package renderer

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"time"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// PanelCloseDuration is how long a die panel's close animation runs; the app
// keeps a closing die panel in its stack that long.
const PanelCloseDuration = 300 * time.Millisecond

const (
	panelOpenDuration = 400 * time.Millisecond
	panelMinScale     = 0.05 // below this a panel draws nothing

	panelWidth    = 84 // virtual pixels
	panelBorder   = 2
	panelNetFaces = 6 // a cross net holds six faces
)

// LightPanelKind says what a light panel shows.
type LightPanelKind int

const (
	// PanelExplanation explains a unit's face in words.
	PanelExplanation LightPanelKind = iota + 1
	// PanelDie shows every face of a unit's die.
	PanelDie
)

// LightPanel is one open panel in the app's stack. FaceIndex -1 means the
// unit's current face. OpenedAt and ClosingAt are UnixNano; ClosingAt 0
// means the panel is open.
type LightPanel struct {
	Kind                LightPanelKind
	UnitID              string
	FaceIndex           int
	OpenedAt, ClosingAt int64
}

// FaceText describes a die face showing pips in words. target names the
// unit it is aimed at, or is empty.
func FaceText(face entity.DieFace, pips int, target string) string {
	var s string
	switch face.Type {
	case entity.DieDamage:
		s = fmt.Sprintf("Deal %d damage", pips)
	case entity.DieShield:
		s = fmt.Sprintf("Shield %d", pips)
	case entity.DieHeal:
		s = fmt.Sprintf("Heal %d", pips)
	case entity.DieMana:
		return fmt.Sprintf("Add %d mana", pips)
	case entity.DieBlank:
		return "Blank"
	default:
		return "Blank"
	}
	if target != "" {
		s += " to " + target
	}
	return s
}

func findUnit(combat model.CombatModel, id string) (entity.Unit, bool) {
	for _, units := range [][]entity.Unit{combat.PlayerUnits, combat.EnemyUnits} {
		for _, u := range units {
			if u.ID == id {
				return u, true
			}
		}
	}
	return entity.Unit{}, false
}

// unitFaces returns the faces of a unit's die: the rolled die if it has
// one, else its template die.
func unitFaces(combat model.CombatModel, u entity.Unit) []entity.DieFace {
	if _, ok := combat.RolledDice[u.ID]; ok {
		return resolve.EffectiveFaces(combat, u.ID)
	}
	if u.HasDie() {
		return u.Die.Faces
	}
	return nil
}

// facePips is the pips face i of u shows: computed in a fight, its base
// value otherwise.
func facePips(combat model.CombatModel, u entity.Unit, faces []entity.DieFace, i int) int {
	if _, ok := combat.RolledDice[u.ID]; ok {
		return resolve.FacePips(combat, u.ID, i)
	}
	return faces[i].Value
}

// currentFaceIndex is the unit's rolled face index, or -1 without a roll.
func currentFaceIndex(combat model.CombatModel, id string) int {
	if rolled, ok := combat.RolledDice[id]; ok {
		return rolled.FaceIndex
	}
	return -1
}

// panelFace resolves faceIndex (-1 for the current face) to a face.
func panelFace(combat model.CombatModel, u entity.Unit, faceIndex int) (entity.DieFace, int) {
	if faceIndex < 0 {
		faceIndex = currentFaceIndex(combat, u.ID)
	}
	faces := unitFaces(combat, u)
	if faceIndex < 0 || faceIndex >= len(faces) {
		return entity.DieFace{Type: entity.DieBlank}, 0
	}
	return faces[faceIndex], facePips(combat, u, faces, faceIndex)
}

// panelTarget names the unit an enemy's current face is aimed at: from
// EnemyTargets for damage, EnemyDefenseTargets for shield or heal. It is
// empty for any other unit, face or case.
func panelTarget(combat model.CombatModel, unitID string, faceIndex int) string {
	u, ok := findUnit(combat, unitID)
	if !ok || !combat.IsEnemyUnit(unitID) {
		return ""
	}
	cur := currentFaceIndex(combat, unitID)
	if cur < 0 || (faceIndex >= 0 && faceIndex != cur) {
		return ""
	}
	var targetID string
	face, _ := panelFace(combat, u, cur)
	switch face.Type {
	case entity.DieDamage:
		targetID = combat.EnemyTargets[unitID]
	case entity.DieShield, entity.DieHeal:
		targetID = combat.EnemyDefenseTargets[unitID]
	case entity.DieMana, entity.DieBlank:
		return ""
	default:
		return ""
	}
	target, ok := findUnit(combat, targetID)
	if !ok {
		return ""
	}
	return DisplayName(target.TemplateID)
}

// PanelRect places a w by h panel under anchor, s pixels below it, clamped
// inside board. It is centered in board if it would cross the bottom, or if
// wide.
func PanelRect(anchor, board image.Rectangle, w, h int, wide bool, s int) image.Rectangle {
	x := min(max(anchor.Min.X, board.Min.X), board.Max.X-w)
	y := anchor.Max.Y + s
	if wide || y+h > board.Max.Y {
		x = board.Min.X + (board.Dx()-w)/2
		y = board.Min.Y + (board.Dy()-h)/2
	}
	return image.Rect(x, y, x+w, y+h)
}

