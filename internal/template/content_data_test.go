package template

import (
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
)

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

// face is a die face for the role table: t is "D", "S", "H" or "-" (blank).
func face(t string, v int) entity.DieFace {
	switch t {
	case "D":
		return entity.DieFace{Type: entity.DieDamage, Value: v}
	case "S":
		return entity.DieFace{Type: entity.DieShield, Value: v}
	case "H":
		return entity.DieFace{Type: entity.DieHeal, Value: v}
	}
	return entity.DieFace{Type: entity.DieBlank}
}

// TestRealContent_RoleTemplates pins the five level-1 role templates (spec E Q3).
func TestRealContent_RoleTemplates(t *testing.T) {
	blank := face("-", 0)
	dmg := []entity.DieFace{face("D", 1), face("D", 2), face("D", 2), face("D", 3), blank, blank}
	gun := []entity.DieFace{face("D", 2), face("D", 3), face("D", 4), blank, blank, blank}
	low := []entity.DieFace{face("D", 1), face("D", 1), face("D", 2), face("D", 2), blank, blank}
	want := map[string][2][]entity.DieFace{
		"brawler":  {dmg, dmg},
		"gunner":   {gun, gun},
		"guardian": {{face("S", 1), face("S", 2), face("S", 2), face("S", 3), blank, blank}, low},
		"medic":    {{face("H", 1), face("H", 2), face("H", 2), face("H", 3), blank, blank}, low},
		"vanguard": {dmg, {face("S", 1), face("S", 1), face("S", 2), face("S", 2), blank, blank}},
	}
	reg := loadRealContent(t)
	for id, dice := range want {
		u, ok := reg.GetUnit(id)
		if !ok {
			t.Errorf("%s: missing", id)
			continue
		}
		if !core.HasTag(u.Tags, "mech") || !core.HasTag(u.Tags, "medium") || u.IsCommand() {
			t.Errorf("%s: tags = %v, want mech, medium", id, u.Tags)
		}
		for attr, v := range map[string]int{"combat_width": 2, "health": 8, "max_health": 8, "shields": 0} {
			if a, has := u.Attributes[attr]; !has || a.Base != v {
				t.Errorf("%s: %s = %+v, want %d", id, attr, a, v)
			}
		}
		if len(u.Dice) != 2 {
			t.Errorf("%s: %d dice, want 2", id, len(u.Dice))
			continue
		}
		for i, d := range u.Dice {
			if len(d.Faces) != 6 {
				t.Errorf("%s die %d: %d faces, want 6", id, i, len(d.Faces))
				continue
			}
			for j, f := range d.Faces {
				if f.Type != dice[i][j].Type || (f.Type != entity.DieBlank && f.Value != dice[i][j].Value) {
					t.Errorf("%s die %d face %d = %+v, want %+v", id, i, j, f, dice[i][j])
				}
			}
		}
	}
}
