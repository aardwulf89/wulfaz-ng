package tea

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// TestUndo_RestoresPreActivationModel plays random command-phase actions
// through Actions. At every undo the Model must equal the one recorded just
// before the activation it undoes, with nothing selected. NextActionSeq is
// the one exception: it stays where it is so every scheduled action keeps a
// unique Seq.
func TestUndo_RestoresPreActivationModel(t *testing.T) {
	fixtures := map[string]func() Model{"command": commandModel, "undo": undoTestModel}
	undos := 0
	for name, build := range fixtures {
		for seed := int64(1); seed <= 300; seed++ {
			rng := rand.New(rand.NewSource(seed))
			r := NewRuntime(build())
			var before []Model // the Model before each activation undo can still reach
			for step := 1; step <= 60; step++ {
				m := r.Model()
				if m.Phase != model.PhaseCombat || m.Combat.DicePhase != model.DicePhasePlayerCommand {
					break
				}
				var acts []Action
				for _, a := range Actions(m, int64(step)*1_000_000) {
					if a.Category() != CategoryMeta {
						acts = append(acts, a)
					}
				}
				if len(acts) == 0 {
					break
				}
				a := acts[rng.Intn(len(acts))]
				switch a.Msg().(type) {
				case model.DiceActivated:
					before = append(before, m)
				case model.RerollClicked:
					before = nil // a reroll is not undoable: undo starts over from it
				case model.UndoRequested:
					r.Do(a)
					undos++
					want := deselectAll(t, before[len(before)-1])
					before = before[:len(before)-1]
					got := r.Model()
					want.Combat.NextActionSeq = got.Combat.NextActionSeq
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("%s seed %d step %d: undo differs in %v", name, seed, step, diffFields(got, want))
					}
					continue
				default: // any other action just plays
				}
				r.Do(a)
			}
		}
	}
	if undos < 50 {
		t.Fatalf("only %d undos exercised, want at least 50", undos)
	}
}

// deselectAll is m with its die and spell selections dropped the way a
// player drops them, so the drops are in its UndoLog too.
func deselectAll(t *testing.T, m Model) Model {
	t.Helper()
	if m.Combat.SelectedUnitID != "" {
		m, _ = m.Update(model.DieDeselected{})
	}
	if m.Combat.SelectedSpell != "" {
		m, _ = m.Update(model.SpellDeselected{})
	}
	if m.Combat.SelectedUnitID != "" || m.Combat.SelectedSpell != "" {
		t.Fatalf("deselect refused: unit %q spell %q", m.Combat.SelectedUnitID, m.Combat.SelectedSpell)
	}
	return m
}

// TestUndo_ClearsSelection: undo leaves nothing selected (Slice & Dice), not
// the unit or spell whose use it undid, nor one selected since; the next
// undo still steps back one use.
func TestUndo_ClearsSelection(t *testing.T) {
	spend := func(m Model) Model {
		m = settle(m, model.DieSelected{UnitID: "A"})
		return settle(m, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
	}
	cast := func(m Model) Model {
		m = settle(m, model.SpellSelected{Spell: model.SpellBurst})
		return settle(m, model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "H", Timestamp: 1})
	}
	tests := []struct {
		name string
		play func(Model) Model
	}{
		{name: "undone die", play: spend},
		{name: "other unit selected since", play: func(m Model) Model {
			return settle(spend(m), model.DieSelected{UnitID: "H"})
		}},
		{name: "undone spell", play: cast},
		{name: "spell selected since", play: func(m Model) Model {
			return settle(spend(m), model.SpellSelected{Spell: model.SpellBurst})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := lockedModel()
			start.Combat.Mana = model.BurstCost // in the undo base, so the replay can afford Burst
			start = start.startUndo()
			played := tt.play(start)
			if UndoDepth(played) != 1 {
				t.Fatalf("fixture: undo depth %d, want 1", UndoDepth(played))
			}
			got, _ := played.Update(model.UndoRequested{})
			if got.Combat.SelectedUnitID != "" || got.Combat.SelectedSpell != "" {
				t.Errorf("after undo: unit %q spell %q selected, want none", got.Combat.SelectedUnitID, got.Combat.SelectedSpell)
			}
			if !reflect.DeepEqual(got.Combat.PlayerUnits, start.Combat.PlayerUnits) || !reflect.DeepEqual(got.Combat.EnemyUnits, start.Combat.EnemyUnits) {
				t.Error("undo did not take the use back")
			}
		})
	}
}

