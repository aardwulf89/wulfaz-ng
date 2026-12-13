package app

import (
	"image"
	"slices"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/ui/renderer"
)

// Unit boxes: heroes A, H at x 0..80, enemies e1, e2 at x 200..280; row i
// spans y 120i..120i+112.
var (
	ptA     = image.Pt(40, 20)
	ptH     = image.Pt(40, 140)
	ptE1    = image.Pt(240, 20)
	ptE2    = image.Pt(240, 140)
	ptEmpty = image.Pt(150, 50)
)

// panelCombat: dice use in an active fight; A activated, H selectable, no
// rerolls, nothing selected.
func panelCombat() model.CombatModel {
	return model.CombatModel{
		Phase:       model.CombatActive,
		DicePhase:   model.DicePhasePlayerCommand,
		PlayerUnits: []entity.Unit{alive("A"), alive("H")},
		EnemyUnits:  []entity.Unit{alive("e1"), alive("e2")},
		RolledDice: map[string][]entity.RolledDie{
			"A":  fired(rolled(true, entity.DieDamage), 0),
			"H":  rolled(true, entity.DieDamage),
			"e1": rolled(true, entity.DieDamage),
			"e2": rolled(true, entity.DieDamage),
		},
		ActivatedDice: map[string]bool{"A": true},
		PlayerTargets: map[string]string{},
	}
}

func lockPhase(c *model.CombatModel) { c.RolledDice["H"] = rolled(false, entity.DieDamage) }

// panelBodyPt is a point on stack entry i's panel, off its faces.
func panelBodyPt(i int) image.Point { return image.Pt(430, 370+100*i) }

// facePt is a point on face f of the die panel at stack entry i.
func facePt(i, f int) image.Point { return image.Pt(308+20*f, 308+100*i) }

// panelRegions mirrors the renderer's order: light panels top first (each die
// panel's faces before its body), then the target button, then the unit
// boxes. Closing entries have no regions.
func panelRegions(stack []renderer.LightPanel) []renderer.HitRegion {
	var regions []renderer.HitRegion
	for i, p := range slices.Backward(stack) {
		if p.ClosingAt != 0 {
			continue
		}
		y := 300 + 100*i
		if p.Kind == renderer.PanelDie {
			for f := range 6 {
				regions = append(regions, renderer.HitRegion{Rect: image.Rect(300+20*f, y, 316+20*f, y+16), Type: "panelface", UnitID: p.UnitID, Index: f, DieIndex: -1})
			}
		}
		regions = append(regions, renderer.HitRegion{Rect: image.Rect(300, y, 440, y+80), Type: "lightpanel", UnitID: p.UnitID, Index: i, DieIndex: -1})
	}
	regions = append(regions, renderer.HitRegion{Rect: image.Rect(600, 0, 620, 20), Type: "target", DieIndex: -1})
	for i, id := range []string{"A", "H"} {
		regions = append(regions, renderer.HitRegion{Rect: image.Rect(0, 120*i, 80, 120*i+112), Type: "unit", UnitID: id, DieIndex: -1})
	}
	for i, id := range []string{"e1", "e2"} {
		regions = append(regions, renderer.HitRegion{Rect: image.Rect(200, 120*i, 280, 120*i+112), Type: "unit", UnitID: id, DieIndex: -1})
	}
	return regions
}

func exp(id string) renderer.LightPanel {
	return renderer.LightPanel{Kind: renderer.PanelExplanation, UnitID: id, FaceIndex: -1}
}

func expFace(id string, f int) renderer.LightPanel {
	return renderer.LightPanel{Kind: renderer.PanelExplanation, UnitID: id, FaceIndex: f}
}

func diePanel(id string) renderer.LightPanel {
	return renderer.LightPanel{Kind: renderer.PanelDie, UnitID: id, FaceIndex: -1}
}

