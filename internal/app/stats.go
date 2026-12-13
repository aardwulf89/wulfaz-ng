package app

import (
	"fmt"
	"image"
	"strings"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
)

// updateHoveredUnit polls the mouse and updates the hovered unit and item.
// Between fights an item (slot, bag, card, or the one being dragged) wins
// over its tile (spec G3).
func (a *App) updateHoveredUnit() {
	if menuUp(a.shown()) { // nothing under the overlay is hovered (final review minor 6)
		a.hoveredUnitID, a.hoveredItemID = "", ""
		return
	}
	mx, my := ebiten.CursorPosition()
	pt := image.Point{mx, my}
	if a.shown().Phase == model.PhaseInterCombat || a.shown().Phase == model.PhaseHub {
		a.hoveredUnitID, a.hoveredItemID = hoverInfo(a.hitRegions, pt, a.shown())
		if !a.gameUI.IsMouseInGameArea(mx, my) && !a.shown().ItemDrag.Active {
			a.hoveredUnitID, a.hoveredItemID = "", ""
		}
		return
	}
	a.hoveredItemID = ""
	if !a.gameUI.IsMouseInGameArea(mx, my) {
		a.hoveredUnitID = ""
		return
	}
	a.hoveredUnitID = hoverTarget(a.hitRegions, pt)
}

// hoverTarget returns the unit whose panel or die contains pt, or "". Dice
// count because an unlocked die sits outside its panel (spec E, E3).
func hoverTarget(regions []renderer.HitRegion, pt image.Point) string {
	for _, region := range regions {
		if (region.Type == "unit" || region.Type == "die") && pt.In(region.Rect) {
			return region.UnitID
		}
	}
	return ""
}

// hoverInfo returns what the party view shows details for at pt: the
// dragged item during a drag; else the item in a slot, bag cell or item card
// under pt; else the unit whose tile is under pt. At most one is set.
func hoverInfo(regions []renderer.HitRegion, pt image.Point, m tea.Model) (unitID, itemID string) {
	if m.ItemDrag.Active {
		return "", itemAtLoc(m, m.ItemDrag.From)
	}
	for _, r := range regions {
		if !pt.In(r.Rect) {
			continue
		}
		switch r.Type {
		case "slot":
			if id := itemAtLoc(m, r.Loc); id != "" {
				return "", id
			}
		case "bag":
			return "", itemAtLoc(m, r.Loc)
		case "card":
			if m.Phase == model.PhaseInterCombat && m.ChoiceType == model.ChoiceReward && r.Index < len(m.RewardOptions) &&
				m.RewardOptions[r.Index].Kind == model.KindItem {
				return "", m.RewardOptions[r.Index].ItemID
			}
			return "", ""
		}
	}
	return hoverTarget(regions, pt), ""
}

// itemAtLoc returns the item at loc, or "".
func itemAtLoc(m tea.Model, loc model.ItemLoc) string {
	if !holdsItem(m, loc) {
		return ""
	}
	if loc.Kind == model.ItemLocSlot {
		return m.Equipped[loc.UnitID][loc.Slot]
	}
	return m.Bag[loc.BagIndex]
}

// clearStats empties the right sidebar's stats widgets.
func (a *App) clearStats() {
	a.gameUI.SetNameText("")
	a.gameUI.SetHPText("")
	a.gameUI.SetShieldText("")
	a.gameUI.SetDescText("")
	a.gameUI.SetDiceFaces(nil)
}

// syncStatsDisplay updates all stats text widgets based on the hovered item
// or unit, as presented at now.
func (a *App) syncStatsDisplay(now int64) {
	if a.hoveredItemID != "" {
		a.clearStats()
		if it, ok := a.shown().Content.Items[a.hoveredItemID]; ok {
			a.gameUI.SetNameText(it.Name)
			a.gameUI.SetDescText(it.Description)
		}
		return
	}
	var unit *entity.Unit
	if a.hoveredUnitID != "" {
		unit = a.findUnit(a.hoveredUnitID, now)
	}
	if unit == nil {
		a.clearStats()
		return
	}
	a.gameUI.SetNameText(renderer.DisplayName(unit.TemplateID))
	a.gameUI.SetHPText(formatHPBar(*unit))
	a.gameUI.SetShieldText(formatShields(*unit))
	a.gameUI.SetDescText("")
	a.gameUI.SetDiceFaces(getDiceFaces(*unit))
}

// findUnit locates a unit by ID in the current phase's data. In combat it
// returns a copy of the unit as presented at now.
func (a *App) findUnit(unitID string, now int64) *entity.Unit {
	switch a.shown().Phase {
	case model.PhaseCombat:
		combat := a.shown().Combat
		for _, units := range [][]entity.Unit{combat.PlayerUnits, combat.EnemyUnits} {
			for i := range units {
				if units[i].ID == unitID {
					u := renderer.PresentedUnit(units[i], combat.Schedule, now)
					return &u
				}
			}
		}
	case model.PhaseInterCombat, model.PhaseHub:
		// The unit as it starts the next fight (spec G Q1): items folded in,
		// next-fight HP.
		m := a.shown()
		for _, u := range m.PlayerRoster {
			if u.ID == unitID {
				eff := tea.NextFightUnit(u, m.Equipped[u.ID], m.Content.Items, m.DiedLastFight[u.ID])
				return &eff
			}
		}
	case model.PhaseMenu, model.PhaseExpeditionEnded, model.PhaseCampaignWon:
		// No units to look up in these phases
	}
	return nil
}

// formatHPBar creates "■■■□□ 3/5" style HP display.
func formatHPBar(unit entity.Unit) string {
	hp := 0
	maxHP := 0
	if h, ok := unit.Attributes["health"]; ok {
		hp = h.Base
	}
	if m, ok := unit.Attributes["max_health"]; ok {
		maxHP = m.Base
	}
	if maxHP <= 0 {
		return ""
	}
	filled := min(max(hp, 0), maxHP)
	empty := maxHP - filled
	return fmt.Sprintf("%s%s %d/%d",
		strings.Repeat("■", filled),
		strings.Repeat("□", empty),
		hp, maxHP)
}

// formatShields returns shield display string.
// Returns empty string if shields <= 0.
func formatShields(unit entity.Unit) string {
	shields := 0
	if s, ok := unit.Attributes["shields"]; ok {
		shields = s.Base
	}
	if shields <= 0 {
		return ""
	}
	return fmt.Sprintf("⛨ %d", shields)
}

// getDiceFaces returns the die faces for display (first die only).
// Returns nil if unit has no dice or first die has < 6 faces.
func getDiceFaces(unit entity.Unit) []entity.DieFace {
	if len(unit.Dice) == 0 || len(unit.Dice[0].Faces) < 6 {
		return nil
	}
	return unit.Dice[0].Faces
}
