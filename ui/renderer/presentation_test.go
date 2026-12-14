package renderer

import (
	"math"
	"slices"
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

// A staggered action (several events) ends after its bump is back at rest:
// the unit must stay at rest until End, never swing past it (finding of the
// Q5 hand check: a poison side's bump stuttered back and forth).
func TestBumpOffsets_StaggeredActionRestsAfterBump(t *testing.T) {
	a := model.ScheduledAction{
		SourceUnitID: "p1", PlayAt: 1000,
		Events: []model.Event{{Kind: model.EventDamaged}, {Kind: model.EventStatusGained}, {Kind: model.EventDamaged}},
	}
	s := []model.ScheduledAction{a}
	prev := float32(math.MaxFloat32)
	for now := a.Impact(); now < a.End(); now += 5_000_000 {
		got := BumpOffsets(s, now)["p1"]
		if got < 0 || got > model.BumpDistance {
			t.Fatalf("at impact+%dms = %v, want within [0, %v]", (now-a.Impact())/1e6, got, model.BumpDistance)
		}
		if got > prev {
			t.Fatalf("at impact+%dms = %v, up from %v: the return isn't monotone", (now-a.Impact())/1e6, got, prev)
		}
		prev = got
	}
	if got := BumpOffsets(s, a.Impact()+model.BumpBackDuration)["p1"]; got != 0 {
		t.Errorf("after the back phase = %v, want 0 (at rest)", got)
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

// A cleave lands on each target at its own staggered event time, so a later
// target keeps its before-values (and stays alive) until its hit lands.
func TestPresentedCombat_StaggeredTargets(t *testing.T) {
	unit := func(id string, hp int) entity.Unit {
		return entity.Unit{ID: id, Attributes: map[string]core.Attribute{"health": {Name: "health", Base: hp}}}
	}
	a := model.ScheduledAction{
		Seq: 1, SourceUnitID: "p1", PlayAt: 1000,
		Targets: []model.ActionTarget{{UnitID: "e1", HealthBefore: 5}, {UnitID: "e2", HealthBefore: 3}},
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3},
			{Kind: model.EventDamaged, TargetUnitID: "e2", Value: 3},
			{Kind: model.EventDied, TargetUnitID: "e2"},
		},
	}
	c := model.CombatModel{EnemyUnits: []entity.Unit{unit("e1", 2), unit("e2", 0)}, Schedule: []model.ScheduledAction{a}}
	hp := func(c model.CombatModel, i int) int { return c.EnemyUnits[i].Attributes["health"].Base }

	got := PresentedCombat(c, a.Impact())
	if hp(got, 0) != 2 || hp(got, 1) != 3 {
		t.Errorf("at impact: e1 %d, e2 %d; want 2 (hit) and 3 (not yet hit)", hp(got, 0), hp(got, 1))
	}
	if !got.EnemyUnits[1].IsAlive() {
		t.Error("at impact: e2 is dead before its hit lands")
	}
	got = PresentedCombat(c, a.EventAt(1))
	if hp(got, 1) != 0 || got.EnemyUnits[1].IsAlive() {
		t.Errorf("at e2's hit: e2 hp %d alive %v; want 0, dead", hp(got, 1), got.EnemyUnits[1].IsAlive())
	}
}

func TestPresentedCombat_FledUntilEnd(t *testing.T) {
	fled := entity.Unit{ID: "e0", Attributes: map[string]core.Attribute{"health": {Name: "health", Base: 2}}}
	a := model.ScheduledAction{
		Seq: 1, SourceUnitID: "p1", PlayAt: 1000,
		Targets: []model.ActionTarget{{UnitID: "e0", HealthBefore: 5}},
		Events:  []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e0", Value: 3}, {Kind: model.EventFled, TargetUnitID: "e0"}},
	}
	c := model.CombatModel{
		EnemyUnits: []entity.Unit{{ID: "e1"}},
		Fled:       []model.FledUnit{{Unit: fled, Index: 0}},
		Schedule:   []model.ScheduledAction{a},
	}
	before := PresentedCombat(c, a.Impact()-1)
	if len(before.EnemyUnits) != 2 || before.EnemyUnits[0].ID != "e0" || before.EnemyUnits[0].Attributes["health"].Base != 5 {
		t.Fatalf("before impact: %+v, want e0 first at 5 hp", before.EnemyUnits)
	}
	if mid := PresentedCombat(c, a.End()-1); len(mid.EnemyUnits) != 2 || mid.EnemyUnits[0].Attributes["health"].Base != 2 {
		t.Errorf("before End: %+v, want e0 still shown at 2 hp", mid.EnemyUnits)
	}
	if after := PresentedCombat(c, a.End()); len(after.EnemyUnits) != 1 || after.EnemyUnits[0].ID != "e1" {
		t.Errorf("at End: %+v, want e1 only", after.EnemyUnits)
	}
	if len(c.EnemyUnits) != 1 {
		t.Error("input mutated")
	}
}

// Two flees playing at once: each Index was taken after the earlier flee
// left the line, so they go back in reverse flee order.
func TestPresentedCombat_TwoFleesKeepSlots(t *testing.T) {
	a := model.ScheduledAction{
		Seq: 1, SourceUnitID: "p1", PlayAt: 1000,
		Events: []model.Event{{Kind: model.EventFled, TargetUnitID: "A"}, {Kind: model.EventFled, TargetUnitID: "B"}},
	}
	c := model.CombatModel{
		EnemyUnits: []entity.Unit{{ID: "C"}},
		Fled:       []model.FledUnit{{Unit: entity.Unit{ID: "A"}, Index: 0}, {Unit: entity.Unit{ID: "B"}, Index: 0}},
		Schedule:   []model.ScheduledAction{a},
	}
	var ids []string
	for _, u := range PresentedCombat(c, a.Impact()).EnemyUnits {
		ids = append(ids, u.ID)
	}
	if want := []string{"A", "B", "C"}; !slices.Equal(ids, want) {
		t.Errorf("line = %v, want %v", ids, want)
	}
}
