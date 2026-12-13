package app

import (
	"image"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
)

// Clicks act on release, over the same thing that was pressed (spec P, Click
// on release). One tracker records each button's press and fires a click on a
// matching release; every click consumer reads it.

// clickTarget is what a press or release is over: a hit region's identity
// (never its Rect, so a region that moves still matches), or empty board.
type clickTarget struct {
	Type     string
	UnitID   string
	DieIndex int
	Index    int
	Loc      model.ItemLoc
	inArea   bool // empty board only: the point is inside the game area
}

// targetAt is the target at pt: the first region containing it, as the
// renderer orders them. A unit's die regions are the unit's own target, so a
// die that moves within its hero's box between press and release still
// matches. A light panel is its unit and kind, not its index in stack, which
// shifts when a closing panel below it is pruned. With no region, the target
// is empty board, inside the game area or not.
func targetAt(regions []renderer.HitRegion, stack []renderer.LightPanel, pt image.Point, inArea bool) clickTarget {
	r, ok := regionAt(regions, pt)
	switch {
	case !ok:
		return clickTarget{inArea: inArea}
	case r.Type == "die" || r.Type == "unit":
		return clickTarget{Type: "unit", UnitID: r.UnitID, DieIndex: -1}
	case r.Type == "lightpanel":
		kind := -1
		if r.Index >= 0 && r.Index < len(stack) {
			kind = int(stack[r.Index].Kind)
		}
		return clickTarget{Type: r.Type, UnitID: r.UnitID, DieIndex: -1, Index: kind}
	default:
		return clickTarget{Type: r.Type, UnitID: r.UnitID, DieIndex: r.DieIndex, Index: r.Index, Loc: r.Loc}
	}
}

// matches reports whether a release over u completes a press over t. Two
// empty points match only inside the game area.
func (t clickTarget) matches(u clickTarget) bool {
	return t == u && (t.Type != "" || t.inArea)
}

// clickScope is the screen a press began on. A release on another screen,
// after combat's phase changed, or after the menu or a confirm opened or
// closed, is no click (P3b).
type clickScope struct {
	Phase   model.GamePhase
	Combat  model.CombatPhase
	Menu    bool
	Confirm model.MenuConfirm
}

// scopeOf is m's click scope.
func scopeOf(m tea.Model) clickScope {
	return clickScope{Phase: m.Phase, Combat: m.Combat.Phase, Menu: m.Menu.Open, Confirm: m.Menu.Confirm}
}

// buttonClick is one button's press record and this frame's click.
type buttonClick struct {
	isDown bool
	target clickTarget
	scope  clickScope
	fired  bool
	at     image.Point
}

// step reads button b's edges this frame. The press is handled before the
// release, so a press and release in one frame still click.
func (c *buttonClick) step(in inputSource, b ebiten.MouseButton, at func(image.Point) clickTarget, scope clickScope) {
	c.fired = false
	pt := image.Pt(in.CursorPosition())
	if in.IsMouseButtonJustPressed(b) {
		c.isDown, c.target, c.scope = true, at(pt), scope
	}
	if !in.IsMouseButtonJustReleased(b) {
		return
	}
	if c.isDown && c.scope == scope && c.target.matches(at(pt)) {
		c.fired, c.at = true, pt
	}
	c.isDown = false
}

// clickTracker turns the left and right buttons' presses and releases into
// clicks.
type clickTracker struct {
	left, right buttonClick
}

// update steps the tracker once per frame, before any input handling.
// regions are last frame's hit regions and stack the light panels they were
// drawn from; inArea tells the game area apart from the sidebar.
func (c *clickTracker) update(in inputSource, regions []renderer.HitRegion, stack []renderer.LightPanel, inArea func(x, y int) bool, scope clickScope) {
	at := func(pt image.Point) clickTarget { return targetAt(regions, stack, pt, inArea(pt.X, pt.Y)) }
	c.left.step(in, ebiten.MouseButtonLeft, at, scope)
	c.right.step(in, ebiten.MouseButtonRight, at, scope)
}

// clicked reports whether button b clicked this frame, and where it was
// released. Only the left and right buttons click.
func (c *clickTracker) clicked(b ebiten.MouseButton) (image.Point, bool) {
	if b == ebiten.MouseButtonLeft {
		return c.left.at, c.left.fired
	}
	if b == ebiten.MouseButtonRight {
		return c.right.at, c.right.fired
	}
	return image.Point{}, false
}

// trackClicks steps the app's click tracker over this frame's input.
func (a *App) trackClicks() {
	a.clicks.update(a.in(), a.hitRegions, a.panels.stack, a.gameUI.IsMouseInGameArea, scopeOf(a.shown()))
}
