package renderer

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
	"wulfaz/internal/tea"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	FrameStroke = 2

	// Dice box rendering
	DieBoxSize = 36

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
)

// HitRegion represents a clickable area on screen for input handling.
type HitRegion struct {
	Rect     image.Rectangle
	Type     string // "die", "unit", "card", "slot", "bag", "spell", "target", "lightpanel" or "panelface"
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
// pips is the value the label shows: the computed pips in a fight.
func drawDieBox(screen *ebiten.Image, x, y float32, face entity.DieFace, pips, state int) image.Rectangle {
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
		drawDieLabel(screen, x, y, face, pips)
	}

	box := image.Rect(int(x), int(y), int(x)+DieBoxSize, int(y)+DieBoxSize)
	markers := KeywordMarkers(face)
	for i, r := range KeywordMarkerRects(box, len(markers)) {
		vector.FillRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), markers[i], false)
	}
	return box
}

// drawDieLabel draws the die's label (e.g. "D3") centered in the box,
// colored by type to match the right panel.
func drawDieLabel(screen *ebiten.Image, x, y float32, face entity.DieFace, pips int) {
	cx := int(x) + DieBoxSize/2
	cy := int(y) + DieBoxSize/2 - FontSize/2
	DrawTextCenteredColor(screen, PipsLabel(face, pips), cx, cy, DieTypeColor(face.Type))
}

// drawIncomingBadge draws "-n", the hp the queued enemy actions will take
// from a hero, in red at the top right of its panel.
func drawIncomingBadge(screen *ebiten.Image, panel image.Rectangle, n int) {
	label := fmt.Sprintf("-%d", n)
	cx := panel.Max.X - MeasureTextWidth(label)/2 - 2
	DrawTextCenteredColor(screen, label, cx, panel.Min.Y+2, colorDieDamage)
}

// drawRedX draws an X for blank (0) die faces.
func drawRedX(screen *ebiten.Image, x, y float32) {
	vector.StrokeLine(screen, x+dieContentPadding, y+dieContentPadding, x+DieBoxSize-dieContentPadding, y+DieBoxSize-dieContentPadding, 2, colorRedUsed, false)
	vector.StrokeLine(screen, x+DieBoxSize-dieContentPadding, y+dieContentPadding, x+dieContentPadding, y+DieBoxSize-dieContentPadding, 2, colorRedUsed, false)
}

func rectCenter(r image.Rectangle) (float32, float32) {
	return float32(r.Min.X+r.Max.X) / 2, float32(r.Min.Y+r.Max.Y) / 2
}

// drawPanel draws a unit's panel: fill, frame, ID at the top and, for units
// with health, HP and shields at the bottom. textInset moves the text right,
// past an enemy panel's dice strip.
func drawPanel(screen *ebiten.Image, unit entity.Unit, c color.RGBA, r image.Rectangle, textInset int) {
	x, y := float32(r.Min.X), float32(r.Min.Y)
	w, h := float32(r.Dx()), float32(r.Dy())
	vector.FillRect(screen, x, y, w, h, c, false)
	vector.StrokeRect(screen, x, y, w, h, FrameStroke, color.White, false)

	textX := r.Min.X + textInset + textPadding
	DrawText(screen, unit.ID, textX, r.Min.Y+textPadding)

	if statText := hpText(unit); statText != "" {
		DrawText(screen, statText, textX, r.Max.Y-unitStatTextYOffset)
	}
}

// hpText is the panel's bottom-row stat text ("HP:5 SH:2"), or "" for a
// unit without health.
func hpText(unit entity.Unit) string {
	if _, hasHP := unit.Attributes["health"]; !hasHP {
		return ""
	}
	statText := fmt.Sprintf("HP:%d", getAttr(unit, "health"))
	if shields := getAttr(unit, "shields"); shields > 0 {
		statText += fmt.Sprintf(" SH:%d", shields)
	}
	return statText
}

// panelTextInset is how far a panel's text moves right: past the dice strip
// on enemy panels, none on player panels (their dice are centered or out).
func panelTextInset(unit entity.Unit, player bool) int {
	if player || !unit.HasDie() {
		return 0
	}
	return DieGap + DieBoxSize
}

