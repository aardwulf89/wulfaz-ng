package app

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// debugState is the env-gated debug keys' view state (J1.12). Every cheat
// goes through tea.ParseCheat and Runtime.Cheat, so the game offers exactly
// what -cheat offers the simulator.
type debugState struct {
	on      bool // WULFAZ_DEBUG=1, read once in New
	overlay bool // F1: the binding list is shown
	cursor  int  // F5/F6: index into the sorted reward-pool item IDs
}

func newDebug() debugState { return debugState{on: os.Getenv("WULFAZ_DEBUG") == "1"} }

var debugKeys = []ebiten.Key{ebiten.KeyF1, ebiten.KeyF2, ebiten.KeyF3, ebiten.KeyF4, ebiten.KeyF5, ebiten.KeyF6, ebiten.KeyF7}

// pollDebugKeys runs the debug key handler for each debug key pressed.
func (a *App) pollDebugKeys() {
	if !a.debug.on {
		return
	}
	for _, k := range debugKeys {
		if inpututil.IsKeyJustPressed(k) {
			a.debugKey(k)
		}
	}
}

// debugKey handles one debug key. With debug off it does nothing.
func (a *App) debugKey(k ebiten.Key) {
	if !a.debug.on {
		return
	}
	switch k {
	case ebiten.KeyF1:
		a.debug.overlay = !a.debug.overlay
		return
	case ebiten.KeyF5, ebiten.KeyF6:
		if n := len(debugItems(a.rt.Model())); n > 0 {
			step := 1
			if k == ebiten.KeyF6 {
				step = -1
			}
			a.debug.cursor = ((a.debug.cursor+step)%n + n) % n
		}
		return
	}
	if s, ok := debugAction(k, a.rt.Model(), a.hoveredUnitID, a.debug.cursor); ok {
		a.cheat(s)
	}
}

// debugAction is the cheat string a debug key builds, if any: F2 wins the
// fight, F3/F4 set the hovered unit to 1/full HP, F7 grants the item at
// itemCursor (wrapping) in the sorted reward pool.
func debugAction(k ebiten.Key, m tea.Model, hovered string, itemCursor int) (string, bool) {
	switch k {
	case ebiten.KeyF2:
		return "win", true
	case ebiten.KeyF3, ebiten.KeyF4:
		if hovered == "" {
			return "", false
		}
		hp := 1
		if k == ebiten.KeyF4 {
			top, ok := debugMaxHealth(m, hovered)
			if !ok {
				return "", false
			}
			hp = top
		}
		return fmt.Sprintf("hp=%s:%d", hovered, hp), true
	case ebiten.KeyF7:
		items := debugItems(m)
		if len(items) == 0 {
			return "", false
		}
		return "item=" + items[(itemCursor%len(items)+len(items))%len(items)], true
	}
	return "", false
}

// debugItems is the reward pool's item IDs, sorted.
func debugItems(m tea.Model) []string {
	ids := make([]string, 0, len(m.Content.Items))
	for id := range m.Content.Items {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// debugMaxHealth is unit id's max health, in the fight or the roster.
func debugMaxHealth(m tea.Model, id string) (int, bool) {
	for _, units := range [][]entity.Unit{m.Combat.PlayerUnits, m.Combat.EnemyUnits, m.PlayerRoster} {
		for _, u := range units {
			if u.ID == id {
				a, ok := u.Attributes["max_health"]
				return a.Base, ok
			}
		}
	}
	return 0, false
}

// cheat sends a registry cheat ("win", "hp=<unit>:<n>", ...); a parse error
// or a rejection is logged.
func (a *App) cheat(s string) {
	msg, err := tea.ParseCheat(s)
	if err == nil {
		err = a.rt.Cheat(msg)
	}
	if err != nil {
		log.Printf("cheat %s: %v", s, err)
	}
}

var debugPanel = color.RGBA{0, 0, 0, 255} // opaque: the sidebar text sits beneath

// drawDebugOverlay lists the bindings and the item cursor in the top-left
// corner, with the renderer's text helpers (ebiten text/v2, as the board).
func (a *App) drawDebugOverlay(screen *ebiten.Image) {
	if !a.debug.on || !a.debug.overlay {
		return
	}
	item := "(none)"
	if items := debugItems(a.rt.Model()); len(items) > 0 {
		item = items[a.debug.cursor%len(items)]
	}
	hovered := a.hoveredUnitID
	if hovered == "" {
		hovered = "(hover a unit)"
	}
	lines := []string{
		"DEBUG (WULFAZ_DEBUG=1)",
		"F1  hide this list",
		"F2  win the fight",
		"F3  hovered unit to 1 HP",
		"F4  hovered unit to full HP",
		"F5/F6  item cursor next/prev",
		"F7  grant item: " + item,
		"hovered: " + hovered,
	}
	const pad, lineH = 6, renderer.FontSize + 4
	w := 0
	for _, l := range lines {
		w = max(w, renderer.MeasureTextWidth(l))
	}
	vector.FillRect(screen, 4, 4, float32(w+2*pad), float32(len(lines)*lineH+2*pad), debugPanel, false)
	for i, l := range lines {
		renderer.DrawText(screen, l, 4+pad, 4+pad+i*lineH)
	}
}
