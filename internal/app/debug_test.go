package app

import (
	"reflect"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"

	"github.com/hajimehoshi/ebiten/v2"
)

func debugUnit(id string, hp, top int) entity.Unit {
	return entity.Unit{ID: id, Attributes: map[string]core.Attribute{
		"health": {Base: hp}, "max_health": {Base: top},
	}}
}

func debugModel() tea.Model {
	return tea.Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Content: template.Content{Items: map[string]template.ItemTemplate{"b_item": {}, "a_item": {}}},
		Combat: model.CombatModel{
			Phase:       model.CombatActive,
			PlayerUnits: []entity.Unit{debugUnit("p1", 4, 9)},
			EnemyUnits:  []entity.Unit{debugUnit("e1", 7, 7)},
		},
	}
}

func TestDebug_DisabledByDefault(t *testing.T) {
	t.Setenv("WULFAZ_DEBUG", "")
	a := &App{rt: tea.NewRuntime(debugModel()), debug: newDebug()}
	before := a.rt.Model()
	for _, k := range []ebiten.Key{ebiten.KeyF1, ebiten.KeyF2, ebiten.KeyF3, ebiten.KeyF4, ebiten.KeyF5, ebiten.KeyF7} {
		a.hoveredUnitID = "e1"
		a.debugKey(k)
	}
	if !reflect.DeepEqual(a.rt.Model(), before) || a.debug.overlay {
		t.Error("debug keys acted with WULFAZ_DEBUG unset")
	}
}

func TestDebugCheat_UsesRegistry(t *testing.T) {
	m := debugModel()
	got, ok := debugAction(ebiten.KeyF3, m, "p1", 0)
	if !ok || got != "hp=p1:1" {
		t.Fatalf("F3 = %q, %v; want hp=p1:1", got, ok)
	}
	msg, err := tea.ParseCheat(got)
	if err != nil || !reflect.DeepEqual(msg, model.HealthSet{UnitID: "p1", HP: 1}) {
		t.Errorf("ParseCheat(%q) = %#v, %v; want HealthSet", got, msg, err)
	}
	for _, c := range []struct {
		key    ebiten.Key
		hover  string
		cursor int
		want   string
		wantOK bool
	}{
		{ebiten.KeyF2, "", 0, "win", true},
		{ebiten.KeyF4, "p1", 0, "hp=p1:9", true},
		{ebiten.KeyF3, "", 0, "", false}, // nothing hovered
		{ebiten.KeyF7, "", 0, "item=a_item", true},
		{ebiten.KeyF7, "", 3, "item=b_item", true}, // the cursor wraps
		{ebiten.KeyF9, "p1", 0, "", false},
	} {
		got, ok := debugAction(c.key, m, c.hover, c.cursor)
		if got != c.want || ok != c.wantOK {
			t.Errorf("debugAction(%v, %q, %d) = %q, %v; want %q, %v", c.key, c.hover, c.cursor, got, ok, c.want, c.wantOK)
		}
	}
}

func TestDebug_EnabledSendsCheat(t *testing.T) {
	t.Setenv("WULFAZ_DEBUG", "1")
	a := &App{rt: tea.NewRuntime(debugModel()), debug: newDebug()}
	a.hoveredUnitID = "p1"
	a.debugKey(ebiten.KeyF3)
	if hp := a.rt.Model().Combat.PlayerUnits[0].Attributes["health"].Base; hp != 1 {
		t.Errorf("F3 left p1 at %d HP, want 1", hp)
	}
	a.debugKey(ebiten.KeyF6) // cursor back one, wrapping to b_item
	if a.debug.cursor != 1 {
		t.Errorf("cursor %d after F6, want 1 (wrapped)", a.debug.cursor)
	}
	a.debugKey(ebiten.KeyF1)
	if !a.debug.overlay {
		t.Error("F1 did not show the overlay")
	}
}
