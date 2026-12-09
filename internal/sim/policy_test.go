package sim

import (
	"math/rand"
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

// A player who asked to end the turn by mistake cancels when a useful
// activation remains (J1.10: the confirm is the misclick guard).
func TestGreedy_CancelsMistakenEndTurn(t *testing.T) {
	r := combatAt(t, repoContent(t))
	rng := rand.New(rand.NewSource(1))
	g := NewGreedy(0)
	for range 200 {
		m := r.Model()
		acts := tea.Actions(m, 0)
		if _, canSelect := find(acts, "DieSelected"); canSelect && tea.AllPlayerDiceLocked(m.Combat) {
			if i, ok := find(acts, "EndTurnRequested"); ok {
				if next := acts[i].Next(); next.Combat.EndTurnConfirmPending {
					got := tea.Actions(next, 0)
					if k := got[g.Choose(next, got, rng)].Key().Type; k != "EndTurnCanceled" {
						t.Fatalf("bot took %s at a mistaken end-turn prompt, want EndTurnCanceled", k)
					}
					return
				}
			}
		}
		r.Do(acts[g.Choose(m, acts, rng)])
	}
	t.Fatal("no command-phase state with a die to select and an end-turn prompt")
}

// The chaos explorer tours action types (J1.10): when it explores, it takes a
// type it has taken least this run, so rare inputs are covered by
// construction, not by chance; it never explores into RunAbandoned.
func TestExplorer_TakesLeastTakenType(t *testing.T) {
	m := combatAt(t, repoContent(t)).Model()
	acts := tea.Actions(m, 0)
	types := map[string]bool{}
	for _, a := range acts {
		types[a.Key().Type] = true
	}
	if len(types) < 2 {
		t.Fatalf("fixture lists %d action types, need 2", len(types))
	}
	e := NewExplorer(1, NewGreedy(0))
	rng := rand.New(rand.NewSource(1))
	taken := map[string]bool{}
	for range len(types) {
		k := acts[e.Choose(m, acts, rng)].Key().Type
		if taken[k] {
			t.Fatalf("explorer took %s twice before every listed type once (%v)", k, taken)
		}
		if k == "RunAbandoned" {
			t.Fatal("explorer explored into RunAbandoned")
		}
		taken[k] = true
		if len(taken) == len(types) || (len(taken) == len(types)-1 && types["RunAbandoned"]) {
			return
		}
	}
}
