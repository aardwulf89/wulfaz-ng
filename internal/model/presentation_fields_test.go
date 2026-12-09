package model

import (
	"reflect"
	"testing"
)

// TestModelHoldsNoPresentationState: what only the view needs (the drag
// pointer, arrows, floating texts) is derived or kept by the app, not stored
// in the Model the rules and the simulator copy and compare (J1.13c).
func TestModelHoldsNoPresentationState(t *testing.T) {
	for _, c := range []struct {
		typ   reflect.Type
		field string
	}{
		{reflect.TypeOf(ItemDragState{}), "X"},
		{reflect.TypeOf(ItemDragState{}), "Y"},
		{reflect.TypeOf(CombatModel{}), "ActiveArrows"},
		{reflect.TypeOf(CombatModel{}), "FloatingTexts"},
	} {
		if _, ok := c.typ.FieldByName(c.field); ok {
			t.Errorf("%s.%s is presentation state", c.typ.Name(), c.field)
		}
	}
}
