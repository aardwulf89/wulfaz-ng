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

// manaReady reports whether rd shows an unused mana face: using it is a
// ManaDieUsed, not a selection (spec K).
func manaReady(rd entity.RolledDie) bool {
	return !rd.Fired && rd.Type() == entity.DieMana
}

func (m Model) handleManaDieUsed(msg model.ManaDieUsed) (Model, model.Cmd) {
	if !m.isValidDiceInteraction(msg.UnitID, model.DicePhasePlayerCommand) || !AllPlayerDiceLocked(m.Combat) {
		return m, nil
	}
	if m.Combat.ActivatedDice[msg.UnitID] || !manaReady(m.Combat.RolledDice[msg.UnitID]) {
		return m, nil
	}
	if u := findUnitByID(m.Combat, msg.UnitID); u == nil || !u.IsAlive() {
		return m, nil // a dead hero's dice stay rolled but feed nothing
	}

	combat := m.Combat
	combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)
	combat.ActivatedDice = maps.Clone(combat.ActivatedDice)
	if combat.ActivatedDice == nil {
		combat.ActivatedDice = map[string]bool{}
	}
	rd := combat.RolledDice[msg.UnitID]
	rd.Fired = true
	combat.RolledDice[msg.UnitID] = rd
	gained := rd.Value()
	combat.Mana += gained
	combat.ActivatedDice[msg.UnitID] = true
	if combat.SelectedUnitID == msg.UnitID {
		combat.SelectedUnitID = ""
	}
	combat.Log = appendLogEntryAt(combat.Log, fmt.Sprintf("%s +%d mana", msg.UnitID, gained), logShowAt(combat))
	m.Combat = combat
	m = m.logUndo(msg)

	if turnSpent(m.Combat) {
		return m, func() model.Msg { return model.PlayerCommandDone{} }
	}
	return m, nil
}

// BurstShown reports whether Burst is on offer: the pool holds mana, or a
// living player unit has a mana face (spec K rule 8).
func BurstShown(c model.CombatModel) bool {
	if c.Mana > 0 {
		return true
	}
	for _, u := range c.PlayerUnits {
		if !u.IsAlive() {
			continue
		}
		for _, f := range u.Die.Faces {
			if f.Type == entity.DieMana {
				return true
			}
		}
	}
	return false
}

// CanAffordBurst reports whether Burst is shown and the pool pays its cost.
func CanAffordBurst(c model.CombatModel) bool {
	return BurstShown(c) && c.Mana >= model.BurstCost
}

// spellsUsable reports whether the player may select or cast now: a live
// fight at dice use, every player die locked.
func (m Model) spellsUsable() bool {
	return m.Phase == model.PhaseCombat &&
		m.Combat.Phase == model.CombatActive &&
		m.Combat.DicePhase == model.DicePhasePlayerCommand &&
		AllPlayerDiceLocked(m.Combat)
}

func (m Model) handleSpellSelected(msg model.SpellSelected) (Model, model.Cmd) {
	if msg.Spell != model.SpellBurst || !m.spellsUsable() || !CanAffordBurst(m.Combat) {
		return m, nil
	}
	if m.Combat.SelectedSpell == msg.Spell {
		return m, nil
	}
	combat := m.Combat
	combat.SelectedSpell = msg.Spell
	combat.SelectedUnitID = ""
	m.Combat = combat
	return m.logUndo(msg), nil
}

func (m Model) handleSpellDeselected(msg model.SpellDeselected) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat || m.Combat.Phase != model.CombatActive || m.Combat.SelectedSpell == "" {
		return m, nil
	}
	combat := m.Combat
	combat.SelectedSpell = ""
	m.Combat = combat
	return m.logUndo(msg), nil
}

func (m Model) handleSpellCast(msg model.SpellCast) (Model, model.Cmd) {
	if !m.spellsUsable() || msg.Spell != model.SpellBurst || m.Combat.SelectedSpell != msg.Spell {
		return m, nil
	}
	if m.Combat.Mana < model.BurstCost {
		return m, nil
	}
	// Same targets as dice: alive.
	target := findUnitByID(m.Combat, msg.TargetUnitID)
	if target == nil || !CanTargetUnit(*target) {
		return m, nil
	}

	combat := m.Combat
	combat.Mana -= model.BurstCost // the cost is paid first, then the effect
	combat.SelectedSpell = ""
	m.Combat = combat
	action := model.Action{TargetUnitID: msg.TargetUnitID, Spell: msg.Spell}
	return m.logUndo(msg), ResolveAction(combat, action, msg.Timestamp)
}
