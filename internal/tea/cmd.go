package tea

import (
	"math/rand"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// RollAllDice creates a Cmd that rolls each unit's die.
// RNG happens here (in Cmd), results passed via Msg (TEA compliance).
func RollAllDice(seed int64, round int, allUnits []entity.Unit) model.Cmd {
	return func() model.Msg {
		rng := rand.New(rand.NewSource(seed))
		rolls := make(map[string]int)

		for _, unit := range allUnits {
			if !unit.HasDie() {
				continue
			}
			rolls[unit.ID] = rng.Intn(len(unit.Die.Faces))
		}

		return model.RoundStarted{Round: round, UnitRolls: rolls}
	}
}

// RerollAllUnlockedDice creates a Cmd that rerolls all unlocked player dice.
func RerollAllUnlockedDice(seed int64, combat model.CombatModel) model.Cmd {
	return func() model.Msg {
		rng := rand.New(rand.NewSource(seed))
		results := make(map[string]int)

		for _, unit := range combat.PlayerUnits {
			if !unit.HasDie() {
				continue
			}

			rd, exists := combat.RolledDice[unit.ID]
			if !exists || rd.Locked {
				continue
			}

			if len(rd.Faces) == 0 {
				results[unit.ID] = 0
				continue
			}
			results[unit.ID] = rng.Intn(len(rd.Faces))
		}

		return model.RerollRequested{Results: results}
	}
}

// AdvanceDicePhase creates a Cmd that advances to next phase.
func AdvanceDicePhase(next model.DicePhase) model.Cmd {
	return func() model.Msg {
		return model.DicePhaseAdvanced{NewPhase: next}
	}
}

// ComputeAITargets computes targets for all enemy units.
// Damage dice: random target (filtered for doomed).
// Shield/Heal dice: lowest HP ally -> stored in DefenseTargets.
func ComputeAITargets(combat model.CombatModel, seed int64) model.Cmd {
	return func() model.Msg {
		rng := rand.New(rand.NewSource(seed))
		targets := make(map[string]string)
		defenseTargets := make(map[string]string)

		// Track incoming damage to filter doomed targets
		incoming := make(map[string]int)

		for _, enemy := range combat.EnemyUnits {
			if !enemy.IsAlive() || !enemy.HasDie() {
				continue
			}

			rd, exists := combat.RolledDice[enemy.ID]
			if !exists || rd.Type() == entity.DieBlank {
				continue
			}

			// A damage face picks a player target
			if rd.Type() == entity.DieDamage {
				validTargets := GetValidEnemyTargets(combat.PlayerUnits)
				if len(validTargets) > 0 {
					validTargets = FilterDoomedTargets(validTargets, incoming, combat)
					targetID := SelectRandomTarget(validTargets, rng)

					if targetID != "" {
						targets[enemy.ID] = targetID
						incoming[targetID] += rd.Value()
					}
				}
			}

			// A shield or heal face picks an ally
			if rd.Type() == entity.DieShield || rd.Type() == entity.DieHeal {
				validAllies := GetValidAlliedTargets(combat.EnemyUnits)
				allyID := SelectLowestHP(validAllies)
				if allyID != "" {
					defenseTargets[enemy.ID] = allyID
				}
			}
		}

		return model.AITargetsComputed{Targets: targets, DefenseTargets: defenseTargets}
	}
}

// StartNextRound wraps RollAllDice with round-based seed variation.
func StartNextRound(baseSeed int64, round int, units []entity.Unit) model.Cmd {
	roundSeed := baseSeed + int64(round)*7919 // Prime offset per round
	return RollAllDice(roundSeed, round, units)
}

// ResolveAction creates a Cmd that resolves action on combat (resolve.Resolve)
// and reports its events. Player dice, enemy dice and spells all resolve here.
func ResolveAction(combat model.CombatModel, action model.Action, timestamp int64) model.Cmd {
	return func() model.Msg {
		return model.ActionResolved{
			SourceUnitID: action.SourceUnitID,
			Events:       resolve.Resolve(combat, action),
			Timestamp:    timestamp,
		}
	}
}

// enemyAction is enemy unitID's action this round: a damage face hits its
// EnemyTargets entry, any other face goes to its EnemyDefenseTargets entry.
func enemyAction(combat model.CombatModel, unitID string) model.Action {
	target := combat.EnemyDefenseTargets[unitID]
	if combat.RolledDice[unitID].Type() == entity.DieDamage {
		target = combat.EnemyTargets[unitID]
	}
	return model.Action{SourceUnitID: unitID, TargetUnitID: target}
}
