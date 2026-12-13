package renderer

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"unicode/utf8"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// PartyView is the app-local view state the party view needs (spec G Q13):
// the bag's scroll offset in rows.
type PartyView struct {
	BagScroll int
	Pointer   image.Point // the mouse, which a drag ghost follows
}

var (
	colorCard     = color.RGBA{45, 45, 70, 255}
	colorGridLine = color.RGBA{80, 80, 106, 255} // matches the sidebar dice net grid
	colorSlotFree = color.RGBA{220, 200, 80, 255}
	colorTarget   = color.RGBA{0, 200, 0, 255}
	colorLifted   = color.RGBA{0, 0, 0, 160}
	colorGhost    = color.RGBA{20, 20, 30, 230}
	colorDim      = color.RGBA{170, 170, 190, 255}
	colorSlot     = color.RGBA{25, 35, 75, 255} // slot boxes read apart from die faces
)

// DisplayName converts a template ID to a display name: "warrior_2" to
// "Warrior 2".
func DisplayName(templateID string) string {
	words := strings.Split(templateID, "_")
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}

// wrapText splits s at spaces into lines that each measure at most maxW. A
// word wider than maxW is cut by runes.
func wrapText(s string, maxW int, measure func(string) int) []string {
	var lines []string
	cur := ""
	for w := range strings.FieldsSeq(s) {
		next := w
		if cur != "" {
			next = cur + " " + w
		}
		if measure(next) <= maxW {
			cur = next
			continue
		}
		if cur != "" {
			lines = append(lines, cur)
		}
		parts := cutRunes(w, maxW, measure)
		lines = append(lines, parts[:len(parts)-1]...)
		cur = parts[len(parts)-1]
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// cutRunes splits a word into pieces that each measure at most maxW (at
// least 1 rune each).
func cutRunes(w string, maxW int, measure func(string) int) []string {
	var parts []string
	rs := []rune(w)
	for len(rs) > 0 {
		n := 1
		for n < len(rs) && measure(string(rs[:n+1])) <= maxW {
			n++
		}
		parts = append(parts, string(rs[:n]))
		rs = rs[n:]
	}
	return parts
}

// fitText returns s, or s cut and ended with "…" so it measures at most maxW.
func fitText(s string, maxW int, measure func(string) int) string {
	if measure(s) <= maxW {
		return s
	}
	rs := []rune(s)
	for n := len(rs) - 1; n > 0; n-- {
		if t := string(rs[:n]) + "…"; measure(t) <= maxW {
			return t
		}
	}
	return "…"
}

// itemAbbrev returns an item's slot label: the initials of its first 2
// words, or the first 2 letters of a 1-word name, uppercase.
func itemAbbrev(name string) string {
	words := strings.Fields(name)
	switch len(words) {
	case 0:
		return ""
	case 1:
		rs := []rune(words[0])
		return strings.ToUpper(string(rs[:min(2, len(rs))]))
	}
	r0, _ := utf8.DecodeRuneInString(words[0])
	r1, _ := utf8.DecodeRuneInString(words[1])
	return strings.ToUpper(string(r0) + string(r1))
}

// fightCardLines is the fight card's text (specs H, N): the fight's place
// in its expedition, BOSS for a boss, the encounter's name, then the
// enemies grouped by template in first-appearance order.
func fightCardLines(opt model.FightOption) []string {
	lines := []string{fmt.Sprintf("Fight %d/%d — %s", opt.Fight, opt.Fights, opt.ZoneName)}
	if opt.Boss {
		lines = append(lines, "BOSS")
	}
	lines = append(lines, opt.Name)
	var order []string
	count := map[string]int{}
	for _, u := range opt.EnemyUnits {
		if count[u.TemplateID] == 0 {
			order = append(order, u.TemplateID)
		}
		count[u.TemplateID]++
	}
	for _, tid := range order {
		lines = append(lines, fmt.Sprintf("%d× %s", count[tid], DisplayName(tid)))
	}
	return lines
}

// previewSlots returns the slots to draw while dragging: the result of the
// drop at target when it is a slot, else the current slots (spec G Q12
// preview, swaps included).
func previewSlots(m tea.Model, target model.ItemLoc) map[string][2]string {
	if !m.ItemDrag.Active || target.Kind != model.ItemLocSlot {
		return m.Equipped
	}
	_, eq := tea.MoveItem(m.Bag, m.Equipped, m.ItemDrag.From, target)
	return eq
}

// tileSlots returns the slots unit id's tile draws and whether they are a
// preview: during a drag onto a slot, both the target unit and the unit the
// item comes from show the result (a cross-unit swap changes both).
func tileSlots(m tea.Model, target model.ItemLoc, eq map[string][2]string, id string) ([2]string, bool) {
	if target.Kind == model.ItemLocSlot && (target.UnitID == id ||
		m.ItemDrag.From.Kind == model.ItemLocSlot && m.ItemDrag.From.UnitID == id) {
		return eq[id], true
	}
	return m.Equipped[id], false
}

// clipLines keeps the first n lines; when some are cut, the last kept line
// ends in an ellipsis within w.
func clipLines(lines []string, n, w int, measure func(string) int) []string {
	if len(lines) <= n {
		return lines
	}
	if n <= 0 {
		return nil
	}
	out := slices.Clone(lines[:n])
	out[n-1] = fitText(out[n-1]+"…", w, measure)
	return out
}

// bagLanding returns the drop target as drawn: a bag cell past where the
// item would land (MoveItem clamps the index) becomes the landing cell.
func bagLanding(m tea.Model, target model.ItemLoc) model.ItemLoc {
	if target.Kind != model.ItemLocBag {
		return target
	}
	n := len(m.Bag)
	if m.ItemDrag.From.Kind == model.ItemLocBag {
		n--
	}
	target.BagIndex = min(target.BagIndex, n)
	return target
}

// itemName returns an item's display name, or its ID if unknown.
func itemName(m tea.Model, id string) string {
	if it, ok := m.Content.Items[id]; ok {
		return it.Name
	}
	return id
}

// renderParty draws the party view (spec G Q6) and returns its hit regions.
func renderParty(screen *ebiten.Image, center image.Rectangle, m tea.Model, view PartyView) []HitRegion {
	p := PartyLayout(center, m.PlayerRoster, StripCards(m))
	scroll := ClampBagScroll(view.BagScroll, len(m.Bag), p.BagRows)
	regions := PartyRegions(p, m, scroll)
	target := model.ItemLoc{Kind: model.ItemLocNone}
	if m.ItemDrag.Active {
		target = DropTarget(regions, view.Pointer, m.Equipped)
	}
	eq := previewSlots(m, target)

	drawCards(screen, p, m)
	for _, u := range m.PlayerRoster {
		slots, preview := tileSlots(m, target, eq, u.ID)
		drawTile(screen, p, m, u, slots, preview, target)
	}
	drawBag(screen, p, m, scroll, bagLanding(m, target))
	if m.ItemDrag.Active {
		drawGhost(screen, m, view.Pointer)
	}
	return regions
}

func fillRect(screen *ebiten.Image, r image.Rectangle, c color.Color) {
	vector.FillRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
}

func strokeRect(screen *ebiten.Image, r image.Rectangle, w float32, c color.Color) {
	vector.StrokeRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), w, c, false)
}

