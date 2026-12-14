package app

import (
	"image"
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"
)

type panelActionKind int

const (
	actNone panelActionKind = iota
	actCloseTop
	actCloseAll
	actOpenExplanation
	actOpenDie
	actToggleFace
)

// panelAction is what a click does to the light panels (spec M G5).
type panelAction struct {
	Kind   panelActionKind
	UnitID string
	Face   int
}

// lightPanels is the stack of open light panels, bottom first (spec M G5):
// an enemy's explanation alone, or a die panel with an optional face
// explanation on top. It is app-layer view state: the Model never sees it.
// A closing die panel stays until its animation ends; closing entries are
// never the top and take no clicks.
type lightPanels struct {
	stack []renderer.LightPanel
	fight int
	// round is the combat round last seen: a new round closes every panel
	// (spec P).
	round int
	// The selection and the activated-hero count last seen, to close the
	// panels when a die, spell or mana die is newly selected or used.
	selUnit, selSpell string
	activated         int
}

// panelClick decides what a left (or right) click at pt does to the light
// panels, and whether that consumes the click. The first region under pt
// wins. A click it does not consume keeps today's meaning for its phase.
func panelClick(regions []renderer.HitRegion, pt image.Point, combat model.CombatModel, stack []renderer.LightPanel, right bool) (panelAction, bool) {
	r, hit := regionAt(regions, pt)
	if hit {
		switch r.Type {
		case "lightpanel":
			return panelBodyClick(r.Index, stack), true
		case "panelface":
			return panelAction{Kind: actToggleFace, UnitID: r.UnitID, Face: r.Index}, true
		case "unit", "die":
			// handled below
		default:
			return panelAction{}, false // the target button, Burst: their own handling
		}
	}
	// D3: right-click's deselect (spec F; spec R dropped its unlock) wins where it applies.
	if right && combat.DicePhase == model.DicePhasePlayerCommand {
		if _, ok := rightClickAction(combat); ok {
			return panelAction{}, false
		}
	}
	if hit {
		if !living(combat, r.UnitID) {
			// Dead or absent units do nothing (spec M R4/G5). A unit the
			// presentation still draws after its death is no empty space, so
			// the click does not continue the phase either (D2).
			return panelAction{}, true
		}
		return unitClick(r.UnitID, combat, stack, right)
	}
	if topOpen(stack) >= 0 {
		return panelAction{Kind: actCloseAll}, true
	}
	return panelAction{}, false
}

// regionAt returns the first region containing pt.
func regionAt(regions []renderer.HitRegion, pt image.Point) (renderer.HitRegion, bool) {
	for _, r := range regions {
		if pt.In(r.Rect) {
			return r, true
		}
	}
	return renderer.HitRegion{}, false
}

// panelBodyClick closes the panel at stack index i: an explanation alone,
// a die panel with the explanation on it.
func panelBodyClick(i int, stack []renderer.LightPanel) panelAction {
	if i >= 0 && i < len(stack) && stack[i].Kind == renderer.PanelExplanation {
		return panelAction{Kind: actCloseTop}
	}
	return panelAction{Kind: actCloseAll}
}

// unitClick routes a click on living unit id's box (spec M G5, D2–D5).
func unitClick(id string, combat model.CombatModel, stack []renderer.LightPanel, right bool) (panelAction, bool) {
	if right {
		return toggleDie(id, stack), true
	}
	selecting := combat.SelectedUnitID != "" || combat.SelectedSpell != ""
	if combat.IsEnemyUnit(id) {
		if selecting {
			return panelAction{}, false // the selection is used on it (D5)
		}
		if openFor(stack, id) {
			return panelAction{Kind: actCloseAll}, true
		}
		return panelAction{Kind: actOpenExplanation, UnitID: id}, true
	}
	if combat.DicePhase == model.DicePhasePreview {
		// Spec P: a hero click in preview ends preview and locks; with a
		// panel open it only closes the panel.
		if topOpen(stack) >= 0 {
			return panelAction{Kind: actCloseAll}, true
		}
		return panelAction{}, false
	}
	if combat.DicePhase != model.DicePhasePlayerCommand {
		return toggleDie(id, stack), true // D2
	}
	if !tea.AllPlayerDiceLocked(combat) {
		if topOpen(stack) >= 0 {
			return panelAction{Kind: actCloseAll}, true
		}
		return panelAction{}, false // the lock toggles
	}
	if selecting || manaUsable(combat, id) || selectable(combat, id) {
		return panelAction{}, false // spec F: select, switch, aid, or use mana (D4)
	}
	return toggleDie(id, stack), true
}

// toggleDie closes the panels if id's die panel is open, else opens it.
func toggleDie(id string, stack []renderer.LightPanel) panelAction {
	for _, p := range stack {
		if p.ClosingAt == 0 && p.Kind == renderer.PanelDie && p.UnitID == id {
			return panelAction{Kind: actCloseAll}
		}
	}
	return panelAction{Kind: actOpenDie, UnitID: id}
}

// openFor reports whether an open panel belongs to unit id.
func openFor(stack []renderer.LightPanel, id string) bool {
	for _, p := range stack {
		if p.ClosingAt == 0 && p.UnitID == id {
			return true
		}
	}
	return false
}

