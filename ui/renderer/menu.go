package renderer

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

// menuHitW is the width of a menu row's or a confirm answer's click region,
// centered on the screen (P3b).
const menuHitW = 360

// menuRowH is the height of one overlay line's click region: the line's
// text, drawn top-left at its y (font.go).
const menuRowH = 20

// overlayLine is one centered line of text, Y pixels below the overlay's
// top. A line with a Type takes clicks: a HitRegion of that Type and Index.
type overlayLine struct {
	Text  string
	Y     int
	Type  string // "menurow" or "confirm"; "" for text only
	Index int    // the menu row's index, or 0 = Yes, 1 = No
}

// renderMenu draws the pause menu, or its confirm, over the whole screen
// and returns its regions: the only ones that take clicks while it is up.
func renderMenu(screen *ebiten.Image, m tea.Model) []HitRegion {
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
	vector.FillRect(screen, 0, 0, float32(w), float32(h), color.RGBA{0, 0, 0, pausedOverlayAlpha}, false)

	top := h/2 - 80
	var regions []HitRegion
	for _, line := range menuLines(m) {
		y := top + line.Y
		DrawTextCentered(screen, line.Text, w/2, y)
		if line.Type != "" {
			regions = append(regions, HitRegion{
				Rect:  image.Rect(w/2-menuHitW/2, y, w/2+menuHitW/2, y+menuRowH),
				Type:  line.Type,
				Index: line.Index,
			})
		}
	}
	return regions
}

// menuLines lays out the overlay (P3b): a confirm's question, its loss line,
// its keys and the Yes and No answers; else the menu's title, one row per
// tea.MenuRows with the cursor's marked, the close key, and the target
// button's description while its row is under the cursor (spec M D9).
func menuLines(m tea.Model) []overlayLine {
	switch m.Menu.Confirm {
	case model.ConfirmAbandon:
		return confirmLines("Abandon the expedition?", "Its items, level-ups and progress are lost.")
	case model.ConfirmNewCampaign:
		return confirmLines("Start a new campaign?", "Your saved campaign is lost.")
	case model.ConfirmQuitUnsaved:
		return confirmLines("Quit to title without saving?", unsavedLoss)
	case model.ConfirmExitUnsaved:
		return confirmLines("Exit without saving?", unsavedLoss)
	case model.ConfirmNone:
	}

	rows := tea.MenuRows(m)
	cursor := tea.MenuCursor(m)
	lines := []overlayLine{{Text: "=== MENU ===", Y: 0}}
	rowY := 30
	for i, row := range rows {
		prefix := "  "
		if i == cursor {
			prefix = "> "
		}
		text := prefix + menuRowLabel(m, row)
		if v, ok := settingValue(m.Settings, row); ok {
			text = fmt.Sprintf("%s%-14s< %s >", prefix, menuRowLabel(m, row), v)
		}
		lines = append(lines, overlayLine{Text: text, Y: rowY, Type: "menurow", Index: i})
		rowY += menuRowH
	}

	lines = append(lines, overlayLine{Text: "ESC to close", Y: rowY + 20})
	if m.Menu.Cursor >= 0 && m.Menu.Cursor < len(rows) && rows[m.Menu.Cursor] == model.MenuRowTargetButton {
		lines = append(lines, overlayLine{Text: targetButtonHelp, Y: rowY + 40})
	}
	return lines
}

// confirmLines lays out a confirm: its question and what is lost, the keys,
// then the Yes and No answers.
func confirmLines(question, loss string) []overlayLine {
	return []overlayLine{
		{Text: question, Y: 0},
		{Text: loss, Y: 20},
		{Text: "ENTER = Yes    BKSP / ESC = No", Y: 50},
		{Text: "Yes", Y: 80, Type: "confirm", Index: 0},
		{Text: "No", Y: 100, Type: "confirm", Index: 1},
	}
}

// menuRowLabel names row. The exit saves only while a campaign is in
// progress: not on the title or the victory screen.
func menuRowLabel(m tea.Model, row model.MenuRow) string {
	switch row {
	case model.MenuRowResolution:
		return "Resolution"
	case model.MenuRowFullscreen:
		return "Fullscreen"
	case model.MenuRowVSync:
		return "VSync"
	case model.MenuRowTargetButton:
		return "Target button"
	case model.MenuRowQuitToTitle:
		return "Save and quit to title"
	case model.MenuRowAbandon:
		return "Abandon expedition"
	case model.MenuRowExit:
		if m.Phase == model.PhaseMenu || m.Phase == model.PhaseCampaignWon {
			return "Exit game"
		}
		return "Save and exit game"
	case model.MenuRowUnknown:
	}
	return "?"
}

// settingValue is a settings row's shown value; ok is false for other rows.
func settingValue(s model.Settings, row model.MenuRow) (string, bool) {
	switch row {
	case model.MenuRowResolution:
		idx := s.ResolutionIndex
		if idx < 0 || idx >= len(model.ResolutionPresets) {
			idx = 0
		}
		return fmt.Sprintf("%d x %d", model.ResolutionPresets[idx][0], model.ResolutionPresets[idx][1]), true
	case model.MenuRowFullscreen:
		return boolLabel(s.Fullscreen), true
	case model.MenuRowVSync:
		return boolLabel(s.VSync), true
	case model.MenuRowTargetButton:
		return boolLabel(s.TargetButton), true
	case model.MenuRowUnknown, model.MenuRowQuitToTitle, model.MenuRowAbandon, model.MenuRowExit:
	}
	return "", false
}

func boolLabel(b bool) string {
	if b {
		return "On "
	}
	return "Off"
}

// unsavedLoss is the loss line of a quit or exit while the last save failed
// (tea.Model.Unsaved).
const unsavedLoss = "The last save failed: progress since the last good save is lost."
