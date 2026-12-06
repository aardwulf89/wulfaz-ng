package app

import (
	"github.com/hajimehoshi/ebiten/v2"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"
)

// commanderSlot is the slot of a side's command unit (the backquote key).
const commanderSlot = 0

// slotKey binds a key to a slot: commanderSlot, or 1..5 for the Nth living
// non-command unit from the top (spec D, Q1/Q2; spec E vertical columns).
type slotKey struct {
	Key  ebiten.Key
	Slot int
}

var slotKeys = []slotKey{
	{ebiten.KeyBackquote, commanderSlot},
	{ebiten.KeyDigit1, 1}, {ebiten.KeyDigit2, 2}, {ebiten.KeyDigit3, 3}, {ebiten.KeyDigit4, 4}, {ebiten.KeyDigit5, 5},
	{ebiten.KeyNumpad1, 1}, {ebiten.KeyNumpad2, 2}, {ebiten.KeyNumpad3, 3}, {ebiten.KeyNumpad4, 4}, {ebiten.KeyNumpad5, 5},
}

// unitForSlot returns the ID of the unit a slot names on one side: the living
// command unit for commanderSlot, else the slot-th living non-command unit in
// column (slice) order, top to bottom. Dead units don't count, so keys shift
// when one dies, as the column closes up.
func unitForSlot(units []entity.Unit, slot int) (string, bool) {
	n := 0
	for _, u := range units {
		if !u.IsAlive() {
			continue
		}
		if u.IsCommand() {
			if slot == commanderSlot {
				return u.ID, true
			}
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
func slotAction(combat model.CombatModel, slot int, shift bool, now int64) (model.Msg, bool) {
	drawn := renderer.PresentedCombat(combat, now)
	// The end-turn y/n prompt takes only Y/N.
	if combat.EndTurnConfirmPending {
		return nil, false
	}
	// Rolling: toggle the lock. Shift has no effect.
	if !tea.AllPlayerDiceLocked(combat) {
		id, ok := unitForSlot(drawn.PlayerUnits, slot)
		if !ok || combat.ActivatedDice[id] {
			return nil, false
		}
		return model.DieLockToggled{UnitID: id}, true
	}

	// Dice use, nothing selected: select the unit's die.
	if combat.SelectedUnitID == "" {
		if shift {
			return nil, false
		}
		id, ok := unitForSlot(drawn.PlayerUnits, slot)
		if !ok || combat.ActivatedDice[id] || !entity.HasNonBlankDie(combat.RolledDice[id]) {
			return nil, false
		}
		return model.DieSelected{UnitID: id}, true
	}

	// A die is selected: pick a target. Enemies by default while a damage die
	// is unfired, else own units; Left Shift flips the side (Q3).
	enemies := entity.HasUnfiredDieOfType(combat.RolledDice[combat.SelectedUnitID], entity.DieDamage)
	if shift {
		enemies = !enemies
	}
	side := drawn.PlayerUnits
	if enemies {
		side = drawn.EnemyUnits
	}
	// Commanders are never targets (spec E Q1), so ` aims at nothing.
	if slot == commanderSlot {
		return nil, false
	}
	target, ok := unitForSlot(side, slot)
	if !ok {
		return nil, false
	}
	return model.DiceActivated{SourceUnitID: combat.SelectedUnitID, TargetUnitID: target, Timestamp: now}, true
}

// backspaceAction returns the Msg Backspace produces in the player-command
// phase: cancel a selection first (Q5), else undo, else unlock all.
func backspaceAction(combat model.CombatModel) (model.Msg, bool) {
	if combat.SelectedUnitID != "" {
		return model.DieDeselected{}, true
	}
	if !tea.AllPlayerDiceLocked(combat) {
		return nil, false
	}
	if len(combat.UndoStack) >= 2 {
		return model.UndoRequested{}, true
	}
	if combat.RerollsRemaining > 0 {
		return model.UnlockAllDiceRequested{}, true
	}
	return nil, false
}
