package tea

import (
	"math/rand"
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// BoardSpaces is the number of positions on the combat board.
const BoardSpaces = 10

// getHP returns unit's current health.
func getHP(u entity.Unit) int {
	if h, ok := u.Attributes["health"]; ok {
		return h.Base
	}
	return 0
}

// getShields returns unit's current shields.
func getShields(u entity.Unit) int {
	if s, ok := u.Attributes["shields"]; ok {
		return s.Base
	}
	return 0
}

// AnyAliveUnits returns true if any non-command unit is alive.
func AnyAliveUnits(units []entity.Unit) bool {
	for _, u := range units {
		if !u.IsCommand() && u.IsAlive() {
			return true
		}
	}
	return false
}

// CanTargetUnit returns true if target can be chosen by any die, on either side:
// it is alive and not a command unit. Commanders are dice-only and never
// targeted (spec E Q1; reverses F-167).
func CanTargetUnit(target entity.Unit) bool {
	return target.IsAlive() && !target.IsCommand()
}

func targetable(units []entity.Unit) []entity.Unit {
	var valid []entity.Unit
	for _, u := range units {
		if CanTargetUnit(u) {
			valid = append(valid, u)
		}
	}
	return valid
}

// GetValidEnemyTargets returns the living non-command units of the opposing side.
func GetValidEnemyTargets(enemies []entity.Unit) []entity.Unit { return targetable(enemies) }

// GetValidAlliedTargets returns the living non-command units of the own side
// (for shield/heal targeting).
func GetValidAlliedTargets(allies []entity.Unit) []entity.Unit { return targetable(allies) }

// FilterDoomedTargets removes targets that will die from incoming damage.
// Returns remaining targets, or all targets if all would be doomed.
func FilterDoomedTargets(enemies []entity.Unit, incoming map[string]int, combat model.CombatModel) []entity.Unit {
	var remaining []entity.Unit

	for _, e := range enemies {
		incomingDmg := incoming[e.ID]
		hp := getHP(e)
		shields := getShields(e)
		effective := hp + shields

		if incomingDmg < effective {
			remaining = append(remaining, e)
		}
	}

	// If all would be doomed, return original list
	if len(remaining) == 0 {
		return enemies
	}
	return remaining
}

// SelectLowestHP returns the unit ID with lowest HP from candidates.
// Ties: first in slice order.
func SelectLowestHP(units []entity.Unit) string {
	if len(units) == 0 {
		return ""
	}

	// Sort by HP
	slices.SortFunc(units, func(a, b entity.Unit) int {
		return getHP(a) - getHP(b)
	})

	return units[0].ID
}

// SelectRandomTarget returns a random unit ID from candidates.
func SelectRandomTarget(units []entity.Unit, rng *rand.Rand) string {
	if len(units) == 0 {
		return ""
	}
	return units[rng.Intn(len(units))].ID
}