// RenderEbiten renders the Model to an Ebitengine screen and returns hit regions.
// centerRect is the area where game content should be rendered (between UI sidebars).
// diceOut is per-player-unit dice lock tween position from DiceTweener.Frame.
// bump is per-unit action bump magnitude from BumpOffsets. view is the
// party view's app-local state (bag scroll).
// title is the title screen's view of the save (app view state).
func RenderEbiten(screen *ebiten.Image, m tea.Model, centerRect image.Rectangle, diceOut, bump map[string]float32, view PartyView, intent IntentView, title TitleView) []HitRegion {
	// Skip rendering if center rect not yet laid out (first frame)
	if centerRect.Dx() == 0 || centerRect.Dy() == 0 {
		return nil
	}

	// Fill only the center area (not sidebars)
	vector.FillRect(screen, float32(centerRect.Min.X), float32(centerRect.Min.Y),
		float32(centerRect.Dx()), float32(centerRect.Dy()), colorBackground, false)

	regions := renderPhase(screen, m, centerRect, diceOut, bump, view, intent, title)
	if m.Menu.Open || m.Menu.Confirm != model.ConfirmNone {
		return renderMenu(screen, m)
	}
	return regions
}

// renderPhase draws the screen of m's phase and returns its regions.
func renderPhase(screen *ebiten.Image, m tea.Model, centerRect image.Rectangle, diceOut, bump map[string]float32, view PartyView, intent IntentView, title TitleView) []HitRegion {
	switch m.Phase {
	case model.PhaseMenu:
		return renderTitle(screen, centerRect, title)
	case model.PhaseCombat:
		return renderCombat(screen, centerRect, m.Combat, diceOut, bump, intent)
	case model.PhaseInterCombat, model.PhaseHub:
		return renderParty(screen, centerRect, m, view)
	case model.PhaseExpeditionEnded:
		return renderExpeditionEnded(screen, centerRect, m)
	case model.PhaseCampaignWon:
		return renderCampaignWon(screen, centerRect, m)
	default:
		DrawText(screen, "Unknown phase", 0, 0)
		return nil
	}
}

// renderCombat draws the vertical columns (spec E, E3). Dead units are not
// drawn: they leave the column at once and the survivors close up.
func renderCombat(screen *ebiten.Image, center image.Rectangle, combat model.CombatModel, diceOut, bump map[string]float32, intent IntentView) []HitRegion {
	s := VirtualScale(screen.Bounds().Dx(), screen.Bounds().Dy())
	l := CombatLayout(center, combat.PlayerUnits, combat.EnemyUnits, deathOrder(combat.Schedule)...)
	ps := placeCombat(l, combat, diceOut, bump)

	incoming := IncomingBadges(combat)
	for _, p := range ps {
		c := colorEnemy
		if p.Player {
			c = colorPlayer
		}
		inset := panelTextInset(p.Unit, p.Player)
		drawPanel(screen, p.Unit, c, p.Panel, inset)
		if marks := StatusMarks(combat.Statuses[p.Unit.ID]); len(marks) > 0 {
			drawStatusMarks(screen, statusMarkRow(p.Panel, inset, MeasureTextWidth(hpText(p.Unit))), marks)
		}
		if n := incoming[p.Unit.ID]; n > 0 {
			drawIncomingBadge(screen, p.Panel, n)
		}
		rolled := combat.RolledDice[p.Unit.ID]
		face, pips := resolve.CurrentPips(combat, p.Unit.ID)
		for _, d := range p.Dice {
			state := getDieState(p.Unit.ID, rolled, combat, p.Player)
			drawDieBox(screen, float32(d.Min.X), float32(d.Min.Y), face, pips, state)
		}
	}

	drawIntentTicks(screen, IntentTicks(combat), l, s)

	spellRegions := drawSpellBar(screen, center, combat)

	var targetRegions []HitRegion
	if intent.ButtonShown {
		live := combat.Phase == model.CombatActive && combat.DicePhase != model.DicePhaseNone
		targetRegions = []HitRegion{drawTargetButton(screen, TargetButtonLayout(center, s), live, s)}
	}

	drawIntentLines(screen, IntentLines(combat, intent.Strength), l, s, intent.Now)

	// Draw floating texts (Wave 7)
	drawFloatingTexts(screen, combat, l)

	panelRegions := drawLightPanels(screen, intent.Panels, combat, l, center, s, intent.Now)

	// Light panels first, then the target button, then everything else: the
	// first region under the pointer wins.
	regions := append(panelRegions, targetRegions...)
	regions = append(regions, combatRegions(ps)...)
	return append(regions, spellRegions...)
}

// ===== Wave 7: Floating Text Rendering =====

// drawFloatingTexts renders all active floating combat texts above units. A
// unit killed this round is found through its ghost rect, so a killing
// blow's number shows where the unit stood.
func drawFloatingTexts(screen *ebiten.Image, combat model.CombatModel, l Layout) {
	now := time.Now().UnixNano()
	durationNano := int64(model.CombatTextDuration)

	for _, ft := range FloatingTexts(combat.Schedule) {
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
		A: uint8(float32(rgba&0xFF) * alpha),
	}
	DrawTextCenteredColor(screen, s, int(x), int(y), c)
}
