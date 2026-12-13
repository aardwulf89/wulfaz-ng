package app

import (
	"image"
	"strings"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
	"wulfaz/ui/renderer"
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
// count of the last campaign's fight 1, or its first impacts play no sound.
func TestStartCampaign_ResetsImpactTracker(t *testing.T) {
	a := &App{rt: tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseMenu}), registry: testRegistry(t)}
	a.impacts = impactTracker{fight: 1, lastSeq: 40}
	a.startCampaign()
	if a.impacts != (impactTracker{}) {
		t.Errorf("impacts = %+v after startCampaign, want reset", a.impacts)
	}
	if a.rt.Model().Phase != model.PhaseHub {
		t.Errorf("phase = %d, want the hub", a.rt.Model().Phase)
	}
}

// The N1.4 smoke path through the App's own dispatch, on the shipped
// content: title → hub (5 zone cards, 1 open) → Borderlands → abandon →
// results (ABANDONED) → hub.
func TestCampaignSmoke_HubAbandonResults(t *testing.T) {
	a := &App{rt: tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseMenu}), registry: testRegistry(t)}
	a.startCampaign()
	m := a.rt.Model()
	if m.Phase != model.PhaseHub {
		t.Fatalf("phase = %d after start, want the hub", m.Phase)
	}
	p := renderer.PartyLayout(image.Rect(224, 30, 1344, 690), m.PlayerRoster, renderer.StripCards(m))
	var open []int
	for _, r := range renderer.PartyRegions(p, m, 0) {
		if r.Type == "card" {
			open = append(open, r.Index)
		}
	}
	if len(p.Cards) != 5 || len(open) != 1 || open[0] != 0 {
		t.Fatalf("hub: %d cards, open %v; want 5 cards, only card 0 open", len(p.Cards), open)
	}
	k, ok := choiceKey(m, 0)
	if !ok || !a.do(k) {
		t.Fatalf("zone card 0 (%#v) not taken", k)
	}
	if m = a.rt.Model(); m.Phase != model.PhaseInterCombat || m.Campaign.ZoneID != "marches" {
		t.Fatalf("after zone 0: phase %d zone %q, want the Borderlands fight card", m.Phase, m.Campaign.ZoneID)
	}
	for _, k := range []tea.ActionKey{
		tea.KeyFor[model.MenuOpened](tea.ActionKey{}),
		tea.KeyFor[model.AbandonRequested](tea.ActionKey{}),
		tea.KeyFor[model.ExpeditionAbandoned](tea.ActionKey{}),
	} {
		if !a.do(k) {
			t.Fatalf("%s between fights not taken", k.Type)
		}
	}
	m = a.rt.Model()
	if m.Phase != model.PhaseExpeditionEnded {
		t.Fatalf("phase = %d after abandon, want results", m.Phase)
	}
	if got := renderer.ExpeditionResultLines(m); len(got) == 0 || !strings.HasPrefix(got[0], "ABANDONED") {
		t.Errorf("results lines = %q, want ABANDONED first", got)
	}
	if !a.do(tea.KeyFor[model.ResultsClosed](tea.ActionKey{})) || a.rt.Model().Phase != model.PhaseHub {
		t.Errorf("phase = %d after closing results, want the hub", a.rt.Model().Phase)
	}
}
