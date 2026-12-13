package resolve

import (
	"slices"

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
// (ruling: projection depth). Then each living unit's HP loses its net
// upkeep poison, read after the queued actions so poison they place counts
// (oracle 2026-12-13, item 17). Loss stays action damage only: defy and the
// incoming badge leave poison out.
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
			if h.Base > 0 {
				hp[u.ID] -= netPoisonLoss(work, u)
			}
		}
	}
	return Projection{HP: hp, Loss: loss}
}

// EnemyAction is enemy unitID's queued action this round, against the target
// it committed to at the roll: its EnemyTargets entry (a damage face), else
// its EnemyDefenseTargets entry. A side that changed since (weakened to 0,
// petrified, exerted) keeps its commitment and resolves record-only.
func EnemyAction(combat model.CombatModel, unitID string) model.Action {
	target, ok := combat.EnemyTargets[unitID]
	if !ok {
		target = combat.EnemyDefenseTargets[unitID]
	}
	return model.Action{SourceUnitID: unitID, TargetUnitID: target}
}
