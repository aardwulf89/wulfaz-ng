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

// pressAction returns the Msgs a left press at pt sends between fights: an
// item under the pointer is picked up (started, then moved to pt so the
// ghost starts at the pointer); else a card is chosen. Nothing during a drag.
func pressAction(regions []renderer.HitRegion, pt image.Point, m tea.Model) []model.Msg {
	if m.ItemDrag.Active {
		return nil
	}
	for _, r := range regions {
		if (r.Type != "slot" && r.Type != "bag") || !pt.In(r.Rect) {
			continue
		}
		if !holdsItem(m, r.Loc) {
			return nil
		}
		return []model.Msg{model.ItemDragStarted{From: r.Loc}, model.ItemDragMoved{X: pt.X, Y: pt.Y}}
	}
	for _, r := range regions {
		if r.Type == "card" && pt.In(r.Rect) {
			return []model.Msg{model.ChoiceSelected{Index: r.Index}}
		}
	}
	return nil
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
func releaseAction(regions []renderer.HitRegion, pt image.Point, m tea.Model, pressed bool) (model.Msg, bool) {
	if !m.ItemDrag.Active || pressed {
		return nil, false
	}
	return model.ItemDropped{To: renderer.DropTarget(regions, pt, m.Equipped)}, true
}

// moveAction reports the pointer mid-drag when it has moved.
func moveAction(pt image.Point, m tea.Model) (model.Msg, bool) {
	if !m.ItemDrag.Active || (pt.X == m.ItemDrag.X && pt.Y == m.ItemDrag.Y) {
		return nil, false
	}
	return model.ItemDragMoved{X: pt.X, Y: pt.Y}, true
}

// escapeAction is ESC between fights: cancel a drag, else abandon the run.
func escapeAction(m tea.Model) model.Msg {
	if m.Phase == model.PhaseInterCombat && m.ItemDrag.Active {
		return model.ItemDragCancelled{}
	}
	return model.RunAbandoned{}
}

// wheelRows adds a wheel offset to the accumulator and returns the whole
// notches to scroll (truncated toward 0) and the remainder.
func wheelRows(acc, yoff float64) (int, float64) {
	acc += yoff
	n := math.Trunc(acc)
	return int(n), acc - n
}