// drawNet draws a die's 6 faces as a cross of cells at origin.
func drawNet(screen *ebiten.Image, origin image.Point, cell int, faces []entity.DieFace) {
	for i := range min(6, len(faces)) {
		r := FaceCell(origin, cell, i)
		fillRect(screen, r, colorDieBox)
		strokeRect(screen, r, 1, colorGridLine)
		cx, cy := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2-FontSize/2
		DrawTextCenteredColor(screen, DieFaceLabel(faces[i]), cx, cy, DieTypeColor(faces[i].Type))
	}
}

func firstDie(u entity.Unit) []entity.DieFace {
	if len(u.Dice) == 0 {
		return nil
	}
	return u.Dice[0].Faces
}

func drawCards(screen *ebiten.Image, p Party, m tea.Model) {
	for i := range min(choiceCount(m), len(p.Cards)) {
		r := p.Cards[i]
		open := cardOpen(m, i)
		textColor, frame := color.Color(color.White), color.Color(color.White)
		if !open {
			textColor, frame = colorDim, colorDim
		}
		fillRect(screen, r, colorCard)
		strokeRect(screen, r, FrameStroke, frame)
		x, y := r.Min.X+textPadding*2, r.Min.Y+textPadding
		w := r.Dx() - textPadding*4
		DrawTextColor(screen, fmt.Sprintf("[%d]", i+1), x, y, colorDim)
		y += partyLineH
		var lines []string
		switch {
		case m.Phase == model.PhaseHub:
			lines = HubCardLines(m.Content, m.Content.Route.HubOrder()[i], m.Campaign.Cleared)
		case m.ChoiceType == model.ChoiceFight:
			lines = fightCardLines(m.NextFight)
		default:
			opt := m.RewardOptions[i]
			if opt.Kind == model.KindLevelUp {
				drawLevelUpCard(screen, r, x, y, w, m, opt)
				continue
			}
			it := m.Content.Items[opt.ItemID]
			DrawText(screen, fitText(it.Name, w, MeasureTextWidth), x, y)
			y += partyLineH
			lines = wrapText(it.Description, w, MeasureTextWidth)
		}
		room := max(0, (r.Max.Y-y)/partyLineH)
		for _, l := range clipLines(lines, room, w, MeasureTextWidth) {
			DrawTextColor(screen, fitText(l, w, MeasureTextWidth), x, y, textColor)
			y += partyLineH
		}
	}
}

