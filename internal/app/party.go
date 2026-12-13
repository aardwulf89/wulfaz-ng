package app

import (
	"image"
	"math"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"
)

// Party view input (spec G Q9, Q12-Q14): pure functions from pointer state
// and hit regions to Msgs. The App only polls Ebitengine and dispatches.

// pickupAction returns the action a left press at pt takes between fights:
// an item under the pointer is picked up (the caller then moves the ghost
// to pt). The drag stays on the press (spec P). Nothing during a drag.
func pickupAction(regions []renderer.HitRegion, pt image.Point, m tea.Model) (tea.ActionKey, bool) {
	if m.ItemDrag.Active {
		return tea.ActionKey{}, false
	}
	for _, r := range regions {
		if (r.Type != "slot" && r.Type != "bag") || !pt.In(r.Rect) {
			continue
		}
		if !holdsItem(m, r.Loc) {
			return tea.ActionKey{}, false
		}
		return tea.KeyFor[model.ItemDragStarted](tea.ActionKey{Loc: r.Loc}), true
	}
	return tea.ActionKey{}, false
}

// cardAction returns the action a left click at pt takes between fights: the
// card under the pointer is chosen. Cards choose on the click, which acts on
// release (spec P). Nothing during a drag.
func cardAction(regions []renderer.HitRegion, pt image.Point, m tea.Model) (tea.ActionKey, bool) {
	if m.ItemDrag.Active {
		return tea.ActionKey{}, false
	}
	for _, r := range regions {
		if r.Type == "card" && pt.In(r.Rect) {
			return choiceKey(m, r.Index)
		}
	}
	return tea.ActionKey{}, false
}

// choiceKey is the action of strip card i (key i+1): in the hub, the zone
// HubOrder()[i], else option i of the choice screen. Update refuses a locked
// zone or a missing option; ok is false only past the hub's zones.
func choiceKey(m tea.Model, i int) (tea.ActionKey, bool) {
	if m.Phase != model.PhaseHub {
		return tea.KeyFor[model.ChoiceSelected](tea.ActionKey{Index: i}), true
	}
	zones := m.Content.Route.HubOrder()
	if i < 0 || i >= len(zones) {
		return tea.ActionKey{}, false
	}
	return tea.KeyFor[model.ZoneSelected](tea.ActionKey{Zone: zones[i].ID}), true
}

// holdsItem reports whether loc holds an item in m.
func holdsItem(m tea.Model, loc model.ItemLoc) bool {
	switch loc.Kind {
	case model.ItemLocSlot:
		return m.Equipped[loc.UnitID][loc.Slot] != ""
	case model.ItemLocBag:
		return loc.BagIndex >= 0 && loc.BagIndex < len(m.Bag)
	}
	return false
}

// releaseAction drops the dragged item at pt once the button is up. It keys
// on the button state, not on a just-released edge, so a release the app
// never saw (outside the window) still ends the drag.
func releaseAction(regions []renderer.HitRegion, pt image.Point, m tea.Model, pressed bool) (tea.ActionKey, bool) {
	if !m.ItemDrag.Active || pressed {
		return tea.ActionKey{}, false
	}
	return tea.KeyFor[model.ItemDropped](tea.ActionKey{Loc: renderer.DropTarget(regions, pt, m.Equipped)}), true
}

// escapeAction is ESC in the party view: cancel a drag, else leave the
// campaign from the hub or abandon the expedition between fights.
func escapeAction(m tea.Model) tea.ActionKey {
	if m.ItemDrag.Active && (m.Phase == model.PhaseInterCombat || m.Phase == model.PhaseHub) {
		return tea.KeyFor[model.ItemDragCancelled](tea.ActionKey{})
	}
	if m.Phase == model.PhaseHub {
		return tea.KeyFor[model.CampaignLeft](tea.ActionKey{})
	}
	return tea.KeyFor[model.ExpeditionAbandoned](tea.ActionKey{})
}

// wheelRows adds a wheel offset to the accumulator and returns the whole
// notches to scroll (truncated toward 0) and the remainder.
func wheelRows(acc, yoff float64) (int, float64) {
	acc += yoff
	n := math.Trunc(acc)
	return int(n), acc - n
}