// FaceExplanationRect places a w by h face explanation above die panel die
// (spec M R4), s pixels clear of it, centered on it and clamped inside board.
// With no room above, it goes below the die panel instead.
func FaceExplanationRect(die, board image.Rectangle, w, h, s int) image.Rectangle {
	x := min(max(die.Min.X+(die.Dx()-w)/2, board.Min.X), board.Max.X-w)
	y := die.Min.Y - s - h
	if y < board.Min.Y {
		y = min(die.Max.Y+s, board.Max.Y-h)
	}
	return image.Rect(x, y, x+w, y+h)
}

// DiePanelFaces places up to six face boxes in a cross net inside a die
// panel r: faces 0 to 3 in a row, face 4 above face 1 and face 5 below it.
// The net sits under the panel's two text lines.
func DiePanelFaces(r image.Rectangle, n, s int) []image.Rectangle {
	rowW := 4*DieBoxSize + 3*s
	x0 := r.Min.X + (r.Dx()-rowW)/2
	pitch := DieBoxSize + s
	top := r.Min.Y + 3*s + 2*FontSize
	cell := func(col, row int) image.Rectangle {
		x, y := x0+col*pitch, top+row*pitch
		return image.Rect(x, y, x+DieBoxSize, y+DieBoxSize)
	}
	cells := [panelNetFaces]image.Rectangle{
		cell(0, 1), cell(1, 1), cell(2, 1), cell(3, 1), // the row
		cell(1, 0), cell(1, 2), // above and below face 1
	}
	return append([]image.Rectangle{}, cells[:min(max(n, 0), panelNetFaces)]...)
}

// panelScale is a die panel's size factor at now: 0 to 1 over 400 ms after
// OpenedAt, 1 to 0 over 300 ms after ClosingAt. An explanation is always 1.
func panelScale(p LightPanel, now int64) float32 {
	if p.Kind != PanelDie {
		return 1
	}
	if p.ClosingAt != 0 {
		return 1 - min(max(float32(now-p.ClosingAt)/float32(PanelCloseDuration), 0), 1)
	}
	return min(max(float32(now-p.OpenedAt)/float32(panelOpenDuration), 0), 1)
}

// scaleRect scales r about its center.
func scaleRect(r image.Rectangle, k float32) image.Rectangle {
	cx, cy := rectCenter(r)
	hw, hh := float32(r.Dx())/2*k, float32(r.Dy())/2*k
	return image.Rect(int(cx-hw+0.5), int(cy-hh+0.5), int(cx+hw+0.5), int(cy+hh+0.5))
}

func unitColor(combat model.CombatModel, id string) color.RGBA {
	if combat.IsPlayerUnit(id) {
		return colorPlayer
	}
	return colorEnemy
}

// placeLightPanels places each panel of the stack at full size, bottom
// first: a die panel or an enemy's explanation under its unit, a face
// explanation above the die panel under it. A panel whose unit is gone gets
// an empty rect.
func placeLightPanels(
	panels []LightPanel,
	combat model.CombatModel,
	l Layout,
	board image.Rectangle,
	s int,
) []image.Rectangle {
	out := make([]image.Rectangle, len(panels))
	w := panelWidth * s
	for i, p := range panels {
		u, ok := findUnit(combat, p.UnitID)
		unitRect, found := l.Bounds(p.UnitID)
		if !ok || !found {
			continue
		}
		wide := combat.IsEnemyUnit(p.UnitID) && GetCombatWidth(u) >= 3
		switch p.Kind {
		case PanelDie:
			out[i] = PanelRect(unitRect, board, w, 2*FontSize+3*DieBoxSize+6*s, wide, s)
		case PanelExplanation:
			// Room for the face box and at least two text lines.
			h := max(len(explanationLines(combat, p, w, s)), 2)*FontSize + DieBoxSize + 4*s
			onDie := p.FaceIndex >= 0 && i > 0 && panels[i-1].Kind == PanelDie && !out[i-1].Empty()
			if onDie {
				out[i] = FaceExplanationRect(out[i-1], board, w, h, s)
				continue
			}
			out[i] = PanelRect(unitRect, board, w, h, wide, s)
		}
	}
	return out
}

// panelBox is where panel p, placed at rect, is drawn at now: a die panel
// scales about its center while it opens or closes. ok is false when nothing
// is drawn: the panel is unplaced or too small.
func panelBox(p LightPanel, rect image.Rectangle, now int64) (image.Rectangle, bool) {
	if rect.Empty() {
		return image.Rectangle{}, false
	}
	if p.Kind != PanelDie {
		return rect, true
	}
	k := panelScale(p, now)
	if k < panelMinScale {
		return image.Rectangle{}, false
	}
	return scaleRect(rect, k), true
}

