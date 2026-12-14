package renderer

import (
	"image"
	"image/color"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"wulfaz/internal/model"
)

// StatusMark is one status chip on a unit's combat panel (spec Q, Q5): a
// short code and amount, red for a debuff and green for a buff.
type StatusMark struct {
	Text   string
	Debuff bool
}

const (
	statusMarkGap   = 4 // between chips
	statusMarkAfter = 6 // between the HP text and the first chip
)

var statusCodes = map[model.StatusKind]string{
	model.StatusPoison:           "Psn",
	model.StatusRegen:            "Rgn",
	model.StatusWeaken:           "Wk",
	model.StatusBoost:            "Bst",
	model.StatusSmith:            "Sm",
	model.StatusVulnerable:       "Vul",
	model.StatusPermaBoost:       "PB",
	model.StatusPetrify:          "Pet",
	model.StatusExert:            "Ex",
	model.StatusDuplicate:        "Dup",
	model.StatusInflictPain:      "iPn",
	model.StatusInflictExert:     "iEx",
	model.StatusInflictSingleUse: "iSU",
	model.StatusInflictDeath:     "iDth",
}

// statusCode is k's chip code, or "?" for a kind without one.
func statusCode(k model.StatusKind) string {
	if c, ok := statusCodes[k]; ok {
		return c
	}
	return "?"
}

// StatusMarks is st's chips, in the hover line's order (UnitStatus.Entries).
// A kind with a value, and petrify, shows its amount after the code.
func StatusMarks(st model.UnitStatus) []StatusMark {
	entries := st.Entries()
	out := make([]StatusMark, 0, len(entries))
	for _, e := range entries {
		text := statusCode(e.Kind)
		if e.Kind.HasValue() {
			text += strconv.Itoa(e.Value)
		}
		out = append(out, StatusMark{Text: text, Debuff: e.Kind.IsDebuff()})
	}
	return out
}

// statusMarkRow is the strip of panel's bottom text row after the HP text,
// whose width is hpW: where the chips go.
func statusMarkRow(panel image.Rectangle, textInset, hpW int) image.Rectangle {
	x := panel.Min.X + textInset + textPadding + hpW + statusMarkAfter
	y := panel.Max.Y - unitStatTextYOffset
	return image.Rect(x, y, panel.Max.X-textPadding, y+FontSize)
}

// fitStatusMarks places chips of the given widths left to right in row,
// statusMarkGap apart. If they don't all fit, the last chips that fit give
// way to a "+n" chip (width plusW(n)) for the n left out: rects then has
// one more rect than the chips shown, and hidden is n. If not even "+n"
// fits, rects is empty and hidden counts every chip.
func fitStatusMarks(row image.Rectangle, widths []int, plusW func(n int) int) (rects []image.Rectangle, hidden int) {
	place := func(ws []int) ([]image.Rectangle, bool) {
		out := make([]image.Rectangle, 0, len(ws))
		x := row.Min.X
		for _, w := range ws {
			r := image.Rect(x, row.Min.Y, x+w, row.Min.Y+FontSize)
			if r.Max.X > row.Max.X {
				return nil, false
			}
			out = append(out, r)
			x = r.Max.X + statusMarkGap
		}
		return out, true
	}
	if rs, ok := place(widths); ok {
		return rs, 0
	}
	for shown := range slices.Backward(widths) {
		n := len(widths) - shown
		ws := append(widths[:shown:shown], plusW(n))
		if rs, ok := place(ws); ok {
			return rs, n
		}
	}
	return nil, len(widths)
}

// drawStatusMarks draws marks in row, with a gray "+n" chip for those that
// don't fit.
func drawStatusMarks(screen *ebiten.Image, row image.Rectangle, marks []StatusMark) {
	widths := make([]int, len(marks))
	for i, m := range marks {
		widths[i] = MeasureTextWidth(m.Text)
	}
	plus := func(n int) string { return "+" + strconv.Itoa(n) }
	rects, hidden := fitStatusMarks(row, widths, func(n int) int { return MeasureTextWidth(plus(n)) })
	for i, r := range rects {
		if hidden > 0 && i == len(rects)-1 {
			DrawTextColor(screen, plus(hidden), r.Min.X, r.Min.Y, colorGrayBlank)
			continue
		}
		var c color.Color = colorDieHeal
		if marks[i].Debuff {
			c = colorDieDamage
		}
		DrawTextColor(screen, marks[i].Text, r.Min.X, r.Min.Y, c)
	}
}
