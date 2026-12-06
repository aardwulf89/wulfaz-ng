package renderer

import (
	"image"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/template"
)

var (
	minCenter = image.Rect(224, 32, 896, 572)   // 672×540: 1120×630 window
	bigCenter = image.Rect(384, 32, 1536, 1048) // 1152×1016: 1920×1080 window
)

// unit builds a regular unit with the given combat_width and dice count.
func unit(id string, width, dice int, alive bool) entity.Unit {
	hp := 8
	if !alive {
		hp = 0
	}
	return entity.Unit{
		ID: id,
		Attributes: map[string]core.Attribute{
			"combat_width": {Name: "combat_width", Base: width},
			"health":       {Name: "health", Base: hp},
			"max_health":   {Name: "max_health", Base: 8},
		},
		Dice: make([]entity.Die, dice),
	}
}

// cmdUnit builds a command unit: no health (spec E Q1).
func cmdUnit(id string, dice int) entity.Unit {
	return entity.Unit{ID: id, Tags: []core.Tag{"command"}, Dice: make([]entity.Die, dice)}
}

func fivePlayers() []entity.Unit {
	return []entity.Unit{cmdUnit("pcmd", 1),
		unit("p1", 2, 2, true), unit("p2", 2, 2, true), unit("p3", 2, 2, true),
		unit("p4", 2, 2, true), unit("p5", 2, 2, true)}
}

// fullEnemies is a 10-height enemy set (the whole budget).
func fullEnemies() []entity.Unit {
	return []entity.Unit{cmdUnit("ecmd", 1),
		unit("e1", 3, 3, true), unit("e2", 3, 3, true), unit("e3", 2, 2, true),
		unit("e4", 1, 1, true), unit("e5", 1, 1, true)}
}

func rows(l Layout) []image.Rectangle {
	var r []image.Rectangle
	for _, id := range []string{"p1", "p2", "p3", "p4", "p5"} {
		r = append(r, l.Panels[id])
	}
	return r
}

func dieRect(p image.Point) image.Rectangle {
	return image.Rectangle{Min: p, Max: p.Add(image.Pt(DieBoxSize, DieBoxSize))}
}

func TestCombatLayout_FivePlayerRowsEqual(t *testing.T) {
	l := CombatLayout(minCenter, fivePlayers(), nil)
	r := rows(l)
	for i := 1; i < len(r); i++ {
		if r[i].Dx() != r[0].Dx() || r[i].Dy() != r[0].Dy() || r[i].Min.X != r[0].Min.X {
			t.Errorf("row %d = %v, want same size and X as row 0 %v", i, r[i], r[0])
		}
		if gap := r[i].Min.Y - r[i-1].Max.Y; gap != 8 {
			t.Errorf("gap above row %d = %d, want 8", i, gap)
		}
	}
}

func TestCombatLayout_EnemyHeightsMatchRows(t *testing.T) {
	enemies := []entity.Unit{unit("e1", 1, 1, true), unit("e2", 1, 1, true), unit("e3", 2, 2, true), unit("e4", 3, 3, true)}
	l := CombatLayout(minCenter, fivePlayers(), enemies)
	r := rows(l)
	e := l.Panels
	if e["e1"].Min.Y != r[0].Min.Y || e["e2"].Max.Y != r[0].Max.Y {
		t.Errorf("smalls %v %v, want to span row 0 %v", e["e1"], e["e2"], r[0])
	}
	if e["e3"].Min.Y != r[1].Min.Y || e["e3"].Max.Y != r[1].Max.Y {
		t.Errorf("medium %v, want row 1's span %v", e["e3"], r[1])
	}
	if e["e4"].Min.Y != r[2].Min.Y {
		t.Errorf("large %v, want to start at row 2 %v", e["e4"], r[2])
	}

	l = CombatLayout(minCenter, fivePlayers(), []entity.Unit{unit("e1", 1, 1, true), unit("e2", 3, 3, true)})
	if got, want := l.Panels["e2"].Max.Y, rows(l)[1].Max.Y; got != want {
		t.Errorf("small+large ends at %d, want row 1's bottom %d", got, want)
	}
}

func TestCombatLayout_FullEnemyBudgetFits(t *testing.T) {
	l := CombatLayout(minCenter, fivePlayers(), fullEnemies())
	if got, want := l.Panels["e5"].Max.Y, rows(l)[4].Max.Y; got != want {
		t.Errorf("last enemy ends at %d, want row 4's bottom %d", got, want)
	}
	for id, r := range l.Panels {
		if !r.In(minCenter) {
			t.Errorf("%s %v outside %v", id, r, minCenter)
		}
	}
}

func TestCombatLayout_ColumnHeightMatchesRows(t *testing.T) {
	if template.ColumnHeight != 2*PlayerRows {
		t.Errorf("template.ColumnHeight = %d, want 2*PlayerRows = %d", template.ColumnHeight, 2*PlayerRows)
	}
}

