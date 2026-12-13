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
// in schedule order wins. The input is not mutated; a unit slice is copied only
// when one of its units has a pending entry.
func PresentedCombat(c model.CombatModel, now int64) model.CombatModel {
	c.PlayerUnits = presentUnits(c.PlayerUnits, c.Schedule, now)
	c.EnemyUnits = presentUnits(c.EnemyUnits, c.Schedule, now)
	return c
}

// PresentedUnit returns u as PresentedCombat would show it at now. It returns
// u unchanged when no not-yet-impacted entry targets it. The input is not mutated.
func PresentedUnit(u entity.Unit, schedule []model.ScheduledAction, now int64) entity.Unit {
	before, ok := firstPendingTarget(u.ID, schedule, now)
	if !ok {
		return u
	}
	attrs := core.CopyAttributes(u.Attributes)
	if attrs == nil {
		attrs = make(map[string]core.Attribute)
	}
	setBase(attrs, "health", before.HealthBefore)
	// Like the model, a unit without shields gets the attribute only when it
	// has some to show.
	if _, has := attrs["shields"]; has || before.ShieldsBefore > 0 {
		setBase(attrs, "shields", before.ShieldsBefore)
	}
	u.Attributes = attrs
	return u
}

// setBase sets attrs[name].Base, naming the attribute if it was absent.
func setBase(attrs map[string]core.Attribute, name string, base int) {
	a, ok := attrs[name]
	if !ok {
		a.Name = name
	}
	a.Base = base
	attrs[name] = a
}

func presentUnits(units []entity.Unit, schedule []model.ScheduledAction, now int64) []entity.Unit {
	var out []entity.Unit
	for i := range units {
		if _, ok := firstPendingTarget(units[i].ID, schedule, now); !ok {
			continue
		}
		if out == nil {
			out = make([]entity.Unit, len(units))
			copy(out, units)
		}
		out[i] = PresentedUnit(units[i], schedule, now)
	}
	if out == nil {
		return units
	}
	return out
}

func firstPendingTarget(unitID string, schedule []model.ScheduledAction, now int64) (model.ActionTarget, bool) {
	for _, a := range schedule {
		if a.LandsAt(unitID) <= now {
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
