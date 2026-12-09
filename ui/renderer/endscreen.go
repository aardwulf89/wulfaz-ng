package renderer

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"wulfaz/internal/tea"

	"github.com/hajimehoshi/ebiten/v2"
)

// EndScreenLines is the end screen's text (spec H): the outcome, where the
// run ended, what beat it, the final party by role and level, and the seed.
func EndScreenLines(m tea.Model) []string {
	r := m.Result
	title := "DEFEAT"
	if r.Victory {
		title = "VICTORY"
	}
	lines := []string{title, tea.FightLabel(m.Content, r.Fight)}
	if !r.Victory {
		lines = append(lines, "Lost to: "+r.LostTo)
	}
	var party []string
	for _, u := range m.PlayerRoster {
		if u.IsCommand() {
			continue
		}
		if l, ok := m.Content.Lines[u.TemplateID]; ok {
			party = append(party, fmt.Sprintf("%s L%d", DisplayName(l.Role), l.Level))
		} else {
			party = append(party, DisplayName(u.TemplateID))
		}
	}
	return append(lines, "Final party:", strings.Join(party, "  "), fmt.Sprintf("Seed: %d", m.Seed))
}

// screenCardW and screenCardH size the title and end screens' one card.
const screenCardW, screenCardH = 240, 48

// drawScreenCard draws a centered card with label, top at y, in the party
// view's card style, and returns its hit region.
func drawScreenCard(screen *ebiten.Image, center image.Rectangle, y int, label string) []HitRegion {
	cx := center.Min.X + center.Dx()/2
	r := image.Rect(cx-screenCardW/2, y, cx+screenCardW/2, y+screenCardH)
	fillRect(screen, r, colorCard)
	strokeRect(screen, r, FrameStroke, color.White)
	DrawTextCentered(screen, label, cx, y+(screenCardH-partyLineH)/2)
	return []HitRegion{{Rect: r, Type: "card", Index: 0, DieIndex: -1}}
}

// renderTitle draws the title screen: the name and a Start card.
func renderTitle(screen *ebiten.Image, center image.Rectangle) []HitRegion {
	cx := center.Min.X + center.Dx()/2
	cy := center.Min.Y + center.Dy()/2
	DrawTextCentered(screen, "WULFAZ", cx, cy-60)
	return drawScreenCard(screen, center, cy-10, "Start")
}

// renderRunEnded draws the end screen: EndScreenLines, then a Back to
// title card.
func renderRunEnded(screen *ebiten.Image, center image.Rectangle, m tea.Model) []HitRegion {
	cx := center.Min.X + center.Dx()/2
	lines := EndScreenLines(m)
	y := center.Min.Y + center.Dy()/2 - (len(lines)*partyLineH+screenCardH)/2 - partyLineH
	for _, l := range lines {
		DrawTextCentered(screen, l, cx, y)
		y += partyLineH
	}
	return drawScreenCard(screen, center, y+partyLineH, "Back to title")
}
