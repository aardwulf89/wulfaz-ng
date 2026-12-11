package renderer

import (
	"fmt"
	"image"
	"image/color"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Spell bar (spec K): the party's mana as pips, one per point (pips past the
// max struck out, as they are lost when the turn ends), then the Burst button
// with its cost as pips, filled for mana held and outlined for mana missing.
// It stands at the bottom of the board's middle gap, between the player dice
// column and the enemy column, so it never covers a unit or a die.
const (
	spellBarMargin = 12 // from the center's bottom edge
	spellBarInset  = 4  // from the gap's sides
	spellRowGap    = 6  // between the button, the pip rows and the label
	manaPipSize    = 12
	manaPipGap     = 4
	burstButtonW   = 120
	burstButtonH   = 28
)

var (
	colorBurstButton = color.RGBA{40, 30, 60, 255}
	colorBurstDim    = color.RGBA{90, 90, 90, 255}
)

// SpellBar is the spell bar's geometry for a pool of mana.
type SpellBar struct {
	Pips   []image.Rectangle // one per mana point, in rows above the button
	Struck []bool            // Struck[i]: pip i is past MaxStoredMana
	MaxAt  image.Point       // center-top of the "(max 3)" label
	Button image.Rectangle   // the Burst button, the "spell" hit region
	Cost   []image.Rectangle // Burst's cost pips inside the button
}

// SpellBarLayout places the bar at the bottom of center's middle gap: the
// button, the pips in rows above it (as many per row as the gap holds), and
// the "(max 3)" label above those.
func SpellBarLayout(center image.Rectangle, mana int) SpellBar {
	mana = max(mana, 0)
	c := measure(center)
	left, right := c.diceX+diceColumnWidth+spellBarInset, c.enemyX-spellBarInset
	mid := (left + right) / 2
	bottom := center.Max.Y - spellBarMargin

	var bar SpellBar
	bw := min(burstButtonW, right-left)
	bar.Button = image.Rect(mid-bw/2, bottom-burstButtonH, mid-bw/2+bw, bottom)
	costY := bar.Button.Min.Y + (burstButtonH-manaPipSize)/2
	for i := range model.BurstCost {
		cx := bar.Button.Max.X - (model.BurstCost-i)*(manaPipSize+manaPipGap)
		bar.Cost = append(bar.Cost, image.Rect(cx, costY, cx+manaPipSize, costY+manaPipSize))
	}

	pitch := manaPipSize + manaPipGap
	perRow := max((right-left+manaPipGap)/pitch, 1)
	top := bar.Button.Min.Y
	for i := range mana {
		row, col := i/perRow, i%perRow
		inRow := min(perRow, mana-row*perRow)
		x := mid - (inRow*pitch-manaPipGap)/2 + col*pitch
		y := bar.Button.Min.Y - spellRowGap - manaPipSize - row*(manaPipSize+spellRowGap)
		bar.Pips = append(bar.Pips, image.Rect(x, y, x+manaPipSize, y+manaPipSize))
		bar.Struck = append(bar.Struck, i >= model.MaxStoredMana)
		top = y
	}
	bar.MaxAt = image.Pt(mid, top-spellRowGap-FontSize)
	return bar
}

// drawSpellBar draws the bar for combat and returns its hit region. Nothing
// is drawn when Burst is not shown (spec K rule 8).
func drawSpellBar(screen *ebiten.Image, center image.Rectangle, combat model.CombatModel) []HitRegion {
	if !tea.BurstShown(combat) {
		return nil
	}
	bar := SpellBarLayout(center, combat.Mana)
	for i, p := range bar.Pips {
		cx, cy := rectCenter(p)
		vector.FillCircle(screen, cx, cy, manaPipSize/2, colorDieMana, true)
		if bar.Struck[i] {
			vector.StrokeLine(screen, float32(p.Min.X), float32(p.Max.Y), float32(p.Max.X), float32(p.Min.Y), 2, colorRedUsed, true)
		}
	}
	DrawTextCenteredColor(screen, fmt.Sprintf("(max %d)", model.MaxStoredMana), bar.MaxAt.X, bar.MaxAt.Y, color.White)

	b := bar.Button
	outline := color.Color(color.White)
	switch {
	case combat.SelectedSpell == model.SpellBurst:
		outline = colorGreenSelect
	case !tea.CanAffordBurst(combat):
		outline = colorBurstDim
	}
	vector.FillRect(screen, float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy()), colorBurstButton, false)
	vector.StrokeRect(screen, float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy()), 2, outline, false)
	label := color.Color(color.White)
	if !tea.CanAffordBurst(combat) {
		label = colorBurstDim
	}
	DrawTextColor(screen, "Burst", b.Min.X+8, b.Min.Y+(b.Dy()-FontSize)/2, label)
	for i, p := range bar.Cost {
		cx, cy := rectCenter(p)
		if i < combat.Mana {
			vector.FillCircle(screen, cx, cy, manaPipSize/2, colorDieMana, true)
			continue
		}
		vector.StrokeCircle(screen, cx, cy, manaPipSize/2-1, 2, colorDieMana, true)
	}
	return []HitRegion{{Rect: b, Type: "spell", DieIndex: -1}}
}
