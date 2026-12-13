package renderer

import (
	"image"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

// StripCards is the number of card columns in the party view: one per
// zone in the hub, else the 3 of a choice screen.
func StripCards(m tea.Model) int {
	if m.Phase == model.PhaseHub {
		return len(m.Content.Route.HubOrder())
	}
	return 3
}

// choiceCount is the number of cards on the strip: every zone in the hub,
// the one fight card once it is drawn, or the reward cards.
func choiceCount(m tea.Model) int {
	if m.Phase == model.PhaseHub {
		return len(m.Content.Route.HubOrder())
	}
	if m.ChoiceType == model.ChoiceFight {
		if m.HasNextFight {
			return 1
		}
		return 0
	}
	return len(m.RewardOptions)
}

// PartyRegions returns the party view's hit regions: cards, slots, bag
// cells (scroll-mapped, empty cells included), then unit tiles. Item
// regions come before tiles so first-match lookups find the item first.
// In the hub a locked zone's card has no region.
func PartyRegions(p Party, m tea.Model, scroll int) []HitRegion {
	var rs []HitRegion
	for i := range min(choiceCount(m), len(p.Cards)) {
		if !cardOpen(m, i) {
			continue
		}
		rs = append(rs, HitRegion{Rect: p.Cards[i], Type: "card", Index: i, DieIndex: -1})
	}
	for _, id := range p.Order {
		s, ok := p.Slots[id]
		if _, equipped := m.Equipped[id]; !ok || !equipped {
			continue // no slots to drop into: Update would refuse the drop
		}
		for k, r := range s {
			rs = append(rs, HitRegion{
				Rect: r, Type: "slot", UnitID: id, DieIndex: -1,
				Loc: model.ItemLoc{Kind: model.ItemLocSlot, UnitID: id, Slot: k},
			})
		}
	}
	first := ClampBagScroll(scroll, len(m.Bag), p.BagRows) * BagCols
	for i, r := range p.BagCells {
		// A cell past the last item drops at the end of the bag: the drop
		// the action list offers there (tea.Actions lists bag 0..len(Bag)).
		rs = append(rs, HitRegion{
			Rect: r, Type: "bag", DieIndex: -1,
			Loc: model.ItemLoc{Kind: model.ItemLocBag, BagIndex: min(first+i, len(m.Bag))},
		})
	}
	for _, id := range p.Order {
		rs = append(rs, HitRegion{Rect: p.Tiles[id], Type: "unit", UnitID: id, DieIndex: -1})
	}
	return rs
}

// DropTarget resolves a drop at pt (spec G Q12): a slot box or bag cell is
// itself; a unit's tile picks slot 0 in its upper half and slot 1 in
// its lower half; anything else (a card, empty space) is ItemLocNone, the end
// of the bag. Pure; the app sends it in ItemDropped and
// the renderer draws the same target.
func DropTarget(regions []HitRegion, pt image.Point, equipped map[string][2]string) model.ItemLoc {
	for _, kind := range []string{"slot", "bag"} {
		for _, r := range regions {
			if r.Type == kind && pt.In(r.Rect) {
				return r.Loc
			}
		}
	}
	for _, r := range regions {
		if r.Type != "unit" || !pt.In(r.Rect) {
			continue
		}
		if _, ok := equipped[r.UnitID]; !ok {
			break
		}
		slot := 1
		if pt.Y < (r.Rect.Min.Y+r.Rect.Max.Y)/2 {
			slot = 0
		}
		return model.ItemLoc{Kind: model.ItemLocSlot, UnitID: r.UnitID, Slot: slot}
	}
	return model.ItemLoc{Kind: model.ItemLocNone}
}

// cardOpen reports whether strip card i can be chosen: every card can but
// a locked zone's in the hub.
func cardOpen(m tea.Model, i int) bool {
	if m.Phase != model.PhaseHub {
		return true
	}
	zones := m.Content.Route.HubOrder()
	return i < len(zones) && m.Content.Route.Unlocked(zones[i].ID, m.Campaign.Cleared)
}
