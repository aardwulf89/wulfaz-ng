package renderer

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"

	"github.com/hajimehoshi/ebiten/v2"
)

// ExpeditionResultLines is the results screen's text (spec N): the outcome
// and zone, then each section that has anything in it: what the clear
// unlocked, what beat the party, the level-ups gained or lost, and the items
// found or lost. IDs are shown with DisplayName and item names.
func ExpeditionResultLines(m tea.Model) []string {
	r := m.Expedition
	zone, _ := m.Content.Route.Zone(r.ZoneID)
	var head, levels, items string
	switch r.Outcome {
	case model.OutcomeCleared:
		head, levels, items = "CLEARED", "Levels gained:", "Items found: "
	case model.OutcomeDefeated:
		head, levels, items = "DEFEATED", "Levels lost:", "Items lost: "
	case model.OutcomeAbandoned, model.OutcomeUnknown:
		head, levels, items = "ABANDONED", "Levels lost:", "Items lost: "
	}
	lines := []string{head + " — " + zoneName(m.Content, r.ZoneID)}
	if len(r.Unlocked) > 0 {
		names := make([]string, 0, len(r.Unlocked))
		for _, id := range r.Unlocked {
			names = append(names, zoneName(m.Content, id))
		}
		lines = append(lines, "Unlocked: "+strings.Join(names, ", "))
	}
	if r.Outcome == model.OutcomeDefeated {
		lines = append(lines, fmt.Sprintf("Fight %d/%d: lost to %s", r.Fight, zone.Fights, r.LostTo))
	}
	if len(r.LevelUps) > 0 {
		lines = append(lines, levels)
		for _, c := range r.LevelUps {
			lines = append(lines, fmt.Sprintf("%s: %s → %s", c.UnitID, DisplayName(c.From), DisplayName(c.To)))
		}
	}
	if len(r.Items) > 0 {
		names := make([]string, 0, len(r.Items))
		for _, id := range r.Items {
			names = append(names, itemName(m, id))
		}
		lines = append(lines, items+strings.Join(names, ", "))
	}
	return lines
}

// CampaignWonLines is the victory screen's text (spec N): the title, the
// number of expeditions, the final party by role and level, and the seed.
func CampaignWonLines(m tea.Model) []string {
	var party []string
	for _, u := range m.PlayerRoster {
		if l, ok := m.Content.Lines[u.TemplateID]; ok {
			party = append(party, fmt.Sprintf("%s L%d", DisplayName(l.Role), l.Level))
		} else {
			party = append(party, DisplayName(u.TemplateID))
		}
	}
	return []string{
		"CAMPAIGN WON",
		fmt.Sprintf("Expeditions: %d", m.Campaign.Expeditions),
		"Final party:",
		strings.Join(party, "  "),
		fmt.Sprintf("Seed: %d", m.Seed),
	}
}

// screenCardW and screenCardH size the title and end screens' one card.
const screenCardW, screenCardH = 240, 48

// drawScreenCard draws a centered card with label, top at y, in the party
// view's card style, and returns its hit region with index.
func drawScreenCard(screen *ebiten.Image, center image.Rectangle, y int, label string, index int) []HitRegion {
	cx := center.Min.X + center.Dx()/2
	r := image.Rect(cx-screenCardW/2, y, cx+screenCardW/2, y+screenCardH)
	fillRect(screen, r, colorCard)
	strokeRect(screen, r, FrameStroke, color.White)
	DrawTextCentered(screen, label, cx, y+(screenCardH-partyLineH)/2)
	return []HitRegion{{Rect: r, Type: "card", Index: index, DieIndex: -1}}
}

// TitleView is the title screen's view of the save (spec N, N2): whether it
// loads, whether New Campaign waits for a confirm, and why a save won't load.
type TitleView struct {
	Continue, Confirm bool
	Notice            string
}

// TitleCard is one title-screen card: Index 0 is Continue, 1 New Campaign.
type TitleCard struct {
	Index int
	Label string
}

// TitleCards lists the title's cards, top to bottom.
func TitleCards(v TitleView) []TitleCard {
	var cards []TitleCard
	if v.Continue {
		cards = append(cards, TitleCard{Index: 0, Label: "Continue"})
	}
	label := "New Campaign"
	if v.Confirm {
		label = "Replace saved campaign?"
	}
	return append(cards, TitleCard{Index: 1, Label: label})
}

// titleCardGap is the space between the title's cards.
const titleCardGap = 16

// renderTitle draws the title screen: the name, its cards, and the notice of
// a save that won't load.
func renderTitle(screen *ebiten.Image, center image.Rectangle, v TitleView) []HitRegion {
	cx := center.Min.X + center.Dx()/2
	cy := center.Min.Y + center.Dy()/2
	DrawTextCentered(screen, "WULFAZ", cx, cy-60)
	var regions []HitRegion
	y := cy - 10
	for _, c := range TitleCards(v) {
		regions = append(regions, drawScreenCard(screen, center, y, c.Label, c.Index)...)
		y += screenCardH + titleCardGap
	}
	if v.Notice != "" {
		DrawTextCentered(screen, v.Notice, cx, y)
	}
	return regions
}

// renderExpeditionEnded draws the results screen: ExpeditionResultLines,
// then a Back to hub card.
func renderExpeditionEnded(screen *ebiten.Image, center image.Rectangle, m tea.Model) []HitRegion {
	return renderLinesScreen(screen, center, ExpeditionResultLines(m), "Back to hub")
}

// renderCampaignWon draws the victory screen: CampaignWonLines, then a Back
// to title card.
func renderCampaignWon(screen *ebiten.Image, center image.Rectangle, m tea.Model) []HitRegion {
	return renderLinesScreen(screen, center, CampaignWonLines(m), "Back to title")
}

// renderLinesScreen draws lines centered in center, then a card with the label
// card below them.
func renderLinesScreen(screen *ebiten.Image, center image.Rectangle, lines []string, card string) []HitRegion {
	cx := center.Min.X + center.Dx()/2
	y := center.Min.Y + center.Dy()/2 - (len(lines)*partyLineH+screenCardH)/2 - partyLineH
	for _, l := range lines {
		DrawTextCentered(screen, l, cx, y)
		y += partyLineH
	}
	return drawScreenCard(screen, center, y+partyLineH, card, 0)
}
