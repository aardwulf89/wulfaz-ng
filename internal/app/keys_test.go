package app

import (
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

const testNow int64 = 42

func alive(id string) entity.Unit { return entity.Unit{ID: id, Dice: []entity.Die{{}}} }

func dead(id string) entity.Unit {
	u := alive(id)
	u.Attributes = map[string]core.Attribute{"health": {Base: 0}}
	return u
}

func commander(u entity.Unit) entity.Unit {
	u.Tags = []core.Tag{"command"}
	return u
}

func rolled(locked bool, faces ...entity.DieType) []entity.RolledDie {
	dice := make([]entity.RolledDie, len(faces))
	for i, f := range faces {
		dice[i] = entity.RolledDie{Faces: []entity.DieFace{{Type: f, Value: 2}}, Locked: locked}
	}
	return dice
}

func fired(d []entity.RolledDie, i int) []entity.RolledDie {
	d[i].Fired = true
	return d
}

// keyCombat: player [pcmd, a, b], enemy [ecmd, e1, e2]; every player die locked
// unless rolling is true. a has a damage die, b a heal die, pcmd a damage die.
func keyCombat(rolling bool) model.CombatModel {
	locked := !rolling
	return model.CombatModel{
		PlayerUnits: []entity.Unit{commander(alive("pcmd")), alive("a"), alive("b")},
		EnemyUnits:  []entity.Unit{commander(alive("ecmd")), alive("e1"), alive("e2")},
		RolledDice: map[string][]entity.RolledDie{
			"pcmd": rolled(true, entity.DieDamage),
			"a":    rolled(locked, entity.DieDamage),
			"b":    rolled(true, entity.DieHeal),
		},
		ActivatedDice: map[string]bool{},
	}
}

// assertMsg checks the action key against want's key (timestamps aside).
func assertMsg(t *testing.T, got tea.ActionKey, ok bool, want model.Msg) {
	t.Helper()
	if !ok {
		t.Fatalf("got no action, want %#v", want)
	}
	if got != tea.KeyOf(want) {
		t.Fatalf("got %#v, want %#v", got, tea.KeyOf(want))
	}
}

func assertNoMsg(t *testing.T, got tea.ActionKey, ok bool) {
	t.Helper()
	if ok {
		t.Fatalf("got %#v, want no msg", got)
	}
}

func assertSlot(t *testing.T, units []entity.Unit, slot int, want string, wantOK bool) {
	t.Helper()
	got, ok := unitForSlot(units, slot)
	if ok != wantOK || got != want {
		t.Errorf("slot %d: got (%q, %v), want (%q, %v)", slot, got, ok, want, wantOK)
	}
}

func TestUnitForSlot_TopToBottom(t *testing.T) {
	units := []entity.Unit{commander(alive("cmd")), alive("a"), alive("b"), alive("c")}
	assertSlot(t, units, 1, "a", true)
	assertSlot(t, units, 3, "c", true)
	assertSlot(t, units, 4, "", false)
	assertSlot(t, units, 0, "cmd", true)
}

func TestUnitForSlot_SkipsDead(t *testing.T) {
	units := []entity.Unit{alive("a"), dead("b"), alive("c")}
	assertSlot(t, units, 2, "c", true)
	assertSlot(t, units, 3, "", false)
}

func TestUnitForSlot_DeadCommander(t *testing.T) {
	units := []entity.Unit{commander(dead("cmd")), alive("a")}
	assertSlot(t, units, 0, "", false)
	assertSlot(t, units, 1, "a", true)
}

func TestSlotAction_RollingTogglesLock(t *testing.T) {
	msg, ok := slotAction(keyCombat(true), 1, true, testNow)
	assertMsg(t, msg, ok, model.DieLockToggled{UnitID: "a"})
}

func TestSlotAction_RollingSkipsActivated(t *testing.T) {
	c := keyCombat(true)
	c.ActivatedDice["a"] = true
	msg, ok := slotAction(c, 1, false, testNow)
	assertNoMsg(t, msg, ok)
}

func TestSlotAction_SelectsDie(t *testing.T) {
	msg, ok := slotAction(keyCombat(false), 1, false, testNow)
	assertMsg(t, msg, ok, model.DieSelected{UnitID: "a"})
}

func TestSlotAction_SelectIgnoresBlankOrUsed(t *testing.T) {
	c := keyCombat(false)
	c.RolledDice["a"] = rolled(true, entity.DieBlank)
	msg, ok := slotAction(c, 1, false, testNow)
	assertNoMsg(t, msg, ok)

	c = keyCombat(false)
	c.ActivatedDice["b"] = true
	msg, ok = slotAction(c, 2, false, testNow)
	assertNoMsg(t, msg, ok)
}

func TestSlotAction_ShiftWithNothingSelected(t *testing.T) {
	msg, ok := slotAction(keyCombat(false), 1, true, testNow)
	assertNoMsg(t, msg, ok)
}

func TestSlotAction_DamageTargetsEnemies(t *testing.T) {
	c := keyCombat(false)
	c.SelectedUnitID = "a"
	msg, ok := slotAction(c, 2, false, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "e2", Timestamp: testNow})
}

