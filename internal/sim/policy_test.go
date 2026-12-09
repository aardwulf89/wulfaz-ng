package sim

import (
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

func withEnemyHealth(m tea.Model, hp int) tea.Model {
	enemies := tea.DeepCopyUnits(m.Combat.EnemyUnits)
	for i, u := range enemies {
		if a, ok := u.Attributes["health"]; ok {
			attrs := map[string]core.Attribute{}
			for k, v := range u.Attributes {
				attrs[k] = v
			}
			a.Base = hp
			attrs["health"] = a
			enemies[i].Attributes = attrs
			break
		}
	}
	m.Combat.EnemyUnits = enemies
	return m
}

func TestScore_PrefersEnemyDamage(t *testing.T) {
	m := combatAt(t, repoContent(t)).Model()
	if Score(withEnemyHealth(m, 1)) <= Score(withEnemyHealth(m, 5)) {
		t.Error("lower enemy HP must score higher")
	}
}

// The bot decides like a player (J1.13e): it never takes back a lock, a
// selection or an activation, and locks each unit's dice at most once per roll.
func TestGreedy_NoChurn(t *testing.T) {
	c := repoContent(t)
	for seed := int64(1); seed <= 2; seed++ {
		log := Run(c, Config{Seed: seed}, NewGreedy(0))
		if log.Final.Phase != model.PhaseRunEnded {
			t.Fatalf("seed %d: run did not end; violations %+v", seed, log.Violations)
		}
		n := map[string]int{}
		for _, s := range log.Steps {
			n[s.Type]++
		}
		for _, typ := range []string{"DieUnlocked", "UnlockAllDiceRequested", "DieDeselected", "UndoRequested", "EndTurnCanceled"} {
			if n[typ] > 0 {
				t.Errorf("seed %d: %d %s steps", seed, n[typ], typ)
			}
		}
		rolls := log.MsgCounts["RoundStarted"] + log.MsgCounts["RerollRequested"]
		if limit := 5 * rolls; n["DieLockToggled"] > limit {
			t.Errorf("seed %d: %d lock toggles over %d rolls, want at most %d", seed, n["DieLockToggled"], rolls, limit)
		}
	}
}
