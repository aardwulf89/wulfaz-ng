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

// Saving (spec N, N2, P3a): the save is the whole Model, written to one JSON
// file by a Cmd, so Update stays pure; a Model with no SavePath (the sim,
// tests) never saves.

// SaveVersion is the save file's format. Bump it when a Model change makes
// an older save unsafe to resume: a field renamed or retyped, an iota enum
// reordered (TestSaveVersion_EnumsPinned catches that one), or a value's
// meaning changed. A new field needs no bump when its zero value is right
// for an older save: the save decodes it as zero, and drops fields the
// Model no longer has.
//
// 2: Q1, one die per unit.
// 3: Q2, face keywords, side layers and new event kinds.
// 4: Q3, dice-use history, fled units, die use counts, new event kinds.
// 5: Q4, statuses.
// 6: Q5, a save in the preview has already fired its first-roll cantrips.
const SaveVersion = 6

// saveFile is the save file: the Model with the format it is written in.
type saveFile struct {
	Version int   `json:"version"`
	Model   Model `json:"model"`
}

// SaveVersionError is a save written in a format other than SaveVersion.
// A save from before formats were numbered reads as format 0.
type SaveVersionError struct {
	Got int
}

func (e *SaveVersionError) Error() string {
	return fmt.Sprintf("save format %d; the game reads format %d", e.Got, SaveVersion)
}

// EncodeSave is m's save file: compact JSON of m without its running
// fields (Content, Settings, SavePath, SaveNotice), which belong to the
// running game: resume takes them from the game it resumes in.
func (m Model) EncodeSave() ([]byte, error) {
	m.Content, m.Settings, m.SavePath, m.SaveNotice = template.Content{}, model.Settings{}, "", ""
	data, err := json.Marshal(saveFile{Version: SaveVersion, Model: m})
	if err != nil {
		return nil, fmt.Errorf("encoding save: %w", err)
	}
	return data, nil
}

// DecodeSave parses a save file into its Model, with Content c. It refuses
// malformed JSON, a format other than SaveVersion (a *SaveVersionError), a
// field whose JSON type no longer fits the Model, and a save that names an
// id c does not have. Its error is one line, for the title screen's notice.
func DecodeSave(data []byte, c template.Content) (Model, error) {
	// The version is read first: another format's Model may not decode.
	var f struct {
		Version int             `json:"version"`
		Model   json.RawMessage `json:"model"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return Model{}, fmt.Errorf("corrupt save: %w", err)
	}
	if f.Version != SaveVersion {
		return Model{}, &SaveVersionError{Got: f.Version}
	}
	var m Model
	if err := json.Unmarshal(f.Model, &m); err != nil {
		return Model{}, fmt.Errorf("unreadable save: %w", err)
	}
	if err := checkRefs(m, c); err != nil {
		return Model{}, err
	}
	m.Content = c
	return m, nil
}

// checkRefs reports the first id of m that later code looks up in c and c
// does not have.
func checkRefs(m Model, c template.Content) error {
	zones := slices.Collect(maps.Keys(m.Campaign.Cleared))
	if m.Campaign.HasSnapshot {
		zones = append(zones, m.Campaign.ZoneID)
	}
	if m.Expedition.ZoneID != "" {
		zones = append(zones, m.Expedition.ZoneID)
	}
	for _, id := range zones {
		if _, ok := c.Route.Zone(id); !ok {
			return fmt.Errorf("unknown zone %q", id)
		}
	}
	for _, units := range [][]entity.Unit{m.PlayerRoster, m.Campaign.Snapshot.Roster, m.Combat.PlayerUnits, m.Combat.EnemyUnits, m.NextFight.EnemyUnits} {
		for _, u := range units {
			if _, ok := c.Units[u.TemplateID]; !ok {
				return fmt.Errorf("unknown unit template %q", u.TemplateID)
			}
		}
	}
	items := slices.Concat(m.Bag, m.Campaign.Snapshot.Bag)
	for _, equipped := range []map[string][2]string{m.Equipped, m.Campaign.Snapshot.Equipped} {
		for _, slots := range equipped {
			items = append(items, slots[:]...)
		}
	}
	for _, o := range m.RewardOptions {
		items = append(items, o.ItemID)
	}
	for _, id := range items {
		if _, ok := c.Items[id]; id != "" && !ok {
			return fmt.Errorf("unknown item %q", id)
		}
	}
	encounters := []string{m.CurrentEncounterID}
	if m.HasNextFight {
		encounters = append(encounters, m.NextFight.EncounterID)
	}
	for _, id := range encounters {
		if id != "" && !slices.ContainsFunc(c.Encounters, func(e template.EncounterTemplate) bool { return e.ID == id }) {
			return fmt.Errorf("unknown encounter %q", id)
		}
	}
	return nil
}

// SaveCampaign returns the Cmd that writes m's save to path: the directory
// is created if missing, and the file is replaced by a rename, so a failed
// write leaves the old save whole.
func SaveCampaign(path string, m Model) model.Cmd {
	return func() model.Msg {
		data, err := m.EncodeSave()
		if err != nil {
			return model.CampaignSaved{Code: 1, Message: SaveErrorReason(err)}
		}
		return writeSaveCmd(path, data)()
	}
}

// writeSaveCmd returns the Cmd that writes an encoded save to path.
func writeSaveCmd(path string, data []byte) model.Cmd {
	return func() model.Msg {
		if err := writeSave(path, data); err != nil {
			return model.CampaignSaved{Code: 1, Message: SaveErrorReason(err)}
		}
		return model.CampaignSaved{}
	}
}

func writeSave(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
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
// error's cause without its paths, "corrupt save" for malformed JSON,
// "unreadable save" for JSON that doesn't fit the Model, and any other
// error (a format or validation failure) as it is.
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
	case errors.As(err, &syntaxErr):
		return "corrupt save"
	case errors.As(err, &typeErr):
		if typeErr.Field != "" {
			return "unreadable save: field " + typeErr.Field
		}
		return "unreadable save"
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

// autosave is the Cmd that writes m's save to m.SavePath. The Runtime runs
// it once an action's or a setup Msg's whole Cmd chain has settled, so the
// save never holds a state with a Cmd still pending. It is nil with no
// SavePath, on the title (no campaign), and after the win (its save is
// deleted).
func (m Model) autosave() model.Cmd {
	if m.SavePath == "" || m.Phase == model.PhaseMenu || m.Phase == model.PhaseCampaignWon {
		return nil
	}
	return SaveCampaign(m.SavePath, m)
}

// resume handles CampaignResumed: on the title, a save that decodes with
// msg's content replaces the Model, which continues in its saved phase. The
// running Version and Settings stay. Every menu action saves, so the menu is
// set afresh: open on a fight (P3a), closed elsewhere, never in a confirm.
// A fight's end-turn prompt is dropped: the menu can't open over it, and
// under it the menu's Msgs would wait (final review Critical 1).
func (m Model) resume(msg model.CampaignResumed) (Model, model.Cmd) {
	if m.Phase != model.PhaseMenu {
		return m, nil
	}
	saved, err := DecodeSave(msg.Data, msg.Content)
	if err != nil {
		return m, nil
	}
	saved.Version, saved.Settings = m.Version, m.Settings
	saved.SavePath, saved.SaveNotice = msg.SavePath, ""
	saved.Menu = model.Menu{Open: saved.Phase == model.PhaseCombat}
	saved.Combat.EndTurnConfirmPending = false
	return saved, nil
}
