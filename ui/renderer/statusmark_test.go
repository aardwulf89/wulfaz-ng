package renderer

import (
	"image"
	"slices"
	"testing"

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
