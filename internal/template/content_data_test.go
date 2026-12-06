package template

import "testing"

// loadRealContent loads the shipped templates from data/templates.
func loadRealContent(t *testing.T) *Registry {
	t.Helper()
	reg := NewRegistry()
	if err := LoadUnitsFromDir("../../data/templates/units", reg); err != nil {
		t.Fatalf("units: %v", err)
	}
	if err := LoadEncountersFromDir("../../data/templates/encounters", reg); err != nil {
		t.Fatalf("encounters: %v", err)
	}
	if err := LoadEventsFromDir("../../data/templates/events", reg); err != nil {
		t.Fatalf("events: %v", err)
	}
	return reg
}

func TestRealContent(t *testing.T) {
	reg := loadRealContent(t)
	if err := ValidateContent(reg); err != nil {
		t.Fatalf("ValidateContent: %v", err)
	}
	snap := reg.Snapshot()

	tiers := map[string]int{}
	for _, e := range snap.Encounters {
		tiers[e.Tier]++
	}
	for _, tier := range []string{TierEasy, TierMedium, TierHard} {
		if tiers[tier] != 2 {
			t.Errorf("tier %s: want 2 encounters, got %d", tier, tiers[tier])
		}
	}

	if len(snap.Events) != 6 {
		t.Errorf("want 6 events, got %d", len(snap.Events))
	}
	kinds := map[string]int{}
	for _, e := range snap.Events {
		kinds[e.Effect.Kind]++
	}
	for _, k := range []string{EffectRepair, EffectRecruit, EffectUpgradeDie} {
		if kinds[k] != 2 {
			t.Errorf("kind %s: want 2 events, got %d", k, kinds[k])
		}
	}

	heavy, ok := reg.GetEncounter("heavy_lance")
	if !ok || heavy.Name != "Heavy Lance" || heavy.Tier != TierHard ||
		len(heavy.Units) != 3 || heavy.Units[0] != "large_mech" || heavy.Command != "enemy_command" {
		t.Errorf("heavy_lance mismatch: %+v", heavy)
	}
	tune, ok := reg.GetEvent("tune_actuators")
	if !ok || tune.Description != "+1 to a die face" || tune.Effect.Amount != 1 {
		t.Errorf("tune_actuators mismatch: %+v", tune)
	}

	for _, id := range []string{"player_command", "enemy_command"} {
		u, ok := reg.GetUnit(id)
		if !ok {
			t.Errorf("%s missing", id)
			continue
		}
		for _, attr := range []string{"health", "max_health", "shields"} {
			if _, has := u.Attributes[attr]; has {
				t.Errorf("%s: commander has %s, want none (spec E Q1)", id, attr)
			}
		}
		if len(u.Dice) != 1 {
			t.Errorf("%s: want 1 die, got %d", id, len(u.Dice))
		}
	}
}