func TestSlotAction_ShiftFlipsToPlayers(t *testing.T) {
	c := keyCombat(false)
	c.SelectedUnitID = "a"
	msg, ok := slotAction(c, 2, true, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "b", Timestamp: testNow})
}

func TestSlotAction_HealTargetsPlayers(t *testing.T) {
	c := keyCombat(false)
	c.SelectedUnitID = "b"
	msg, ok := slotAction(c, 1, false, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "b", TargetUnitID: "a", Timestamp: testNow})
	msg, ok = slotAction(c, 1, true, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "b", TargetUnitID: "e1", Timestamp: testNow})
}

func TestSlotAction_DefaultSideFollowsUnfiredDamage(t *testing.T) {
	c := keyCombat(false)
	c.RolledDice["a"] = fired(rolled(true, entity.DieDamage, entity.DieHeal), 0)
	c.SelectedUnitID = "a"
	msg, ok := slotAction(c, 2, false, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "b", Timestamp: testNow})
}

// Commanders are never targets (spec E Q1), so with a die selected the
// backquote key aims at nothing, on either side.
func TestSlotAction_BacktickHasNoTarget(t *testing.T) {
	c := keyCombat(false)
	for _, sel := range []string{"a", "b"} {
		c.SelectedUnitID = sel
		for _, shift := range []bool{false, true} {
			msg, ok := slotAction(c, commanderSlot, shift, testNow)
			assertNoMsg(t, msg, ok)
		}
	}

	// Still selects the commander's own die.
	c.SelectedUnitID = ""
	msg, ok := slotAction(c, commanderSlot, false, testNow)
	assertMsg(t, msg, ok, model.DieSelected{UnitID: "pcmd"})

	// And still toggles the commander's lock while rolling.
	msg, ok = slotAction(keyCombat(true), commanderSlot, false, testNow)
	assertMsg(t, msg, ok, model.DieLockToggled{UnitID: "pcmd"})
}

// Keys count the units as drawn: a unit already dead in the model stays in
// the column until its hit lands, so key 2 still names the unit drawn second.
func TestSlotAction_CountsDrawnUnits(t *testing.T) {
	c := keyCombat(false)
	c.EnemyUnits = []entity.Unit{commander(alive("ecmd")), dead("e1"), alive("e2"), alive("e3")}
	c.Schedule = []model.ScheduledAction{{Seq: 1, SourceUnitID: "a", PlayAt: testNow + 1e9,
		Targets: []model.ActionTarget{{UnitID: "e1", HealthBefore: 5}}}}
	c.SelectedUnitID = "a"
	msg, ok := slotAction(c, 2, false, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "e2", Timestamp: testNow})
}

func TestSlotAction_OutOfRange(t *testing.T) {
	c := keyCombat(false)
	c.SelectedUnitID = "a"
	msg, ok := slotAction(c, 5, false, testNow)
	assertNoMsg(t, msg, ok)
}

func TestSlotAction_IgnoredWhileEndTurnConfirmPending(t *testing.T) {
	c := keyCombat(false)
	c.EndTurnConfirmPending = true
	msg, ok := slotAction(c, 1, false, testNow)
	assertNoMsg(t, msg, ok)
}

func TestBackspaceAction_DeselectsBeforeUndo(t *testing.T) {
	c := keyCombat(false)
	c.SelectedUnitID = "a"
	c.UndoStack = make([]model.UndoSnapshot, 3)
	msg, ok := backspaceAction(c)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

func TestBackspaceAction_UndoAndUnlock(t *testing.T) {
	c := keyCombat(false)
	c.UndoStack = make([]model.UndoSnapshot, 2)
	msg, ok := backspaceAction(c)
	assertMsg(t, msg, ok, model.UndoRequested{})

	c.UndoStack = make([]model.UndoSnapshot, 1)
	c.RerollsRemaining = 1
	msg, ok = backspaceAction(c)
	assertMsg(t, msg, ok, model.UnlockAllDiceRequested{})

	c.RerollsRemaining = 0
	msg, ok = backspaceAction(c)
	assertNoMsg(t, msg, ok)
}

func TestBackspaceAction_RollingDoesNothing(t *testing.T) {
	c := keyCombat(true)
	c.UndoStack = make([]model.UndoSnapshot, 2)
	c.RerollsRemaining = 1
	msg, ok := backspaceAction(c)
	assertNoMsg(t, msg, ok)
}
