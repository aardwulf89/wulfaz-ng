package renderer

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

const (
	FrameStroke = 2

	// Dice box rendering
	DieBoxSize = 24

	// Die detail rendering
	dieContentPadding = 4 // Used in drawRedX for X positioning

	// Text rendering
	unitStatTextYOffset = 16
	textPadding         = 4 // Common padding for text in panels

	// Overlay
	pausedOverlayAlpha = 128
)

var (
	colorBackground  = color.RGBA{30, 30, 50, 255}
	colorPlayer      = color.RGBA{60, 100, 200, 255}
	colorEnemy       = color.RGBA{200, 60, 60, 255}
	colorGreenSelect = color.RGBA{0, 255, 0, 255}  // Selected die
	colorRedUsed     = color.RGBA{255, 0, 0, 255}  // Activated/used die
	colorDieBox      = color.RGBA{40, 40, 40, 255} // Die background
	colorGrayBlank   = color.RGBA{40, 40, 40, 255} // Blank die border (#282828)

	// Wave 7: Arrow colors
	colorArrowDamage = color.RGBA{255, 80, 80, 220}  // Red
	colorArrowShield = color.RGBA{80, 140, 255, 220} // Blue
	colorArrowHeal   = color.RGBA{80, 255, 140, 220} // Green
)

// HitRegion represents a clickable area on screen for input handling.
type HitRegion struct {
	Rect     image.Rectangle
	Type     string // "die", "unit", "card", "slot" or "bag"
	UnitID   string
	DieIndex int           // -1 for non-die regions
	Loc      model.ItemLoc // slot and bag regions: the item location
	Index    int           // card regions: the option index
}

func getAttr(unit entity.Unit, name string) int {
	if attr, ok := unit.Attributes[name]; ok {
		return attr.Base
	}
	return 0
}

// GetCombatWidth returns the combat_width attribute of a unit, defaulting to 1.
func GetCombatWidth(unit entity.Unit) int {
	if cw := getAttr(unit, "combat_width"); cw > 0 {
		return cw
	}
	return 1
}

// getDieState returns die outline state for an individual die:
// 0=normal, 2=selected, 3=fired/activated, 4=blank
// Priority: fired > selected > blank > normal
// Lock state is shown by die position (spec B), not by outline.
func getDieState(unitID string, rolled entity.RolledDie, combat model.CombatModel, isPlayerUnit bool) int {
	// Fired die (spent) — highest priority
	if rolled.Fired {
		return 3 // red
	}
	// Selected (only for player units, only unfired dice)
	if isPlayerUnit && combat.SelectedUnitID == unitID && !rolled.Fired {
		return 2 // green
	}
	// Blank faces get gray state
	if rolled.Type() == entity.DieBlank {
		return 4 // gray for blank
	}
	return 0 // white
}

// drawDieBox draws a single die box and returns its hit region rectangle.
func drawDieBox(screen *ebiten.Image, x, y float32, face entity.DieFace, state int) image.Rectangle {
	// Background
	vector.FillRect(screen, x, y, DieBoxSize, DieBoxSize, colorDieBox, false)

	// Outline based on state
	var outline color.Color = color.White
	switch state {
	case 2:
		outline = colorGreenSelect
	case 3:
		outline = colorRedUsed
	case 4:
		outline = colorGrayBlank
	}
	vector.StrokeRect(screen, x, y, DieBoxSize, DieBoxSize, 2, outline, false)

	// Content: red X for blank, colored type label otherwise
	if face.Type == entity.DieBlank {
		drawRedX(screen, x, y)
	} else {
		drawDieLabel(screen, x, y, face)
	}

	return image.Rect(int(x), int(y), int(x)+DieBoxSize, int(y)+DieBoxSize)
}

// drawDieLabel draws the die's type label (e.g. "D3") centered in the box,
// colored by type to match the right panel.
func drawDieLabel(screen *ebiten.Image, x, y float32, face entity.DieFace) {
	cx := int(x) + DieBoxSize/2
	cy := int(y) + DieBoxSize/2 - FontSize/2
	DrawTextCenteredColor(screen, DieFaceLabel(face), cx, cy, DieTypeColor(face.Type))
}

// drawRedX draws an X for blank (0) die faces.
func drawRedX(screen *ebiten.Image, x, y float32) {
	vector.StrokeLine(screen, x+dieContentPadding, y+dieContentPadding, x+DieBoxSize-dieContentPadding, y+DieBoxSize-dieContentPadding, 2, colorRedUsed, false)
	vector.StrokeLine(screen, x+DieBoxSize-dieContentPadding, y+dieContentPadding, x+dieContentPadding, y+DieBoxSize-dieContentPadding, 2, colorRedUsed, false)
}

