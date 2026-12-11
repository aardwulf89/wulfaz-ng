package app

import (
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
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
func slotAction(combat model.CombatModel, slot int, shift bool, now int64) (tea.ActionKey, bool) {
	drawn := renderer.PresentedCombat(combat, now)
	// The end-turn y/n prompt takes only Y/N.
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
	// party (spec K). Commanders are never targets.
	if combat.SelectedSpell != "" {
		side := drawn.EnemyUnits
		if shift {
			side = drawn.PlayerUnits
		}
		target, ok := unitForSlot(side, slot)
		if !ok || slot == commanderSlot {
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
		if !ok || combat.ActivatedDice[id] || !entity.HasNonBlankDie(combat.RolledDice[id]) {
			return tea.ActionKey{}, false
		}
		if manaUsable(combat, id) {
			return tea.KeyFor[model.ManaDieUsed](tea.ActionKey{Unit: id}), true
		}
		return tea.KeyFor[model.DieSelected](tea.ActionKey{Unit: id}), true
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
		return tea.ActionKey{}, false
	}
	target, ok := unitForSlot(side, slot)
	if !ok {
		return tea.ActionKey{}, false
	}
	return tea.KeyFor[model.DiceActivated](tea.ActionKey{Unit: combat.SelectedUnitID, Target: target}), true
}

// backspaceAction returns the Msg Backspace produces in the player-command
// phase: cancel a selection first (Q5), else undo, else unlock all.
func backspaceAction(combat model.CombatModel, undoDepth int) (tea.ActionKey, bool) {
	if combat.SelectedSpell != "" {
		return tea.KeyFor[model.SpellDeselected](tea.ActionKey{}), true
	}
	if combat.SelectedUnitID != "" {
		return tea.KeyFor[model.DieDeselected](tea.ActionKey{}), true
	}
	if !tea.AllPlayerDiceLocked(combat) {
		return tea.ActionKey{}, false
	}
	if undoDepth > 0 {
		return tea.KeyFor[model.UndoRequested](tea.ActionKey{}), true
	}
	if combat.RerollsRemaining > 0 {
		return tea.KeyFor[model.UnlockAllDiceRequested](tea.ActionKey{}), true
	}
	return tea.ActionKey{}, false
}
