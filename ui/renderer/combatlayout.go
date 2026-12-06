package renderer

import (
	"image"

	"wulfaz/internal/entity"
)

// Vertical combat layout (spec E, E3): player commander, 5 player rows, the
// player dice column, a gap, the enemy column, the enemy commander.
const (
	// PlayerRows is the number of equal player rows.
	PlayerRows = 5
	// DieGap is the gap between dice, and between a die strip and its panel edge.
	DieGap = 4

	boardMargin     = 10  // center edge to the columns
	rowGap          = 8   // between player rows; even, so a half pitch is whole
	colGap          = 12  // between a commander column and its unit column; > model.BumpDistance
	maxRowHeight    = 144 // row height cap for tall windows
	diceColumnWidth = 2*DieBoxSize + 3*DieGap

	minCommandWidth = 100
	minUnitWidth    = 120
	commandWidthPct = 15
	unitWidthPct    = 20
)

// DiceAnchor places a unit's dice: die i's top-left is In (locked, inside the
// panel) or Out (unlocked), lerped by the tween's out-ness, plus i*Step.
type DiceAnchor struct{ In, Out, Step image.Point }

// At returns die i's top-left at tween out-ness out, rounded to the nearest pixel.
func (a DiceAnchor) At(i int, out float32) image.Point {
	lerp := func(from, to int) int {
		d := float32(to-from) * out
		if d < 0 {
			return from - int(-d+0.5)
		}
		return from + int(d+0.5)
	}
	return image.Pt(lerp(a.In.X, a.Out.X), lerp(a.In.Y, a.Out.Y)).Add(a.Step.Mul(i))
}

// Layout is the rest geometry of one frame's board.
type Layout struct {
	Panels map[string]image.Rectangle // living units and commanders, by unit ID
	Dice   map[string]DiceAnchor      // units in Panels that have dice
	Ghosts map[string]image.Rectangle // dead non-command units: the rect held just before dying
}

// Bounds returns a unit's panel, or its ghost if it has died.
func (l Layout) Bounds(id string) (image.Rectangle, bool) {
	if r, ok := l.Panels[id]; ok {
		return r, true
	}
	r, ok := l.Ghosts[id]
	return r, ok
}

// columns holds one frame's column and row metrics.
type columns struct {
	top, rowH, pitch    int
	cmdX, cmdW          int
	unitX, unitW, diceX int
	enemyX, enemyCmdX   int
}

func measure(center image.Rectangle) columns {
	var c columns
	avail := center.Dy() - 2*boardMargin
	c.rowH = min((avail-(PlayerRows-1)*rowGap)/PlayerRows, maxRowHeight)
	c.rowH -= c.rowH % 2
	colH := PlayerRows*c.rowH + (PlayerRows-1)*rowGap
	c.top = center.Min.Y + (center.Dy()-colH)/2
	c.pitch = c.rowH + rowGap

	c.cmdW = max(minCommandWidth, center.Dx()*commandWidthPct/100)
	c.unitW = max(minUnitWidth, center.Dx()*unitWidthPct/100)
	c.cmdX = center.Min.X + boardMargin
	c.unitX = c.cmdX + c.cmdW + colGap
	c.diceX = c.unitX + c.unitW + DieGap
	c.enemyCmdX = center.Max.X - boardMargin - c.cmdW
	c.enemyX = c.enemyCmdX - colGap - c.unitW
	return c
}

// CombatLayout computes the rest geometry for the given sides. Living
// non-command units are packed top to bottom in slice order: one row per
// player unit, and combat_width half-row pitches per enemy unit. deaths lists
// unit IDs in the order they died (earliest first; see deathOrder), so a
// dead unit's ghost is the rect it held when it died.
func CombatLayout(center image.Rectangle, players, enemies []entity.Unit, deaths ...string) Layout {
	c := measure(center)
	l := Layout{
		Panels: make(map[string]image.Rectangle),
		Dice:   make(map[string]DiceAnchor),
		Ghosts: make(map[string]image.Rectangle),
	}
	rank := make(map[string]int, len(deaths))
	for i, id := range deaths {
		rank[id] = i + 1
	}
	c.place(l, players, true, rank)
	c.place(l, enemies, false, rank)
	return l
}

// place lays out one side into l. rank orders deaths: a higher rank died
// later; 0 means unknown (died before every ranked unit).
func (c columns) place(l Layout, units []entity.Unit, player bool, rank map[string]int) {
	var cmd *entity.Unit
	var living []entity.Unit
	for i := range units {
		switch {
		case units[i].IsCommand():
			if cmd == nil {
				cmd = &units[i]
			}
		case units[i].IsAlive():
			living = append(living, units[i])
		}
	}

	if cmd != nil {
		x := c.cmdX
		if !player {
			x = c.enemyCmdX
		}
		r := image.Rect(x, c.top, x+c.cmdW, c.top+c.rowH)
		l.Panels[cmd.ID] = r
		if a, ok := c.anchor(r, len(cmd.Dice), player, true); ok {
			l.Dice[cmd.ID] = a
		}
	}

	for id, r := range c.pack(living, player) {
		l.Panels[id] = r
	}
	for _, u := range living {
		if a, ok := c.anchor(l.Panels[u.ID], len(u.Dice), player, false); ok {
			l.Dice[u.ID] = a
		}
	}

	// A dead unit's ghost is where it stood when it died: packed with the
	// living units and every unit that died after it.
	for i, u := range units {
		if u.IsCommand() || u.IsAlive() {
			continue
		}
		var withIt []entity.Unit
		for j, v := range units {
			if v.IsCommand() {
				continue
			}
			if j == i || v.IsAlive() || rank[v.ID] > rank[u.ID] {
				withIt = append(withIt, v)
			}
		}
		l.Ghosts[u.ID] = c.pack(withIt, player)[u.ID]
	}
}

// pack stacks the given non-command units top to bottom, ignoring health.
func (c columns) pack(units []entity.Unit, player bool) map[string]image.Rectangle {
	out := make(map[string]image.Rectangle, len(units))
	half := c.pitch / 2
	u := 0
	for _, unit := range units {
		if unit.IsCommand() {
			continue
		}
		x, w, h := c.unitX, c.unitW, 2
		if !player {
			x, h = c.enemyX, GetCombatWidth(unit)
		}
		y0 := c.top + u*half
		y1 := c.top + (u+h)*half - rowGap
		out[unit.ID] = image.Rect(x, y0, x+w, y1)
		u += h
	}
	return out
}

// anchor returns the dice anchor for n dice on panel r.
func (c columns) anchor(r image.Rectangle, n int, player, command bool) (DiceAnchor, bool) {
	if n == 0 {
		return DiceAnchor{}, false
	}
	span := n*DieBoxSize + (n-1)*DieGap
	if !player {
		// A strip on the panel's left edge, facing the player.
		p := image.Pt(r.Min.X+DieGap, r.Min.Y+(r.Dy()-span)/2)
		return DiceAnchor{In: p, Out: p, Step: image.Pt(0, DieBoxSize+DieGap)}, true
	}
	in := image.Pt(r.Min.X+(r.Dx()-span)/2, r.Min.Y+(r.Dy()-DieBoxSize)/2)
	out := image.Pt(c.diceX+(diceColumnWidth-span)/2, in.Y)
	if command {
		// Unit 1 sits to the commander's right: its dice go out downward.
		out = image.Pt(in.X, r.Max.Y+rowGap)
	}
	return DiceAnchor{In: in, Out: out, Step: image.Pt(DieBoxSize+DieGap, 0)}, true
}