// topOpenBelow is the index of the topmost open panel below end, or -1.
func topOpenBelow(stack []renderer.LightPanel, end int) int {
	for i := end - 1; i >= 0; i-- {
		if stack[i].ClosingAt == 0 {
			return i
		}
	}
	return -1
}

// topOpen is the index of the topmost open panel, or -1.
func topOpen(stack []renderer.LightPanel) int {
	return topOpenBelow(stack, len(stack))
}

// living reports whether unit id is in the fight and alive.
func living(combat model.CombatModel, id string) bool {
	for _, units := range [][]entity.Unit{combat.PlayerUnits, combat.EnemyUnits} {
		for _, u := range units {
			if u.ID == id {
				return u.IsAlive()
			}
		}
	}
	return false
}

// apply carries out a and sets the arrow strengths to match (spec M R2):
// opening pins the unit on; closing an explanation turns every unit off
// unless a die panel is then on top; closing a die panel turns its unit off.
func (p *lightPanels) apply(a panelAction, in *intentState, now int64) {
	switch a.Kind {
	case actNone:
	case actCloseTop:
		p.closeTop(in, now)
	case actCloseAll:
		p.closeAll(in, now)
	case actOpenExplanation:
		p.open(renderer.PanelExplanation, a.UnitID, in, now)
	case actOpenDie:
		p.open(renderer.PanelDie, a.UnitID, in, now)
	case actToggleFace:
		p.toggleFace(a.UnitID, a.Face, now)
	}
}

// open closes every light panel, then opens kind for id with its arrows on.
func (p *lightPanels) open(kind renderer.LightPanelKind, id string, in *intentState, now int64) {
	p.closeAll(in, now)
	p.stack = append(p.stack, renderer.LightPanel{Kind: kind, UnitID: id, FaceIndex: -1, OpenedAt: now})
	in.on(id)
}

// closeTop closes the topmost open panel. An explanation has no close
// animation, so it leaves the stack at once; a die panel starts closing.
func (p *lightPanels) closeTop(in *intentState, now int64) {
	i := topOpen(p.stack)
	if i < 0 {
		return
	}
	top := p.stack[i]
	if top.Kind == renderer.PanelDie {
		p.stack[i].ClosingAt = max(now, 1) // 0 would mean still open
		in.off(top.UnitID)
		return
	}
	p.stack = slices.Delete(p.stack, i, i+1)
	if j := topOpen(p.stack); j < 0 || p.stack[j].Kind != renderer.PanelDie {
		in.allOff()
	}
}

// closeAll closes every open panel, top first.
func (p *lightPanels) closeAll(in *intentState, now int64) {
	for topOpen(p.stack) >= 0 {
		p.closeTop(in, now)
	}
}

// toggleFace opens face's explanation on id's die panel, swaps the one
// there for it, or closes it if it is that face's. The die panel and its
// arrows stay.
func (p *lightPanels) toggleFace(id string, face int, now int64) {
	top := topOpen(p.stack)
	die := top
	if die >= 0 && p.stack[die].Kind == renderer.PanelExplanation {
		die = topOpenBelow(p.stack, die)
	}
	if die < 0 || p.stack[die].Kind != renderer.PanelDie || p.stack[die].UnitID != id {
		return
	}
	if top != die {
		shown := p.stack[top].FaceIndex
		p.stack = slices.Delete(p.stack, top, top+1)
		if shown == face {
			return
		}
	}
	p.stack = append(p.stack, renderer.LightPanel{Kind: renderer.PanelExplanation, UnitID: id, FaceIndex: face, OpenedAt: now})
}

// prune runs every combat frame. It closes the panels on a new fight, a
// new round, a resolved combat, a new selection or a used die, and when
// their unit is no longer living; it drops a closing die panel once its
// animation ends.
func (p *lightPanels) prune(fight int, combat model.CombatModel, in *intentState, now int64) {
	if fight != p.fight {
		p.closeAll(in, now)
		*p = lightPanels{fight: fight, round: combat.Round}
	}
	if combat.Round != p.round {
		p.closeAll(in, now)
		p.round = combat.Round
	}
	activated := 0
	for _, u := range combat.PlayerUnits {
		if combat.ActivatedDice[u.ID] {
			activated++
		}
	}
	selected := (combat.SelectedUnitID != "" && combat.SelectedUnitID != p.selUnit) ||
		(combat.SelectedSpell != "" && combat.SelectedSpell != p.selSpell) ||
		activated > p.activated
	p.selUnit, p.selSpell, p.activated = combat.SelectedUnitID, combat.SelectedSpell, activated
	if selected || combat.Phase == model.CombatResolved {
		p.closeAll(in, now)
	}
	for _, lp := range p.stack {
		if lp.ClosingAt == 0 && !living(combat, lp.UnitID) {
			p.closeAll(in, now)
			break
		}
	}
	p.stack = slices.DeleteFunc(p.stack, func(lp renderer.LightPanel) bool {
		return !living(combat, lp.UnitID) || (lp.ClosingAt != 0 && now-lp.ClosingAt >= int64(renderer.PanelCloseDuration))
	})
}

// clear forgets every panel and what prune has seen, outside combat; the
// caller zeroes the arrows.
func (p *lightPanels) clear() {
	*p = lightPanels{}
}
