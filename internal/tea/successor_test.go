package tea

import (
	"reflect"
	"testing"

	"wulfaz/internal/model"
)

// Every listed action carries the Model Update returned for it, and Do from
// that successor ends exactly where dispatching the Msg afresh ends.
func TestActions_SuccessorMatchesRedispatch(t *testing.T) {
	for name, build := range map[string]func() Model{
		"player command": commandModel, "locked": lockedModel, "selected": func() Model { return selectedModel("A") },
		"undo": undoTestModel, "drag": dragModel,
	} {
		m := build()
		for _, a := range Actions(m, 1_000_000) {
			want, _ := m.Update(a.Msg())
			if !reflect.DeepEqual(a.Next(), want) {
				t.Errorf("%s %s: Next differs from Update", name, a.Label())
			}
			viaDo, fresh := NewRuntime(m), NewRuntime(m)
			viaDo.Do(a)
			fresh.dispatch(a.Msg())
			if !reflect.DeepEqual(viaDo.Model(), fresh.Model()) {
				t.Errorf("%s %s: Do differs from dispatching the Msg", name, a.Label())
			}
		}
	}
}

// changed agrees with reflect.DeepEqual on every guard row's rejected and
// accepted Model, so the header shortcut never changes a verdict.
func TestChanged_AgreesWithDeepEqual(t *testing.T) {
	for _, gc := range guardCases {
		msg := gc.brokenMsg
		if msg == nil {
			msg = gc.ac.msg
		}
		for _, m := range []Model{gc.ac.build(), with(gc.ac.build, gc.breakModel)()} {
			for _, x := range []model.Msg{msg, gc.ac.msg} {
				got, _ := m.Update(x)
				if want := !reflect.DeepEqual(got, m); changed(got, m) != want {
					t.Errorf("%s %T: changed = %v, DeepEqual says %v", gc.name, x, !want, want)
				}
			}
		}
	}
}