// ===== Wave 7: Arrow and Flash Rendering =====

// arrowColor returns the color for an arrow based on effect type
func arrowColor(effectType entity.DieType) color.RGBA {
	switch effectType {
	case entity.DieDamage:
		return colorArrowDamage
	case entity.DieShield:
		return colorArrowShield
	case entity.DieHeal:
		return colorArrowHeal
	case entity.DieBlank:
		return color.RGBA{200, 200, 200, 220}
	}
	return color.RGBA{200, 200, 200, 220}
}

// arrowEnds returns the panels an arrow runs between. Arrows last until the
// next round, so an arrow whose source or target has died is not drawn: its
// ghost rect is where a survivor has closed up, and the arrow would point at
// the wrong unit. The killing blow's floating text still uses the ghost.
func arrowEnds(l Layout, arrow model.TargetingArrow) (src, dst image.Rectangle, ok bool) {
	src, ok = l.Panels[arrow.SourceUnitID]
	if !ok {
		return src, dst, false
	}
	dst, ok = l.Panels[arrow.TargetUnitID]
	return src, dst, ok
}

// drawTargetingArrows renders all active arrows between panel centers.
func drawTargetingArrows(screen *ebiten.Image, combat model.CombatModel, l Layout) {
	for _, arrow := range combat.ActiveArrows {
		src, dst, ok := arrowEnds(l, arrow)
		if !ok {
			continue
		}
		srcX, srcY := rectCenter(src)
		dstX, dstY := rectCenter(dst)

		c := arrowColor(arrow.EffectType)

		if arrow.IsDashed {
			drawDashedLine(screen, srcX, srcY, dstX, dstY, c)
		} else {
			vector.StrokeLine(screen, srcX, srcY, dstX, dstY, 3, c, false)
		}
		drawArrowhead(screen, srcX, srcY, dstX, dstY, c)
	}
}

func rectCenter(r image.Rectangle) (float32, float32) {
	return float32(r.Min.X+r.Max.X) / 2, float32(r.Min.Y+r.Max.Y) / 2
}

// drawDashedLine draws a dashed line (8px dash, 4px gap)
func drawDashedLine(screen *ebiten.Image, x1, y1, x2, y2 float32, c color.RGBA) {
	const dashLen = 8.0
	const gapLen = 4.0

	dx := x2 - x1
	dy := y2 - y1
	length := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	if length == 0 {
		return
	}

	unitX := dx / length
	unitY := dy / length

	drawn := float32(0)
	for drawn < length {
		endDash := drawn + dashLen
		if endDash > length {
			endDash = length
		}

		sx := x1 + unitX*drawn
		sy := y1 + unitY*drawn
		ex := x1 + unitX*endDash
		ey := y1 + unitY*endDash

		vector.StrokeLine(screen, sx, sy, ex, ey, 2, c, false)
		drawn = endDash + gapLen
	}
}

// drawArrowhead draws a V-shaped arrowhead at the destination
func drawArrowhead(screen *ebiten.Image, x1, y1, x2, y2 float32, c color.RGBA) {
	const headLen = 10.0
	const headAngle = 0.4 // radians (~23 degrees)

	dx := x2 - x1
	dy := y2 - y1
	length := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	if length == 0 {
		return
	}

	// Unit vector pointing back from destination
	ux := -dx / length
	uy := -dy / length

	// Rotate for left and right sides of arrowhead
	cos := float32(math.Cos(headAngle))
	sin := float32(math.Sin(headAngle))

	// Left arm of arrowhead
	lx := x2 + headLen*(ux*cos-uy*sin)
	ly := y2 + headLen*(ux*sin+uy*cos)

	// Right arm of arrowhead
	rx := x2 + headLen*(ux*cos+uy*sin)
	ry := y2 + headLen*(-ux*sin+uy*cos)

	vector.StrokeLine(screen, x2, y2, lx, ly, 2, c, false)
	vector.StrokeLine(screen, x2, y2, rx, ry, 2, c, false)
}

