package app

import (
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"

	"github.com/hajimehoshi/ebiten/v2"
)

const testNow int64 = 42

func alive(id string) entity.Unit {
	return entity.Unit{ID: id, Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieBlank}}}}
}

func dead(id string) entity.Unit {
	u := alive(id)
	u.Attributes = map[string]core.Attribute{"health": {Base: 0}}
	return u
}

func rolled(locked bool, face entity.DieType) entity.RolledDie {
	return entity.RolledDie{Faces: []entity.DieFace{{Type: face, Value: 2}}, Locked: locked}
}

func fired(d entity.RolledDie) entity.RolledDie {
	d.Fired = true
	return d
}

// keyCombat: player [a, b], enemy [e1, e2]; every player die locked unless
// rolling is true. a has a damage die, b a heal die.
func keyCombat(rolling bool) model.CombatModel {
	locked := !rolling
	return model.CombatModel{
		PlayerUnits: []entity.Unit{alive("a"), alive("b")},
		EnemyUnits:  []entity.Unit{alive("e1"), alive("e2")},
		RolledDice: map[string]entity.RolledDie{
			"a": rolled(locked, entity.DieDamage),
			"b": rolled(true, entity.DieHeal),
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
	units := []entity.Unit{alive("a"), alive("b"), alive("c")}
	assertSlot(t, units, 1, "a", true)
	assertSlot(t, units, 3, "c", true)
	assertSlot(t, units, 4, "", false)
	assertSlot(t, units, 0, "", false)
}

func TestUnitForSlot_SkipsDead(t *testing.T) {
	units := []entity.Unit{alive("a"), dead("b"), alive("c")}
	assertSlot(t, units, 2, "c", true)
	assertSlot(t, units, 3, "", false)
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
	c.RolledDice["a"] = fired(rolled(true, entity.DieDamage))
	c.SelectedUnitID = "a"
	msg, ok := slotAction(c, 2, false, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "b", Timestamp: testNow})
}

func TestSlotAction_BacktickUnbound(t *testing.T) {
	for _, sk := range slotKeys {
		if sk.Key == ebiten.KeyBackquote {
			t.Errorf("slotKeys binds the backquote key to slot %d", sk.Slot)
		}
	}
}

// Keys count the units as drawn: a unit already dead in the model stays in
// the column until its hit lands, so key 2 still names the unit drawn second.
func TestSlotAction_CountsDrawnUnits(t *testing.T) {
	c := keyCombat(false)
	c.EnemyUnits = []entity.Unit{dead("e1"), alive("e2"), alive("e3")}
	c.Schedule = []model.ScheduledAction{{
		Seq: 1, SourceUnitID: "a", PlayAt: testNow + 1e9,
		Targets: []model.ActionTarget{{UnitID: "e1", HealthBefore: 5}},
	}}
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

// Z undoes before it deselects: one press takes the use back and the undo
// drops the selection (spec R, as in Slice & Dice).
func TestUndoKeyAction_UndoBeforeDeselect(t *testing.T) {
	c := keyCombat(false)
	c.SelectedUnitID = "a"
	msg, ok := undoKeyAction(c, 2)
	assertMsg(t, msg, ok, model.UndoRequested{})
}

func TestUndoKeyAction_UnlockBeforeDeselect(t *testing.T) {
	c := keyCombat(false)
	c.SelectedUnitID = "a"
	c.RerollsRemaining = 1
	msg, ok := undoKeyAction(c, 0)
	assertMsg(t, msg, ok, model.UnlockAllDiceRequested{})
}

func TestUndoKeyAction_DeselectLast(t *testing.T) {
	c := keyCombat(false)
	c.SelectedUnitID = "a"
	c.RerollsRemaining = 0
	msg, ok := undoKeyAction(c, 0)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

func TestUndoKeyAction_UndoAndUnlock(t *testing.T) {
	c := keyCombat(false)
	msg, ok := undoKeyAction(c, 1)
	assertMsg(t, msg, ok, model.UndoRequested{})

	c.RerollsRemaining = 1
	msg, ok = undoKeyAction(c, 0)
	assertMsg(t, msg, ok, model.UnlockAllDiceRequested{})

	c.RerollsRemaining = 0
	msg, ok = undoKeyAction(c, 0)
	assertNoMsg(t, msg, ok)
}

func TestUndoKeyAction_RollingDoesNothing(t *testing.T) {
	c := keyCombat(true)
	c.RerollsRemaining = 1
	msg, ok := undoKeyAction(c, 1)
	assertNoMsg(t, msg, ok)
}

// withHP gives u a health and max_health of hp.
func withHP(u entity.Unit, hp int) entity.Unit {
	u.Attributes = map[string]core.Attribute{"health": {Base: hp}, "max_health": {Base: 5}}
	return u
}

func TestEnterAction_EndsTurn(t *testing.T) {
	msg, ok := enterAction(keyCombat(false))
	assertMsg(t, msg, ok, model.EndTurnRequested{})
}

func TestEnterAction_LocksWhileRolling(t *testing.T) {
	msg, ok := enterAction(keyCombat(true))
	assertMsg(t, msg, ok, model.AllDiceLocked{})
}

func TestEnterAction_MandatoryUnusedSendsNothing(t *testing.T) {
	combat := keyCombat(false)
	combat.RolledDice["a"] = entity.RolledDie{
		Faces:  []entity.DieFace{{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordMandatory}}},
		Locked: true,
	}
	msg, ok := enterAction(combat)
	assertNoMsg(t, msg, ok)
}

func TestSlotAction_ZeroPipDamageDefaultsToPlayers(t *testing.T) {
	combat := keyCombat(false)
	combat.RolledDice["a"] = entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage}}, Locked: true}
	combat.SelectedUnitID = "a"
	msg, ok := slotAction(combat, 1, false, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "a", Timestamp: testNow})
}