// lightPanelRegions returns the stack's hit regions at now, top panel first:
// for each drawn open panel the face boxes it shows whole (a die panel),
// then the panel itself. rects are the panels' places from placeLightPanels.
// A closing panel has none.
func lightPanelRegions(
	panels []LightPanel,
	combat model.CombatModel,
	rects []image.Rectangle,
	s int,
	now int64,
) []HitRegion {
	var out []HitRegion
	for i, p := range slices.Backward(panels) {
		box, drawn := panelBox(p, rects[i], now)
		u, found := findUnit(combat, p.UnitID)
		if !drawn || !found || p.ClosingAt != 0 {
			continue
		}
		if p.Kind == PanelDie {
			for fi, fr := range DiePanelFaces(rects[i], len(unitFaces(combat, u)), s) {
				if fr.In(box) { // a face the scaling box shows only in part takes no click
					out = append(out, HitRegion{Rect: fr, Type: "panelface", UnitID: p.UnitID, Index: fi, DieIndex: -1})
				}
			}
		}
		out = append(out, HitRegion{Rect: box, Type: "lightpanel", UnitID: p.UnitID, Index: i, DieIndex: -1})
	}
	return out
}

// drawLightPanels draws the stack bottom to top and returns its hit regions
// (lightPanelRegions).
func drawLightPanels(
	screen *ebiten.Image,
	panels []LightPanel,
	combat model.CombatModel,
	l Layout,
	board image.Rectangle,
	s int,
	now int64,
) []HitRegion {
	rects := placeLightPanels(panels, combat, l, board, s)
	for i, p := range panels {
		u, found := findUnit(combat, p.UnitID)
		box, drawn := panelBox(p, rects[i], now)
		if !found || !drawn {
			continue
		}
		switch p.Kind {
		case PanelDie:
			drawDiePanel(screen, u, combat, rects[i], box, s)
		case PanelExplanation:
			drawExplanation(screen, u, combat, p, box, s)
		}
	}
	return lightPanelRegions(panels, combat, rects, s, now)
}

func drawPanelBox(screen *ebiten.Image, r image.Rectangle, c color.RGBA) {
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	vector.FillRect(screen, x, y, w, h, colorBackground, false)
	vector.StrokeRect(screen, x, y, w, h, panelBorder, c, false)
}

// drawExplanation draws one face of u with its description.
func drawExplanation(
	screen *ebiten.Image,
	u entity.Unit,
	combat model.CombatModel,
	p LightPanel,
	r image.Rectangle,
	s int,
) {
	drawPanelBox(screen, r, unitColor(combat, u.ID))
	face, pips := panelFace(combat, u, p.FaceIndex)
	dieX := r.Min.X + (r.Dx()-DieBoxSize)/2
	drawDieBox(screen, float32(dieX), float32(r.Min.Y+s), face, pips, 0)
	y := r.Min.Y + 2*s + DieBoxSize
	for _, line := range explanationLines(combat, p, r.Dx(), s) {
		DrawTextCentered(screen, line, (r.Min.X+r.Max.X)/2, y)
		y += FontSize
	}
}

// explanationLines is explanation p's description wrapped to a panel w
// pixels wide; empty if its unit is gone.
func explanationLines(combat model.CombatModel, p LightPanel, w, s int) []string {
	u, ok := findUnit(combat, p.UnitID)
	if !ok {
		return nil
	}
	face, pips := panelFace(combat, u, p.FaceIndex)
	desc := FaceText(face, pips, panelTarget(combat, u.ID, p.FaceIndex))
	return wrapText(desc, w-2*s, MeasureTextWidth)
}

// drawDiePanel draws u's die panel in box, the panel's place r scaled at
// now: the box, then u's name, HP and face net laid out in r and clipped to
// the box, so a scaling box reveals its contents rather than spilling them.
func drawDiePanel(
	screen *ebiten.Image,
	u entity.Unit,
	combat model.CombatModel,
	r, box image.Rectangle,
	s int,
) {
	drawPanelBox(screen, box, unitColor(combat, u.ID))
	clip, ok := screen.SubImage(box.Inset(panelBorder)).(*ebiten.Image)
	if !ok {
		return
	}
	cx := (r.Min.X + r.Max.X) / 2
	DrawTextCentered(clip, DisplayName(u.TemplateID), cx, r.Min.Y+s)
	hp := fmt.Sprintf("HP %d/%d", max(getAttr(u, "health"), 0), getAttr(u, "max_health"))
	if sh := getAttr(u, "shields"); sh > 0 {
		hp += fmt.Sprintf("  ⛨ %d", sh)
	}
	DrawTextCentered(clip, hp, cx, r.Min.Y+2*s+FontSize)

	faces := unitFaces(combat, u)
	rects := DiePanelFaces(r, len(faces), s)
	cur := -1
	if combat.IsEnemyUnit(u.ID) {
		cur = currentFaceIndex(combat, u.ID)
	}
	for i, fr := range rects {
		state := 0
		switch {
		case i == cur:
			state = 2
		case faces[i].Type == entity.DieBlank:
			state = 4
		}
		drawDieBox(clip, float32(fr.Min.X), float32(fr.Min.Y), faces[i], facePips(combat, u, faces, i), state)
	}
}
