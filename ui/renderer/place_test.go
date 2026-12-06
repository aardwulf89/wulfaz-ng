package renderer

import (
	"image"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func placeFixture() (Layout, model.CombatModel) {
	c := model.CombatModel{
		PlayerUnits: []entity.Unit{cmdUnit("pcmd", 1), unit("p1", 2, 2, true), unit("p2", 2, 2, false)},
		EnemyUnits:  []entity.Unit{unit("e1", 2, 2, true)},
		RolledDice: map[string][]entity.RolledDie{
			"pcmd": {{}},
			"p1":   {{}, {}},
			"e1":   {{}, {}},
		},
	}
	return CombatLayout(minCenter, c.PlayerUnits, c.EnemyUnits), c
}

func findPlacement(t *testing.T, ps []placement, id string) placement {
	t.Helper()
	for _, p := range ps {
		if p.Unit.ID == id {
			return p
		}
	}
	t.Fatalf("no placement for %s", id)
	return placement{}
}

func TestPlaceCombat_SkipsDead(t *testing.T) {
	l, c := placeFixture()
	ps := placeCombat(l, c, nil, nil)
	for _, p := range ps {
		if p.Unit.ID == "p2" {
			t.Error("dead p2 has a placement")
		}
	}
	for _, r := range combatRegions(ps) {
		if r.UnitID == "p2" {
			t.Errorf("dead p2 has region %+v", r)
		}
	}
}

func TestPlaceCombat_LungeDirection(t *testing.T) {
	l, c := placeFixture()
	ps := placeCombat(l, c, map[string]float32{"p1": 1}, map[string]float32{"p1": 10, "e1": 10})
	for _, tc := range []struct {
		id string
		dx int
	}{{"p1", 10}, {"e1", -10}} {
		p := findPlacement(t, ps, tc.id)
		if want := l.Panels[tc.id].Add(image.Pt(tc.dx, 0)); p.Panel != want {
			t.Errorf("%s panel %v, want %v", tc.id, p.Panel, want)
		}
		out := float32(0)
		if tc.id == "p1" {
			out = 1
		}
		if want := l.Dice[tc.id].At(0, out).Add(image.Pt(tc.dx, 0)); p.Dice[0].Min != want {
			t.Errorf("%s die 0 at %v, want %v", tc.id, p.Dice[0].Min, want)
		}
	}
}

func TestPlaceCombat_DiceFollowTween(t *testing.T) {
	l, c := placeFixture()
	a := l.Dice["p1"]
	p := findPlacement(t, placeCombat(l, c, map[string]float32{"p1": 1}, nil), "p1")
	if p.Dice[0].Min != a.Out || p.Dice[1].Min != a.Out.Add(a.Step) {
		t.Errorf("out dice at %v, %v; want %v, %v", p.Dice[0].Min, p.Dice[1].Min, a.Out, a.Out.Add(a.Step))
	}
	p = findPlacement(t, placeCombat(l, c, map[string]float32{"p1": 0}, nil), "p1")
	if p.Dice[0].Min != a.In {
		t.Errorf("in die at %v, want %v", p.Dice[0].Min, a.In)
	}
	for i, d := range p.Dice {
		if d.Dx() != DieBoxSize || d.Dy() != DieBoxSize {
			t.Errorf("die %d is %v, want %d square", i, d, DieBoxSize)
		}
	}
}

func TestPlaceCombat_NoRolledDiceNoDice(t *testing.T) {
	l, c := placeFixture()
	delete(c.RolledDice, "p1")
	if p := findPlacement(t, placeCombat(l, c, nil, nil), "p1"); p.Dice != nil {
		t.Errorf("p1 without rolled dice has dice %v", p.Dice)
	}
}

func TestCombatRegions_UnitThenDice(t *testing.T) {
	l, c := placeFixture()
	ps := placeCombat(l, c, map[string]float32{"p1": 1}, nil)
	p := findPlacement(t, ps, "p1")
	want := []HitRegion{
		{Rect: p.Panel, Type: "unit", UnitID: "p1", DieIndex: -1},
		{Rect: p.Dice[0], Type: "die", UnitID: "p1", DieIndex: 0},
		{Rect: p.Dice[1], Type: "die", UnitID: "p1", DieIndex: 1},
	}
	var got []HitRegion
	cmdUnitRegion := false
	for _, r := range combatRegions(ps) {
		if r.UnitID == "p1" {
			got = append(got, r)
		}
		if r.UnitID == "pcmd" && r.Type == "unit" {
			cmdUnitRegion = true
		}
	}
	if len(got) != len(want) {
		t.Fatalf("p1 regions %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("p1 region %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if !cmdUnitRegion {
		t.Error("commander has no unit region")
	}
}

// A commander's full lunge toward the enemy must not slide its panel under
// the unit column beside it.
func TestPlaceCombat_CommanderLungeClearsUnits(t *testing.T) {
	_, c := placeFixture()
	c.EnemyUnits = append([]entity.Unit{cmdUnit("ecmd", 1)}, c.EnemyUnits...)
	l := CombatLayout(minCenter, c.PlayerUnits, c.EnemyUnits)
	bump := map[string]float32{"pcmd": model.BumpDistance, "ecmd": model.BumpDistance}
	ps := placeCombat(l, c, nil, bump)
	if p := findPlacement(t, ps, "pcmd"); p.Panel.Overlaps(l.Panels["p1"]) {
		t.Errorf("lunging player commander %v overlaps p1 %v", p.Panel, l.Panels["p1"])
	}
	if p := findPlacement(t, ps, "ecmd"); p.Panel.Overlaps(l.Panels["e1"]) {
		t.Errorf("lunging enemy commander %v overlaps e1 %v", p.Panel, l.Panels["e1"])
	}
}

// A unit dies at the last scheduled hit that found it with health; deaths
// come out in that order.
func TestDeathOrder_ByLastHit(t *testing.T) {
	hit := func(id string, hp int) model.ScheduledAction {
		return model.ScheduledAction{Targets: []model.ActionTarget{{UnitID: id, HealthBefore: hp}}}
	}
	got := deathOrder([]model.ScheduledAction{hit("e3", 5), hit("e1", 2), hit("e3", 3), hit("e2", 0)})
	want := []string{"e1", "e3"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("deathOrder = %v, want %v", got, want)
	}
}

// An arrow lives until the next round, so an arrow to a unit that has died
// must not end on the ghost rect, which a survivor has closed up into.
func TestArrowEnds_DeadEndpointHidden(t *testing.T) {
	l, _ := placeFixture()
	if _, _, ok := arrowEnds(l, model.TargetingArrow{SourceUnitID: "e1", TargetUnitID: "p2"}); ok {
		t.Error("arrow to dead p2 is drawn")
	}
	if _, _, ok := arrowEnds(l, model.TargetingArrow{SourceUnitID: "p2", TargetUnitID: "e1"}); ok {
		t.Error("arrow from dead p2 is drawn")
	}
	src, dst, ok := arrowEnds(l, model.TargetingArrow{SourceUnitID: "p1", TargetUnitID: "e1"})
	if !ok || src != l.Panels["p1"] || dst != l.Panels["e1"] {
		t.Errorf("arrow p1→e1 = %v, %v, %v; want the two panels", src, dst, ok)
	}
}
