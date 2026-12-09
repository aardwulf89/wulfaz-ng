package sim

import (
	"math/rand"
	"reflect"
	"testing"

	"wulfaz/internal/core"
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

// The bot never steps back into a state it has seen this fight: after
// locking A, unlocking A again would return to the visited start.
func TestGreedy_AvoidsVisited(t *testing.T) {
	r := combatAt(t, repoContent(t))
	start := r.Model()
	var lockA tea.Action
	for _, a := range tea.Actions(start, 0) {
		if a.Key().Type == "DieLockToggled" {
			lockA = a
			break
		}
	}
	if lockA.Key().Type == "" {
		t.Fatal("no lock action at the start of the turn")
	}
	for seed := int64(0); seed < 30; seed++ {
		g := NewGreedy(0)
		rng := rand.New(rand.NewSource(seed))
		g.Choose(start, []tea.Action{lockA}, rng) // visits start
		rr := tea.NewRuntime(start)
		rr.Do(lockA)
		locked := rr.Model()
		acts := tea.Actions(locked, 0)
		i := g.Choose(locked, acts, rng)
		next := tea.NewRuntime(locked)
		next.Do(acts[i])
		if reflect.DeepEqual(next.Model(), start) {
			t.Fatalf("seed %d: bot returned to the visited start via %s", seed, acts[i].Label())
		}
	}
}