// diffFields names the Model and Combat fields where a and b differ.
func diffFields(a, b Model) []string {
	var out []string
	walk := func(prefix string, x, y reflect.Value) {
		for i := range x.NumField() {
			if !reflect.DeepEqual(x.Field(i).Interface(), y.Field(i).Interface()) {
				out = append(out, prefix+x.Type().Field(i).Name)
			}
		}
	}
	walk("", reflect.ValueOf(a), reflect.ValueOf(b))
	walk("Combat.", reflect.ValueOf(a.Combat), reflect.ValueOf(b.Combat))
	return out
}

// TestUndoEntry_RoundTrips fills every field of each logged Msg type and
// checks the entry rebuilds it, so a field added to one of them can't be
// dropped from the undo log unnoticed.
func TestUndoEntry_RoundTrips(t *testing.T) {
	for _, msg := range []model.Msg{
		model.DieLockToggled{},
		model.DieUnlocked{},
		model.UnlockAllDiceRequested{},
		model.AllDiceLocked{},
		model.DieSelected{},
		model.DieDeselected{},
		model.DiceActivated{},
		model.ActionResolved{},
		model.EndTurnRequested{},
		model.EndTurnCanceled{},
		model.ManaDieUsed{},
		model.SpellSelected{},
		model.SpellDeselected{},
		model.SpellCast{},
	} {
		v := reflect.New(reflect.TypeOf(msg)).Elem()
		fill(v)
		full := v.Interface().(model.Msg)
		if got := undoEntryOf(full).Msg(); !reflect.DeepEqual(got, full) {
			t.Errorf("%T: round trip gave %+v, want %+v", full, got, full)
		}
	}
}

// fill sets every field of v, recursively, to a non-zero value.
func fill(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("x" + v.Type().Name())
	case reflect.Int, reflect.Int64, reflect.Int32:
		v.SetInt(7)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Struct:
		for _, field := range v.Fields() {
			fill(field)
		}
	case reflect.Slice:
		s := reflect.MakeSlice(v.Type(), 1, 1)
		fill(s.Index(0))
		v.Set(s)
	default:
		panic("fill: unhandled kind " + v.Kind().String())
	}
}

// TestUndo_ReplaysActionResolvedEvents undoes a Burst cast after a die
// activation: the replay re-applies the activation's logged events, so the
// units come back exactly as the activation left them.
func TestUndo_ReplaysActionResolvedEvents(t *testing.T) {
	m := commandModel()
	m.Combat.Mana = model.BurstCost
	// step feeds msg to Update and, when it returns a Cmd, feeds back the
	// ActionResolved that Cmd produces.
	step := func(m Model, msg model.Msg) (Model, []model.Event) {
		t.Helper()
		next, cmd := m.Update(msg)
		if cmd == nil {
			if reflect.DeepEqual(next, m) {
				t.Fatalf("%T was ignored", msg)
			}
			return next, nil
		}
		res, ok := cmd().(model.ActionResolved)
		if !ok {
			t.Fatalf("%T: Cmd gave %T, want ActionResolved", msg, cmd())
		}
		next, _ = next.Update(res)
		return next, res.Events
	}

	m, _ = step(m, model.AllDiceLocked{})
	m, _ = step(m, model.DieSelected{UnitID: "A"})
	m, hit := step(m, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
	if h := m.Combat.EnemyUnits[0].Attributes["health"].Base; h != 7 {
		t.Fatalf("e1 health after the hit = %d, want 7", h)
	}
	want := m
	m, _ = step(m, model.SpellSelected{Spell: model.SpellBurst})
	m, _ = step(m, model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "H", Timestamp: 2})
	if s := m.Combat.PlayerUnits[1].Attributes["shields"].Base; s != model.BurstValue {
		t.Fatalf("H shields after Burst = %d, want %d", s, model.BurstValue)
	}

	got, _ := m.Update(model.UndoRequested{})
	for _, side := range []struct {
		name      string
		got, want []entity.Unit
	}{
		{"PlayerUnits", got.Combat.PlayerUnits, want.Combat.PlayerUnits},
		{"EnemyUnits", got.Combat.EnemyUnits, want.Combat.EnemyUnits},
	} {
		g, err := json.Marshal(side.got)
		if err != nil {
			t.Fatal(err)
		}
		w, err := json.Marshal(side.want)
		if err != nil {
			t.Fatal(err)
		}
		if string(g) != string(w) {
			t.Errorf("%s after undo:\n got %s\nwant %s", side.name, g, w)
		}
	}
	i := slices.IndexFunc(got.UndoLog, func(e UndoEntry) bool { return e.Type == "ActionResolved" })
	if i < 0 {
		t.Fatalf("replayed UndoLog has no ActionResolved entry: %+v", got.UndoLog)
	}
	if !reflect.DeepEqual(got.UndoLog[i].Events, hit) {
		t.Errorf("logged events = %+v, want %+v", got.UndoLog[i].Events, hit)
	}
}