// drawPanel draws a unit's panel: fill, frame, ID at the top and, for units
// with health, HP and shields at the bottom. textInset moves the text right,
// past an enemy panel's dice strip. Commanders have no HP (spec E Q1).
func drawPanel(screen *ebiten.Image, unit entity.Unit, c color.RGBA, r image.Rectangle, textInset int) {
	x, y := float32(r.Min.X), float32(r.Min.Y)
	w, h := float32(r.Dx()), float32(r.Dy())
	vector.FillRect(screen, x, y, w, h, c, false)
	vector.StrokeRect(screen, x, y, w, h, FrameStroke, color.White, false)

	textX := r.Min.X + textInset + textPadding
	DrawText(screen, unit.ID, textX, r.Min.Y+textPadding)

	if _, hasHP := unit.Attributes["health"]; hasHP {
		statText := fmt.Sprintf("HP:%d", getAttr(unit, "health"))
		if shields := getAttr(unit, "shields"); shields > 0 {
			statText += fmt.Sprintf(" SH:%d", shields)
		}
		DrawText(screen, statText, textX, r.Max.Y-unitStatTextYOffset)
	}
}

// panelTextInset is how far a panel's text moves right: past the dice strip
// on enemy panels, none on player panels (their dice are centered or out).
func panelTextInset(unit entity.Unit, player bool) int {
	if player || len(unit.Dice) == 0 {
		return 0
	}
	return DieGap + DieBoxSize
}

// RenderEbiten renders the Model to an Ebitengine screen and returns hit regions.
// centerRect is the area where game content should be rendered (between UI sidebars).
// diceOut is per-player-unit dice lock tween position from DiceTweener.Frame.
// bump is per-unit action bump magnitude from BumpOffsets.
func RenderEbiten(screen *ebiten.Image, m tea.Model, centerRect image.Rectangle, diceOut map[string]float32, bump map[string]float32) []HitRegion {
	// Skip rendering if center rect not yet laid out (first frame)
	if centerRect.Dx() == 0 || centerRect.Dy() == 0 {
		return nil
	}

	// Fill only the center area (not sidebars)
	vector.FillRect(screen, float32(centerRect.Min.X), float32(centerRect.Min.Y),
		float32(centerRect.Dx()), float32(centerRect.Dy()), colorBackground, false)

	switch m.Phase {
	case model.PhaseMenu:
		renderMenu(screen, centerRect)
		return nil
	case model.PhaseCombat:
		return renderCombat(screen, centerRect, m.Combat, m.Settings, diceOut, bump)
	case model.PhaseInterCombat:
		return renderInterCombat(screen, centerRect, m)
	case model.PhaseGameOver:
		renderGameOver(screen, centerRect)
		return nil
	default:
		DrawText(screen, "Unknown phase", 0, 0)
		return nil
	}
}

func renderMenu(screen *ebiten.Image, center image.Rectangle) {
	cx := center.Min.X + center.Dx()/2
	cy := center.Min.Y + center.Dy()/2
	DrawTextCentered(screen, "=== WULFAZ ===", cx, cy-20)
	DrawTextCentered(screen, "Press SPACE to start", cx, cy+10)
}

func renderGameOver(screen *ebiten.Image, center image.Rectangle) {
	cx := center.Min.X + center.Dx()/2
	cy := center.Min.Y + center.Dy()/2
	DrawTextCentered(screen, "=== GAME OVER ===", cx, cy-10)
	DrawTextCentered(screen, "Press ESC to quit", cx, cy+20)
}

// renderCombat draws the vertical columns (spec E, E3). Dead units are not
// drawn: they leave the column at once and the survivors close up.
func renderCombat(screen *ebiten.Image, center image.Rectangle, combat model.CombatModel, settings model.Settings, diceOut map[string]float32, bump map[string]float32) []HitRegion {
	l := CombatLayout(center, combat.PlayerUnits, combat.EnemyUnits, deathOrder(combat.Schedule)...)
	ps := placeCombat(l, combat, diceOut, bump)

	for _, p := range ps {
		c := colorEnemy
		if p.Player {
			c = colorPlayer
		}
		drawPanel(screen, p.Unit, c, p.Panel, panelTextInset(p.Unit, p.Player))
		rolled := combat.RolledDice[p.Unit.ID]
		for i, d := range p.Dice {
			state := getDieState(p.Unit.ID, rolled[i], combat, p.Player)
			drawDieBox(screen, float32(d.Min.X), float32(d.Min.Y), rolled[i].CurrentFace(), state)
		}
	}

	// Draw targeting arrows (Wave 7)
	if len(combat.ActiveArrows) > 0 {
		drawTargetingArrows(screen, combat, l)
	}

	// Draw floating texts (Wave 7)
	drawFloatingTexts(screen, combat, l)

	// Paused overlay (covers entire screen including sidebars)
	if combat.Phase == model.CombatPaused {
		renderPausedOverlay(screen, settings, combat.PauseMenuCursor)
	}

	return combatRegions(ps)
}

