package renderer

import (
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
const (
	spellBarMargin = 12 // from the center's bottom edge
	manaPipSize    = 12
	manaPipGap     = 4
	burstButtonW   = 120
	burstButtonH   = 28
	maxLabelW      = 56 // room for "(max 3)"
)

var (
	colorBurstButton = color.RGBA{40, 30, 60, 255}
	colorBurstDim    = color.RGBA{90, 90, 90, 255}
)

// SpellBar is the spell bar's geometry for a pool of mana.
type SpellBar struct {
	Pips   []image.Rectangle // one per mana point
	Struck []bool            // Struck[i]: pip i is past MaxStoredMana
	MaxAt  image.Point       // where "(max 3)" is drawn
	Button image.Rectangle   // the Burst button, the "spell" hit region
	Cost   []image.Rectangle // Burst's cost pips inside the button
}

// SpellBarLayout places the bar centered at the bottom of center.
func SpellBarLayout(center image.Rectangle, mana int) SpellBar {
	mana = max(mana, 0)
	pipsW := mana*(manaPipSize+manaPipGap) + maxLabelW
	total := pipsW + burstButtonW
	x := center.Min.X + (center.Dx()-total)/2
	bottom := center.Max.Y - spellBarMargin
	pipY := bottom - burstButtonH + (burstButtonH-manaPipSize)/2

	var bar SpellBar
	for i := range mana {
		px := x + i*(manaPipSize+manaPipGap)
		bar.Pips = append(bar.Pips, image.Rect(px, pipY, px+manaPipSize, pipY+manaPipSize))
		bar.Struck = append(bar.Struck, i >= model.MaxStoredMana)
	}
	bar.MaxAt = image.Pt(x+mana*(manaPipSize+manaPipGap), bottom-burstButtonH/2-FontSize/2)

	bx := x + pipsW
	bar.Button = image.Rect(bx, bottom-burstButtonH, bx+burstButtonW, bottom)
	for i := range model.BurstCost {
		cx := bar.Button.Max.X - (model.BurstCost-i)*(manaPipSize+manaPipGap)
		bar.Cost = append(bar.Cost, image.Rect(cx, pipY, cx+manaPipSize, pipY+manaPipSize))
	}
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
	DrawTextColor(screen, "(max 3)", bar.MaxAt.X, bar.MaxAt.Y, color.White)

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
