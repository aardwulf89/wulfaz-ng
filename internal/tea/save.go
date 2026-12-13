package tea

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// Saving (spec N, N2): the campaign is written to one JSON file by a Cmd, so
// Update stays pure; a Model with no SavePath (the sim, tests) never saves.

// DecodeSave parses a save file and validates it against the content. Its
// error is one line, for the title screen's notice.
func DecodeSave(data []byte, c template.Content) (model.CampaignSave, error) {
	var s model.CampaignSave
	if err := json.Unmarshal(data, &s); err != nil {
		return model.CampaignSave{}, fmt.Errorf("corrupt save: %w", err)
	}
	if err := ValidateSave(s, c); err != nil {
		return model.CampaignSave{}, err
	}
	return s, nil
}

// ValidateSave reports why s cannot be resumed with content c: another
// format version, or an ID the content does not have.
func ValidateSave(s model.CampaignSave, c template.Content) error {
	if s.Format != model.SaveFormat {
		return fmt.Errorf("save format %d, this build reads %d", s.Format, model.SaveFormat)
	}
	if s.Expeditions < 0 {
		return errors.New("negative expeditions")
	}
	for id := range s.Cleared {
		if _, ok := c.Route.Zone(id); !ok {
			return fmt.Errorf("unknown zone %q", id)
		}
	}
	if len(s.Roster) == 0 {
		return errors.New("no units")
	}
	inRoster := make(map[string]bool, len(s.Roster))
	for _, u := range s.Roster {
		if u.ID == "" {
			return errors.New("a unit has no id")
		}
		if inRoster[u.ID] {
			return fmt.Errorf("duplicate unit id %q", u.ID)
		}
		inRoster[u.ID] = true
		if _, ok := c.Units[u.TemplateID]; !ok {
			return fmt.Errorf("unknown unit template %q", u.TemplateID)
		}
		if _, ok := s.Equipped[u.ID]; !ok {
			return fmt.Errorf("unit %q has no item slots", u.ID)
		}
	}
	items := append([]string(nil), s.Bag...)
	for id, slots := range s.Equipped {
		if !inRoster[id] {
			return fmt.Errorf("slots for %q, not in the roster", id)
		}
		for _, item := range slots {
			if item != "" {
				items = append(items, item)
			}
		}
	}
	for _, item := range items {
		if _, ok := c.Items[item]; !ok {
			return fmt.Errorf("unknown item %q", item)
		}
	}
	return nil
}

// SaveCampaign returns the Cmd that writes s to path: the directory is
// created if missing, and the file is replaced by a rename, so a failed
// write leaves the old save whole.
func SaveCampaign(path string, s model.CampaignSave) model.Cmd {
	return func() model.Msg {
		if err := writeSave(path, s); err != nil {
			return model.CampaignSaved{Code: 1, Message: SaveErrorReason(err)}
		}
		return model.CampaignSaved{}
	}
}

func writeSave(path string, s model.CampaignSave) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding save: %w", err)
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating save dir: %w", err)
	}
	f, err := os.CreateTemp(dir, ".campaign-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp save: %w", err)
	}
	tmp := f.Name()
	_, werr := f.Write(data)
	serr := f.Sync() // the bytes reach the disk before the rename makes them the save
	cerr := f.Close()
	if err = errors.Join(werr, serr, cerr); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("writing temp save: %w", err)
	}
	if err = os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replacing save: %w", err)
	}
	return nil
}

// SaveErrorReason is err in a few words for a one-line notice: a file
// error's cause without its paths, "corrupt save" for JSON that won't
// decode, and any other error (a validation failure) as it is.
func SaveErrorReason(err error) string {
	var pathErr *fs.PathError
	var linkErr *os.LinkError
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &pathErr):
		return pathErr.Err.Error()
	case errors.As(err, &linkErr):
		return linkErr.Err.Error()
	case errors.As(err, &syntaxErr), errors.As(err, &typeErr):
		return "corrupt save"
	}
	return err.Error()
}

// DeleteSave returns the Cmd that removes the save at path. A missing file
// counts as deleted.
func DeleteSave(path string) model.Cmd {
	return func() model.Msg {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return model.SaveDeleted{Code: 1, Message: SaveErrorReason(err)}
		}
		return model.SaveDeleted{}
	}
}

// CampaignSave is the campaign as the save file holds it: the progress and
// the live party (in the hub, or at an expedition's start, the party the
// expedition set out with).
func (m Model) CampaignSave() model.CampaignSave {
	roster := make([]model.SavedUnit, len(m.PlayerRoster))
	for i, u := range m.PlayerRoster {
		roster[i] = model.SavedUnit{ID: u.ID, TemplateID: u.TemplateID, Position: u.Position}
	}
	return model.CampaignSave{
		Format:      model.SaveFormat,
		Seed:        m.Seed,
		Cleared:     maps.Clone(m.Campaign.Cleared),
		Expeditions: m.Campaign.Expeditions,
		Roster:      roster,
		Bag:         slices.Clone(m.Bag),
		Equipped:    maps.Clone(m.Equipped),
	}
}

// autosave is the Cmd that writes m's campaign to m.SavePath, or nil when
// m has no SavePath.
func (m Model) autosave() model.Cmd {
	if m.SavePath == "" {
		return nil
	}
	return SaveCampaign(m.SavePath, m.CampaignSave())
}

// withSave runs save before cmd. With no save it is cmd unchanged, so a
// Model without a SavePath returns exactly the Cmds it would without saving.
func withSave(save, cmd model.Cmd) model.Cmd {
	switch {
	case save == nil:
		return cmd
	case cmd == nil:
		return save
	}
	return model.Batch(save, cmd)
}

// resume handles CampaignResumed: on the title, with a save valid for its
// content, the campaign continues in the hub. Each unit is rebuilt from its
// template at full HP, as the hub holds it.
func (m Model) resume(msg model.CampaignResumed) (Model, model.Cmd) {
	if m.Phase != model.PhaseMenu || ValidateSave(msg.Save, msg.Content) != nil {
		return m, nil
	}
	s := msg.Save
	m = m.fresh()
	m.Seed = s.Seed
	m.Content = msg.Content
	m.SavePath = msg.SavePath
	roster := make([]entity.Unit, len(s.Roster))
	for i, su := range s.Roster {
		u := instantiate(msg.Content, su.TemplateID, su.ID)
		u.Position = su.Position
		roster[i] = nextFightVitals(u, false)
	}
	m.PlayerRoster = roster
	m.Bag = slices.Clone(s.Bag)
	m.Equipped = maps.Clone(s.Equipped)
	cleared := maps.Clone(s.Cleared)
	if cleared == nil {
		cleared = map[string]bool{}
	}
	m.Campaign = model.Campaign{Cleared: cleared, Expeditions: s.Expeditions}
	m.Phase = model.PhaseHub
	return m, nil
}
