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

// pressAction returns the action a left press at pt takes between fights:
// an item under the pointer is picked up (the caller then moves the ghost
// to pt); else a card is chosen. Nothing during a drag.
func pressAction(regions []renderer.HitRegion, pt image.Point, m tea.Model) (tea.ActionKey, bool) {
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
	for _, r := range regions {
		if r.Type == "card" && pt.In(r.Rect) {
			return tea.KeyFor[model.ChoiceSelected](tea.ActionKey{Index: r.Index}), true
		}
	}
	return tea.ActionKey{}, false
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

// moveAction reports the pointer mid-drag when it has moved.
func moveAction(pt image.Point, m tea.Model) (model.Msg, bool) {
	if !m.ItemDrag.Active || (pt.X == m.ItemDrag.X && pt.Y == m.ItemDrag.Y) {
		return nil, false
	}
	return model.ItemDragMoved{X: pt.X, Y: pt.Y}, true
}

// escapeAction is ESC between fights: cancel a drag, else abandon the run.
func escapeAction(m tea.Model) tea.ActionKey {
	if m.Phase == model.PhaseInterCombat && m.ItemDrag.Active {
		return tea.KeyFor[model.ItemDragCancelled](tea.ActionKey{})
	}
	return tea.KeyFor[model.RunAbandoned](tea.ActionKey{})
}

// wheelRows adds a wheel offset to the accumulator and returns the whole
// notches to scroll (truncated toward 0) and the remainder.
func wheelRows(acc, yoff float64) (int, float64) {
	acc += yoff
	n := math.Trunc(acc)
	return int(n), acc - n
}
