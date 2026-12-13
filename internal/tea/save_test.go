package tea

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// validSave is a usable save of testContent: z1 cleared, two expeditions
// taken, one item in the bag and one worn.
func validSave() model.CampaignSave {
	return model.CampaignSave{
		Format:      model.SaveFormat,
		Seed:        5,
		Cleared:     map[string]bool{"z1": true},
		Expeditions: 2,
		Roster: []model.SavedUnit{
			{ID: "player_1", TemplateID: "goblin", Position: 0},
			{ID: "player_2", TemplateID: "orc", Position: 2},
		},
		Bag:      []string{"a_item"},
		Equipped: map[string][2]string{"player_1": {"b_item", ""}, "player_2": {}},
	}
}

func mustJSON(t *testing.T, s model.CampaignSave) []byte {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestDecodeSave(t *testing.T) {
	edit := func(f func(*model.CampaignSave)) model.CampaignSave {
		s := validSave()
		f(&s)
		return s
	}
	valid := mustJSON(t, validSave())
	tests := []struct {
		name    string
		data    []byte
		wantErr string // "" = accepted
	}{
		{name: "valid", data: valid},
		{name: "empty file", data: []byte{}, wantErr: "corrupt"},
		{name: "truncated", data: valid[:len(valid)/2], wantErr: "corrupt"},
		{name: "other format", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Format = 2 })), wantErr: "format 2"},
		{name: "unknown zone", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Cleared = map[string]bool{"zz": true} })), wantErr: `unknown zone "zz"`},
		{name: "unknown template", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Roster[1].TemplateID = "dragon" })), wantErr: "unknown unit template"},
		{name: "unknown item in bag", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Bag = []string{"x_item"} })), wantErr: "unknown item"},
		{name: "unknown item in slot", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Equipped["player_2"] = [2]string{"", "x_item"} })), wantErr: "unknown item"},
		{name: "no units", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Roster, s.Equipped = nil, map[string][2]string{} })), wantErr: "no units"},
		{name: "duplicate unit id", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Roster[1].ID = "player_1" })), wantErr: "duplicate unit id"},
		{name: "slots for a unit not in the roster", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Equipped["ghost"] = [2]string{} })), wantErr: "not in the roster"},
		{name: "unit without slots", data: mustJSON(t, edit(func(s *model.CampaignSave) { delete(s.Equipped, "player_2") })), wantErr: "no item slots"},
		{name: "negative expeditions", data: mustJSON(t, edit(func(s *model.CampaignSave) { s.Expeditions = -1 })), wantErr: "expeditions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeSave(tt.data, testContent())
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("DecodeSave: %v", err)
				}
				if !reflect.DeepEqual(got, validSave()) {
					t.Errorf("decoded %+v, want %+v", got, validSave())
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

func readSave(t *testing.T, path string) model.CampaignSave {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := DecodeSave(data, testContent())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSaveCampaign_WritesAndReadsBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "campaign.json")
	if got := SaveCampaign(path, validSave())(); got != (model.CampaignSaved{}) {
		t.Fatalf("SaveCampaign = %+v, want success", got)
	}
	if got := readSave(t, path); !reflect.DeepEqual(got, validSave()) {
		t.Errorf("read back %+v, want %+v", got, validSave())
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
	if got := SaveCampaign(path, validSave())(); got != (model.CampaignSaved{}) {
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
		if got := SaveCampaign(path, validSave())(); got != (model.CampaignSaved{}) {
			t.Fatalf("first save failed: %+v", got)
		}
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		other := validSave()
		other.Expeditions = 9
		got := SaveCampaign(path, other)()
		saved, ok := got.(model.CampaignSaved)
		if !ok || saved.Code != 1 || saved.Message == "" {
			t.Fatalf("SaveCampaign = %+v, want Code 1 with a message", got)
		}
		if s := readSave(t, path); !reflect.DeepEqual(s, validSave()) {
			t.Errorf("old save changed to %+v", s)
		}
	})
	t.Run("path is a directory", func(t *testing.T) {
		path := t.TempDir()
		got := SaveCampaign(path, validSave())()
		if saved, ok := got.(model.CampaignSaved); !ok || saved.Code != 1 {
			t.Fatalf("SaveCampaign = %+v, want Code 1", got)
		}
	})
}

func TestDeleteSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "campaign.json")
	if err := os.WriteFile(path, mustJSON(t, validSave()), 0o600); err != nil {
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

func readSaveIn(t *testing.T, path string, c template.Content) model.CampaignSave {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := DecodeSave(data, c)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// resumeFrom is what Continue does after a quit: a fresh title model resumes
// the file on disk.
func resumeFrom(t *testing.T, path string, c template.Content) Model {
	t.Helper()
	m, _ := titleModel().Update(model.CampaignResumed{Save: readSaveIn(t, path, c), Content: c, SavePath: path})
	if m.Phase != model.PhaseHub {
		t.Fatalf("resume: phase %d, want the hub", m.Phase)
	}
	return m
}

func TestAutosave_Points(t *testing.T) {
	r, path, c := savedRuntime(t)
	check := func(step string, want model.CampaignSave) {
		t.Helper()
		if got := readSaveIn(t, path, c); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: file %+v\nwant %+v", step, got, want)
		}
	}
	start := r.model.CampaignSave()
	check("CampaignStarted", start)
	if start.Expeditions != 0 || len(start.Cleared) != 0 || len(start.Roster) != 5 {
		t.Errorf("start save %+v", start)
	}

	r.dispatch(model.ZoneSelected{ZoneID: "marches"})
	want := start
	want.Expeditions = 1
	check("ZoneSelected", want)

	r.dispatch(model.ExpeditionAbandoned{})
	check("abandon", r.model.CampaignSave())
	r.dispatch(model.ResultsClosed{})

	clearZone(t, r, "marches")
	check("clear", r.model.CampaignSave())
	if s := readSaveIn(t, path, c); !s.Cleared["marches"] || s.Expeditions != 2 {
		t.Errorf("clear save %+v, want marches cleared after 2 expeditions", s)
	}

	r.dispatch(model.ResultsClosed{})
	equipFirstBagItem(t, r)
	check("hub ItemDropped", r.model.CampaignSave())

	r.dispatch(model.ZoneSelected{ZoneID: "barrows"})
	r.dispatch(model.ChoiceSelected{Index: 0})
	r.dispatch(model.CombatEnded{Victor: model.VictorEnemy})
	check("defeat", r.model.CampaignSave())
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

func TestResume_RoundTrip(t *testing.T) {
	r, _, c := savedRuntime(t)
	clearZone(t, r, "marches")
	r.dispatch(model.ResultsClosed{})
	equipFirstBagItem(t, r)
	orig := r.model
	data, err := json.Marshal(orig.CampaignSave())
	if err != nil {
		t.Fatal(err)
	}
	s, err := DecodeSave(data, c)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := titleModel().Update(model.CampaignResumed{Save: s, Content: c, SavePath: orig.SavePath})
	if m.Phase != model.PhaseHub {
		t.Fatalf("phase %d, want the hub", m.Phase)
	}
	for name, eq := range map[string]bool{
		"PlayerRoster":         reflect.DeepEqual(m.PlayerRoster, orig.PlayerRoster),
		"Bag":                  reflect.DeepEqual(m.Bag, orig.Bag),
		"Equipped":             reflect.DeepEqual(m.Equipped, orig.Equipped),
		"Campaign.Cleared":     reflect.DeepEqual(m.Campaign.Cleared, orig.Campaign.Cleared),
		"Campaign.Expeditions": m.Campaign.Expeditions == orig.Campaign.Expeditions,
		"Seed":                 m.Seed == orig.Seed,
		"SavePath":             m.SavePath == orig.SavePath,
	} {
		if !eq {
			t.Errorf("%s differs after resume", name)
		}
	}
	if !reflect.DeepEqual(m.PlayerRoster, orig.PlayerRoster) {
		t.Logf("resumed %+v\noriginal %+v", m.PlayerRoster, orig.PlayerRoster)
	}
}

func TestResume_ReplaysLikeTheOriginal(t *testing.T) {
	r, path, c := savedRuntime(t)
	clearZone(t, r, "marches")
	r.dispatch(model.ResultsClosed{})
	resumed := NewRuntime(resumeFrom(t, path, c))
	r.dispatch(model.ZoneSelected{ZoneID: "barrows"})
	resumed.dispatch(model.ZoneSelected{ZoneID: "barrows"})
	if !r.model.HasNextFight || !reflect.DeepEqual(resumed.model.NextFight, r.model.NextFight) {
		t.Errorf("resumed draws %+v, original %+v", resumed.model.NextFight, r.model.NextFight)
	}
}

func TestQuitMidExpedition_ResumesAsAbandoned(t *testing.T) {
	r, path, c := savedRuntime(t)
	before := r.model.PlayerRoster
	r.dispatch(model.ZoneSelected{ZoneID: "marches"})
	r.dispatch(model.ChoiceSelected{Index: 0})
	r.dispatch(model.CombatEnded{Victor: model.VictorPlayer})
	r.dispatch(model.ChoiceSelected{Index: 0}) // fight 1's level-up
	if reflect.DeepEqual(r.model.PlayerRoster, before) {
		t.Fatal("fixture: the level-up did not change the party")
	}
	m := resumeFrom(t, path, c) // the game quit mid-expedition
	if !reflect.DeepEqual(m.PlayerRoster, before) || m.Campaign.Expeditions != 1 || len(m.Campaign.Cleared) != 0 {
		t.Errorf("resumed expeditions %d cleared %v; party restored %v", m.Campaign.Expeditions, m.Campaign.Cleared, reflect.DeepEqual(m.PlayerRoster, before))
	}
	m, _ = m.Update(model.ZoneSelected{ZoneID: "marches"})
	if m.Campaign.Expeditions != 2 || m.ExpeditionSeed() == r.model.ExpeditionSeed() {
		t.Errorf("next expedition %d seed %d, want expedition 2 with a new seed (quit one %d)", m.Campaign.Expeditions, m.ExpeditionSeed(), r.model.ExpeditionSeed())
	}
}

func TestQuitOnResults_KeepsTheClear(t *testing.T) {
	r, path, c := savedRuntime(t)
	clearZone(t, r, "marches") // ESC here quits the game
	m := resumeFrom(t, path, c)
	if !m.Campaign.Cleared["marches"] || !reflect.DeepEqual(m.Bag, r.model.Bag) || !reflect.DeepEqual(m.PlayerRoster, r.model.PlayerRoster) {
		t.Errorf("resumed cleared %v bag %v, want the clear and its gains %v", m.Campaign.Cleared, m.Bag, r.model.Bag)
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
	_, typeErr := DecodeSave([]byte(`{"roster": "x"}`), testContent())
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
	got, ok := SaveCampaign(path, validSave())().(model.CampaignSaved)
	if !ok || got.Code != 1 || strings.Contains(got.Message, dir) {
		t.Errorf("got %+v, want Code 1 and a message without the path", got)
	}
}
