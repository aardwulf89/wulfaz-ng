package tea

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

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
			return model.CampaignSaved{Code: 1, Message: err.Error()}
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
	cerr := f.Close()
	if err = errors.Join(werr, cerr); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("writing temp save: %w", err)
	}
	if err = os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replacing save: %w", err)
	}
	return nil
}

// DeleteSave returns the Cmd that removes the save at path. A missing file
// counts as deleted.
func DeleteSave(path string) model.Cmd {
	return func() model.Msg {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return model.SaveDeleted{Code: 1, Message: err.Error()}
		}
		return model.SaveDeleted{}
	}
}
