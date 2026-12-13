package tea

import (
	"slices"

	"wulfaz/internal/entity"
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

// AnyAliveUnits returns true if any unit is alive.
func AnyAliveUnits(units []entity.Unit) bool {
	for _, u := range units {
		if u.IsAlive() {
			return true
		}
	}
	return false
}

// CanTargetUnit returns true if target can be chosen by any die, on either side:
// it is alive.
func CanTargetUnit(target entity.Unit) bool {
	return target.IsAlive()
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

// GetValidAlliedTargets returns the living units of the own side
// (for shield/heal targeting).
func GetValidAlliedTargets(allies []entity.Unit) []entity.Unit { return targetable(allies) }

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
