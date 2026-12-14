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

	"wulfaz/internal/entity"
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
	do(KeyFor[model.DieSelected](ActionKey{Unit: firstActingPlayer(t, r.model.Combat)}))
	m := r.model
	if m.Phase != model.PhaseCombat || len(m.Combat.EnemyUnits) == 0 || !m.HasUndo || m.Combat.SelectedUnitID == "" {
		t.Fatalf("fixture: phase %d enemies %d undo %v selected %q", m.Phase, len(m.Combat.EnemyUnits), m.HasUndo, m.Combat.SelectedUnitID)
	}
	m.SavePath, m.Settings, m.SaveNotice = "/x", vsync, "n"
	return m
}

// firstActingPlayer returns the first player unit whose rolled die is not
// blank, so a fixture that selects it has a die that can hit.
func firstActingPlayer(t *testing.T, c model.CombatModel) string {
	t.Helper()
	for _, u := range c.PlayerUnits {
		if c.RolledDice[u.ID].Type() != entity.DieBlank {
			return u.ID
		}
	}
	t.Fatal("fixture: every player die rolled blank")
	return ""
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
	if len(file) != 2 || file["version"] == nil || file["model"] == nil {
		t.Fatalf("keys %v, want version and model", slices.Sorted(maps.Keys(file)))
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

func TestDecodeSave_RoundTripHistoryAndFled(t *testing.T) {
	m := midFightModel(t)
	m.Combat.History = []model.DieUse{{UnitID: "x", Face: 1, Pips: 2, Keywords: []entity.Keyword{entity.KeywordPair}, TargetUnitID: "y"}}
	m.Combat.Fled = []model.FledUnit{{Unit: m.Combat.EnemyUnits[0], Index: 0}}
	rd := m.Combat.RolledDice
	m.Combat.RolledDice = entity.CopyRolledDiceMap(rd)
	for id, d := range m.Combat.RolledDice {
		d.Uses = 1
		m.Combat.RolledDice[id] = d
	}
	data := mustEncode(t, m)
	got, err := DecodeSave(data, testContent())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Combat.History, m.Combat.History) || !reflect.DeepEqual(got.Combat.Fled, m.Combat.Fled) {
		t.Errorf("history %+v fled %+v, want %+v %+v", got.Combat.History, got.Combat.Fled, m.Combat.History, m.Combat.Fled)
	}
	// 6: a save in the preview has fired its first-roll cantrips (Q5), so
	// an older preview save must not resume.
	if SaveVersion != 6 {
		t.Errorf("SaveVersion = %d, want 6", SaveVersion)
	}
}

func TestDecodeSave_RoundTripStatuses(t *testing.T) {
	m := midFightModel(t)
	id := m.Combat.PlayerUnits[0].ID
	m.Combat.Statuses = map[string]model.UnitStatus{id: {
		Poison: 2, Petrified: []int{0, -1},
		Timed:   []model.TimedStatus{{Kind: model.StatusDuplicate, Copy: entity.DieFace{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordCleave}}}},
		Cleanse: model.CleanseBudget{Poison: 1},
	}}
	got, err := DecodeSave(mustEncode(t, m), testContent())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Combat.Statuses, m.Combat.Statuses) {
		t.Errorf("statuses %+v, want %+v", got.Combat.Statuses, m.Combat.Statuses)
	}
}