func renderPausedOverlay(screen *ebiten.Image, settings model.Settings, cursor int) {
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()

	// Semi-transparent overlay
	vector.FillRect(screen, 0, 0, float32(w), float32(h),
		color.RGBA{0, 0, 0, pausedOverlayAlpha}, false)

	cx := w / 2
	startY := h/2 - 80

	DrawTextCentered(screen, "=== PAUSED ===", cx, startY)

	// Settings rows
	labels := [4]string{"Resolution", "Fullscreen", "VSync", "Quit"}
	idx := settings.ResolutionIndex
	if idx < 0 || idx >= len(model.ResolutionPresets) {
		idx = 0
	}
	values := [4]string{
		fmt.Sprintf("%d x %d",
			model.ResolutionPresets[idx][0],
			model.ResolutionPresets[idx][1]),
		boolLabel(settings.Fullscreen),
		boolLabel(settings.VSync),
		"",
	}

	rowY := startY + 30
	for i := 0; i < model.PauseMenuItemCount; i++ {
		prefix := "  "
		if i == cursor {
			prefix = "> "
		}
		if values[i] != "" {
			line := fmt.Sprintf("%s%-14s< %s >", prefix, labels[i], values[i])
			DrawTextCentered(screen, line, cx, rowY)
		} else {
			line := fmt.Sprintf("%s%s", prefix, labels[i])
			DrawTextCentered(screen, line, cx, rowY)
		}
		rowY += 20
	}

	DrawTextCentered(screen, "ESC to resume", cx, rowY+20)
}

func boolLabel(b bool) string {
	if b {
		return "On "
	}
	return "Off"
}

// renderInterCombat renders the inter-combat phase: the roster in the same
// column as in combat (fixed order, spec E), without dice.
func renderInterCombat(screen *ebiten.Image, center image.Rectangle, m tea.Model) []HitRegion {
	var regions []HitRegion
	l := CombatLayout(center, m.PlayerRoster, nil)
	for _, unit := range m.PlayerRoster {
		r, ok := l.Panels[unit.ID]
		if !ok {
			continue
		}
		drawPanel(screen, unit, colorPlayer, r, 0)
		regions = append(regions, HitRegion{Rect: r, Type: "unit", UnitID: unit.ID, DieIndex: -1})
	}
	return regions
}

// ===== Wave 7: Floating Text Rendering =====

// drawFloatingTexts renders all active floating combat texts above units. A
// unit killed this round is found through its ghost rect, so a killing
// blow's number shows where the unit stood.
func drawFloatingTexts(screen *ebiten.Image, combat model.CombatModel, l Layout) {
	now := time.Now().UnixNano()
	durationNano := int64(model.CombatTextDuration)

	for _, ft := range combat.FloatingTexts {
		elapsed := now - ft.StartedAt
		if elapsed < 0 || elapsed > durationNano {
			continue
		}

		r, ok := l.Bounds(ft.UnitID)
		if !ok {
			continue // Unit not found
		}
		unitX, unitY := float32(r.Min.X), float32(r.Min.Y)
		unitW, unitH := float32(r.Dx()), float32(r.Dy())

		// Progress: 0.0 to 1.0
		progress := float32(elapsed) / float32(durationNano)

		// Y position: start at 40% from top, scroll to 10% from top
		startY := unitY + unitH*0.4
		endY := unitY + unitH*0.1
		textY := startY + (endY-startY)*progress

		// Stack offset (capped at MaxTextStack)
		textY += float32(ft.YOffset) * 14

		// Center X
		textX := unitX + unitW/2

		drawCombatText(screen, ft.Text, textX, textY, ft.ColorRGBA, 1.0)
	}
}

// drawCombatText draws centered, colored text with alpha support.
func drawCombatText(screen *ebiten.Image, s string, x, y float32, rgba uint32, alpha float32) {
	c := color.RGBA{
		R: uint8((rgba >> 24) & 0xFF),
		G: uint8((rgba >> 16) & 0xFF),
		B: uint8((rgba >> 8) & 0xFF),
		A: uint8(float32((rgba)&0xFF) * alpha),
	}
	DrawTextCenteredColor(screen, s, int(x), int(y), c)
}
