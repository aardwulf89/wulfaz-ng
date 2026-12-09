package tea

import (
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func healthOf(units []entity.Unit, id string) int {
	for _, u := range units {
		if u.ID == id {
			return u.Attributes["health"].Base
		}
	}
	return -1
}

// withHealth returns units with unitID's health set, without aliasing them.
func withHealth(units []entity.Unit, id string, hp int) []entity.Unit {
	units = DeepCopyUnits(units)
	for i, u := range units {
		if u.ID == id {
			units[i] = setHealth(u, hp)
		}
	}
	return units
}

func damagedA(m *Model) { m.Combat.PlayerUnits = withHealth(m.Combat.PlayerUnits, "A", 5) }

func TestHealthSet_Clamps(t *testing.T) {
	m := with(commandModel, damagedA)()
	got, _ := m.Update(model.HealthSet{UnitID: "A", HP: 999})
	if hp := healthOf(got.Combat.PlayerUnits, "A"); hp != 10 {
		t.Errorf("HP 999: health %d, want max 10", hp)
	}
	got, _ = m.Update(model.HealthSet{UnitID: "A", HP: -3})
	if hp := healthOf(got.Combat.PlayerUnits, "A"); hp != 0 {
		t.Errorf("HP -3: health %d, want 0", hp)
	}
}

// A unit at 0 in a fight is dead: the cheat takes the death path, so the
// fight ends when the last enemy falls.
func TestHealthSet_KillingLastEnemyEndsFight(t *testing.T) {
	r := NewRuntime(commandModel())
	if err := r.Cheat(model.HealthSet{UnitID: "e1", HP: 0}); err != nil {
		t.Fatal(err)
	}
	if m := r.Model(); m.Phase == model.PhaseCombat && m.Combat.Phase == model.CombatActive {
		t.Errorf("fight still live after its last enemy fell (phase %d, combat %d)", m.Phase, m.Combat.Phase)
	}
}

func TestHealthSet_NoHealthRejected(t *testing.T) {
	if Accepts(commandModel(), model.HealthSet{UnitID: "pcmd", HP: 3}) {
		t.Error("HealthSet on a unit without health was accepted")
	}
}

// Every fight starts its units at full health, so a roster HP between fights
// is never seen: the cheat is refused there (J1 final review).
func TestHealthSet_BetweenFightsRejected(t *testing.T) {
	if Accepts(interModel(model.ChoiceFight), model.HealthSet{UnitID: "player_1", HP: 3}) {
		t.Error("HealthSet between fights was accepted; the next fight would undo it")
	}
}

// Undo replays from its floor: a cheat in combat re-floors it, so undo never
// silently reverts the cheat.
func TestHealthSet_RefloorsUndo(t *testing.T) {
	m, _ := selectedModel("A").Update(model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
	m, _ = m.Update(model.HealthSet{UnitID: "H", HP: 4})
	if UndoDepth(m) != 0 || healthOf(m.UndoBase.PlayerUnits, "H") != 4 {
		t.Errorf("undo depth %d, floor H %d: want 0 and the cheated 4", UndoDepth(m), healthOf(m.UndoBase.PlayerUnits, "H"))
	}
}

func TestItemGranted_AppendsToBag(t *testing.T) {
	got, _ := itemModel().Update(model.ItemGranted{ItemID: "d_item"})
	if want := []string{"a_item", "b_item", "d_item"}; !reflect.DeepEqual(got.Bag, want) {
		t.Errorf("Bag = %v, want %v", got.Bag, want)
	}
}

func TestItemGranted_UnknownRejected(t *testing.T) {
	if Accepts(itemModel(), model.ItemGranted{ItemID: "nope"}) {
		t.Error("ItemGranted of an item outside the reward pool was accepted")
	}
}

func TestParseCheat(t *testing.T) {
	for _, c := range []struct {
		in   string
		want model.Msg
	}{
		{"win", model.FightWon{}},
		{"hp=player_1:3", model.HealthSet{UnitID: "player_1", HP: 3}},
		{"item=a_item", model.ItemGranted{ItemID: "a_item"}},
	} {
		got, err := ParseCheat(c.in)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParseCheat(%q) = %#v, %v; want %#v", c.in, got, err, c.want)
		}
	}
	for _, bad := range []string{"nope=1", "hp=player_1", "hp=player_1:x", "item=", "win=3", ""} {
		if _, err := ParseCheat(bad); err == nil {
			t.Errorf("ParseCheat(%q): no error", bad)
		}
	}
	for _, s := range Cheats() {
		if s.Name == "" || s.Usage == "" || s.Build == nil {
			t.Errorf("incomplete CheatSpec %+v", s)
		}
	}
}

func TestRuntime_CheatRejectedIsAnError(t *testing.T) {
	r := NewRuntime(itemModel())
	before := r.Model()
	if err := r.Cheat(model.ItemGranted{ItemID: "nope"}); err == nil {
		t.Error("a rejected cheat returned no error")
	}
	if !reflect.DeepEqual(r.Model(), before) {
		t.Error("a rejected cheat changed the model")
	}
}
