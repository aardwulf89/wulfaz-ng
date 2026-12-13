package tea

import (
	"bytes"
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
	"syscall"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// midFightModel is a real z1 fight in dice use, with all dice locked, one
// die selected and an undo log: the richest state a save holds. Its
// running fields are set so the tests can see them left out.
func midFightModel(t *testing.T) Model {
	t.Helper()
	r := NewRuntime(fightCardModel())
	do := func(k ActionKey) {
		t.Helper()
		if !r.DoKey(k, 1) {
			t.Fatalf("fixture: %s not listed", k.Type)
		}
	}
	do(KeyFor[model.ChoiceSelected](ActionKey{Index: 0}))
	do(KeyFor[model.PreviewDone](ActionKey{}))
	do(KeyFor[model.AllDiceLocked](ActionKey{}))
	do(KeyFor[model.DieSelected](ActionKey{Unit: r.model.Combat.PlayerUnits[0].ID}))
	m := r.model
	if m.Phase != model.PhaseCombat || len(m.Combat.EnemyUnits) == 0 || !m.HasUndo || m.Combat.SelectedUnitID == "" {
		t.Fatalf("fixture: phase %d enemies %d undo %v selected %q", m.Phase, len(m.Combat.EnemyUnits), m.HasUndo, m.Combat.SelectedUnitID)
	}
	m.Combat.PauseMenuCursor = 2
	m.SavePath, m.Settings, m.SaveNotice = "/x", vsync, "n"
	return m
}

func mustEncode(t *testing.T, m Model) []byte {
	t.Helper()
	data, err := m.EncodeSave()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestEncodeSave_LeavesOutTheRunningFields(t *testing.T) {
	data := mustEncode(t, midFightModel(t))
	var file map[string]json.RawMessage
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if len(file) != 2 || file["shape"] == nil || file["model"] == nil {
		t.Fatalf("keys %v, want shape and model", slices.Sorted(maps.Keys(file)))
	}
	var m Model
	if err := json.Unmarshal(file["model"], &m); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.Content, template.Content{}) || m.Settings != (model.Settings{}) || m.SavePath != "" || m.SaveNotice != "" {
		t.Errorf("saved running fields: content %v settings %+v path %q notice %q", !reflect.DeepEqual(m.Content, template.Content{}), m.Settings, m.SavePath, m.SaveNotice)
	}
}

func TestDecodeSave_RoundTrip(t *testing.T) {
	data := mustEncode(t, midFightModel(t))
	got, err := DecodeSave(data, testContent())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Content, testContent()) || got.SavePath != "" || got.Settings != (model.Settings{}) || got.SaveNotice != "" {
		t.Errorf("decoded running fields: path %q settings %+v notice %q", got.SavePath, got.Settings, got.SaveNotice)
	}
	if again := mustEncode(t, got); !bytes.Equal(again, data) {
		t.Errorf("re-encode differs:\n%s\nwant\n%s", again, data)
	}
}

