package renderer

import (
	"math"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func TestBumpOffsets_Curve(t *testing.T) {
	a := model.ScheduledAction{SourceUnitID: "p1", PlayAt: 1000}
	s := []model.ScheduledAction{a}

	if _, ok := BumpOffsets(s, 999)["p1"]; ok {
		t.Fatal("present before PlayAt")
	}
	if got := BumpOffsets(s, 1000)["p1"]; got != 0 {
		t.Fatalf("at PlayAt = %v, want 0", got)
	}
	if got := BumpOffsets(s, a.Impact())["p1"]; math.Abs(float64(got-model.BumpDistance)) > 0.01 {
		t.Fatalf("at impact = %v, want %v", got, model.BumpDistance)
	}
	mid := BumpOffsets(s, a.Impact()+model.BumpBackDuration/2)["p1"]
	if mid <= 0 || mid >= model.BumpDistance {
		t.Fatalf("mid-back = %v, want strictly between 0 and %v", mid, model.BumpDistance)
	}
	if _, ok := BumpOffsets(s, a.End())["p1"]; ok {
		t.Fatal("present at End")
	}
}

func TestBumpOffsets_OverlapSums(t *testing.T) {
	a := model.ScheduledAction{SourceUnitID: "p1", PlayAt: 1000}
	s := []model.ScheduledAction{a, a}
	got := BumpOffsets(s, a.Impact())["p1"]
	if math.Abs(float64(got-2*model.BumpDistance)) > 0.02 {
		t.Fatalf("overlap = %v, want %v", got, 2*model.BumpDistance)
	}
}

func presCombat(hp int, before ...int) (model.CombatModel, []model.ScheduledAction) {
	c := model.CombatModel{
		EnemyUnits: []entity.Unit{{ID: "e1", Attributes: map[string]core.Attribute{
			"health":  {Name: "health", Base: hp},
			"shields": {Name: "shields", Base: 0},
		}}},
	}
	var sched []model.ScheduledAction
	for i, b := range before {
		sched = append(sched, model.ScheduledAction{
			Seq: i, SourceUnitID: "p1", PlayAt: int64(1000 + i*1_000_000_000),
			Targets: []model.ActionTarget{{UnitID: "e1", HealthBefore: b, ShieldsBefore: 3 + i}},
		})
	}
	c.Schedule = sched
	return c, sched
}

func hpOf(c model.CombatModel) int { return c.EnemyUnits[0].Attributes["health"].Base }

func TestPresentedCombat_BeforeAndAfterImpact(t *testing.T) {
	c, s := presCombat(7, 10)
	if got := hpOf(PresentedCombat(c, s[0].Impact()-1)); got != 10 {
		t.Fatalf("before impact HP = %d, want 10", got)
	}
	if got := PresentedCombat(c, s[0].Impact()-1).EnemyUnits[0].Attributes["shields"].Base; got != 3 {
		t.Fatalf("before impact shields = %d, want 3", got)
	}
	if got := hpOf(PresentedCombat(c, s[0].Impact())); got != 7 {
		t.Fatalf("at impact HP = %d, want 7", got)
	}
}

func TestPresentedCombat_TwoQueuedHitsSameTarget(t *testing.T) {
	c, s := presCombat(2, 10, 6)
	if got := hpOf(PresentedCombat(c, s[0].Impact()-1)); got != 10 {
		t.Fatalf("before first = %d, want 10", got)
	}
	if got := hpOf(PresentedCombat(c, s[0].Impact())); got != 6 {
		t.Fatalf("between = %d, want 6", got)
	}
	if got := hpOf(PresentedCombat(c, s[1].Impact())); got != 2 {
		t.Fatalf("after both = %d, want 2", got)
	}
}

func TestPresentedCombat_DeadUntilImpact(t *testing.T) {
	c, s := presCombat(0, 4)
	if !PresentedCombat(c, s[0].Impact()-1).EnemyUnits[0].IsAlive() {
		t.Fatal("unit should be alive before impact")
	}
	if PresentedCombat(c, s[0].Impact()).EnemyUnits[0].IsAlive() {
		t.Fatal("unit should be dead at impact")
	}
}

func TestBumpedX_TowardEnemy(t *testing.T) {
	if got := bumpedX(100, 8, true); got != 108 {
		t.Errorf("player side = %v, want 108 (right)", got)
	}
	if got := bumpedX(100, 8, false); got != 92 {
		t.Errorf("enemy side = %v, want 92 (left)", got)
	}
}

func TestPresentedCombat_NoShieldsAttrAddedForZero(t *testing.T) {
	c, s := presCombat(7, 10)
	delete(c.EnemyUnits[0].Attributes, "shields")
	c.Schedule[0].Targets[0].ShieldsBefore = 0
	got := PresentedCombat(c, s[0].Impact()-1).EnemyUnits[0].Attributes
	if _, ok := got["shields"]; ok {
		t.Errorf("shields attr added: %+v", got["shields"])
	}

	c.Schedule[0].Targets[0].ShieldsBefore = 3
	got = PresentedCombat(c, s[0].Impact()-1).EnemyUnits[0].Attributes
	if sh := got["shields"]; sh.Name != "shields" || sh.Base != 3 {
		t.Errorf("shields attr = %+v, want Name shields, Base 3", sh)
	}
}

func TestPresentedCombat_NothingPendingSharesSlices(t *testing.T) {
	c, s := presCombat(7, 10)
	c.PlayerUnits = []entity.Unit{{ID: "p1"}}
	got := PresentedCombat(c, s[0].Impact())
	if &got.EnemyUnits[0] != &c.EnemyUnits[0] || &got.PlayerUnits[0] != &c.PlayerUnits[0] {
		t.Error("unit slices copied with nothing pending")
	}
	got = PresentedCombat(c, s[0].Impact()-1)
	if &got.EnemyUnits[0] == &c.EnemyUnits[0] {
		t.Error("enemy slice not copied with a pending target")
	}
	if &got.PlayerUnits[0] != &c.PlayerUnits[0] {
		t.Error("player slice copied with no pending player target")
	}
}

func TestPresentedCombat_DoesNotMutateInput(t *testing.T) {
	c, s := presCombat(7, 10)
	_ = PresentedCombat(c, s[0].Impact()-1)
	if got := hpOf(c); got != 7 {
		t.Fatalf("input mutated: HP = %d, want 7", got)
	}
}
