package renderer

import (
	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func easeOutCubic(p float32) float32 {
	q := 1 - p
	return 1 - q*q*q
}

func easeInOutCubic(q float32) float32 {
	if q < 0.5 {
		return 4 * q * q * q
	}
	r := -2*q + 2
	return 1 - r*r*r/2
}

// BumpOffsets returns the bump magnitude per source unit at now. Units with no
// active schedule entry are absent; overlapping entries for a unit are summed.
func BumpOffsets(schedule []model.ScheduledAction, now int64) map[string]float32 {
	var out map[string]float32
	for _, a := range schedule {
		if now < a.PlayAt || now >= a.End() {
			continue
		}
		var off float32
		if now < a.Impact() {
			p := float32(now-a.PlayAt) / float32(model.BumpOutDuration)
			off = model.BumpDistance * easeOutCubic(p)
		} else {
			q := float32(now-a.Impact()) / float32(model.BumpBackDuration)
			off = model.BumpDistance * (1 - easeInOutCubic(q))
		}
		if out == nil {
			out = make(map[string]float32)
		}
		out[a.SourceUnitID] += off
	}
	return out
}

// PresentedCombat returns a copy of c where units targeted by a not-yet-impacted
// scheduled action show their pre-action health and shields. The first such entry
// in schedule order wins. The input is not mutated.
func PresentedCombat(c model.CombatModel, now int64) model.CombatModel {
	c.PlayerUnits = presentUnits(c.PlayerUnits, c.Schedule, now)
	c.EnemyUnits = presentUnits(c.EnemyUnits, c.Schedule, now)
	return c
}

func presentUnits(units []entity.Unit, schedule []model.ScheduledAction, now int64) []entity.Unit {
	if units == nil {
		return nil
	}
	out := make([]entity.Unit, len(units))
	copy(out, units)
	for i := range out {
		before, ok := firstPendingTarget(out[i].ID, schedule, now)
		if !ok {
			continue
		}
		attrs := core.CopyAttributes(out[i].Attributes)
		if attrs == nil {
			attrs = make(map[string]core.Attribute)
		}
		h := attrs["health"]
		h.Base = before.HealthBefore
		attrs["health"] = h
		s := attrs["shields"]
		s.Base = before.ShieldsBefore
		attrs["shields"] = s
		out[i].Attributes = attrs
	}
	return out
}

func firstPendingTarget(unitID string, schedule []model.ScheduledAction, now int64) (model.ActionTarget, bool) {
	for _, a := range schedule {
		if a.Impact() <= now {
			continue
		}
		for _, t := range a.Targets {
			if t.UnitID == unitID {
				return t, true
			}
		}
	}
	return model.ActionTarget{}, false
}