func TestDecodeSave(t *testing.T) {
	enc := func(f func(*Model)) []byte {
		m := midFightModel(t)
		f(&m)
		return mustEncode(t, m)
	}
	valid := enc(func(*Model) {})
	withVersion := func(v int) []byte {
		return bytes.Replace(valid, fmt.Appendf(nil, `"version":%d`, SaveVersion), fmt.Appendf(nil, `"version":%d`, v), 1)
	}
	unknownField := bytes.Replace(valid, []byte(`"model":{`), []byte(`"model":{"NoSuchField":[1,2],`), 1)
	tests := []struct {
		name    string
		data    []byte
		wantErr string // "" = accepted
	}{
		{name: "valid", data: valid},
		{name: "empty file", data: []byte{}, wantErr: "corrupt"},
		{name: "truncated", data: valid[:len(valid)/2], wantErr: "corrupt"},
		{name: "a field this build lacks is ignored", data: unknownField},
		{name: "older format", data: withVersion(SaveVersion - 1), wantErr: fmt.Sprintf("save format %d; the game reads format %d", SaveVersion-1, SaveVersion)},
		{name: "newer format", data: withVersion(SaveVersion + 1), wantErr: fmt.Sprintf("save format %d; the game reads format %d", SaveVersion+1, SaveVersion)},
		{name: "unversioned (shape-era) save", data: []byte(`{"shape":"0123456789abcdef","model":{}}`), wantErr: fmt.Sprintf("save format 0; the game reads format %d", SaveVersion)},
		{name: "a field's type changed", data: fmt.Appendf(nil, `{"version":%d,"model":{"Seed":"x"}}`, SaveVersion), wantErr: "unreadable save"},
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

// TestSaveVersion_EnumsPinned pins the iota enums a save holds as numbers.
// Reordering one, or adding one anywhere but last, changes what an older
// save's numbers mean: bump SaveVersion, then update this table.
func TestSaveVersion_EnumsPinned(t *testing.T) {
	for _, tc := range []struct {
		name      string
		got, want int
	}{
		{"PhaseMenu", int(model.PhaseMenu), 0},
		{"PhaseCombat", int(model.PhaseCombat), 1},
		{"PhaseInterCombat", int(model.PhaseInterCombat), 2},
		{"PhaseCampaignWon", int(model.PhaseCampaignWon), 3},
		{"PhaseHub", int(model.PhaseHub), 4},
		{"PhaseExpeditionEnded", int(model.PhaseExpeditionEnded), 5},
		{"CombatSetup", int(model.CombatSetup), 0},
		{"CombatActive", int(model.CombatActive), 1},
		{"CombatResolved", int(model.CombatResolved), 2},
		{"DicePhaseNone", int(model.DicePhaseNone), 0},
		{"DicePhasePreview", int(model.DicePhasePreview), 1},
		{"DicePhasePlayerCommand", int(model.DicePhasePlayerCommand), 2},
		{"DicePhaseExecution", int(model.DicePhaseExecution), 3},
		{"DicePhaseRoundEnd", int(model.DicePhaseRoundEnd), 4},
		{"OutcomeUnknown", int(model.OutcomeUnknown), 0},
		{"OutcomeCleared", int(model.OutcomeCleared), 1},
		{"OutcomeDefeated", int(model.OutcomeDefeated), 2},
		{"OutcomeAbandoned", int(model.OutcomeAbandoned), 3},
		{"ChoiceReward", int(model.ChoiceReward), 0},
		{"ChoiceFight", int(model.ChoiceFight), 1},
		{"MenuRowUnknown", int(model.MenuRowUnknown), 0},
		{"MenuRowResolution", int(model.MenuRowResolution), 1},
		{"MenuRowFullscreen", int(model.MenuRowFullscreen), 2},
		{"MenuRowVSync", int(model.MenuRowVSync), 3},
		{"MenuRowTargetButton", int(model.MenuRowTargetButton), 4},
		{"MenuRowQuitToTitle", int(model.MenuRowQuitToTitle), 5},
		{"MenuRowAbandon", int(model.MenuRowAbandon), 6},
		{"MenuRowExit", int(model.MenuRowExit), 7},
		{"ConfirmNone", int(model.ConfirmNone), 0},
		{"ConfirmAbandon", int(model.ConfirmAbandon), 1},
		{"ConfirmNewCampaign", int(model.ConfirmNewCampaign), 2},
		{"ConfirmQuitUnsaved", int(model.ConfirmQuitUnsaved), 3},
		{"ConfirmExitUnsaved", int(model.ConfirmExitUnsaved), 4},
		{"EventInvalid", int(model.EventInvalid), 0},
		{"EventDamaged", int(model.EventDamaged), 1},
		{"EventShielded", int(model.EventShielded), 2},
		{"EventHealed", int(model.EventHealed), 3},
		{"EventManaGained", int(model.EventManaGained), 4},
		{"EventPipsChanged", int(model.EventPipsChanged), 5},
		{"EventSideBlanked", int(model.EventSideBlanked), 6},
		{"EventDied", int(model.EventDied), 7},
		{"EventDieReadied", int(model.EventDieReadied), 8},
		{"EventDieUsed", int(model.EventDieUsed), 9},
		{"EventFled", int(model.EventFled), 10},
		{"EventStatusGained", int(model.EventStatusGained), 11},
		{"EventCleansed", int(model.EventCleansed), 12},
		{"EventMaxHealthGained", int(model.EventMaxHealthGained), 13},
		{"EventUpkeepTicked", int(model.EventUpkeepTicked), 14},
		{"StatusInvalid", int(model.StatusInvalid), 0},
		{"StatusPoison", int(model.StatusPoison), 1},
		{"StatusInflictDeath", int(model.StatusInflictDeath), 14},
		{"KeywordInvalid", int(entity.KeywordInvalid), 0},
		{"KeywordDamage", int(entity.KeywordDamage), 1},
		{"KeywordStasis", int(entity.KeywordStasis), 31},
		{"KeywordMandatory", int(entity.KeywordMandatory), 32},
		{"KeywordPair", int(entity.KeywordPair), 33},
		{"KeywordFierce", int(entity.KeywordFierce), 43},
		{"KeywordPoison", int(entity.KeywordPoison), 44},
		{"KeywordPlague", int(entity.KeywordPlague), 61},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %d, pinned at %d: bump SaveVersion (%d) and update this table", tc.name, tc.got, tc.want, SaveVersion)
		}
	}
}

func TestResume_Exact(t *testing.T) {
	prompted := midFightModel(t)
	prompted.Combat.EndTurnConfirmPending = true
	for name, saved := range map[string]Model{
		"hub":             hubModel(),
		"between fights":  interModel(model.ChoiceReward),
		"fight":           midFightModel(t),
		"end-turn prompt": prompted,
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

func TestResume_MenuNormalised(t *testing.T) {
	fight := midFightModel(t)
	fight.Menu = model.Menu{Open: true, Cursor: 4, Confirm: model.ConfirmAbandon}
	hub := hubModel()
	hub.Menu = model.Menu{Open: true, Cursor: 2}
	for name, tt := range map[string]struct {
		saved Model
		want  model.Menu
	}{
		"fight": {fight, model.Menu{}},
		"hub":   {hub, model.Menu{}},
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := titleModel().Update(model.CampaignResumed{Data: mustEncode(t, tt.saved), Content: testContent(), SavePath: "/p"})
			if m.Menu != tt.want {
				t.Errorf("Menu = %+v, want %+v", m.Menu, tt.want)
			}
		})
	}
}

// A fight saved with the end-turn prompt up comes back with the prompt up
// and the menu closed, so the prompt's answers act.
func TestResume_EndTurnPromptKept(t *testing.T) {
	fight := midFightModel(t)
	fight.Combat.EndTurnConfirmPending = true
	m, _ := titleModel().Update(model.CampaignResumed{Data: mustEncode(t, fight), Content: testContent(), SavePath: "/p"})
	if !m.Combat.EndTurnConfirmPending || m.Menu != (model.Menu{}) {
		t.Fatalf("prompt %v menu %+v, want the prompt up and the menu closed", m.Combat.EndTurnConfirmPending, m.Menu)
	}
	if !Accepts(m, model.EndTurnCanceled{}) {
		t.Error("EndTurnCanceled refused after resume: the player is locked out")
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
	if err := r.Send(model.CampaignStarted{Seed: 21, Content: c, Roster: roster, SavePath: path}); err != nil {
		t.Fatal(err)
	}
	return r, path, c
}

// clearZone plays zone's every fight to a win and takes each reward's first
// option, ending on the results screen.
// equipFirstBagItem drags the bag's first item into player_1's slot 0.
func fileBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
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

// Final review minor: notices stay short — the OS cause without paths, a
// fixed phrase for undecodable JSON, validation messages as they are.
// now is the fixed clock the runtime tests act at: time only stamps the
// presentation record.
const now = int64(1)

// playFirst takes n play actions, the i-th being the (i mod count)-th play
// action listed, so a run does not stall on one toggle. It fails the test if
// none is listed, and returns the keys taken.
func playFirst(t *testing.T, r *Runtime, n int) []ActionKey {
	t.Helper()
	keys := make([]ActionKey, 0, n)
	for i := range n {
		var play []Action
		for _, a := range Actions(r.Model(), now) {
			if a.Category() == CategoryPlay {
				play = append(play, a)
			}
		}
		if len(play) == 0 {
			t.Fatalf("step %d: no play action in phase %d", i, r.Model().Phase)
		}
		a := play[i%len(play)]
		r.Do(a)
		keys = append(keys, a.Key())
	}
	return keys
}

// attack is the play action that wins a fight soonest: a die at an enemy,
// else locking, selecting or ending the turn, else the first listed.
func attack(t *testing.T, m Model) Action {
	t.Helper()
	enemy := map[string]bool{}
	for _, u := range m.Combat.EnemyUnits {
		enemy[u.ID] = true
	}
	var play []Action
	for _, a := range Actions(m, now) {
		if a.Category() == CategoryPlay {
			play = append(play, a)
		}
	}
	if len(play) == 0 {
		t.Fatalf("no play action in phase %d", m.Phase)
	}
	rank := func(a Action) int {
		if hit, ok := a.Msg().(model.DiceActivated); ok && enemy[hit.TargetUnitID] {
			return 0
		}
		// A blank die selects but has nothing to hit: picking it again
		// would loop, so it ranks last.
		if sel, ok := a.Msg().(model.DieSelected); ok && m.Combat.RolledDice[sel.UnitID].Type() == entity.DieBlank {
			return 99
		}
		order := []ActionKey{
			KeyFor[model.AllDiceLocked](ActionKey{}),
			KeyFor[model.DieSelected](ActionKey{}),
			KeyFor[model.EndTurnRequested](ActionKey{}),
			KeyFor[model.EndTurnConfirmed](ActionKey{}),
		}
		for i, want := range order {
			if a.Key().Type == want.Type {
				return i + 1
			}
		}
		return len(order) + 1
	}
	return slices.MinFunc(play, func(a, b Action) int { return rank(a) - rank(b) })
}

// fileIsModel fails the test unless the file at path is r's Model saved.
func fileIsModel(t *testing.T, r *Runtime, path, step string) {
	t.Helper()
	if got := fileBytes(t, path); !bytes.Equal(got, mustEncode(t, r.Model())) {
		t.Errorf("%s: the file is not the runtime's Model", step)
	}
}

func TestAutosave_AfterEveryAction(t *testing.T) {
	r, path, _ := savedRuntime(t)
	fileIsModel(t, r, path, "CampaignStarted")
	if !r.DoKey(KeyFor[model.ZoneSelected](ActionKey{Zone: "marches"}), now) {
		t.Fatal("ZoneSelected not listed")
	}
	fileIsModel(t, r, path, "ZoneSelected")
	for i := range 30 {
		playFirst(t, r, 1)
		fileIsModel(t, r, path, fmt.Sprintf("play %d (phase %d)", i, r.Model().Phase))
	}
}

// An action that leaves the save's bytes as they were writes nothing: a
// settings change in the menu changes only the unsaved Settings.
func TestAutosave_SkipsAnUnchangedSave(t *testing.T) {
	m := midFightModel(t)
	m.SavePath = filepath.Join(t.TempDir(), "campaign.json")
	r := NewRuntime(m)
	if !r.DoKey(KeyFor[model.MenuOpened](ActionKey{}), now) {
		t.Fatal("MenuOpened not listed")
	}
	if err := os.WriteFile(m.SavePath, []byte("sentinel"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !r.DoKey(KeyFor[model.SettingValueCycled](ActionKey{Delta: 1}), now) {
		t.Fatal("SettingValueCycled not listed")
	}
	if got := string(fileBytes(t, m.SavePath)); got != "sentinel" {
		t.Error("an unchanged save was written again")
	}
	if !r.DoKey(KeyFor[model.MenuClosed](ActionKey{}), now) {
		t.Fatal("MenuClosed not listed")
	}
	fileIsModel(t, r, m.SavePath, "a changed save after a skipped one")
}

func TestAutosave_UpdateReturnsNoSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "never.json")
	run := func(cmd model.Cmd) {
		if cmd != nil {
			cmd() // a Batch runs every part
		}
	}
	_, cmd := titleModel().Update(model.CampaignStarted{Seed: 1, Content: testContent(), Roster: damagedRoster(), SavePath: path})
	run(cmd)
	hub := hubModel()
	hub.SavePath = path
	_, cmd = hub.Update(model.ZoneSelected{ZoneID: "z1"})
	run(cmd)
	hub.Bag = []string{"a_item"}
	hub.ItemDrag = model.ItemDragState{Active: true, From: bagAt(0)}
	_, cmd = hub.Update(model.ItemDropped{To: slot("player_1", 0)})
	run(cmd)
	inter := interModel(model.ChoiceReward)
	inter.SavePath = path
	_, cmd = inter.Update(model.ExpeditionAbandoned{})
	run(cmd)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("an Update Cmd wrote the save: %v", err)
	}
}

func TestAutosave_NoPathAndCheatsWriteNothing(t *testing.T) {
	saved, path, c := savedRuntime(t) // reads the content before the Chdir below
	dir := t.TempDir()
	r := NewRuntime(hubModel())
	t.Chdir(dir)
	if !r.DoKey(KeyFor[model.ZoneSelected](ActionKey{Zone: "z1"}), now) {
		t.Fatal("ZoneSelected not listed")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("a Model without a SavePath wrote %d files", len(entries))
	}
	before := fileBytes(t, path)
	item := slices.Sorted(maps.Keys(c.Items))[0]
	if err := saved.Cheat(model.ItemGranted{ItemID: item}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(fileBytes(t, path), before) {
		t.Error("a cheat rewrote the save")
	}
}

func TestResume_MidFightPlaysOnLikeTheOriginal(t *testing.T) {
	r, path, c := savedRuntime(t)
	if !r.DoKey(KeyFor[model.ZoneSelected](ActionKey{Zone: "marches"}), now) {
		t.Fatal("ZoneSelected not listed")
	}
	for r.Model().Phase != model.PhaseCombat || r.Model().Combat.DicePhase != model.DicePhasePlayerCommand {
		playFirst(t, r, 1)
	}
	playFirst(t, r, 3)
	resumed := NewRuntime(resumeFrom(t, path, c))
	if !bytes.Equal(mustEncode(t, resumed.Model()), mustEncode(t, r.Model())) {
		t.Fatal("resumed, the fight differs from the original")
	}
	for i := range 40 {
		for _, k := range playFirst(t, r, 1) {
			if !resumed.DoKey(k, now) {
				t.Fatalf("step %d: the resumed run does not list %s", i, k.Type)
			}
		}
		if !bytes.Equal(mustEncode(t, resumed.Model()), mustEncode(t, r.Model())) {
			t.Fatalf("step %d: the resumed run differs from the original", i)
		}
	}
}

func TestResume_UndoSurvives(t *testing.T) {
	m := midFightModel(t)
	// One die per unit (spec Q, D6): every player die shows damage, so the
	// hit leaves a usable die and the turn, with its undo, goes on.
	rolled := entity.CopyRolledDiceMap(m.Combat.RolledDice)
	for _, u := range m.Combat.PlayerUnits {
		rd := rolled[u.ID]
		rd.FaceIndex = 0
		rolled[u.ID] = rd
	}
	m.Combat.RolledDice = rolled
	m.SavePath = filepath.Join(t.TempDir(), "campaign.json")
	before := m.Combat.ActivatedDice
	r := NewRuntime(m)
	target := m.Combat.EnemyUnits[0].ID
	if !r.DoKey(KeyFor[model.DiceActivated](ActionKey{Unit: m.Combat.SelectedUnitID, Target: target}), now) {
		t.Fatal("DiceActivated not listed")
	}
	if reflect.DeepEqual(r.Model().Combat.ActivatedDice, before) {
		t.Fatal("fixture: the activation changed nothing")
	}
	resumed := NewRuntime(resumeFrom(t, m.SavePath, testContent()))
	if !resumed.DoKey(KeyFor[model.UndoRequested](ActionKey{}), now) {
		t.Fatal("undo not listed after resume")
	}
	if got := resumed.Model().Combat.ActivatedDice; len(got) != len(before) || !maps.Equal(got, before) {
		t.Errorf("activated after undo %v, want %v", got, before)
	}
}

func TestWin_DeletesSaveThroughDo(t *testing.T) {
	m := interModel(model.ChoiceFight)
	m.Campaign.ZoneID = "z2"
	m.Campaign.Cleared = map[string]bool{"z1": true}
	m.CurrentEncounterID = "z2_a"
	m, _ = m.Update(DrawNextFight(m.Content, m.ExpeditionSeed(), "z2", 2, 1, "z2_a")())
	m.SavePath = filepath.Join(t.TempDir(), "campaign.json")
	if err := os.WriteFile(m.SavePath, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := NewRuntime(m)
	if !r.DoKey(KeyFor[model.ChoiceSelected](ActionKey{Index: 0}), now) {
		t.Fatal("the boss card's fight not listed")
	}
	for _, u := range r.Model().Combat.EnemyUnits {
		if err := r.Cheat(model.HealthSet{UnitID: u.ID, HP: 1}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; r.Model().Phase != model.PhaseCampaignWon; i++ {
		if i == 500 || r.Model().Phase != model.PhaseCombat {
			t.Fatalf("step %d: phase %d, want the boss fight won", i, r.Model().Phase)
		}
		r.Do(attack(t, r.Model()))
	}
	if _, err := os.Stat(m.SavePath); !os.IsNotExist(err) {
		t.Errorf("save there after the win: %v", err)
	}
}

func TestSaveErrorReason(t *testing.T) {
	_, jsonErr := DecodeSave([]byte("{"), testContent())
	_, typeErr := DecodeSave(fmt.Appendf(nil, `{"version":%d,"model": 3}`, SaveVersion), testContent())
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"path error", fmt.Errorf("creating temp save: %w", &fs.PathError{Op: "open", Path: "/a/very/long/path", Err: syscall.EACCES}), "permission denied"},
		{"link error", fmt.Errorf("replacing save: %w", &os.LinkError{Op: "rename", Old: "/x/.tmp", New: "/x/campaign.json", Err: syscall.EISDIR}), "is a directory"},
		{"syntax", jsonErr, "corrupt save"},
		{"type", typeErr, "unreadable save"},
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

// TestDecodeSave_RefusesVersion6: a format-6 save may hold a DieUnlocked
// undo entry, which no longer replays; it is refused, never replayed.
func TestDecodeSave_RefusesVersion6(t *testing.T) {
	_, err := DecodeSave([]byte(`{"version":6,"model":{}}`), testContent())
	var verr *SaveVersionError
	if !errors.As(err, &verr) || verr.Got != 6 {
		t.Fatalf("err = %v, want a *SaveVersionError with Got 6", err)
	}
}
