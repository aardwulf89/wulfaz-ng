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
