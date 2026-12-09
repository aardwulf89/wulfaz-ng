package model

// Action bump timing. Game logic resolves instantly; each presented action is
// recorded as a ScheduledAction and the view interpolates against it.
const (
	BumpDistance     float32 = 10          // pixels the source unit lunges toward its target
	BumpOutDuration  int64   = 90_000_000  // nanoseconds from PlayAt to impact
	BumpBackDuration int64   = 120_000_000 // nanoseconds from impact back to rest
	ActionGap        int64   = 150_000_000 // nanoseconds between one action's End and the next PlayAt
)

// ActionTarget records a target's state before the action was applied, so the
// view can show pre-impact values until the action lands.
type ActionTarget struct {
	UnitID        string
	HealthBefore  int
	ShieldsBefore int
}

// ScheduledAction is one presented action slotted on the presentation timeline.
type ScheduledAction struct {
	Seq          int
	SourceUnitID string
	PlayAt       int64 // Unix nanoseconds
	Targets      []ActionTarget
	Results      []DiceEffectResult // what the action did: the view derives its texts and arrows from them
}

// Impact is when the bump reaches its target.
func (a ScheduledAction) Impact() int64 {
	return a.PlayAt + BumpOutDuration
}

// End is when the source unit is back at rest.
func (a ScheduledAction) End() int64 {
	return a.PlayAt + BumpOutDuration + BumpBackDuration
}

// NextPlayAt slots an action arriving at ts behind the schedule tail.
// An idle schedule (tail == 0) plays immediately.
func NextPlayAt(tail, ts int64) int64 {
	if tail == 0 {
		return ts
	}
	return max(ts, tail+ActionGap)
}

// CopySchedule deep-copies a schedule, including each entry's Targets.
func CopySchedule(s []ScheduledAction) []ScheduledAction {
	if s == nil {
		return nil
	}
	out := make([]ScheduledAction, len(s))
	for i, a := range s {
		a.Targets = append([]ActionTarget(nil), a.Targets...)
		out[i] = a
	}
	return out
}
