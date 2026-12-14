package tea

import (
	"math/rand"
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// RollAllDice creates a Cmd that rolls each unit's die for the round that
// starts at timestamp. RNG happens here (in Cmd), results passed via Msg (TEA
// compliance).
func RollAllDice(seed int64, round int, allUnits []entity.Unit, timestamp int64) model.Cmd {
	return func() model.Msg {
		rng := rand.New(rand.NewSource(seed))
		rolls := make(map[string]int)

		for _, unit := range allUnits {
			if !unit.HasDie() {
				continue
			}
			rolls[unit.ID] = rng.Intn(len(unit.Die.Faces))
		}

		return model.RoundStarted{Round: round, UnitRolls: rolls, Timestamp: timestamp}
	}
}

// RerollAllUnlockedDice creates a Cmd that rerolls all unlocked player dice.
func RerollAllUnlockedDice(seed int64, combat model.CombatModel, timestamp int64) model.Cmd {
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

		return model.RerollRequested{Results: results, Timestamp: timestamp}
	}
}

// AdvanceDicePhase creates a Cmd that advances to next phase.
func AdvanceDicePhase(next model.DicePhase) model.Cmd {
	return func() model.Msg {
		return model.DicePhaseAdvanced{NewPhase: next}
	}
}

// ComputeAITargets commits every enemy's target for the round, in line
// order (Ref §13.3). Each damage face picks through resolve.ChooseEnemyTarget
// on a working combat that already holds the picks before it, so later
// monsters see earlier commitments in the projection. A shield or heal face
// picks the lowest-hp ally (D11). Dead enemies, diceless ones and blank faces
// pick nothing. timestamp, the round's start, rides on the result.
func ComputeAITargets(combat model.CombatModel, seed, timestamp int64) model.Cmd {
	return func() model.Msg {
		rng := rand.New(rand.NewSource(seed))
		work := combat
		work.EnemyTargets = map[string]string{}
		work.EnemyDefenseTargets = map[string]string{}
		for _, enemy := range combat.EnemyUnits {
			if !enemy.IsAlive() || !enemy.HasDie() {
				continue
			}
			if _, ok := combat.RolledDice[enemy.ID]; !ok {
				continue
			}
			face, _ := resolve.CurrentPips(work, enemy.ID)
			switch face.Type {
			case entity.DieDamage:
				if id := resolve.ChooseEnemyTarget(work, enemy.ID, rng.Int()); id != "" {
					work.EnemyTargets[enemy.ID] = id
				}
			case entity.DieShield, entity.DieHeal:
				if id := SelectLowestHP(GetValidAlliedTargets(work.EnemyUnits)); id != "" {
					work.EnemyDefenseTargets[enemy.ID] = id
				}
			case entity.DieBlank, entity.DieMana:
			}
		}
		return model.AITargetsComputed{Targets: work.EnemyTargets, DefenseTargets: work.EnemyDefenseTargets, Timestamp: timestamp}
	}
}

// StartNextRound wraps RollAllDice with round-based seed variation.
func StartNextRound(baseSeed int64, round int, units []entity.Unit, timestamp int64) model.Cmd {
	roundSeed := baseSeed + int64(round)*7919 // Prime offset per round
	return RollAllDice(roundSeed, round, units, timestamp)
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

// ResolveUpkeep runs the end-of-round upkeep on combat (phase Q4).
func ResolveUpkeep(combat model.CombatModel, timestamp int64) model.Cmd {
	return func() model.Msg {
		return model.UpkeepResolved{Events: resolve.Upkeep(combat), Timestamp: timestamp}
	}
}

// FireCantrips fires the cantrips of the landed hero dice (Ref §10): in line
// order (ruling: cantrip order), each living hero in landed whose current
// face has cantrip picks a target uniformly from resolve.CantripTargets with
// rolls seeded by seed, and resolves on the state the cantrips before it
// left. A cantrip with no target fires nothing (oracle 16). The die is not
// used; its after-use keywords run (oracle 18).
func FireCantrips(combat model.CombatModel, landed []string, seed, timestamp int64, initial bool) model.Cmd {
	return func() model.Msg {
		rng := rand.New(rand.NewSource(seed))
		work := combat
		var results []model.CantripResult
		for _, u := range combat.PlayerUnits {
			if !slices.Contains(landed, u.ID) || !hasCantrip(work, u.ID) {
				continue
			}
			pool := resolve.CantripTargets(work, u.ID)
			if len(pool) == 0 {
				continue
			}
			target := pool[rng.Intn(len(pool))]
			evs := resolve.Resolve(work, model.Action{SourceUnitID: u.ID, TargetUnitID: target})
			if len(evs) == 0 {
				continue
			}
			results = append(results, model.CantripResult{SourceUnitID: u.ID, Events: evs})
			work = resolve.Apply(work, evs)
		}
		return model.CantripsFired{Results: results, Initial: initial, Timestamp: timestamp}
	}
}

// hasCantrip reports whether living hero unitID's current face has cantrip.
func hasCantrip(combat model.CombatModel, unitID string) bool {
	if u := findUnitByID(combat, unitID); u == nil || !u.IsAlive() {
		return false
	}
	f, _ := resolve.CurrentPips(combat, unitID)
	return f.Has(entity.KeywordCantrip)
}

// landedCantrips lists the ids among ids whose current face has cantrip.
func landedCantrips(combat model.CombatModel, ids []string) []string {
	var out []string
	for _, id := range ids {
		if hasCantrip(combat, id) {
			out = append(out, id)
		}
	}
	return out
}
