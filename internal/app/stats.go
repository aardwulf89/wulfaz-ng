package app

import (
	"fmt"
	"image"
	"strings"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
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
	m := a.shown()
	inFight := m.Phase == model.PhaseCombat
	faces := shownDiceFaces(m.Combat, inFight, *unit)
	a.gameUI.SetNameText(renderer.DisplayName(unit.TemplateID))
	a.gameUI.SetHPText(formatHPBar(*unit))
	a.gameUI.SetShieldText(formatShields(*unit))
	desc := keywordLines(faces, m.Content.Keywords)
	if line := statusLine(m.Combat.Statuses[unit.ID]); inFight && line != "" {
		desc = strings.TrimSuffix(line+"\n"+desc, "\n")
	}
	a.gameUI.SetDescText(desc)
	a.gameUI.SetDiceFaces(getDiceFaces(faces))
}

// shownDiceFaces is unit's faces as the sidebar shows them: in a fight with
// a rolled die, the effective faces at their computed pips
// (resolve.FacePips); otherwise the die's own faces at base values.
func shownDiceFaces(combat model.CombatModel, inFight bool, unit entity.Unit) []entity.DieFace {
	if _, rolled := combat.RolledDice[unit.ID]; !inFight || !rolled {
		return unit.Die.Faces
	}
	faces := resolve.EffectiveFaces(combat, unit.ID)
	for i := range faces {
		faces[i].Value = resolve.FacePips(combat, unit.ID, i)
	}
	return faces
}

// statusLine lists a unit's statuses for the sidebar (phase Q4, ruling 7):
// "Statuses: poison 2, regen 1, weaken 3 (next turn), …". Poison and regen
// come first, then the timed statuses with a value (oldest first), perma
// boost, the petrified count, then the timed statuses without one. "(next
// turn)" marks a status whose next upkeep tick passes it by. It is empty
// for a unit with no status.
func statusLine(st model.UnitStatus) string {
	var parts []string
	add := func(cond bool, s string) {
		if cond {
			parts = append(parts, s)
		}
	}
	timed := func(valued bool) {
		for _, t := range st.Timed {
			if t.Kind.HasValue() != valued {
				continue
			}
			s := t.Kind.Label(t.Value)
			if t.Kind == model.StatusExert {
				s = "exerted"
			}
			if t.SkipTick {
				s += " (next turn)"
			}
			parts = append(parts, s)
		}
	}
	add(st.Poison > 0, fmt.Sprintf("poison %d", st.Poison))
	add(st.Regen > 0, fmt.Sprintf("regen %d", st.Regen))
	timed(true)
	add(st.PermaBoost > 0, fmt.Sprintf("perma boost %d", st.PermaBoost))
	stones := 0
	for _, f := range st.Petrified {
		if f >= 0 {
			stones++
		}
	}
	add(stones > 0, fmt.Sprintf("petrified %d", stones))
	timed(false)
	if len(parts) == 0 {
		return ""
	}
	return "Statuses: " + strings.Join(parts, ", ")
}

// keywordLines describes faces' keywords, one line per face that has any:
// "Face 2: Cleave — <text>; Engage — <text>". Faces count from 1. It is
// empty when no face has a keyword.
func keywordLines(faces []entity.DieFace, texts map[entity.Keyword]template.KeywordText) string {
	var lines []string
	for i, f := range faces {
		if len(f.Keywords) == 0 {
			continue
		}
		parts := make([]string, 0, len(f.Keywords))
		for _, k := range f.Keywords {
			kt := texts[k]
			parts = append(parts, kt.Name+" — "+kt.Text)
		}
		lines = append(lines, fmt.Sprintf("Face %d: %s", i+1, strings.Join(parts, "; ")))
	}
	return strings.Join(lines, "\n")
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
		max(hp, 0), maxHP) // hp can go below 0 on death; it shows as 0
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

// getDiceFaces returns faces for the dice net, or nil when there are fewer
// than 6.
func getDiceFaces(faces []entity.DieFace) []entity.DieFace {
	if len(faces) < 6 {
		return nil
	}
	return faces
}
