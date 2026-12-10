package tea

import (
	"fmt"
	"maps"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// Mana and Burst (spec K): the party pools mana from mana faces and spends
// it on Burst during dice use.

// turnSpent reports whether the player's turn has nothing left to do, so it
// ends on its own: every die is used and the pool can't pay for Burst.
func turnSpent(c model.CombatModel) bool {
	return allPlayerDiceActivated(c) && c.Mana < model.BurstCost
}

// HasOnlyManaUnfired reports whether dice hold an unfired mana face and no
// other unfired non-blank face: using them is a ManaDieUsed, not a selection.
func HasOnlyManaUnfired(dice []entity.RolledDie) bool {
	mana := false
	for _, d := range dice {
		switch t := d.Type(); {
		case d.Fired || t == entity.DieBlank:
		case t == entity.DieMana:
			mana = true
		default:
			return false
		}
	}
	return mana
}

func (m Model) handleManaDieUsed(msg model.ManaDieUsed) (Model, model.Cmd) {
	if !m.isValidDiceInteraction(msg.UnitID, model.DicePhasePlayerCommand) || !AllPlayerDiceLocked(m.Combat) {
		return m, nil
	}
	if m.Combat.ActivatedDice[msg.UnitID] || !entity.HasUnfiredDieOfType(m.Combat.RolledDice[msg.UnitID], entity.DieMana) {
		return m, nil
	}

	combat := m.Combat
	combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)
	combat.ActivatedDice = maps.Clone(combat.ActivatedDice)
	if combat.ActivatedDice == nil {
		combat.ActivatedDice = map[string]bool{}
	}
	dice := combat.RolledDice[msg.UnitID]
	gained := 0
	for i := range dice {
		if !dice[i].Fired && dice[i].Type() == entity.DieMana {
			dice[i].Fired = true
			gained += dice[i].Value()
		}
	}
	combat.Mana += gained
	if entity.AllNonBlankFired(dice) {
		combat.ActivatedDice[msg.UnitID] = true
		if combat.SelectedUnitID == msg.UnitID {
			combat.SelectedUnitID = ""
		}
	}
	combat.Log = appendLogEntryAt(combat.Log, fmt.Sprintf("%s +%d mana", msg.UnitID, gained), logShowAt(combat))
	m.Combat = combat
	m = m.logUndo(msg)

	if turnSpent(m.Combat) {
		return m, func() model.Msg { return model.PlayerCommandDone{} }
	}
	return m, nil
}