// HubCardLines is a zone card's text in the hub (spec N): the name, its
// tier, then New or Cleared and its length; or, while locked, what opens it.
func HubCardLines(c template.Content, z template.Zone, cleared map[string]bool) []string {
	lines := []string{z.Name, fmt.Sprintf("Tier %d", c.Route.Tier(z.ID))}
	if !c.Route.Unlocked(z.ID, cleared) {
		names := make([]string, 0, len(z.Requires))
		for _, id := range z.Requires {
			names = append(names, zoneName(c, id))
		}
		join := " and "
		if z.AnyOf {
			join = " or "
		}
		return append(lines, "Locked", "Needs: "+strings.Join(names, join))
	}
	status := "New"
	if cleared[z.ID] {
		status = "Cleared"
	}
	fights := fmt.Sprintf("%d fights", z.Fights)
	if z.Fights == 1 {
		fights = "1 fight"
	}
	return append(lines, status, fights)
}

// zoneName is the name of zone id, or id if the route has none.
func zoneName(c template.Content, id string) string {
	if z, ok := c.Route.Zone(id); ok {
		return z.Name
	}
	return id
}

// drawLevelUpCard draws a level-up card: the unit and its new template, and
// the unit's current effective die beside the candidate's with the unit's
// items applied.
func drawLevelUpCard(screen *ebiten.Image, r image.Rectangle, x, y, w int, m tea.Model, opt model.RewardOption) {
	var cur entity.Unit
	for _, u := range m.PlayerRoster {
		if u.ID == opt.TargetUnitID {
			cur = tea.NextFightUnit(u, m.Equipped[u.ID], m.Content.Items, m.DiedLastFight[u.ID])
		}
	}
	cand := template.EffectiveUnit(opt.LevelUpTemplate, m.Equipped[opt.TargetUnitID], m.Content.Items)
	DrawText(screen, fitText("Level up: "+DisplayName(cur.TemplateID), w, MeasureTextWidth), x, y)
	y += partyLineH
	DrawText(screen, fitText("→ "+DisplayName(cand.TemplateID), w, MeasureTextWidth), x, y)
	y += partyLineH
	arrowW := MeasureTextWidth("→") + 2*textPadding
	cell := min((w-arrowW)/8, (r.Max.Y-textPadding-y)/3)
	if cell < 8 {
		return
	}
	netW := 4 * cell
	left := x + (w-2*netW-arrowW)/2
	drawNet(screen, image.Pt(left, y), cell, firstDie(cur))
	DrawText(screen, "→", left+netW+textPadding, y+cell+cell/2-FontSize/2)
	drawNet(screen, image.Pt(left+netW+arrowW, y), cell, firstDie(cand))
}

func isLoc(m tea.Model, loc model.ItemLoc) bool {
	return m.ItemDrag.Active && m.ItemDrag.From == loc
}