func TestCombatLayout_PacksLivingOnly(t *testing.T) {
	players := []entity.Unit{unit("a", 2, 2, true), unit("b", 2, 2, false), unit("c", 2, 2, true)}
	enemies := []entity.Unit{unit("e1", 2, 2, false), unit("e2", 2, 2, true)}
	l := CombatLayout(minCenter, players, enemies)
	if got, want := l.Panels["c"].Min.Y-l.Panels["a"].Max.Y, 8; got != want {
		t.Errorf("c is %d below a, want %d (row 1)", got, want)
	}
	for _, id := range []string{"b", "e1"} {
		if _, ok := l.Panels[id]; ok {
			t.Errorf("dead %s has a panel", id)
		}
		if _, ok := l.Dice[id]; ok {
			t.Errorf("dead %s has dice", id)
		}
	}
	if l.Panels["e2"].Min.Y != l.Panels["a"].Min.Y {
		t.Errorf("e2 %v, want row 0 (with a %v)", l.Panels["e2"], l.Panels["a"])
	}
}

func TestCombatLayout_GhostOfDeadUnit(t *testing.T) {
	players := []entity.Unit{unit("a", 2, 2, true), unit("b", 2, 2, false), unit("c", 2, 2, true)}
	enemies := []entity.Unit{unit("e1", 2, 2, false), unit("e2", 2, 2, true)}
	l := CombatLayout(minCenter, players, enemies)
	if got, want := l.Ghosts["b"], l.Panels["c"]; got != want {
		t.Errorf("ghost b = %v, want row 1 %v", got, want)
	}
	if got, want := l.Ghosts["e1"], l.Panels["e2"]; got != want {
		t.Errorf("ghost e1 = %v, want row 0 %v", got, want)
	}
	for _, id := range []string{"a", "c", "e2"} {
		if _, ok := l.Ghosts[id]; ok {
			t.Errorf("living %s has a ghost", id)
		}
	}
}

// Two kills in one round, the lower unit first: c's ghost stays where c
// stood when it died (row 2, with a still above it), not where it would be
// once a's death closed the column further.
func TestCombatLayout_GhostStaysWhereItDied(t *testing.T) {
	players := []entity.Unit{unit("a", 2, 2, false), unit("b", 2, 2, true), unit("c", 2, 2, false)}
	l := CombatLayout(minCenter, players, nil, "c", "a")
	full := CombatLayout(minCenter, fivePlayers(), nil)
	if got, want := l.Ghosts["c"], full.Panels["p3"]; got != want {
		t.Errorf("ghost c = %v, want row 2 %v", got, want)
	}
	if got, want := l.Ghosts["a"], full.Panels["p1"]; got != want {
		t.Errorf("ghost a = %v, want row 0 %v", got, want)
	}
}

func TestCombatLayout_Commanders(t *testing.T) {
	l := CombatLayout(minCenter, fivePlayers(), fullEnemies())
	row0 := rows(l)[0]
	pc, ec := l.Panels["pcmd"], l.Panels["ecmd"]
	if pc.Min.Y != row0.Min.Y || pc.Max.Y != row0.Max.Y || pc.Max.X > l.Panels["p1"].Min.X {
		t.Errorf("player commander %v, want row 0's span %v left of p1 %v", pc, row0, l.Panels["p1"])
	}
	if ec.Min.Y != row0.Min.Y || ec.Max.Y != row0.Max.Y || ec.Min.X < l.Panels["e1"].Max.X {
		t.Errorf("enemy commander %v, want row 0's span right of e1 %v", ec, l.Panels["e1"])
	}
}

func TestCombatLayout_DiceAnchors(t *testing.T) {
	players := fivePlayers()
	players[5] = unit("p5", 2, 0, true) // no dice
	l := CombatLayout(minCenter, players, fullEnemies())

	p1, a := l.Panels["p1"], l.Dice["p1"]
	if a.In.Y != a.Out.Y {
		t.Errorf("p1 dice In.Y %d != Out.Y %d", a.In.Y, a.Out.Y)
	}
	for i := 0; i < 2; i++ {
		out := dieRect(a.At(i, 1))
		if out.Min.X < p1.Max.X {
			t.Errorf("p1 die %d out %v overlaps panel %v", i, out, p1)
		}
		for _, id := range []string{"e1", "e2", "e3", "e4", "e5"} {
			if out.Max.X > l.Panels[id].Min.X {
				t.Errorf("p1 die %d out %v reaches enemy %s %v", i, out, id, l.Panels[id])
			}
		}
		if in := dieRect(a.At(i, 0)); !in.In(p1) {
			t.Errorf("p1 die %d in %v outside panel %v", i, in, p1)
		}
	}

	pc, c := l.Panels["pcmd"], l.Dice["pcmd"]
	if c.At(0, 1).Y < pc.Max.Y {
		t.Errorf("commander die out %v not below panel %v", c.At(0, 1), pc)
	}
	if in := dieRect(c.At(0, 0)); !in.In(pc) {
		t.Errorf("commander die in %v outside panel %v", in, pc)
	}

	e1, e := l.Panels["e1"], l.Dice["e1"]
	if e.In != e.Out {
		t.Errorf("enemy dice In %v != Out %v", e.In, e.Out)
	}
	if e.In.X != e1.Min.X+DieGap {
		t.Errorf("enemy dice X %d, want panel left + DieGap %d", e.In.X, e1.Min.X+DieGap)
	}
	for i := 0; i < 3; i++ {
		if r := dieRect(e.At(i, 0)); !r.In(e1) {
			t.Errorf("enemy die %d %v outside panel %v", i, r, e1)
		}
	}

	if _, ok := l.Dice["p5"]; ok {
		t.Error("unit without dice has a dice anchor")
	}
}

