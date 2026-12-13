package resolve

import (
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// Projection is the outcome of the enemy actions still queued this turn
// (Ref §5.1 deathwish, §6 defy, §9 rescue).
type Projection struct {
	HP   map[string]int // every unit's health after the queued actions, unfloored
	Loss map[string]int // per unit: hp lost to the queued hits after shields, overkill included
}

// Doomed reports whether unit id is projected at 0 hp or less.
func (p Projection) Doomed(id string) bool {
	h, ok := p.HP[id]
	return ok && h <= 0
}

// Project runs the queued enemy actions on a copy of combat, in EnemyUnits
// order, each on the state the previous one left. An enemy that is dead at
// its turn, or whose die has already fired, is skipped. Actions resolve at
// depth 1, so deathwish, defy and rescue inside them don't project again
// (ruling: projection depth). Net poison is 0 until Q4.
func Project(combat model.CombatModel) Projection {
	work := combat
	loss := map[string]int{}
	for _, e := range combat.EnemyUnits {
		if !aliveIn(work, e.ID) || work.RolledDice[e.ID].Fired {
			continue
		}
		evs := resolveAction(work, EnemyAction(work, e.ID), 1)
		for _, ev := range evs {
			if ev.Kind == model.EventDamaged {
				loss[ev.TargetUnitID] += ev.Value - ev.ShieldAbsorbed
			}
		}
		work = Apply(work, evs)
	}
	hp := map[string]int{}
	for _, u := range slices.Concat(work.PlayerUnits, work.EnemyUnits) {
		if h, ok := u.Attributes["health"]; ok {
			hp[u.ID] = h.Base
		}
	}
	return Projection{HP: hp, Loss: loss}
}

// EnemyAction is enemy unitID's queued action this round: a damage face hits
// its EnemyTargets entry; any other face goes to its EnemyDefenseTargets entry.
func EnemyAction(combat model.CombatModel, unitID string) model.Action {
	target := combat.EnemyDefenseTargets[unitID]
	if currentFace(combat, unitID).Type == entity.DieDamage {
		target = combat.EnemyTargets[unitID]
	}
	return model.Action{SourceUnitID: unitID, TargetUnitID: target}
}
