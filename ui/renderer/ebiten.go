package renderer

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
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

	switch m.Phase {
	case model.PhaseMenu:
		return renderTitle(screen, centerRect, title)
	case model.PhaseCombat:
		return renderCombat(screen, centerRect, m.Combat, m.Settings, diceOut, bump, intent)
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
func renderCombat(screen *ebiten.Image, center image.Rectangle, combat model.CombatModel, settings model.Settings, diceOut, bump map[string]float32, intent IntentView) []HitRegion {
	s := VirtualScale(screen.Bounds().Dx(), screen.Bounds().Dy())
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

	// Paused overlay (covers entire screen including sidebars)
	if combat.Phase == model.CombatPaused {
		renderPausedOverlay(screen, settings, combat.PauseMenuCursor)
	}

	// Light panels first, then the target button, then everything else: the
	// first region under the pointer wins.
	regions := append(panelRegions, targetRegions...)
	regions = append(regions, combatRegions(ps)...)
	return append(regions, spellRegions...)
}

func renderPausedOverlay(screen *ebiten.Image, settings model.Settings, cursor int) {
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()

	// Semi-transparent overlay
	vector.FillRect(screen, 0, 0, float32(w), float32(h),
		color.RGBA{0, 0, 0, pausedOverlayAlpha}, false)

	startY := h/2 - 80
	for _, line := range pauseMenuLines(settings, cursor) {
		DrawTextCentered(screen, line.Text, w/2, startY+line.Y)
	}
}

// overlayLine is one centered line of text, Y pixels below the overlay's title.
type overlayLine struct {
	Text string
	Y    int
}

// pauseMenuLines lays out the pause overlay's text: the title, one row per
// model.PauseRow* with the cursor's marked, the resume key, and the target
// button's description while its row is under the cursor (spec M D9).
func pauseMenuLines(settings model.Settings, cursor int) []overlayLine {
	labels := [model.PauseMenuItemCount]string{"Resolution", "Fullscreen", "VSync", "Target button", "Abandon expedition"}
	idx := settings.ResolutionIndex
	if idx < 0 || idx >= len(model.ResolutionPresets) {
		idx = 0
	}
	values := [model.PauseMenuItemCount]string{
		model.PauseRowResolution: fmt.Sprintf("%d x %d",
			model.ResolutionPresets[idx][0],
			model.ResolutionPresets[idx][1]),
		model.PauseRowFullscreen:   boolLabel(settings.Fullscreen),
		model.PauseRowVSync:        boolLabel(settings.VSync),
		model.PauseRowTargetButton: boolLabel(settings.TargetButton),
	}

	lines := []overlayLine{{Text: "=== PAUSED ===", Y: 0}}
	rowY := 30
	for i := range model.PauseMenuItemCount {
		prefix := "  "
		if i == cursor {
			prefix = "> "
		}
		text := prefix + labels[i]
		if values[i] != "" {
			text = fmt.Sprintf("%s%-14s< %s >", prefix, labels[i], values[i])
		}
		lines = append(lines, overlayLine{Text: text, Y: rowY})
		rowY += 20
	}

	lines = append(lines, overlayLine{Text: "ESC to resume", Y: rowY + 20})
	if cursor == model.PauseRowTargetButton {
		lines = append(lines, overlayLine{Text: targetButtonHelp, Y: rowY + 40})
	}
	return lines
}

func boolLabel(b bool) string {
	if b {
		return "On "
	}
	return "Off"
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
