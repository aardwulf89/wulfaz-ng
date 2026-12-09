package app

import (
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

func TestNextSeed(t *testing.T) {
	t.Setenv("WULFAZ_SEED", "42")
	if got := nextSeed(); got != 42 {
		t.Errorf("WULFAZ_SEED=42: nextSeed() = %d, want 42", got)
	}
	t.Setenv("WULFAZ_SEED", "x")
	if got := nextSeed(); got == 0 {
		t.Error("WULFAZ_SEED=x: nextSeed() = 0, want the clock fallback")
	}
	t.Setenv("WULFAZ_SEED", "")
	if got := nextSeed(); got == 0 {
		t.Error("WULFAZ_SEED unset: nextSeed() = 0, want the clock fallback")
	}
}

// testRegistry loads the shipped templates, as app.New does.
func testRegistry(t *testing.T) *template.Registry {
	t.Helper()
	reg := template.NewRegistry()
	for dir, load := range map[string]func(string, *template.Registry) error{
		"units":      template.LoadUnitsFromDir,
		"items":      template.LoadItemsFromDir,
		"encounters": template.LoadEncountersFromDir,
		"routes":     template.LoadRoutesFromDir,
	} {
		if err := load("../../data/templates/"+dir, reg); err != nil {
			t.Fatalf("load %s: %v", dir, err)
		}
	}
	return reg
}

// Final review Important 1: a new run's fight 1 must not inherit the impact
// count of the last run's fight 1, or its first impacts play no sound.
func TestStartRun_ResetsImpactTracker(t *testing.T) {
	a := &App{rt: tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseMenu}), registry: testRegistry(t)}
	a.impacts = impactTracker{fight: 1, lastSeq: 40}
	a.startRun()
	if a.impacts != (impactTracker{}) {
		t.Errorf("impacts = %+v after startRun, want reset", a.impacts)
	}
	if a.rt.Model().Phase != model.PhaseInterCombat {
		t.Errorf("phase = %d, want the fight-1 card", a.rt.Model().Phase)
	}
}
