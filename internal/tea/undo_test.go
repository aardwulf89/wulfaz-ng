package tea

import (
	"math/rand"
	"reflect"
	"testing"

	"wulfaz/internal/model"
)

// TestUndo_RestoresPreActivationModel plays random command-phase actions
// through Actions. At every undo the Model must equal the one recorded just
// before the activation it undoes. NextActionSeq is the one exception: it
// stays where it is so every scheduled action keeps a unique Seq.
func TestUndo_RestoresPreActivationModel(t *testing.T) {
	fixtures := map[string]func() Model{"player command": commandModel, "undo": undoTestModel}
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
					want := before[len(before)-1]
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
		model.UnitDiceEffectsApplied{},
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
