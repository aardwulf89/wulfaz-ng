package model

import "testing"

func TestNextPlayAt(t *testing.T) {
	cases := []struct {
		tail, ts, want int64
	}{
		{0, 500, 500},
		{1000, 500, 1000 + ActionGap},
		{1000, 10_000_000_000, 10_000_000_000},
	}
	for _, c := range cases {
		if got := NextPlayAt(c.tail, c.ts); got != c.want {
			t.Errorf("NextPlayAt(%d, %d) = %d, want %d", c.tail, c.ts, got, c.want)
		}
	}
}

func TestImpactAndEnd(t *testing.T) {
	a := ScheduledAction{PlayAt: 100}
	if got, want := a.Impact(), 100+BumpOutDuration; got != want {
		t.Errorf("Impact() = %d, want %d", got, want)
	}
	if got, want := a.End(), 100+BumpOutDuration+BumpBackDuration; got != want {
		t.Errorf("End() = %d, want %d", got, want)
	}
}

func TestScheduledAction_End(t *testing.T) {
	for _, n := range []int{0, 1, 3} {
		a := ScheduledAction{PlayAt: 100, Events: make([]Event, n)}
		want := a.Impact() + 120_000_000 + int64(max(n-1, 0))*80_000_000
		if got := a.End(); got != want {
			t.Errorf("%d events: End() = %d, want %d", n, got, want)
		}
		if EventStagger != 80_000_000 {
			t.Errorf("EventStagger = %d, want 80ms", EventStagger)
		}
	}
}

func TestCopySchedule_DeepCopiesTargets(t *testing.T) {
	orig := []ScheduledAction{{Seq: 1, Targets: []ActionTarget{{UnitID: "e1", HealthBefore: 10}}}}
	cp := CopySchedule(orig)
	cp[0].Targets[0].HealthBefore = 99
	if orig[0].Targets[0].HealthBefore != 10 {
		t.Error("CopySchedule shares Targets backing array with the original")
	}
	if CopySchedule(nil) != nil {
		t.Error("CopySchedule(nil) should be nil")
	}
}

func TestScheduledAction_LandsAt(t *testing.T) {
	a := ScheduledAction{PlayAt: 100, Events: []Event{
		{Kind: EventDamaged, TargetUnitID: "e1"}, {Kind: EventDamaged, TargetUnitID: "e2"}, {Kind: EventDied, TargetUnitID: "e2"},
	}}
	for id, want := range map[string]int64{"e1": a.Impact(), "e2": a.EventAt(1), "x": a.Impact()} {
		if got := a.LandsAt(id); got != want {
			t.Errorf("LandsAt(%s) = %d, want %d", id, got, want)
		}
	}
}