// A rampage kill readies A's die; undo replays the logged ActionResolved,
// DieReadied included, so each undo steps back exactly one use.
func TestUndo_RestoresReadiedDie(t *testing.T) {
	m := rampageModel().startUndo() // the base holds the rampage fixture
	m = settle(m, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
	m, _ = m.Update(model.DieSelected{UnitID: "A"})
	m = settle(m, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e2", Timestamp: 2})
	if !m.Combat.ActivatedDice["A"] {
		t.Fatal("A's die is not spent after the second use")
	}

	got, _ := m.Update(model.UndoRequested{})
	if got.Combat.RolledDice["A"].Fired || got.Combat.ActivatedDice["A"] {
		t.Error("first undo: A's die is used, want it readied by the replayed rampage")
	}
	if e1 := findUnitByID(got.Combat, "e1"); e1 == nil || e1.IsAlive() {
		t.Error("first undo: e1 is alive, want the first use kept")
	}
	if e2 := findUnitByID(got.Combat, "e2"); e2 == nil || e2.Attributes["health"].Base != 10 {
		t.Error("first undo: e2 is hurt, want the second use undone")
	}

	got, _ = got.Update(model.UndoRequested{})
	if got.Combat.RolledDice["A"].Fired || got.Combat.ActivatedDice["A"] {
		t.Error("second undo: A's die is used")
	}
	if e1 := findUnitByID(got.Combat, "e1"); e1 == nil || e1.Attributes["health"].Base != 3 {
		t.Error("second undo: e1 is not back at 3 hp")
	}
	if UndoDepth(got) != 0 {
		t.Errorf("UndoDepth = %d, want 0", UndoDepth(got))
	}
}

// An action scheduled after an earlier undo keeps its Seq when a later undo
// replays it: Seqs already presented are never handed out again.
func TestUndo_ReplayKeepsScheduleSeq(t *testing.T) {
	m := selectedModel("A")
	m.Combat.Mana = model.BurstCost // the turn stays open once both dice are used
	m = m.startUndo()
	m = settle(m, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1}) // Seq 1
	m, _ = m.Update(model.UndoRequested{})
	m, _ = m.Update(model.DieSelected{UnitID: "A"})
	m = settle(m, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 2}) // Seq 2
	want := m.Combat.Schedule
	m, _ = m.Update(model.DieSelected{UnitID: "H"})
	m = settle(m, model.DiceActivated{SourceUnitID: "H", TargetUnitID: "A", Timestamp: 3}) // Seq 3
	m, _ = m.Update(model.UndoRequested{})
	if !reflect.DeepEqual(m.Combat.Schedule, want) {
		t.Errorf("schedule after undo = %+v, want %+v", m.Combat.Schedule, want)
	}
}

// TestUndo_UnderEndTurnPrompt: undo acts under the end-turn prompt (Slice &
// Dice), takes back the last use, and leaves the prompt closed; the turn
// then goes on and can ask to end again.
func TestUndo_UnderEndTurnPrompt(t *testing.T) {
	start := lockedModel().startUndo()
	m := settle(start, model.DieSelected{UnitID: "A"})
	m = settle(m, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
	m, _ = m.Update(model.EndTurnRequested{UsableDiceCount: 1})
	if !m.Combat.EndTurnConfirmPending {
		t.Fatal("fixture: the end-turn prompt is not up")
	}
	if !Accepts(m, model.UndoRequested{}) {
		t.Fatal("UndoRequested refused under the end-turn prompt")
	}
	got, _ := m.Update(model.UndoRequested{})
	if got.Combat.EndTurnConfirmPending {
		t.Error("the prompt is still up after undo")
	}
	if UndoDepth(got) != 0 {
		t.Errorf("undo depth %d, want 0", UndoDepth(got))
	}
	if !reflect.DeepEqual(got.Combat.EnemyUnits, start.Combat.EnemyUnits) {
		t.Error("undo did not take the hit back")
	}
	if !Accepts(got, model.EndTurnRequested{UsableDiceCount: 2}) {
		t.Error("EndTurnRequested refused after the undo")
	}
}
