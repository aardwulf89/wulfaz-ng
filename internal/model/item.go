package model

// ItemLoc names where an item sits or lands in a drag (spec G Q12): one of a
// unit's 2 slots, a bag cell, or nowhere (empty space).
type ItemLoc struct {
	Kind     string // ItemLocSlot, ItemLocBag or ItemLocNone
	UnitID   string // slot: the unit
	Slot     int    // slot: 0 or 1
	BagIndex int    // bag: the cell index
}

// Item location kinds.
const (
	ItemLocSlot = "slot"
	ItemLocBag  = "bag"
	ItemLocNone = "none"
)
