package renderer

import (
	"image"

	"wulfaz/internal/entity"
)

// Party view layout (spec G Q6, plan G3 Design): the card strip, a row of
// unit tiles (commander first), and the bag grid.
const (
	// BagCols is the number of bag grid columns.
	BagCols = 6

	partyGap   = 8
	partyLineH = FontSize + 4
	bagCellH   = 28
	bagCellGap = 4
	maxNetCell = 32
	minCardH   = 100
	maxCardH   = 160
	cardHPct   = 22
	partyTiles = 6 // commander + PlayerRows
)

// netCells is the (col, row) of each die face in the 4x3 net: face 0 top,
// 1 left, 2 middle, 3 right, 4 rightmost, 5 bottom. It is the same table as
// layout.diceNetCells (ui/layout imports renderer, so it cannot be shared).
var netCells = [6]image.Point{{1, 0}, {0, 1}, {1, 1}, {2, 1}, {3, 1}, {1, 2}}

// Party is the rest geometry of the party view.
type Party struct {
	Cards     [3]image.Rectangle            // card i in column i
	Order     []string                      // tile order: commander, then units in roster order
	Tiles     map[string]image.Rectangle    // by unit ID
	NetOrigin map[string]image.Point        // top-left of each tile's 4x3 net
	Cell      int                           // net cell size
	Slots     map[string][2]image.Rectangle // non-command units: net cells (0,0) and (0,2)
	BagHeader image.Rectangle
	BagArea   image.Rectangle
	BagCells  []image.Rectangle // BagRows*BagCols visible cells, row-major
	BagRows   int
}

// NetCell returns the rect of net cell (col, row) for a net at origin.
func NetCell(origin image.Point, cell, col, row int) image.Rectangle {
	tl := origin.Add(image.Pt(col*cell, row*cell))
	return image.Rectangle{Min: tl, Max: tl.Add(image.Pt(cell, cell))}
}

// FaceCell returns the rect of die face i (0-5) in a net at origin.
func FaceCell(origin image.Point, cell, i int) image.Rectangle {
	return NetCell(origin, cell, netCells[i].X, netCells[i].Y)
}

// PartyLayout lays out the party view in center. Pure.
func PartyLayout(center image.Rectangle, roster []entity.Unit) Party {
	m := boardMargin
	left, right := center.Min.X+m, center.Max.X-m
	width := right - left
	p := Party{
		Tiles:     map[string]image.Rectangle{},
		NetOrigin: map[string]image.Point{},
		Slots:     map[string][2]image.Rectangle{},
	}

	// Cards: 3 fixed columns.
	y := center.Min.Y + m
	cardH := min(max(center.Dy()*cardHPct/100, minCardH), maxCardH)
	cardW := (width - 2*partyGap) / 3
	for i := range p.Cards {
		x := left + i*(cardW+partyGap)
		p.Cards[i] = image.Rect(x, y, x+cardW, y+cardH)
	}
	y += cardH + partyGap

	// Tiles: commander first, then the rest in roster order.
	for _, u := range roster {
		if u.IsCommand() {
			p.Order = append(p.Order, u.ID)
		}
	}
	for _, u := range roster {
		if !u.IsCommand() {
			p.Order = append(p.Order, u.ID)
		}
	}
	tileW := (width - (partyTiles-1)*partyGap) / partyTiles
	p.Cell = min((tileW-2*textPadding)/4, maxNetCell)
	tileH := 2*textPadding + 2*partyLineH + 3*p.Cell
	command := map[string]bool{}
	for _, u := range roster {
		command[u.ID] = u.IsCommand()
	}
	for i, id := range p.Order {
		x := left + i*(tileW+partyGap)
		tile := image.Rect(x, y, x+tileW, y+tileH)
		p.Tiles[id] = tile
		origin := image.Pt(x+(tileW-4*p.Cell)/2, y+textPadding+2*partyLineH)
		p.NetOrigin[id] = origin
		if !command[id] {
			p.Slots[id] = [2]image.Rectangle{NetCell(origin, p.Cell, 0, 0), NetCell(origin, p.Cell, 0, 2)}
		}
	}
	y += tileH + partyGap

	// Bag: header line, then the grid.
	p.BagHeader = image.Rect(left, y, right, y+partyLineH)
	y += partyLineH
	p.BagArea = image.Rect(left, y, right, center.Max.Y-m)
	p.BagRows = max(1, (p.BagArea.Dy()+bagCellGap)/(bagCellH+bagCellGap))
	cellW := (width - (BagCols-1)*bagCellGap) / BagCols
	for r := 0; r < p.BagRows; r++ {
		for c := 0; c < BagCols; c++ {
			x := left + c*(cellW+bagCellGap)
			cy := y + r*(bagCellH+bagCellGap)
			p.BagCells = append(p.BagCells, image.Rect(x, cy, x+cellW, cy+bagCellH))
		}
	}
	return p
}

// bagTotalRows is the number of grid rows bagLen items fill.
func bagTotalRows(bagLen int) int { return (bagLen + BagCols - 1) / BagCols }

// ClampBagScroll clamps a bag scroll offset (in rows) so the view never
// starts past the last full page.
func ClampBagScroll(scroll, bagLen, rows int) int {
	return min(max(scroll, 0), max(0, bagTotalRows(bagLen)-rows))
}

// BagRowsHidden returns how many filled rows lie above and below the view.
func BagRowsHidden(scroll, bagLen, rows int) (above, below int) {
	scroll = ClampBagScroll(scroll, bagLen, rows)
	return scroll, max(0, bagTotalRows(bagLen)-scroll-rows)
}
