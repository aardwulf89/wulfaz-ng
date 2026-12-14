package app

import (
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
)

// slotKey binds a key to a slot: 1..5 for the Nth living unit from the top
// (spec D, Q1/Q2; spec E vertical columns).
type slotKey struct {
	Key  ebiten.Key
	Slot int
}

var slotKeys = []slotKey{
	{ebiten.KeyDigit1, 1},
	{ebiten.KeyDigit2, 2},
	{ebiten.KeyDigit3, 3},
	{ebiten.KeyDigit4, 4},
	{ebiten.KeyDigit5, 5},
	{ebiten.KeyNumpad1, 1},
	{ebiten.KeyNumpad2, 2},
	{ebiten.KeyNumpad3, 3},
	{ebiten.KeyNumpad4, 4},
	{ebiten.KeyNumpad5, 5},
}

// slotKeyPressed returns the slot of the first slot key pressed this frame.
func slotKeyPressed(in inputSource) (int, bool) {
	for _, sk := range slotKeys {
		if in.IsKeyJustPressed(sk.Key) {
			return sk.Slot, true
		}
	}
	return 0, false
}

// unitForSlot returns the ID of the unit a slot names on one side: the
// slot-th living unit in column (slice) order, top to bottom, counted from 1.
// Dead units don't count, so keys shift when one dies, as the column closes up.
func unitForSlot(units []entity.Unit, slot int) (string, bool) {
	n := 0
	for _, u := range units {
		if !u.IsAlive() {
			continue
		}
		n++
		if n == slot {
			return u.ID, true
		}
	}
	return "", false
}

// slotAction returns the Msg a slot key press produces in the player-command
// phase. shift is Left Shift held; now stamps DiceActivated. Target validity
// is left to tea.Update, as for clicks. Slots count the units as drawn at now:
// a unit dead in the model stays in the column until its hit lands.
func slotAction(combat model.CombatModel, slot int, shift bool, now int64) (tea.ActionKey, bool) {
	drawn := renderer.PresentedCombat(combat, now)
	// The end-turn prompt takes only its own keys (spec R).
	if combat.EndTurnConfirmPending {
		return tea.ActionKey{}, false
	}
	// Rolling: toggle the lock. Shift has no effect.
	if !tea.AllPlayerDiceLocked(combat) {
		id, ok := unitForSlot(drawn.PlayerUnits, slot)
		if !ok || combat.ActivatedDice[id] {
			return tea.ActionKey{}, false
		}
		return tea.KeyFor[model.DieLockToggled](tea.ActionKey{Unit: id}), true
	}

	// Burst selected: pick its target, enemies by default, Left Shift for the
	// party (spec K).
	if combat.SelectedSpell != "" {
		side := drawn.EnemyUnits
		if shift {
			side = drawn.PlayerUnits
		}
		target, ok := unitForSlot(side, slot)
		if !ok {
			return tea.ActionKey{}, false
		}
		return tea.KeyFor[model.SpellCast](tea.ActionKey{Spell: combat.SelectedSpell, Target: target}), true
	}

	// Dice use, nothing selected: use a mana face, else select the unit's die.
	if combat.SelectedUnitID == "" {
		if shift {
			return tea.ActionKey{}, false
		}
		id, ok := unitForSlot(drawn.PlayerUnits, slot)
		if !ok || combat.ActivatedDice[id] || combat.RolledDice[id].Type() == entity.DieBlank {
			return tea.ActionKey{}, false
		}
		if manaUsable(combat, id) {
			return tea.KeyFor[model.ManaDieUsed](tea.ActionKey{Unit: id}), true
		}
		return tea.KeyFor[model.DieSelected](tea.ActionKey{Unit: id}), true
	}

	// A die is selected: pick a target. Enemies by default while a damage die
	// is unfired, else own units; Left Shift flips the side (Q3).
	sel := combat.SelectedUnitID
	enemies := !combat.RolledDice[sel].Fired && slices.ContainsFunc(resolve.LegalTargets(combat, sel), combat.IsEnemyUnit)
	if shift {
		enemies = !enemies
	}
	side := drawn.PlayerUnits
	if enemies {
		side = drawn.EnemyUnits
	}
	target, ok := unitForSlot(side, slot)
	if !ok {
		return tea.ActionKey{}, false
	}
	return tea.KeyFor[model.DiceActivated](tea.ActionKey{Unit: sel, Target: target}), true
}

// undoKeyAction returns the Msg Z produces once every die is locked: undo
// first (it also drops the selection), else back to rolling, else cancel
// the selection (spec R, as in Slice & Dice). While rolling it does nothing.
func undoKeyAction(combat model.CombatModel, undoDepth int) (tea.ActionKey, bool) {
	switch {
	case !tea.AllPlayerDiceLocked(combat):
		return tea.ActionKey{}, false
	case undoDepth > 0:
		return tea.KeyFor[model.UndoRequested](tea.ActionKey{}), true
	case combat.RerollsRemaining > 0:
		return tea.KeyFor[model.UnlockAllDiceRequested](tea.ActionKey{}), true
	case combat.SelectedSpell != "":
		return tea.KeyFor[model.SpellDeselected](tea.ActionKey{}), true
	case combat.SelectedUnitID != "":
		return tea.KeyFor[model.DieDeselected](tea.ActionKey{}), true
	}
	return tea.ActionKey{}, false
}
