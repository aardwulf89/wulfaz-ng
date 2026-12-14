package renderer

import (
	"image"
	"slices"
	"strconv"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/model"
)

func TestStatusMarks(t *testing.T) {
	if got := StatusMarks(model.UnitStatus{}); len(got) != 0 {
		t.Errorf("StatusMarks(none) = %v, want empty", got)
	}
	st := model.UnitStatus{
		Poison: 2, Regen: 1, PermaBoost: 1, Petrified: []int{0, 2, -1},
		Timed: []model.TimedStatus{
			{Kind: model.StatusWeaken, Value: 3, SkipTick: true},
			{Kind: model.StatusExert, SkipTick: true},
			{Kind: model.StatusInflictPain},
			{Kind: model.StatusBoost, Value: 1},
		},
	}
	want := []StatusMark{
		{Text: "Psn2", Debuff: true},
		{Text: "Rgn1"},
		{Text: "Wk3", Debuff: true},
		{Text: "Bst1"},
		{Text: "PB1"},
		{Text: "Pet2", Debuff: true},
		{Text: "Ex", Debuff: true},
		{Text: "iPn", Debuff: true},
	}
	if got := StatusMarks(st); !slices.Equal(got, want) {
		t.Errorf("StatusMarks =\n%v\nwant\n%v", got, want)
	}
}

func TestStatusMarkCodes(t *testing.T) {
	for k, want := range map[model.StatusKind]string{
		model.StatusSmith: "Sm", model.StatusVulnerable: "Vul", model.StatusDuplicate: "Dup",
		model.StatusInflictExert: "iEx", model.StatusInflictSingleUse: "iSU", model.StatusInflictDeath: "iDth",
	} {
		if got := statusCode(k); got != want {
			t.Errorf("statusCode(%v) = %q, want %q", k, got, want)
		}
	}
}

func TestFitStatusMarks(t *testing.T) {
	plusW := func(int) int { return 14 }
	widths := func(n int) []int {
		w := make([]int, n)
		for i := range w {
			w[i] = 20
		}
		return w
	}
	tests := []struct {
		name       string
		row        image.Rectangle
		n          int
		wantRects  int
		wantHidden int
	}{
		{"all fit", image.Rect(0, 50, 100, 62), 4, 4, 0},
		{"some give way to +n", image.Rect(0, 50, 100, 62), 6, 4, 3},
		{"only +n fits", image.Rect(0, 50, 16, 62), 3, 1, 3},
		{"nothing fits", image.Rect(0, 50, 10, 62), 3, 0, 3},
		{"empty row", image.Rect(40, 50, 30, 62), 2, 0, 2},
		{"no statuses", image.Rect(0, 50, 100, 62), 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rects, hidden := fitStatusMarks(tt.row, widths(tt.n), plusW)
			if len(rects) != tt.wantRects || hidden != tt.wantHidden {
				t.Fatalf("got %d rects hidden %d, want %d rects hidden %d", len(rects), hidden, tt.wantRects, tt.wantHidden)
			}
			for i, r := range rects {
				if !r.In(tt.row) || r.Dy() != FontSize {
					t.Errorf("rect %d %v not a full-height chip inside row %v", i, r, tt.row)
				}
				for j := range i {
					if r.Overlaps(rects[j]) {
						t.Errorf("rects %d and %d overlap", j, i)
					}
				}
			}
			if hidden > 0 && len(rects) > 0 && rects[len(rects)-1].Dx() != 14 {
				t.Errorf("last rect %v is not the +n chip", rects[len(rects)-1])
			}
		})
	}
}

func TestStatusMarkRow_ClearsDie(t *testing.T) {
	for _, center := range []image.Rectangle{minCenter, bigCenter} {
		l := CombatLayout(center, fivePlayers(), fullEnemies())
		for _, id := range []string{"p1", "e1", "e4"} {
			p := l.Panels[id]
			row := statusMarkRow(p, panelTextInset(unit(id, 1, 1, true), id[0] == 'p'), 60)
			if row.Min.Y < p.Min.Y || row.Max.Y > p.Max.Y || row.Max.X > p.Max.X-textPadding {
				t.Errorf("%v %s: row %v not inside panel %v", center, id, row, p)
			}
			if d := dieRect(l.Dice[id].At(0, 0)); d.Overlaps(row) {
				t.Errorf("%v %s: row %v overlaps the die %v", center, id, row, d)
			}
		}
	}
}

// Real chip widths on a width-1 enemy panel with a wide HP text (Review
// Focus 3): every chip stays inside the panel and a +n chip counts the rest.
func TestStatusMarks_ManyOnNarrowPanel(t *testing.T) {
	st := model.UnitStatus{
		Poison: 12, Regen: 9, PermaBoost: 3, Petrified: []int{0, 1, 2},
		Timed: []model.TimedStatus{
			{Kind: model.StatusWeaken, Value: 3},
			{Kind: model.StatusExert},
			{Kind: model.StatusInflictPain},
			{Kind: model.StatusVulnerable, Value: 2},
		},
	}
	marks := StatusMarks(st)
	widths := make([]int, len(marks))
	for i, m := range marks {
		widths[i] = MeasureTextWidth(m.Text)
	}
	plusW := func(n int) int { return MeasureTextWidth("+" + strconv.Itoa(n)) }
	for _, center := range []image.Rectangle{minCenter, bigCenter} {
		enemies := fullEnemies()
		e := enemies[3] // e4, one slot wide
		e.Attributes["health"] = core.Attribute{Name: "health", Base: 120, Min: 0}
		e.Attributes["shields"] = core.Attribute{Name: "shields", Base: 15}
		enemies[3] = e
		l := CombatLayout(center, fivePlayers(), enemies)
		p := l.Panels["e4"]
		row := statusMarkRow(p, panelTextInset(e, false), MeasureTextWidth(hpText(e)))
		rects, hidden := fitStatusMarks(row, widths, plusW)
		if hidden == 0 {
			t.Errorf("%v: all %d chips fit, want some counted by +n", center, len(marks))
		}
		inner := p.Inset(FrameStroke)
		for i, r := range rects {
			if !r.In(inner) {
				t.Errorf("%v: chip %d %v outside the panel %v", center, i, r, inner)
			}
		}
	}
}
