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

// ItemDragState is an item drag in progress (spec G Q12). The zero value is
// no drag.
type ItemDragState struct {
	Active bool
	From   ItemLoc // where the dragged item sits
	X, Y   int     // the pointer, for drawing the dragged item
}

// ItemDragStarted: the player picked up the item at From.
type ItemDragStarted struct{ From ItemLoc }

func (ItemDragStarted) msgKind() Kind { return KindInput }

// ItemDragMoved: the pointer moved to (X, Y) mid-drag.
type ItemDragMoved struct{ X, Y int }

func (ItemDragMoved) msgKind() Kind { return KindView }

// ItemDropped: the player released the dragged item over To.
type ItemDropped struct{ To ItemLoc }

func (ItemDropped) msgKind() Kind { return KindInput }

// ItemDragCancelled: the drag ended with no move (Escape).
type ItemDragCancelled struct{}

func (ItemDragCancelled) msgKind() Kind { return KindInput }
