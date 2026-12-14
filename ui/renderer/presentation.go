package renderer

import (
	"slices"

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
			// A staggered action ends after the bump is back (End covers
			// its later events), so q passes 1; the unit rests until End.
			q := min(float32(now-a.Impact())/float32(model.BumpBackDuration), 1)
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
//
// A fled unit is back in its line, at min(Index, len), until the action that
// holds its EventFled ends: its hits and its text play on its panel, then it
// vanishes (Q3 design: Flee).
func PresentedCombat(c model.CombatModel, now int64) model.CombatModel {
	c.PlayerUnits, c.EnemyUnits = withFleeing(c, now)
	c.PlayerUnits = presentUnits(c.PlayerUnits, c.Schedule, now)
	c.EnemyUnits = presentUnits(c.EnemyUnits, c.Schedule, now)
	return c
}

// withFleeing returns c's lines with each fled unit whose flee hasn't finished
// playing at now put back at its index. It copies a line only when it adds to it.
func withFleeing(c model.CombatModel, now int64) (players, enemies []entity.Unit) {
	players, enemies = c.PlayerUnits, c.EnemyUnits
	// Each Index was taken after the earlier flees left the line, so undo
	// them latest first.
	for _, f := range slices.Backward(c.Fled) {
		if !fleePlaying(f.Unit.ID, c.Schedule, now) {
			continue
		}
		line := &enemies
		if f.Hero {
			line = &players
		}
		i := min(f.Index, len(*line))
		*line = slices.Insert(slices.Clone(*line), i, f.Unit)
	}
	return players, enemies
}

// fleePlaying reports whether a scheduled action holding unitID's EventFled
// hasn't reached its End at now.
func fleePlaying(unitID string, schedule []model.ScheduledAction, now int64) bool {
	for _, a := range schedule {
		if now >= a.End() {
			continue
		}
		for _, ev := range a.Events {
			if ev.Kind == model.EventFled && ev.TargetUnitID == unitID {
				return true
			}
		}
	}
	return false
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
