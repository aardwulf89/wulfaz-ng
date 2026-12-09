package tea

import (
	"reflect"
	"testing"

	"wulfaz/internal/model"
)

func keysOf(acts []Action) []ActionKey {
	out := make([]ActionKey, len(acts))
	for i, a := range acts {
		out[i] = a.Key()
	}
	return out
}

func findAction(acts []Action, k ActionKey) (Action, bool) {
	for _, a := range acts {
		if a.Key() == k {
			return a, true
		}
	}
	return Action{}, false
}

func TestActions_CommandModel(t *testing.T) {
	acts := Actions(commandModel(), 0)
	for _, k := range []ActionKey{
		KeyFor[model.DieLockToggled](ActionKey{Unit: "A"}),
		KeyFor[model.DieLockToggled](ActionKey{Unit: "H"}),
		KeyFor[model.AllDiceLocked](ActionKey{}),
	} {
		if _, ok := findAction(acts, k); !ok {
			t.Errorf("missing %+v in %+v", k, keysOf(acts))
		}
	}
	p, ok := findAction(acts, KeyFor[model.PlayerPaused](ActionKey{}))
	if !ok || p.Category() != CategoryMeta {
		t.Errorf("PlayerPaused: listed=%v category=%v, want listed Meta", ok, p.Category())
	}
	for _, a := range acts {
		if a.Key().Type == "DiceActivated" {
			t.Errorf("nothing selected, but %s is listed", a.Label())
		}
	}
}

func TestActions_SelectedModel(t *testing.T) {
	acts := Actions(selectedModel("A"), 0)
	if _, ok := findAction(acts, KeyFor[model.DiceActivated](ActionKey{Unit: "A", Target: "e1"})); !ok {
		t.Errorf("DiceActivated A>e1 missing from %+v", keysOf(acts))
	}
	if _, ok := findAction(acts, KeyFor[model.DiceActivated](ActionKey{Unit: "A", Target: "ecmd"})); ok {
		t.Error("commanders are never targets")
	}
}

func TestActions_AllAccepted(t *testing.T) {
	fixtures := map[string]Model{
		"command":    commandModel(),
		"locked":     lockedModel(),
		"selected":   selectedModel("A"),
		"reward":     interModel(model.ChoiceReward),
		"fight card": fightCardModel(),
	}
	for name, m := range fixtures {
		acts := Actions(m, 0)
		if len(acts) == 0 {
			t.Errorf("%s: no actions", name)
		}
		for _, a := range acts {
			if !Accepts(m, a.Msg()) {
				t.Errorf("%s: %s listed but not accepted", name, a.Label())
			}
			if model.KindOf(a.Msg()) != model.KindInput {
				t.Errorf("%s: %s is %v, want input", name, a.Label(), model.KindOf(a.Msg()))
			}
		}
	}
}

func TestActions_Deterministic(t *testing.T) {
	m := selectedModel("A")
	if a, b := keysOf(Actions(m, 5)), keysOf(Actions(m, 5)); !reflect.DeepEqual(a, b) {
		t.Errorf("order differs:\n%+v\n%+v", a, b)
	}
}

func TestRuntime_SendRejectsInput(t *testing.T) {
	r := NewRuntime(commandModel())
	if err := r.Send(model.DieSelected{UnitID: "A"}); err == nil {
		t.Error("Send accepted an Input Msg")
	}
	if !reflect.DeepEqual(r.Model(), commandModel()) {
		t.Error("model changed")
	}
}

func TestRuntime_CheatRejectsNonCheat(t *testing.T) {
	r := NewRuntime(commandModel())
	if err := r.Cheat(model.DieSelected{UnitID: "A"}); err == nil {
		t.Error("Cheat accepted an Input Msg")
	}
}

func TestRuntime_DoKey(t *testing.T) {
	r := NewRuntime(commandModel())
	if r.DoKey(KeyFor[model.DieSelected](ActionKey{Unit: "nobody"}), 0) {
		t.Error("an unlisted key was done")
	}
	if !reflect.DeepEqual(r.Model(), commandModel()) {
		t.Error("an unlisted key changed the model")
	}
	if !r.DoKey(KeyFor[model.AllDiceLocked](ActionKey{}), 0) {
		t.Fatal("AllDiceLocked not done")
	}
	if !AllPlayerDiceLocked(r.Model().Combat) {
		t.Error("dice not locked")
	}
}

// Review focus 1 (plan J1): input during a presentation still works.
func TestDoKey_DuringSchedule(t *testing.T) {
	m := lockedModel()
	m.Combat.Schedule = []model.ScheduledAction{{Seq: 1, SourceUnitID: "H", PlayAt: 1_000_000}}
	r := NewRuntime(m)
	if !r.DoKey(KeyFor[model.DieSelected](ActionKey{Unit: "A"}), 10) {
		t.Fatal("DieSelected refused while the schedule plays")
	}
	if r.Model().Combat.SelectedUnitID != "A" {
		t.Error("A not selected")
	}
}

func TestKeyOf_MatchesListedKey(t *testing.T) {
	want := KeyOf(model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 99})
	if _, ok := findAction(Actions(selectedModel("A"), 0), want); !ok {
		t.Errorf("KeyOf %+v not listed", want)
	}
}

// ActionsWhere is Actions narrowed by key before any probe runs (J1.13g):
// same actions, same order, for every guard fixture.
func TestActionsWhere_IsFilteredActions(t *testing.T) {
	isActivate := func(k ActionKey) bool { return k.Type == "DiceActivated" }
	seen := 0
	for _, gc := range guardCases {
		m := gc.ac.build()
		var want []ActionKey
		for _, a := range Actions(m, 0) {
			if isActivate(a.Key()) {
				want = append(want, a.Key())
			}
		}
		var got []ActionKey
		for _, a := range ActionsWhere(m, 0, isActivate) {
			got = append(got, a.Key())
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: ActionsWhere = %v, want %v", gc.name, got, want)
		}
		seen += len(want)
	}
	if seen == 0 {
		t.Fatal("no fixture lists a DiceActivated action: the test checks nothing")
	}
}
