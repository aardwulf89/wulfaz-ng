package tea

import (
	"maps"
	"slices"

	"wulfaz/internal/model"
)

// MoveItem applies a drop (spec G Q12) and returns the new bag and slots;
// neither input is modified. Precondition (the Update guards ensure it):
// from holds an item and to is valid.
//
// A drop on a filled slot swaps: the slot's item goes to from. Any other drop
// removes the item from from and puts it at to: an empty slot, a bag cell
// (inserted at the index clamped to the bag after removal), or the end of the
// bag for empty space.
func MoveItem(bag []string, equipped map[string][2]string, from, to model.ItemLoc) ([]string, map[string][2]string) {
	bag = slices.Clone(bag)
	equipped = maps.Clone(equipped)
	x := itemAt(bag, equipped, from)
	if to == from {
		return bag, equipped
	}
	if to.Kind == model.ItemLocSlot {
		if y := equipped[to.UnitID][to.Slot]; y != "" {
			setSlot(equipped, to, x)
			if from.Kind == model.ItemLocSlot {
				setSlot(equipped, from, y)
			} else {
				bag[from.BagIndex] = y
			}
			return bag, equipped
		}
	}
	if from.Kind == model.ItemLocSlot {
		setSlot(equipped, from, "")
	} else {
		bag = slices.Delete(bag, from.BagIndex, from.BagIndex+1)
	}
	switch to.Kind {
	case model.ItemLocSlot:
		setSlot(equipped, to, x)
	case model.ItemLocBag:
		bag = slices.Insert(bag, min(max(to.BagIndex, 0), len(bag)), x)
	default:
		bag = append(bag, x)
	}
	return bag, equipped
}

// itemAt returns the item at loc, "" for none or an empty slot.
func itemAt(bag []string, equipped map[string][2]string, loc model.ItemLoc) string {
	switch loc.Kind {
	case model.ItemLocSlot:
		return equipped[loc.UnitID][loc.Slot]
	case model.ItemLocBag:
		return bag[loc.BagIndex]
	}
	return ""
}

// setSlot writes id into loc's slot of equipped, which the caller owns.
func setSlot(equipped map[string][2]string, loc model.ItemLoc, id string) {
	s := equipped[loc.UnitID]
	s[loc.Slot] = id
	equipped[loc.UnitID] = s
}

// validSlot reports whether loc is a slot of a unit that has slots.
func validSlot(m Model, loc model.ItemLoc) bool {
	_, ok := m.Equipped[loc.UnitID]
	return ok && loc.Slot >= 0 && loc.Slot < 2
}

// validDragOrigin reports whether loc holds an item that can be picked up.
func validDragOrigin(m Model, loc model.ItemLoc) bool {
	switch loc.Kind {
	case model.ItemLocBag:
		return loc.BagIndex >= 0 && loc.BagIndex < len(m.Bag)
	case model.ItemLocSlot:
		return validSlot(m, loc) && m.Equipped[loc.UnitID][loc.Slot] != ""
	}
	return false
}

// validDropTarget reports whether an item can land at loc. A bag index out
// of range is valid: MoveItem clamps it.
func validDropTarget(m Model, loc model.ItemLoc) bool {
	switch loc.Kind {
	case model.ItemLocSlot:
		return validSlot(m, loc)
	case model.ItemLocBag, model.ItemLocNone:
		return true
	}
	return false
}

func (m Model) handleItemDragStarted(msg model.ItemDragStarted) (Model, model.Cmd) {
	if !m.itemsEditable() {
		return m, nil
	}
	if m.ItemDrag.Active {
		return m, nil
	}
	if !validDragOrigin(m, msg.From) {
		return m, nil
	}
	m.ItemDrag = model.ItemDragState{Active: true, From: msg.From}
	return m, nil
}

func (m Model) handleItemDropped(msg model.ItemDropped) (Model, model.Cmd) {
	if !m.itemsEditable() {
		return m, nil
	}
	if !m.ItemDrag.Active {
		return m, nil
	}
	if !validDropTarget(m, msg.To) {
		return m, nil
	}
	m.Bag, m.Equipped = MoveItem(m.Bag, m.Equipped, m.ItemDrag.From, msg.To)
	m.ItemDrag = model.ItemDragState{}
	if m.Phase == model.PhaseHub {
		return m, m.autosave() // the hub party is the campaign's
	}
	return m, nil
}

func (m Model) handleItemDragCancelled(model.ItemDragCancelled) (Model, model.Cmd) {
	if !m.itemsEditable() {
		return m, nil
	}
	if !m.ItemDrag.Active {
		return m, nil
	}
	m.ItemDrag = model.ItemDragState{}
	return m, nil
}

// itemsEditable reports whether the party's items can be moved: between
// fights and in the hub (specs G, N).
func (m Model) itemsEditable() bool {
	return m.Phase == model.PhaseInterCombat || m.Phase == model.PhaseHub
}
