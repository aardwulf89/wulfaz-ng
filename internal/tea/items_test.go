package tea

import (
	"reflect"
	"testing"

	"wulfaz/internal/model"
)

func slot(unitID string, s int) model.ItemLoc {
	return model.ItemLoc{Kind: model.ItemLocSlot, UnitID: unitID, Slot: s}
}

func bagAt(i int) model.ItemLoc { return model.ItemLoc{Kind: model.ItemLocBag, BagIndex: i} }

var noneLoc = model.ItemLoc{Kind: model.ItemLocNone}

func TestMoveItem(t *testing.T) {
	type eq = map[string][2]string
	cases := []struct {
		name     string
		bag      []string
		equipped eq
		from, to model.ItemLoc
		wantBag  []string
		wantEq   eq
	}{
		{"bag to empty slot", []string{"a", "b"}, eq{"p1": {"", ""}}, bagAt(0), slot("p1", 0), []string{"b"}, eq{"p1": {"a", ""}}},
		{"bag to filled slot swaps into bag index", []string{"a", "b"}, eq{"p1": {"x", ""}}, bagAt(1), slot("p1", 0), []string{"a", "x"}, eq{"p1": {"b", ""}}},
		{"slot to filled slot of another unit swaps", nil, eq{"p1": {"a", ""}, "p2": {"", "b"}}, slot("p1", 0), slot("p2", 1), nil, eq{"p1": {"b", ""}, "p2": {"", "a"}}},
		{"slot to its own slot is a no-op", []string{"x"}, eq{"p1": {"a", ""}}, slot("p1", 0), slot("p1", 0), []string{"x"}, eq{"p1": {"a", ""}}},
		{"slot to the unit's other empty slot", nil, eq{"p1": {"a", ""}}, slot("p1", 0), slot("p1", 1), nil, eq{"p1": {"", "a"}}},
		{"slot to bag cell inserts", []string{"x", "y"}, eq{"p1": {"a", ""}}, slot("p1", 0), bagAt(1), []string{"x", "a", "y"}, eq{"p1": {"", ""}}},
		{"slot to empty space unequips to the end", []string{"x"}, eq{"p1": {"a", ""}}, slot("p1", 0), noneLoc, []string{"x", "a"}, eq{"p1": {"", ""}}},
		{"bag reorder forward", []string{"a", "b", "c"}, eq{}, bagAt(0), bagAt(2), []string{"b", "c", "a"}, eq{}},
		{"bag reorder backward", []string{"a", "b", "c"}, eq{}, bagAt(2), bagAt(0), []string{"c", "a", "b"}, eq{}},
		{"bag index past end clamps", []string{"a", "b"}, eq{"p1": {"x", ""}}, slot("p1", 0), bagAt(99), []string{"a", "b", "x"}, eq{"p1": {"", ""}}},
		{"negative bag index clamps to 0", []string{"a", "b"}, eq{"p1": {"x", ""}}, slot("p1", 0), bagAt(-3), []string{"x", "a", "b"}, eq{"p1": {"", ""}}},
		{"bag to empty space moves to the end", []string{"a", "b", "c"}, eq{}, bagAt(0), noneLoc, []string{"b", "c", "a"}, eq{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bag, equipped := moveItem(tc.bag, tc.equipped, tc.from, tc.to)
			if len(bag) != len(tc.wantBag) || (len(bag) > 0 && !reflect.DeepEqual(bag, tc.wantBag)) {
				t.Errorf("bag = %v, want %v", bag, tc.wantBag)
			}
			if !reflect.DeepEqual(equipped, tc.wantEq) {
				t.Errorf("equipped = %v, want %v", equipped, tc.wantEq)
			}
		})
	}
}

func TestMoveItem_NoAliasing(t *testing.T) {
	bag := []string{"a", "b"}
	equipped := map[string][2]string{"p1": {"x", ""}}
	moveItem(bag, equipped, bagAt(1), slot("p1", 0))
	if !reflect.DeepEqual(bag, []string{"a", "b"}) {
		t.Errorf("input bag = %v, want [a b]", bag)
	}
	if equipped["p1"] != [2]string{"x", ""} {
		t.Errorf("input p1 = %v, want [x ]", equipped["p1"])
	}
}