func TestPanelClick(t *testing.T) {
	var (
		none      = panelAction{}
		closeAll  = panelAction{Kind: actCloseAll}
		closeTop  = panelAction{Kind: actCloseTop}
		openExpE1 = panelAction{Kind: actOpenExplanation, UnitID: "e1"}
	)
	tests := []struct {
		name         string
		setup        func(c *model.CombatModel)
		stack        []renderer.LightPanel
		pt           image.Point
		right        bool
		want         panelAction
		wantConsumed bool
	}{
		{name: "enemy opens explanation, lock phase", setup: lockPhase, pt: ptE1, want: openExpE1, wantConsumed: true},
		{name: "enemy opens explanation, dice use", pt: ptE1, want: openExpE1, wantConsumed: true},
		{name: "same enemy closes", stack: []renderer.LightPanel{exp("e1")}, pt: ptE1, want: closeAll, wantConsumed: true},
		{name: "other enemy swaps", stack: []renderer.LightPanel{exp("e1")}, pt: ptE2, want: panelAction{Kind: actOpenExplanation, UnitID: "e2"}, wantConsumed: true},
		{name: "enemy over hero die panel", stack: []renderer.LightPanel{diePanel("A")}, pt: ptE1, want: openExpE1, wantConsumed: true},
		{name: "same enemy die panel closes", stack: []renderer.LightPanel{diePanel("e1")}, pt: ptE1, want: closeAll, wantConsumed: true},
		{name: "enemy with selection", setup: func(c *model.CombatModel) { c.SelectedUnitID = "H" }, pt: ptE1, want: none},
		{name: "enemy with spell", setup: func(c *model.CombatModel) { c.SelectedSpell = model.SpellBurst }, pt: ptE1, want: none},
		{name: "enemy in preview", setup: func(c *model.CombatModel) { c.DicePhase = model.DicePhasePreview }, pt: ptE1, want: openExpE1, wantConsumed: true},
		{name: "dead enemy does nothing", setup: func(c *model.CombatModel) { c.EnemyUnits[0] = dead("e1") }, stack: []renderer.LightPanel{exp("e2")}, pt: ptE1, want: none, wantConsumed: true},
		{name: "dead enemy in execution does not continue", setup: func(c *model.CombatModel) { c.DicePhase = model.DicePhaseExecution; c.EnemyUnits[0] = dead("e1") }, pt: ptE1, want: none, wantConsumed: true},
		{name: "hero lock phase, no panel", setup: lockPhase, pt: ptH, want: none},
		{name: "hero lock phase, panel open", setup: lockPhase, stack: []renderer.LightPanel{exp("e1")}, pt: ptH, want: closeAll, wantConsumed: true},
		{name: "selectable hero dice use", pt: ptH, want: none},
		{name: "mana hero dice use", setup: func(c *model.CombatModel) { c.RolledDice["H"] = rolled(true, entity.DieMana) }, pt: ptH, want: none},
		{name: "activated hero dice use", pt: ptA, want: panelAction{Kind: actOpenDie, UnitID: "A"}, wantConsumed: true},
		{name: "blank hero dice use", setup: func(c *model.CombatModel) { c.RolledDice["H"] = rolled(true, entity.DieBlank) }, pt: ptH, want: panelAction{Kind: actOpenDie, UnitID: "H"}, wantConsumed: true},
		{name: "activated hero, own panel open", stack: []renderer.LightPanel{diePanel("A")}, pt: ptA, want: closeAll, wantConsumed: true},
		{name: "preview hero left with no panel goes to the lock", setup: func(c *model.CombatModel) { c.DicePhase = model.DicePhasePreview; lockPhase(c) }, pt: ptH, want: none},
		{name: "preview hero left with a panel open closes it", setup: func(c *model.CombatModel) { c.DicePhase = model.DicePhasePreview; lockPhase(c) }, stack: []renderer.LightPanel{exp("e1")}, pt: ptH, want: closeAll, wantConsumed: true},
		{name: "hero in execution", setup: func(c *model.CombatModel) { c.DicePhase = model.DicePhaseExecution }, pt: ptH, want: panelAction{Kind: actOpenDie, UnitID: "H"}, wantConsumed: true},
		{name: "hero in round end", setup: func(c *model.CombatModel) { c.DicePhase = model.DicePhaseRoundEnd }, pt: ptH, want: panelAction{Kind: actOpenDie, UnitID: "H"}, wantConsumed: true},
		{name: "empty board, panel open", stack: []renderer.LightPanel{exp("e1")}, pt: ptEmpty, want: closeAll, wantConsumed: true},
		{name: "empty board, nothing open", pt: ptEmpty, want: none},
		{name: "empty board, only a closing panel", stack: []renderer.LightPanel{{Kind: renderer.PanelDie, UnitID: "A", FaceIndex: -1, ClosingAt: 1}}, pt: ptEmpty, want: none},
		{name: "on panel", stack: []renderer.LightPanel{diePanel("e1"), expFace("e1", 2)}, pt: panelBodyPt(1), want: closeTop, wantConsumed: true},
		{name: "on die panel body", stack: []renderer.LightPanel{diePanel("e1")}, pt: panelBodyPt(0), want: closeAll, wantConsumed: true},
		{name: "panel face", stack: []renderer.LightPanel{diePanel("e1")}, pt: facePt(0, 2), want: panelAction{Kind: actToggleFace, UnitID: "e1", Face: 2}, wantConsumed: true},
		{name: "target button not consumed", stack: []renderer.LightPanel{exp("e1")}, pt: image.Pt(610, 10), want: none},
		{name: "right on enemy", pt: ptE1, right: true, want: panelAction{Kind: actOpenDie, UnitID: "e1"}, wantConsumed: true},
		{name: "right on own die panel unit", stack: []renderer.LightPanel{diePanel("e1")}, pt: ptE1, right: true, want: closeAll, wantConsumed: true},
		{name: "right on enemy with its explanation open", stack: []renderer.LightPanel{exp("e1")}, pt: ptE1, right: true, want: panelAction{Kind: actOpenDie, UnitID: "e1"}, wantConsumed: true},
		{name: "right with selection", setup: func(c *model.CombatModel) { c.SelectedUnitID = "H" }, pt: ptE1, right: true, want: none},
		{name: "right unlock applies", setup: func(c *model.CombatModel) { c.RerollsRemaining = 1 }, pt: ptH, right: true, want: none},
		{name: "right on activated hero", setup: func(c *model.CombatModel) { c.RerollsRemaining = 1 }, pt: ptA, right: true, want: panelAction{Kind: actOpenDie, UnitID: "A"}, wantConsumed: true},
		{name: "right on hero in preview", setup: func(c *model.CombatModel) { c.DicePhase = model.DicePhasePreview }, pt: ptH, right: true, want: panelAction{Kind: actOpenDie, UnitID: "H"}, wantConsumed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			if tt.setup != nil {
				tt.setup(&combat)
			}
			got, consumed := panelClick(panelRegions(tt.stack), tt.pt, combat, tt.stack, tt.right)
			if consumed != tt.wantConsumed {
				t.Fatalf("consumed = %v, want %v (action %+v)", consumed, tt.wantConsumed, got)
			}
			if consumed && got != tt.want {
				t.Errorf("action = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// The first region under the point wins: a panel drawn over the target
// button takes the click, and a panel over a unit hides the unit.
func TestPanelClick_PanelOverButtonAndUnit(t *testing.T) {
	stack := []renderer.LightPanel{exp("e1")}
	over := image.Rect(0, 0, 700, 700)
	regions := []renderer.HitRegion{
		{Rect: over, Type: "lightpanel", UnitID: "e1", Index: 0, DieIndex: -1},
		{Rect: over, Type: "target", DieIndex: -1},
		{Rect: over, Type: "unit", UnitID: "e2", DieIndex: -1},
	}
	got, consumed := panelClick(regions, image.Pt(10, 10), panelCombat(), stack, false)
	if !consumed || got != (panelAction{Kind: actCloseTop}) {
		t.Errorf("got %+v, %v; want closeTop, consumed", got, consumed)
	}
	if targetRegionAt(regions, image.Pt(10, 10)) {
		t.Error("targetRegionAt under a panel: want false")
	}
}

// openPanels is the stack without closing entries.
func openPanels(p *lightPanels) []renderer.LightPanel {
	var out []renderer.LightPanel
	for _, lp := range p.stack {
		if lp.ClosingAt == 0 {
			out = append(out, lp)
		}
	}
	return out
}

func assertPanels(t *testing.T, p *lightPanels, want ...renderer.LightPanel) {
	t.Helper()
	got := openPanels(p)
	if len(got) != len(want) {
		t.Fatalf("open panels = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].Kind != want[i].Kind || got[i].UnitID != want[i].UnitID || got[i].FaceIndex != want[i].FaceIndex {
			t.Fatalf("open panels = %+v, want %+v", got, want)
		}
	}
}

func assertStrength(t *testing.T, in *intentState, now int64, id string, want float32) {
	t.Helper()
	if got := in.strengths(now)[id]; got != want {
		t.Errorf("strength %s = %v, want %v", id, got, want)
	}
}

func TestLightPanels_Apply(t *testing.T) {
	const now = int64(1_000_000_000)
	var p lightPanels
	in := newIntentState()

	p.apply(panelAction{Kind: actOpenExplanation, UnitID: "e1"}, in, now)
	assertPanels(t, &p, exp("e1"))
	assertStrength(t, in, now, "e1", 1)

	p.apply(panelAction{Kind: actOpenDie, UnitID: "H"}, in, now)
	assertPanels(t, &p, diePanel("H"))
	assertStrength(t, in, now, "e1", 0)
	assertStrength(t, in, now, "H", 1)
	if got := p.stack[len(p.stack)-1].OpenedAt; got != now {
		t.Errorf("die panel OpenedAt = %d, want %d", got, now)
	}

	p.apply(panelAction{Kind: actToggleFace, UnitID: "H", Face: 2}, in, now)
	assertPanels(t, &p, diePanel("H"), expFace("H", 2))

	p.apply(panelAction{Kind: actCloseTop}, in, now)
	assertPanels(t, &p, diePanel("H"))
	assertStrength(t, in, now, "H", 1)

	p.apply(panelAction{Kind: actCloseAll}, in, now)
	assertPanels(t, &p)
	assertStrength(t, in, now, "H", 0)
}

// Closing an explanation with no die panel under it turns every arrow off,
// landing fades included.
func TestLightPanels_CloseExplanationAllOff(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	in.observe(1, intentCombat(), 0)
	p.apply(panelAction{Kind: actOpenExplanation, UnitID: "e1"}, in, 0)
	p.apply(panelAction{Kind: actCloseTop}, in, 0)
	assertPanels(t, &p)
	if got := in.strengths(0); len(got) != 0 {
		t.Errorf("strengths = %v, want none", got)
	}
}

// A die panel's close keeps only that unit's arrows off; others keep theirs.
func TestLightPanels_CloseDieOffOnlyThatUnit(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	in.observe(1, intentCombat(), 0)
	p.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, in, 0)
	p.apply(panelAction{Kind: actCloseAll}, in, 0)
	assertStrength(t, in, 0, "A", 0)
	assertStrength(t, in, 0, "e1", 1)
}

// While a hold is on, closing a hero's die panel leaves that hero lit; the
// hold's release turns it off.
func TestLightPanels_CloseDieDuringHoldKeepsHeroLit(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	combat := intentCombat()
	in.setHold(true, combat)
	p.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, in, 0)
	in.setHold(true, combat)
	p.apply(panelAction{Kind: actCloseAll}, in, 0)
	in.setHold(true, combat)
	assertStrength(t, in, 0, "A", 1)
	assertStrength(t, in, 0, "H", 1)
	in.setHold(false, combat)
	assertStrength(t, in, 0, "A", 0)
	assertStrength(t, in, 0, "H", 0)
}

func TestLightPanels_ToggleFace(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	p.apply(panelAction{Kind: actOpenDie, UnitID: "e1"}, in, 0)
	p.apply(panelAction{Kind: actToggleFace, UnitID: "e1", Face: 1}, in, 0)
	p.apply(panelAction{Kind: actToggleFace, UnitID: "e1", Face: 3}, in, 0)
	assertPanels(t, &p, diePanel("e1"), expFace("e1", 3))
	p.apply(panelAction{Kind: actToggleFace, UnitID: "e1", Face: 3}, in, 0)
	assertPanels(t, &p, diePanel("e1"))
	assertStrength(t, in, 0, "e1", 1)
}

// A closing die panel stays in the stack for its 300 ms animation, then goes.
func TestLightPanels_ClosingDiePanelLingers(t *testing.T) {
	const ms = int64(1_000_000)
	var p lightPanels
	in := newIntentState()
	combat := panelCombat()
	p.prune(1, combat, in, 0)
	p.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, in, 0)
	p.apply(panelAction{Kind: actCloseAll}, in, 10*ms)
	p.prune(1, combat, in, 309*ms)
	if len(p.stack) != 1 || p.stack[0].ClosingAt != 10*ms {
		t.Fatalf("stack at 299 ms into the close = %+v, want the closing die panel", p.stack)
	}
	p.prune(1, combat, in, 310*ms)
	if len(p.stack) != 0 {
		t.Errorf("stack after the close = %+v, want empty", p.stack)
	}
}

func TestLightPanels_PruneDeadUnit(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	combat := panelCombat()
	p.prune(1, combat, in, 0)
	p.apply(panelAction{Kind: actOpenExplanation, UnitID: "e1"}, in, 0)
	combat.EnemyUnits[0] = dead("e1")
	p.prune(1, combat, in, 0)
	if len(p.stack) != 0 {
		t.Errorf("stack = %+v, want empty", p.stack)
	}
	assertStrength(t, in, 0, "e1", 0)
}

func TestLightPanels_PruneOnNewFight(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	combat := panelCombat()
	p.prune(1, combat, in, 0)
	p.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, in, 0)
	p.prune(2, combat, in, 0)
	if len(p.stack) != 0 {
		t.Errorf("stack = %+v, want empty", p.stack)
	}
	assertStrength(t, in, 0, "A", 0)
}

// A new round closes every panel (spec P); the first prune of a fight only
// records the round.
func TestLightPanels_PruneOnNewRound(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	combat := panelCombat()
	combat.Round = 3
	p.prune(1, combat, in, 0)
	p.apply(panelAction{Kind: actOpenDie, UnitID: "H"}, in, 0)
	p.prune(1, combat, in, 0)
	assertPanels(t, &p, diePanel("H"))
	combat.Round = 4
	p.prune(1, combat, in, 0)
	if got := openPanels(&p); len(got) != 0 {
		t.Errorf("open panels after round change = %+v, want none", got)
	}
}

// A unit's death closes only its own panels: another unit's panel that is
// still closing stays as it is (spec P, Unit death).
func TestLightPanels_PruneDeadUnitKeepsOthersClosing(t *testing.T) {
	const ms = int64(1_000_000)
	var p lightPanels
	in := newIntentState()
	combat := panelCombat()
	p.prune(1, combat, in, 0)
	p.apply(panelAction{Kind: actOpenDie, UnitID: "H"}, in, 0)
	p.apply(panelAction{Kind: actOpenExplanation, UnitID: "e1"}, in, 10*ms) // H's panel starts closing at 10 ms
	combat.EnemyUnits[0] = dead("e1")
	p.prune(1, combat, in, 20*ms)
	if len(p.stack) != 1 || p.stack[0].UnitID != "H" || p.stack[0].ClosingAt != 10*ms {
		t.Errorf("stack = %+v, want only H's panel, still closing from 10 ms", p.stack)
	}
}

func TestLightPanels_PruneOnResolve(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	combat := panelCombat()
	p.prune(1, combat, in, 0)
	p.apply(panelAction{Kind: actOpenExplanation, UnitID: "e1"}, in, 0)
	combat.Phase = model.CombatResolved
	p.prune(1, combat, in, 0)
	assertPanels(t, &p)
	assertStrength(t, in, 0, "e1", 0)
}

func TestLightPanels_SelectionCloses(t *testing.T) {
	tests := []struct {
		name   string
		change func(c *model.CombatModel)
		closes bool
	}{
		{name: "die selected", change: func(c *model.CombatModel) { c.SelectedUnitID = "H" }, closes: true},
		{name: "spell selected", change: func(c *model.CombatModel) { c.SelectedSpell = model.SpellBurst }, closes: true},
		{name: "mana die used", change: func(c *model.CombatModel) { c.ActivatedDice["H"] = true }, closes: true},
		{name: "nothing changed", change: func(*model.CombatModel) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p lightPanels
			in := newIntentState()
			combat := panelCombat()
			p.prune(1, combat, in, 0)
			p.apply(panelAction{Kind: actOpenExplanation, UnitID: "e1"}, in, 0)
			tt.change(&combat)
			p.prune(1, combat, in, 0)
			if open := len(openPanels(&p)) > 0; open == tt.closes {
				t.Errorf("panels open = %v, want %v", open, !tt.closes)
			}
		})
	}
}

// Only a change of selection closes panels; one that stays put does not.
func TestLightPanels_SameSelectionKeepsPanels(t *testing.T) {
	var p lightPanels
	in := newIntentState()
	combat := panelCombat()
	combat.SelectedUnitID = "H"
	p.prune(1, combat, in, 0)
	p.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, in, 0)
	p.prune(1, combat, in, 0)
	assertPanels(t, &p, diePanel("A"))
}

func TestCombatKeysText(t *testing.T) {
	if got := combatKeysText(model.CombatModel{Phase: model.CombatActive}); got != "ESC=Close/Pause  TAB=Targeting" {
		t.Errorf("active: %q", got)
	}
	if got := combatKeysText(model.CombatModel{Phase: model.CombatPaused}); got != "ESC=Resume  UP/DN  L/R" {
		t.Errorf("paused: %q", got)
	}
}
