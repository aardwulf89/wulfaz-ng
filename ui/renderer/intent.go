package renderer

import (
	"image/color"
	"maps"
	"math"
	"slices"
	"time"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	intentMinWidth = 2
	intentMaxWidth = 40

	intentDash   = 5 // virtual pixels
	intentGap    = 2
	intentPeriod = 500 * time.Millisecond // one dash-plus-gap scrolls past

	tickInset = 2 // virtual pixels the tick stops short of the panel's top and bottom
)

// IntentLine is one enemy attack line, from the enemy panel to its hero
// target. Width is in virtual pixels; Alpha is the strength of the panel
// that draws it.
type IntentLine struct {
	SourceUnitID, TargetUnitID string
	Width                      int
	Alpha                      float32
}

// IntentView is the app-local state the intent display needs.
type IntentView struct {
	Now      int64
	Strength map[string]float32
	Panels   []LightPanel // open light panels, bottom of the stack first
	// ButtonShown is whether the target button is drawn this frame.
	ButtonShown bool
}

// IntentLines derives the lines to draw. Per enemy in ID order, one line if
// its own panel has strength, then one if its target's panel has. Only a
// living enemy's planned damage attack on a hero draws; a hero who died
// keeps the line, since the attack still lands on its slot (Ref §20).
func IntentLines(combat model.CombatModel, strength map[string]float32) []IntentLine {
	var lines []IntentLine
	for _, e := range slices.Sorted(maps.Keys(combat.EnemyTargets)) {
		t := combat.EnemyTargets[e]
		if !unitAlive(combat.EnemyUnits, e) || !combat.IsPlayerUnit(t) {
			continue
		}
		value, ok := damageValue(combat, e)
		if !ok {
			continue
		}
		line := IntentLine{SourceUnitID: e, TargetUnitID: t, Width: min(max(value+1, intentMinWidth), intentMaxWidth)}
		for _, panel := range []string{e, t} {
			if a := strength[panel]; a > 0 {
				line.Alpha = a
				lines = append(lines, line)
			}
		}
	}
	return lines
}

// IntentTicks lists the living enemies that plan to hit a hero, sorted by
// ID, whatever their strength.
func IntentTicks(combat model.CombatModel) []string {
	var ticks []string
	for _, e := range slices.Sorted(maps.Keys(combat.EnemyTargets)) {
		if unitAlive(combat.EnemyUnits, e) && combat.IsPlayerUnit(combat.EnemyTargets[e]) {
			ticks = append(ticks, e)
		}
	}
	return ticks
}

// VirtualScale converts the reference's virtual pixels to ours.
func VirtualScale(w, h int) int {
	return max(1, min(max(w, h)/290, min(w, h)/155))
}

// damageValue is enemy id's computed damage pips, if its face deals damage
// and has pips above 0.
func damageValue(combat model.CombatModel, id string) (int, bool) {
	if _, ok := combat.RolledDice[id]; !ok {
		return 0, false
	}
	if f, pips := resolve.CurrentPips(combat, id); f.Type == entity.DieDamage && pips > 0 {
		return pips, true
	}
	return 0, false
}

// IncomingBadges maps each living hero the queued enemy actions will hurt
// to the hp they take after shields, overkill included (resolve.Project).
// The board recomputes it every frame, so it follows every action.
func IncomingBadges(combat model.CombatModel) map[string]int {
	loss := resolve.Project(combat).Loss
	out := map[string]int{}
	for _, u := range combat.PlayerUnits {
		if n := loss[u.ID]; n > 0 && u.IsAlive() {
			out[u.ID] = n
		}
	}
	return out
}

// unitAlive reports whether id is one of units and alive.
func unitAlive(units []entity.Unit, id string) bool {
	for _, u := range units {
		if u.ID == id {
			return u.IsAlive()
		}
	}
	return false
}

// intentLineEnds returns the line's ends: the source panel's left-edge
// midpoint and the target's mid Y, at the target panel's right edge or just
// past its unlocked die, whichever is further right. A dead unit has no
// panel, so its line is not drawn (its ghost rect may hold a survivor).
func intentLineEnds(l Layout, line IntentLine) (x0, y0, x1, y1 float32, ok bool) {
	src, ok := l.Panels[line.SourceUnitID]
	if !ok {
		return 0, 0, 0, 0, false
	}
	dst, ok := l.Panels[line.TargetUnitID]
	if !ok {
		return 0, 0, 0, 0, false
	}
	// A hero's unlocked die sits beside its panel at the panel's mid Y, so
	// the line stops just past that die rather than crossing it (spec Q,
	// Q5). An enemy's die is inside its panel, so its end is the edge.
	end := dst.Max.X
	if a, ok := l.Dice[line.TargetUnitID]; ok {
		end = max(end, a.Out.X+DieBoxSize+DieGap)
	}
	return float32(src.Min.X), float32(src.Min.Y+src.Max.Y) / 2,
		float32(end), float32(dst.Min.Y+dst.Max.Y) / 2, true
}

// drawIntentLines draws each line as scrolling dashes, s pixels per virtual
// pixel, in colorPlayer faded by the line's alpha.
func drawIntentLines(screen *ebiten.Image, lines []IntentLine, l Layout, s int, now int64) {
	for _, line := range lines {
		x0, y0, x1, y1, ok := intentLineEnds(l, line)
		if !ok {
			continue
		}
		length := float32(math.Hypot(float64(x1-x0), float64(y1-y0)))
		if length == 0 {
			continue
		}
		ux, uy := (x1-x0)/length, (y1-y0)/length
		c := fade(colorPlayer, line.Alpha)
		for _, d := range intentDashes(length, s, now) {
			a, b := d[0], d[1]
			vector.StrokeLine(screen, x0+ux*a, y0+uy*a, x0+ux*b, y0+uy*b, float32(line.Width*s), c, false)
		}
	}
}

// intentDashes returns the dashes on a line of the given length at now, each
// as its start and end distance from the line's start: intentDash long every
// intentDash+intentGap, s pixels per virtual pixel, scrolled one period per
// intentPeriod and clipped to the line.
func intentDashes(length float32, s int, now int64) [][2]float32 {
	period := float32((intentDash + intentGap) * s)
	phase := float32(now%int64(intentPeriod)) / float32(intentPeriod) * period
	var dashes [][2]float32
	for start := phase - period; start < length; start += period {
		a, b := max(start, 0), min(start+float32(intentDash*s), length)
		if b > a {
			dashes = append(dashes, [2]float32{a, b})
		}
	}
	return dashes
}

// fade scales c by alpha. Ebitengine colors are premultiplied, so the
// channels scale with it.
func fade(c color.RGBA, alpha float32) color.RGBA {
	alpha = min(max(alpha, 0), 1)
	scale := func(v uint8) uint8 { return uint8(float32(v) * alpha) }
	return color.RGBA{R: scale(c.R), G: scale(c.G), B: scale(c.B), A: scale(c.A)}
}

// drawIntentTicks draws a bar left of each listed enemy's panel.
func drawIntentTicks(screen *ebiten.Image, ticks []string, l Layout, s int) {
	for _, id := range ticks {
		r, ok := l.Panels[id]
		if !ok {
			continue
		}
		top, bottom := r.Min.Y+tickInset*s, r.Max.Y-tickInset*s
		if bottom <= top {
			continue
		}
		vector.FillRect(screen, float32(r.Min.X-s), float32(top), float32(s), float32(bottom-top), colorPlayer, false)
	}
}