func TestDecodeSave(t *testing.T) {
	enc := func(f func(*Model)) []byte {
		m := midFightModel(t)
		f(&m)
		return mustEncode(t, m)
	}
	valid := enc(func(*Model) {})
	otherBuild := bytes.Replace(valid, []byte(`"shape":"`+SaveShape()+`"`), []byte(`"shape":"0000000000000000"`), 1)
	tests := []struct {
		name    string
		data    []byte
		wantErr string // "" = accepted
	}{
		{name: "valid", data: valid},
		{name: "empty file", data: []byte{}, wantErr: "corrupt"},
		{name: "truncated", data: valid[:len(valid)/2], wantErr: "corrupt"},
		{name: "another build", data: otherBuild, wantErr: "another build"},
		{name: "unknown zone", data: enc(func(m *Model) { m.Campaign.Cleared = map[string]bool{"zz": true} }), wantErr: `unknown zone "zz"`},
		{name: "unknown template", data: enc(func(m *Model) { m.PlayerRoster[1].TemplateID = "dragon" }), wantErr: `unknown unit template "dragon"`},
		{name: "unknown enemy template", data: enc(func(m *Model) { m.Combat.EnemyUnits[0].TemplateID = "dragon" }), wantErr: `unknown unit template "dragon"`},
		{name: "unknown item in bag", data: enc(func(m *Model) { m.Bag = []string{"x_item"} }), wantErr: `unknown item "x_item"`},
		{name: "unknown item in slot", data: enc(func(m *Model) {
			m.Equipped = map[string][2]string{m.PlayerRoster[0].ID: {"", "x_item"}}
		}), wantErr: `unknown item "x_item"`},
		{name: "unknown reward item", data: enc(func(m *Model) {
			m.RewardOptions = []model.RewardOption{{Kind: model.KindItem, ItemID: "x_item"}}
		}), wantErr: `unknown item "x_item"`},
		{name: "unknown encounter", data: enc(func(m *Model) { m.CurrentEncounterID = "nowhere" }), wantErr: `unknown encounter "nowhere"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeSave(tt.data, testContent())
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("DecodeSave: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want one containing %q", err, tt.wantErr)
			}
			if strings.Contains(err.Error(), "\n") {
				t.Errorf("err %q is not one line", err)
			}
		})
	}
}

func TestSaveShape(t *testing.T) {
	type a struct {
		X int
		Y []string
	}
	type b struct {
		X int
		Y []int
	}
	first, again := shapeOf(reflect.TypeFor[a]()), shapeOf(reflect.TypeFor[a]())
	if first != again {
		t.Error("shapeOf is not deterministic")
	}
	if first == shapeOf(reflect.TypeFor[b]()) {
		t.Error("shapeOf misses a changed field type")
	}
	if len(SaveShape()) != 16 {
		t.Errorf("SaveShape %q, want 16 hex digits", SaveShape())
	}
}

func TestResume_Exact(t *testing.T) {
	paused := midFightModel(t)
	paused.Combat.Phase = model.CombatPaused
	for name, saved := range map[string]Model{
		"hub":            hubModel(),
		"between fights": interModel(model.ChoiceReward),
		"paused fight":   paused,
	} {
		t.Run(name, func(t *testing.T) {
			data := mustEncode(t, saved)
			m, _ := titleModel().Update(model.CampaignResumed{Data: data, Content: testContent(), SavePath: "/p"})
			if m.SavePath != "/p" || m.Settings != titleModel().Settings || m.Phase != saved.Phase {
				t.Errorf("path %q settings %+v phase %d", m.SavePath, m.Settings, m.Phase)
			}
			if got := mustEncode(t, m); !bytes.Equal(got, data) {
				t.Errorf("resumed model re-encodes differently")
			}
		})
	}
}

func TestResume_FightOpensPaused(t *testing.T) {
	data := mustEncode(t, midFightModel(t))
	m, _ := titleModel().Update(model.CampaignResumed{Data: data, Content: testContent(), SavePath: "/p"})
	if m.Combat.Phase != model.CombatPaused || m.Combat.PauseMenuCursor != 0 {
		t.Errorf("combat phase %d cursor %d, want paused at row 0", m.Combat.Phase, m.Combat.PauseMenuCursor)
	}
}

func TestResume_RefusesBadDataAndOtherPhases(t *testing.T) {
	data := mustEncode(t, hubModel())
	if m, _ := titleModel().Update(model.CampaignResumed{Data: []byte("{"), Content: testContent()}); !reflect.DeepEqual(m, titleModel()) {
		t.Error("bad data changed the title model")
	}
	hub := hubModel()
	if m, _ := hub.Update(model.CampaignResumed{Data: data, Content: testContent()}); !reflect.DeepEqual(m, hub) {
		t.Error("a resume outside the title changed the model")
	}
}

func TestSaveCampaign_WritesAndReadsBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "campaign.json")
	if got := SaveCampaign(path, hubModel())(); got != (model.CampaignSaved{}) {
		t.Fatalf("SaveCampaign = %+v, want success", got)
	}
	if got := fileBytes(t, path); !bytes.Equal(got, mustEncode(t, hubModel())) {
		t.Errorf("read back %s, want the encoded hub model", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("dir holds %d entries, want only the save (no temp leftovers)", len(entries))
	}
}

func TestSaveCampaign_CreatesDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "campaign.json")
	if got := SaveCampaign(path, hubModel())(); got != (model.CampaignSaved{}) {
		t.Fatalf("SaveCampaign = %+v, want success", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("save not written: %v", err)
	}
}

func TestSaveCampaign_FailureKeepsOldFile(t *testing.T) {
	t.Run("unwritable dir", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignores directory permissions")
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "campaign.json")
		if got := SaveCampaign(path, hubModel())(); got != (model.CampaignSaved{}) {
			t.Fatalf("first save failed: %+v", got)
		}
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		other := hubModel()
		other.Campaign.Expeditions = 9
		got := SaveCampaign(path, other)()
		saved, ok := got.(model.CampaignSaved)
		if !ok || saved.Code != 1 || saved.Message == "" {
			t.Fatalf("SaveCampaign = %+v, want Code 1 with a message", got)
		}
		if got := fileBytes(t, path); !bytes.Equal(got, mustEncode(t, hubModel())) {
			t.Errorf("old save changed to %s", got)
		}
	})
	t.Run("path is a directory", func(t *testing.T) {
		path := t.TempDir()
		got := SaveCampaign(path, hubModel())()
		if saved, ok := got.(model.CampaignSaved); !ok || saved.Code != 1 {
			t.Fatalf("SaveCampaign = %+v, want Code 1", got)
		}
	})
}

func TestDeleteSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "campaign.json")
	if err := os.WriteFile(path, mustEncode(t, hubModel()), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := DeleteSave(path)(); got != (model.SaveDeleted{}) {
		t.Fatalf("DeleteSave = %+v, want success", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("file still there: %v", err)
	}
	if got := DeleteSave(path)(); got != (model.SaveDeleted{}) {
		t.Errorf("DeleteSave of a missing file = %+v, want success", got)
	}
}

func TestCampaignSaved_SetsAndClearsNotice(t *testing.T) {
	m, cmd := hubModel().Update(model.CampaignSaved{Code: 1, Message: "disk full"})
	if m.SaveNotice != "Could not save the campaign: disk full" || cmd != nil {
		t.Fatalf("notice %q cmd %v", m.SaveNotice, cmd != nil)
	}
	m, _ = m.Update(model.CampaignSaved{})
	if m.SaveNotice != "" {
		t.Errorf("notice %q after a good save, want cleared", m.SaveNotice)
	}
	won := hubModel()
	won.Phase = model.PhaseCampaignWon
	won, _ = won.Update(model.SaveDeleted{Code: 1, Message: "busy"})
	if won.SaveNotice != "Could not delete the finished campaign's save: busy" {
		t.Errorf("notice %q", won.SaveNotice)
	}
}

// ===== N2.2: autosave points, resume, delete on win =====

// savedRuntime is a real-content campaign started in the hub, saving to a
// fresh temp file.
func savedRuntime(t *testing.T) (*Runtime, string, template.Content) {
	t.Helper()
	c := realContent(t)
	roster, err := StartingRoster(c)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "campaign.json")
	r := NewRuntime(titleModel())
	r.dispatch(model.CampaignStarted{Seed: 21, Content: c, Roster: roster, SavePath: path})
	return r, path, c
}

// clearZone plays zone's every fight to a win and takes each reward's first
// option, ending on the results screen.
func clearZone(t *testing.T, r *Runtime, zone string) {
	t.Helper()
	r.dispatch(model.ZoneSelected{ZoneID: zone})
	for r.model.Phase == model.PhaseInterCombat {
		r.dispatch(model.ChoiceSelected{Index: 0}) // fight card
		r.dispatch(model.CombatEnded{Victor: model.VictorPlayer})
		if r.model.Phase == model.PhaseInterCombat && r.model.ChoiceType == model.ChoiceReward {
			r.dispatch(model.ChoiceSelected{Index: 0})
		}
	}
	if r.model.Phase != model.PhaseExpeditionEnded || r.model.Expedition.Outcome != model.OutcomeCleared {
		t.Fatalf("phase %d result %+v, want %s cleared", r.model.Phase, r.model.Expedition, zone)
	}
}

// equipFirstBagItem drags the bag's first item into player_1's slot 0.
func equipFirstBagItem(t *testing.T, r *Runtime) {
	t.Helper()
	if len(r.model.Bag) == 0 {
		t.Fatal("fixture: empty bag")
	}
	r.dispatch(model.ItemDragStarted{From: bagAt(0)})
	r.dispatch(model.ItemDropped{To: slot("player_1", 0)})
	if r.model.Equipped["player_1"][0] == "" {
		t.Fatal("fixture: drop not taken")
	}
}

func fileBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// readSaveIn decodes the save at path with content c.
func readSaveIn(t *testing.T, path string, c template.Content) Model {
	t.Helper()
	m, err := DecodeSave(fileBytes(t, path), c)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// resumeFrom is what Continue does after a quit: a fresh title model resumes
// the file on disk, in its saved phase.
func resumeFrom(t *testing.T, path string, c template.Content) Model {
	t.Helper()
	m, _ := titleModel().Update(model.CampaignResumed{Data: fileBytes(t, path), Content: c, SavePath: path})
	if m.Phase == model.PhaseMenu {
		t.Fatal("resume: still on the title")
	}
	return m
}

func TestAutosave_Points(t *testing.T) {
	r, path, c := savedRuntime(t)
	check := func(step string, expeditions int, cleared bool) {
		t.Helper()
		s := readSaveIn(t, path, c)
		if s.Campaign.Expeditions != expeditions || s.Campaign.Cleared["marches"] != cleared {
			t.Errorf("%s: file expeditions %d cleared %v, want %d %v", step, s.Campaign.Expeditions, s.Campaign.Cleared["marches"], expeditions, cleared)
		}
	}
	check("CampaignStarted", 0, false)
	r.dispatch(model.ZoneSelected{ZoneID: "marches"})
	check("ZoneSelected", 1, false)
	r.dispatch(model.ExpeditionAbandoned{})
	check("abandon", 1, false)
	r.dispatch(model.ResultsClosed{})
	clearZone(t, r, "marches")
	check("clear", 2, true)
	r.dispatch(model.ResultsClosed{})
	equipFirstBagItem(t, r)
	if s := readSaveIn(t, path, c); !reflect.DeepEqual(s.Equipped, r.model.Equipped) {
		t.Errorf("hub ItemDropped: file equipped %v, want %v", s.Equipped, r.model.Equipped)
	}
}

func TestAutosave_NoPathNoCmd(t *testing.T) {
	if _, cmd := titleModel().Update(model.CampaignStarted{Seed: 1, Content: testContent(), Roster: damagedRoster()}); cmd != nil {
		t.Error("CampaignStarted without a path returned a Cmd")
	}
	_, cmd := hubModel().Update(model.ZoneSelected{ZoneID: "z1"})
	if _, ok := cmd().(model.NextFightDrawn); !ok {
		t.Error("ZoneSelected without a path must return only the draw")
	}
	if _, endCmd := interModel(model.ChoiceReward).Update(model.ExpeditionAbandoned{}); endCmd != nil {
		t.Error("an expedition end without a path returned a Cmd")
	}
	hub := hubModel()
	hub.Bag = []string{"a_item"}
	hub.ItemDrag = model.ItemDragState{Active: true, From: bagAt(0)}
	m, dropCmd := hub.Update(model.ItemDropped{To: slot("player_1", 0)})
	if dropCmd != nil || m.Equipped["player_1"][0] != "a_item" {
		t.Errorf("hub drop without a path: cmd %v slot %q", dropCmd != nil, m.Equipped["player_1"][0])
	}
}

func TestResume_ReplaysLikeTheOriginal(t *testing.T) {
	r, path, c := savedRuntime(t)
	clearZone(t, r, "marches")
	resumed := NewRuntime(resumeFrom(t, path, c))
	for _, rt := range []*Runtime{r, resumed} {
		rt.dispatch(model.ResultsClosed{})
		rt.dispatch(model.ZoneSelected{ZoneID: "barrows"})
	}
	if !r.model.HasNextFight || !reflect.DeepEqual(resumed.model.NextFight, r.model.NextFight) {
		t.Errorf("resumed draws %+v, original %+v", resumed.model.NextFight, r.model.NextFight)
	}
}

func TestWin_DeletesSave(t *testing.T) {
	final := func() Model {
		m := combatModel(2)
		m.Campaign.ZoneID = "z2"
		m.Campaign.Cleared = map[string]bool{"z1": true}
		m.CurrentEncounterID = "z2_boss"
		return m
	}
	path := filepath.Join(t.TempDir(), "campaign.json")
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := final()
	m.SavePath = path
	r := NewRuntime(m)
	r.dispatch(model.CombatEnded{Victor: model.VictorPlayer})
	if r.model.Phase != model.PhaseCampaignWon {
		t.Fatalf("phase %d, want the victory screen", r.model.Phase)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("save still there after the win: %v", err)
	}
	if _, cmd := final().Update(model.CombatEnded{Victor: model.VictorPlayer}); cmd != nil {
		t.Error("a win without a path returned a Cmd")
	}
}

// Final review minor: notices stay short — the OS cause without paths, a
// fixed phrase for undecodable JSON, validation messages as they are.
func TestSaveErrorReason(t *testing.T) {
	_, jsonErr := DecodeSave([]byte("{"), testContent())
	_, typeErr := DecodeSave([]byte(`{"model": 3}`), testContent())
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"path error", fmt.Errorf("creating temp save: %w", &fs.PathError{Op: "open", Path: "/a/very/long/path", Err: syscall.EACCES}), "permission denied"},
		{"link error", fmt.Errorf("replacing save: %w", &os.LinkError{Op: "rename", Old: "/x/.tmp", New: "/x/campaign.json", Err: syscall.EISDIR}), "is a directory"},
		{"syntax", jsonErr, "corrupt save"},
		{"type", typeErr, "corrupt save"},
		{"validation", errors.New(`unknown zone "z9"`), `unknown zone "z9"`},
	} {
		if got := SaveErrorReason(tc.err); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSaveCampaign_FailureMessageIsShort(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "campaign.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	got, ok := SaveCampaign(path, hubModel())().(model.CampaignSaved)
	if !ok || got.Code != 1 || strings.Contains(got.Message, dir) {
		t.Errorf("got %+v, want Code 1 and a message without the path", got)
	}
}