func drawTile(screen *ebiten.Image, p Party, m tea.Model, u entity.Unit, slots [2]string, preview bool, target model.ItemLoc) {
	r, ok := p.Tiles[u.ID]
	if !ok {
		return
	}
	eff := tea.NextFightUnit(u, slots, m.Content.Items, m.DiedLastFight[u.ID])
	fillRect(screen, r, colorPlayer)
	frame := color.Color(color.White)
	if preview {
		frame = colorTarget
	}
	strokeRect(screen, r, FrameStroke, frame)
	x, w := r.Min.X+textPadding, r.Dx()-2*textPadding
	DrawText(screen, fitText(DisplayName(u.TemplateID), w, MeasureTextWidth), x, r.Min.Y+textPadding)
	hp := fmt.Sprintf("HP %d/%d", getAttr(eff, "health"), getAttr(eff, "max_health"))
	DrawText(screen, fitText(hp, w, MeasureTextWidth), x, r.Min.Y+textPadding+partyLineH)
	drawNet(screen, p.NetOrigin[u.ID], p.Cell, firstDie(eff))

	for k, sr := range p.Slots[u.ID] {
		loc := model.ItemLoc{Kind: model.ItemLocSlot, UnitID: u.ID, Slot: k}
		fillRect(screen, sr, colorSlot)
		switch {
		case target == loc:
			fillRect(screen, sr, colorTarget)
		case m.ItemDrag.Active && m.Equipped[u.ID][k] == "":
			strokeRect(screen, sr, 2, colorSlotFree)
		default:
			strokeRect(screen, sr, 1, colorGridLine)
		}
		if id := slots[k]; id != "" {
			cx, cy := (sr.Min.X+sr.Max.X)/2, (sr.Min.Y+sr.Max.Y)/2-FontSize/2
			DrawTextCentered(screen, itemAbbrev(itemName(m, id)), cx, cy)
		}
		if isLoc(m, loc) {
			fillRect(screen, sr, colorLifted)
		}
	}
}

func drawBag(screen *ebiten.Image, p Party, m tea.Model, scroll int, target model.ItemLoc) {
	DrawText(screen, fmt.Sprintf("Bag (%d)", len(m.Bag)), p.BagHeader.Min.X, p.BagHeader.Min.Y)
	if above, below := BagRowsHidden(scroll, len(m.Bag), p.BagRows); above > 0 || below > 0 {
		hint := fmt.Sprintf("more: %d above, %d below", above, below)
		DrawTextColor(screen, hint, p.BagHeader.Max.X-MeasureTextWidth(hint), p.BagHeader.Min.Y, colorDim)
	}
	for i, r := range p.BagCells {
		idx := scroll*BagCols + i
		loc := model.ItemLoc{Kind: model.ItemLocBag, BagIndex: idx}
		fillRect(screen, r, colorDieBox)
		if target == loc {
			strokeRect(screen, r, 2, colorTarget)
		} else {
			strokeRect(screen, r, 1, colorGridLine)
		}
		if idx >= len(m.Bag) {
			continue
		}
		name := fitText(itemName(m, m.Bag[idx]), r.Dx()-2*textPadding, MeasureTextWidth)
		DrawText(screen, name, r.Min.X+textPadding, (r.Min.Y+r.Max.Y)/2-FontSize/2)
		if isLoc(m, loc) {
			fillRect(screen, r, colorLifted)
		}
	}
}

// drawGhost draws the dragged item's name at the pointer.
func drawGhost(screen *ebiten.Image, m tea.Model, pointer image.Point) {
	var id string
	switch from := m.ItemDrag.From; from.Kind {
	case model.ItemLocSlot:
		id = m.Equipped[from.UnitID][from.Slot]
	case model.ItemLocBag:
		if from.BagIndex >= 0 && from.BagIndex < len(m.Bag) {
			id = m.Bag[from.BagIndex]
		}
	}
	if id == "" {
		return
	}
	name := itemName(m, id)
	x, y := pointer.X+10, pointer.Y+10
	r := image.Rect(x, y, x+MeasureTextWidth(name)+2*textPadding, y+partyLineH+textPadding)
	fillRect(screen, r, colorGhost)
	strokeRect(screen, r, 1, colorTarget)
	DrawText(screen, name, x+textPadding, y+textPadding/2+1)
}