func TestCombatLayout_FitsWindows(t *testing.T) {
	for _, center := range []image.Rectangle{minCenter, bigCenter} {
		players := fivePlayers()
		players[3] = unit("p3x", 2, 2, false) // dead: a ghost, not a panel
		l := CombatLayout(center, players, fullEnemies())
		var all []image.Rectangle
		for id, r := range l.Panels {
			if !r.In(center) {
				t.Errorf("%v: panel %s %v outside", center, id, r)
			}
			all = append(all, r)
		}
		for id, r := range l.Ghosts {
			if !r.In(center) {
				t.Errorf("%v: ghost %s %v outside", center, id, r)
			}
		}
		maxDieX := 0
		for id, a := range l.Dice {
			n := 3
			for _, u := range append(players, fullEnemies()...) {
				if u.ID == id {
					n = len(u.Dice)
				}
			}
			for i := 0; i < n; i++ {
				for _, out := range []float32{0, 1} {
					r := dieRect(a.At(i, out))
					if !r.In(center) {
						t.Errorf("%v: %s die %d (out %v) %v outside", center, id, i, out, r)
					}
				}
			}
			if id[0] == 'p' && id != "pcmd" {
				maxDieX = max(maxDieX, dieRect(a.At(n-1, 1)).Max.X)
			}
		}
		for i := range all {
			for j := i + 1; j < len(all); j++ {
				if all[i].Overlaps(all[j]) {
					t.Errorf("%v: panels %v and %v overlap", center, all[i], all[j])
				}
			}
		}
		minEnemyX := center.Max.X
		for _, id := range []string{"e1", "e2", "e3", "e4", "e5"} {
			minEnemyX = min(minEnemyX, l.Panels[id].Min.X)
		}
		if gap := minEnemyX - maxDieX; gap < 40 {
			t.Errorf("%v: middle gap %d, want >= 40", center, gap)
		}
	}
}

func TestCombatLayout_TallCenterCapsRows(t *testing.T) {
	r := rows(CombatLayout(bigCenter, fivePlayers(), nil))
	if r[0].Dy() != 144 {
		t.Errorf("row height %d, want 144", r[0].Dy())
	}
	above, below := r[0].Min.Y-bigCenter.Min.Y, bigCenter.Max.Y-r[4].Max.Y
	if d := above - below; d < -1 || d > 1 {
		t.Errorf("space above %d, below %d: not centered", above, below)
	}
}

func TestDiceAnchorAt(t *testing.T) {
	a := DiceAnchor{In: image.Pt(10, 20), Out: image.Pt(110, 20), Step: image.Pt(28, 0)}
	for _, tc := range []struct {
		i    int
		out  float32
		want image.Point
	}{{0, 0, image.Pt(10, 20)}, {0, 1, image.Pt(110, 20)}, {1, 1, image.Pt(138, 20)}, {0, 0.5, image.Pt(60, 20)}} {
		if got := a.At(tc.i, tc.out); got != tc.want {
			t.Errorf("At(%d, %v) = %v, want %v", tc.i, tc.out, got, tc.want)
		}
	}
}

func TestLayoutBounds_FallsBackToGhost(t *testing.T) {
	l := CombatLayout(minCenter, []entity.Unit{unit("a", 2, 2, true), unit("b", 2, 2, false)}, nil)
	if r, ok := l.Bounds("a"); !ok || r != l.Panels["a"] {
		t.Errorf("Bounds(a) = %v, %v; want panel %v", r, ok, l.Panels["a"])
	}
	if r, ok := l.Bounds("b"); !ok || r != l.Ghosts["b"] {
		t.Errorf("Bounds(b) = %v, %v; want ghost %v", r, ok, l.Ghosts["b"])
	}
	if _, ok := l.Bounds("zzz"); ok {
		t.Error("Bounds(zzz) found a rect")
	}
}
