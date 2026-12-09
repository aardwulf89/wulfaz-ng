package tea

import (
	"encoding/json"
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
			bag, equipped := MoveItem(tc.bag, tc.equipped, tc.from, tc.to)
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
	MoveItem(bag, equipped, bagAt(1), slot("p1", 0))
	if !reflect.DeepEqual(bag, []string{"a", "b"}) {
		t.Errorf("input bag = %v, want [a b]", bag)
	}
	if equipped["p1"] != [2]string{"x", ""} {
		t.Errorf("input p1 = %v, want [x ]", equipped["p1"])
	}
}

func TestItemDragStarted_SetsState(t *testing.T) {
	m, cmd := itemModel().Update(model.ItemDragStarted{From: slot("player_1", 0)})
	if want := (model.ItemDragState{Active: true, From: slot("player_1", 0)}); m.ItemDrag != want || cmd != nil {
		t.Errorf("ItemDrag = %+v (cmd %v), want %+v", m.ItemDrag, cmd != nil, want)
	}
}

func TestItemDragMoved_TracksPointer(t *testing.T) {
	m, _ := dragModel().Update(model.ItemDragMoved{X: 5, Y: 7})
	if want := (model.ItemDragState{Active: true, From: bagAt(0), X: 5, Y: 7}); m.ItemDrag != want {
		t.Errorf("ItemDrag = %+v, want %+v", m.ItemDrag, want)
	}
}

func TestItemDropped_AppliesMoveAndClearsDrag(t *testing.T) {
	in := dragModel()
	m, _ := in.Update(model.ItemDropped{To: slot("player_2", 0)})
	if !reflect.DeepEqual(m.Bag, []string{"b_item"}) || m.Equipped["player_2"] != [2]string{"a_item", ""} {
		t.Errorf("bag %v, player_2 %v; want [b_item] and [a_item ]", m.Bag, m.Equipped["player_2"])
	}
	if m.ItemDrag != (model.ItemDragState{}) {
		t.Errorf("ItemDrag = %+v, want cleared", m.ItemDrag)
	}
	if !reflect.DeepEqual(in.Bag, []string{"a_item", "b_item"}) || in.Equipped["player_2"] != [2]string{"", ""} {
		t.Errorf("input model changed: bag %v, player_2 %v", in.Bag, in.Equipped["player_2"])
	}
}

func TestItemDropped_BagIndexClamped(t *testing.T) {
	m, _ := dragModel().Update(model.ItemDropped{To: bagAt(99)})
	if !reflect.DeepEqual(m.Bag, []string{"b_item", "a_item"}) || m.ItemDrag.Active {
		t.Errorf("bag %v (drag %+v), want [b_item a_item] and no drag", m.Bag, m.ItemDrag)
	}
}

func TestItemDragCancelled_LeavesItems(t *testing.T) {
	in := dragModel()
	m, _ := in.Update(model.ItemDragCancelled{})
	if !reflect.DeepEqual(m.Bag, in.Bag) || !reflect.DeepEqual(m.Equipped, in.Equipped) || m.ItemDrag != (model.ItemDragState{}) {
		t.Errorf("bag %v equipped %v drag %+v; want items unchanged and no drag", m.Bag, m.Equipped, m.ItemDrag)
	}
}

func TestItemDrag_JSONMarshal(t *testing.T) {
	m := dragModel()
	m.ItemDrag.X, m.ItemDrag.Y = 3, 4
	if _, err := json.Marshal(m); err != nil {
		t.Errorf("json.Marshal(model): %v", err)
	}
}

// A drag never carries into a fight (G2 final review): CombatStarted ends it.
func TestCombatStarted_ClearsItemDrag(t *testing.T) {
	m := dragModel()
	m.ChoiceType = model.ChoiceFight
	f := DrawNextFight(m.Content, 1, 2, 1, "")().(model.NextFightDrawn).Fight
	m.NextFight, m.HasNextFight = f, true
	started := model.CombatStarted{Combat: newCombat(m.PlayerRoster, f.EnemyUnits, nil, nil, nil), EncounterID: f.EncounterID}
	m, _ = m.Update(started)
	if m.ItemDrag != (model.ItemDragState{}) {
		t.Errorf("ItemDrag = %+v, want cleared by CombatStarted", m.ItemDrag)
	}
}
