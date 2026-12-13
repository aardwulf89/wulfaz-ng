package tea

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// Saving (spec N, N2, P3a): the save is the whole Model, written to one JSON
// file by a Cmd, so Update stays pure; a Model with no SavePath (the sim,
// tests) never saves.

// saveFile is the save file: the Model with the shape of the build that
// wrote it.
type saveFile struct {
	Shape string `json:"shape"`
	Model Model  `json:"model"`
}

// runningFields are the Model's fields that belong to the running game, not
// to the campaign: a save leaves them out, and resume takes them from the
// game it resumes in.
var runningFields = map[string]bool{"Content": true, "Settings": true, "SavePath": true, "SaveNotice": true}

// SaveShape identifies the saved Model's type: the first 16 hex digits of
// the sha256 of its shape and of the saved enums' values. A build that
// changes either refuses an older save with no version to bump.
func SaveShape() string { return saveShape() }

var saveShape = sync.OnceValue(func() string {
	return saveShapeOf(reflect.TypeFor[Model](), saveEnums())
})

// saveShapeOf hashes struct type t's saved fields (all but runningFields)
// with the enum table enums.
func saveShapeOf(t reflect.Type, enums string) string {
	var b strings.Builder
	for f := range t.Fields() {
		if runningFields[f.Name] {
			continue
		}
		fmt.Fprintf(&b, "%s %s;", f.Name, shapeOf(f.Type))
	}
	b.WriteString(enums)
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])[:16]
}

// saveEnums is the name=value table of the iota enums the save holds as
// numbers. The reflected type cannot see a constant added or reordered, so
// this table carries them into the shape. A new enum in the Model belongs
// here.
func saveEnums() string {
	var b strings.Builder
	add := func(name string, v int) { fmt.Fprintf(&b, "%s=%d;", name, v) }
	add("PhaseMenu", int(model.PhaseMenu))
	add("PhaseCombat", int(model.PhaseCombat))
	add("PhaseInterCombat", int(model.PhaseInterCombat))
	add("PhaseCampaignWon", int(model.PhaseCampaignWon))
	add("PhaseHub", int(model.PhaseHub))
	add("PhaseExpeditionEnded", int(model.PhaseExpeditionEnded))
	add("CombatSetup", int(model.CombatSetup))
	add("CombatActive", int(model.CombatActive))
	add("CombatResolved", int(model.CombatResolved))
	add("DicePhaseNone", int(model.DicePhaseNone))
	add("DicePhasePreview", int(model.DicePhasePreview))
	add("DicePhasePlayerCommand", int(model.DicePhasePlayerCommand))
	add("DicePhaseExecution", int(model.DicePhaseExecution))
	add("DicePhaseRoundEnd", int(model.DicePhaseRoundEnd))
	add("OutcomeUnknown", int(model.OutcomeUnknown))
	add("OutcomeCleared", int(model.OutcomeCleared))
	add("OutcomeDefeated", int(model.OutcomeDefeated))
	add("OutcomeAbandoned", int(model.OutcomeAbandoned))
	add("ChoiceReward", int(model.ChoiceReward))
	add("ChoiceFight", int(model.ChoiceFight))
	add("MenuRowUnknown", int(model.MenuRowUnknown))
	add("MenuRowResolution", int(model.MenuRowResolution))
	add("MenuRowFullscreen", int(model.MenuRowFullscreen))
	add("MenuRowVSync", int(model.MenuRowVSync))
	add("MenuRowTargetButton", int(model.MenuRowTargetButton))
	add("MenuRowQuitToTitle", int(model.MenuRowQuitToTitle))
	add("MenuRowAbandon", int(model.MenuRowAbandon))
	add("MenuRowExit", int(model.MenuRowExit))
	add("ConfirmNone", int(model.ConfirmNone))
	add("ConfirmAbandon", int(model.ConfirmAbandon))
	add("ConfirmNewCampaign", int(model.ConfirmNewCampaign))
	add("ConfirmQuitUnsaved", int(model.ConfirmQuitUnsaved))
	add("ConfirmExitUnsaved", int(model.ConfirmExitUnsaved))
	return b.String()
}

// shapeOf is a deterministic text of t: its kind and name, and for a
// struct its fields in order, for a map its key and element, for a slice
// or array its element (and length). Interfaces are "any". A type met
// again inside itself is written by name only.
func shapeOf(t reflect.Type) string {
	var b strings.Builder
	writeShape(&b, t, map[reflect.Type]bool{})
	return b.String()
}

func writeShape(b *strings.Builder, t reflect.Type, seen map[reflect.Type]bool) {
	fmt.Fprintf(b, "%s:%s", t.Kind(), t.String())
	if seen[t] {
		return
	}
	switch t.Kind() {
	case reflect.Struct:
		seen[t] = true
		b.WriteString("{")
		for f := range t.Fields() {
			fmt.Fprintf(b, "%s %s ", f.Name, f.Tag.Get("json"))
			writeShape(b, f.Type, seen)
			b.WriteString(";")
		}
		b.WriteString("}")
		delete(seen, t)
	case reflect.Map:
		b.WriteString("[")
		writeShape(b, t.Key(), seen)
		b.WriteString("]")
		writeShape(b, t.Elem(), seen)
	case reflect.Array:
		fmt.Fprintf(b, "[%d]", t.Len())
		writeShape(b, t.Elem(), seen)
	case reflect.Slice, reflect.Pointer:
		b.WriteString("[]")
		writeShape(b, t.Elem(), seen)
	case reflect.Interface:
		b.WriteString("any")
	}
}

// EncodeSave is m's save file: compact JSON of m without its running fields.
func (m Model) EncodeSave() ([]byte, error) {
	m.Content, m.Settings, m.SavePath, m.SaveNotice = template.Content{}, model.Settings{}, "", ""
	data, err := json.Marshal(saveFile{Shape: SaveShape(), Model: m})
	if err != nil {
		return nil, fmt.Errorf("encoding save: %w", err)
	}
	return data, nil
}

// DecodeSave parses a save file into its Model, with Content c. It refuses
// corrupt JSON, a save of another shape, and a save that names an id c does
// not have. Its error is one line, for the title screen's notice.
func DecodeSave(data []byte, c template.Content) (Model, error) {
	// The shape is read first: another build's Model may not decode at all.
	var f struct {
		Shape string          `json:"shape"`
		Model json.RawMessage `json:"model"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return Model{}, fmt.Errorf("corrupt save: %w", err)
	}
	if f.Shape != SaveShape() {
		return Model{}, errors.New("save from another build")
	}
	var m Model
	if err := json.Unmarshal(f.Model, &m); err != nil {
		return Model{}, fmt.Errorf("corrupt save: %w", err)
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
