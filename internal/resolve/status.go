package resolve

import (
	"slices"

	"wulfaz/internal/model"
)

// applyStatus returns s with a status event folded in (Ref §8.2, oracle
// 2026-12-13 items 5, 10, 11, 14). s is already Apply's own copy, but its
// slices may still be shared with the input, so it clones before writing.
func applyStatus(s model.UnitStatus, ev model.Event) model.UnitStatus {
	s = s.Clone()
	switch ev.Kind {
	case model.EventStatusGained:
		return gainStatus(s, ev)
	case model.EventCleansed:
		return cleanse(s, ev.Value)
	case model.EventUpkeepTicked:
		s.Timed = slices.DeleteFunc(s.Timed, func(t model.TimedStatus) bool { return !t.SkipTick })
		for i := range s.Timed {
			s.Timed[i].SkipTick = false
		}
		if len(s.Timed) == 0 {
			s.Timed = nil
		}
		s.Cleanse = model.CleanseBudget{}
	case model.EventInvalid, model.EventDamaged, model.EventShielded, model.EventHealed, model.EventManaGained,
		model.EventPipsChanged, model.EventSideBlanked, model.EventDied, model.EventDieReadied, model.EventDieUsed,
		model.EventFled, model.EventMaxHealthGained:
	}
	return s
}

// withheld is how much of status event ev the holder of s doesn't get:
// what the cleanse budget blocks, or, for a status with no value, 1 when
// the event changes nothing. It mirrors gainStatus.
func withheld(s model.UnitStatus, ev model.Event) int {
	has := slices.ContainsFunc(s.Timed, func(t model.TimedStatus) bool { return t.Kind == ev.Status })
	switch ev.Status {
	case model.StatusPoison:
		return min(ev.Value, s.Cleanse.Poison)
	case model.StatusWeaken:
		return min(ev.Value, s.Cleanse.Weaken)
	case model.StatusPetrify:
		return min(ev.Value, s.Cleanse.Petrify)
	case model.StatusExert:
		if slices.ContainsFunc(s.Timed, func(t model.TimedStatus) bool { return t.Kind == ev.Status && t.SkipTick == ev.SkipTick }) {
			return 1
		}
	case model.StatusInflictPain, model.StatusInflictExert, model.StatusInflictSingleUse, model.StatusInflictDeath:
		if has || s.Cleanse.Inflict >= 1 {
			return 1
		}
	case model.StatusInvalid, model.StatusRegen, model.StatusVulnerable, model.StatusBoost, model.StatusSmith,
		model.StatusPermaBoost, model.StatusDuplicate:
	}
	return 0
}

// block spends up to n of budget on a new debuff and returns what gets
// through.
func block(n int, budget *int) int {
	b := min(n, *budget)
	*budget -= b
	return n - b
}

func gainStatus(s model.UnitStatus, ev model.Event) model.UnitStatus {
	n := ev.Value
	switch ev.Status {
	case model.StatusPoison:
		s.Poison += block(n, &s.Cleanse.Poison)
	case model.StatusRegen:
		s.Regen += n
	case model.StatusPermaBoost:
		s.PermaBoost += n
	case model.StatusWeaken:
		if n = block(n, &s.Cleanse.Weaken); n > 0 {
			s.Timed = mergeTimed(s.Timed, ev.Status, n, ev.SkipTick)
		}
	case model.StatusVulnerable:
		s.Timed = mergeTimed(s.Timed, ev.Status, n, ev.SkipTick)
	case model.StatusBoost, model.StatusSmith:
		s.Timed = append(s.Timed, model.TimedStatus{Kind: ev.Status, Value: n, SkipTick: ev.SkipTick})
	case model.StatusPetrify:
		for range block(n, &s.Cleanse.Petrify) {
			s.Petrified = append(s.Petrified, nextPetrified(s.Petrified))
		}
	case model.StatusExert:
		if !slices.ContainsFunc(s.Timed, func(t model.TimedStatus) bool { return t.Kind == ev.Status && t.SkipTick == ev.SkipTick }) {
			s.Timed = append(s.Timed, model.TimedStatus{Kind: ev.Status, SkipTick: ev.SkipTick})
		}
	case model.StatusDuplicate:
		s.Timed = slices.DeleteFunc(s.Timed, func(t model.TimedStatus) bool { return t.Kind == model.StatusDuplicate })
		f := ev.CopyFace
		f.Keywords = slices.Clone(f.Keywords)
		s.Timed = append(s.Timed, model.TimedStatus{Kind: ev.Status, SkipTick: ev.SkipTick, Copy: f})
	case model.StatusInflictPain, model.StatusInflictExert, model.StatusInflictSingleUse, model.StatusInflictDeath:
		if s.Has(ev.Status) {
			break
		}
		if block(1, &s.Cleanse.Inflict) == 0 {
			break
		}
		s.Timed = append(s.Timed, model.TimedStatus{Kind: ev.Status, SkipTick: ev.SkipTick})
	case model.StatusInvalid:
	}
	return s
}

// mergeTimed adds n of kind k to the entry with the same tick status, or
// appends one (oracle 5: only same-duration, same-skip buffs merge).
func mergeTimed(ts []model.TimedStatus, k model.StatusKind, n int, skip bool) []model.TimedStatus {
	if i := slices.IndexFunc(ts, func(t model.TimedStatus) bool { return t.Kind == k && t.SkipTick == skip }); i >= 0 {
		ts[i].Value += n
		return ts
	}
	return append(ts, model.TimedStatus{Kind: k, Value: n, SkipTick: skip})
}

// nextPetrified is the next face petrify fills, or -1 once all six are in.
func nextPetrified(have []int) int {
	for _, f := range model.PetrifyOrder {
		if !slices.Contains(have, f) {
			return f
		}
	}
	return -1
}

// inflicts is the four inflict statuses.
var inflicts = []model.StatusKind{
	model.StatusInflictPain, model.StatusInflictExert, model.StatusInflictSingleUse, model.StatusInflictDeath,
}

// isInflict reports whether k is one of the four inflict statuses.
func isInflict(k model.StatusKind) bool { return slices.Contains(inflicts, k) }

// cleanse adds n to each cleanse budget, then spends the budgets on what s
// has, newest first (Ref §20). Vulnerable, boost, smith and exert stay.
func cleanse(s model.UnitStatus, n int) model.UnitStatus {
	c := &s.Cleanse
	c.Poison += n
	c.Weaken += n
	c.Petrify += n
	c.Inflict += n

	p := min(s.Poison, c.Poison)
	s.Poison -= p
	c.Poison -= p

	p = min(len(s.Petrified), c.Petrify)
	s.Petrified = s.Petrified[:len(s.Petrified)-p]
	c.Petrify -= p
	if len(s.Petrified) == 0 {
		s.Petrified = nil
	}

	for i := len(s.Timed) - 1; i >= 0; i-- {
		t := &s.Timed[i]
		switch {
		case t.Kind == model.StatusWeaken && c.Weaken > 0:
			w := min(t.Value, c.Weaken)
			t.Value -= w
			c.Weaken -= w
			if t.Value == 0 {
				t.Kind = model.StatusInvalid
			}
		case isInflict(t.Kind) && c.Inflict > 0:
			c.Inflict--
			t.Kind = model.StatusInvalid
		}
	}
	s.Timed = slices.DeleteFunc(s.Timed, func(t model.TimedStatus) bool { return t.Kind == model.StatusInvalid })
	if len(s.Timed) == 0 {
		s.Timed = nil
	}
	return s
}
