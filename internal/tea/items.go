package tea

import (
	"maps"
	"slices"

	"wulfaz/internal/model"
)

// moveItem applies a drop (spec G Q12) and returns the new bag and slots;
// neither input is modified. Precondition (the Update guards ensure it):
// from holds an item and to is valid.
//
// A drop on a filled slot swaps: the slot's item goes to from. Any other drop
// removes the item from from and puts it at to: an empty slot, a bag cell
// (inserted at the index clamped to the bag after removal), or the end of the
// bag for empty space.
func moveItem(bag []string, equipped map[string][2]string, from, to model.ItemLoc) ([]string, map[string][2]string) {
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
