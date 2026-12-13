package sim

import (
	"maps"
	"math/rand"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

func withEnemyHealth(m tea.Model, hp int) tea.Model {
	enemies := tea.DeepCopyUnits(m.Combat.EnemyUnits)
	for i, u := range enemies {
		if a, ok := u.Attributes["health"]; ok {
			attrs := map[string]core.Attribute{}
			maps.Copy(attrs, u.Attributes)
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
		if log.Final.Phase != model.PhaseCampaignWon {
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
// construction, not by chance; it never explores into ExpeditionAbandoned.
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
		if k == "ExpeditionAbandoned" {
			t.Fatal("explorer explored into ExpeditionAbandoned")
		}
		taken[k] = true
		if len(taken) == len(types) || (len(taken) == len(types)-1 && types["ExpeditionAbandoned"]) {
			return
		}
	}
}

// diceUse is the first fight at dice use: every player die locked, the first
// player unit with dice showing mana 2 when mana is set.
func diceUse(t *testing.T, mana bool) tea.Model {
	t.Helper()
	m := combatAt(t, repoContent(t)).Model()
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	first := ""
	for _, u := range m.Combat.PlayerUnits {
		rd, ok := m.Combat.RolledDice[u.ID]
		if !ok {
			continue
		}
		rd.Locked = true
		m.Combat.RolledDice[u.ID] = rd
		if first == "" {
			first = u.ID
		}
	}
	if mana {
		rd := m.Combat.RolledDice[first]
		rd.Faces = []entity.DieFace{{Type: entity.DieMana, Value: 2}}
		rd.FaceIndex = 0
		m.Combat.RolledDice[first] = rd
	}
	return m
}

func choose(m tea.Model) tea.Action {
	acts := tea.Actions(m, 0)
	return acts[NewGreedy(0).Choose(m, acts, rand.New(rand.NewSource(1)))]
}

func TestGreedy_UsesManaDieFirst(t *testing.T) {
	if k := choose(diceUse(t, true)).Key(); k.Type != "ManaDieUsed" {
		t.Errorf("bot took %s, want ManaDieUsed", k.Type)
	}
}

func TestGreedy_CastsBurstWhenAffordable(t *testing.T) {
	m := diceUse(t, false)
	m.Combat.ActivatedDice = map[string]bool{}
	for id, rd := range m.Combat.RolledDice {
		rd.Fired = true
		m.Combat.RolledDice[id] = rd
		m.Combat.ActivatedDice[id] = true
	}
	m.Combat.Mana = 2
	a := choose(m)
	if a.Key().Type != "SpellSelected" {
		t.Fatalf("bot took %s, want SpellSelected", a.Key().Type)
	}
	b := choose(a.Next())
	if k := b.Key(); k.Type != "SpellCast" || !a.Next().Combat.IsEnemyUnit(k.Target) {
		t.Errorf("bot took %s on %q, want SpellCast on an enemy", k.Type, k.Target)
	}
}

// hubOf is the hub of c with route a; b, c need a; d needs b or c, with
// cleared marked cleared and zone as the last expedition's zone.
func hubOf(t *testing.T, cleared map[string]bool, zone string) tea.Model {
	t.Helper()
	c := repoContent(t)
	c.Route = template.Route{ID: "t", Zones: []template.Zone{
		{ID: "a", Name: "A", Fights: 1},
		{ID: "b", Name: "B", Fights: 1, Requires: []string{"a"}},
		{ID: "c", Name: "C", Fights: 1, Requires: []string{"a"}},
		{ID: "d", Name: "D", Fights: 1, Requires: []string{"b", "c"}, AnyOf: true},
	}}
	roster, err := tea.StartingRoster(c)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := tea.Model{Version: 1, Phase: model.PhaseMenu}.Update(model.CampaignStarted{Seed: 1, Content: c, Roster: roster})
	m.Campaign.Cleared = cleared
	m.Campaign.ZoneID = zone
	return m
}

func pickedZone(t *testing.T, m tea.Model, seed int64) string {
	t.Helper()
	acts := tea.Actions(m, 0)
	i := pickZone(m, acts, rand.New(rand.NewSource(seed)))
	if i < 0 {
		return ""
	}
	if acts[i].Key().Type != "ZoneSelected" {
		t.Fatalf("pickZone chose %s, want a ZoneSelected", acts[i].Label())
	}
	return acts[i].Key().Zone
}

func TestPickZone(t *testing.T) {
	if got := pickedZone(t, hubOf(t, map[string]bool{}, ""), 1); got != "a" {
		t.Errorf("nothing cleared: %q, want a", got)
	}
	seen := map[string]bool{}
	for seed := range int64(50) {
		got := pickedZone(t, hubOf(t, map[string]bool{"a": true}, "a"), seed)
		if got != "b" && got != "c" {
			t.Fatalf("a cleared, seed %d: %q, want b or c", seed, got)
		}
		seen[got] = true
	}
	if !seen["b"] || !seen["c"] {
		t.Errorf("a cleared: picked %v over 50 seeds, want both tier-1 zones", seen)
	}
	if got := pickedZone(t, hubOf(t, map[string]bool{"a": true}, "c"), 1); got != "c" {
		t.Errorf("after a defeat in c: %q, want c again", got)
	}
	if got := pickedZone(t, hubOf(t, map[string]bool{"a": true, "b": true, "c": true}, "c"), 1); got != "d" {
		t.Errorf("a b c cleared: %q, want d", got)
	}
}

// The hub is a fixed policy: greedy's random rate does not reach it.
func TestGreedy_HubIgnoresRandom(t *testing.T) {
	m := hubOf(t, map[string]bool{"a": true}, "a")
	acts := tea.Actions(m, 0)
	g := NewGreedy(1.0)
	for seed := range int64(20) {
		k := acts[g.Choose(m, acts, rand.New(rand.NewSource(seed)))].Key()
		if k.Type != "ZoneSelected" || (k.Zone != "b" && k.Zone != "c") {
			t.Fatalf("seed %d: greedy(1.0) took %+v in the hub, want ZoneSelected b or c", seed, k)
		}
	}
}

func TestExplorer_NeverTakesCampaignLeft(t *testing.T) {
	m := hubOf(t, map[string]bool{}, "")
	m.Menu = model.Menu{Open: true}
	acts := tea.Actions(m, 0)
	if _, ok := find(acts, "CampaignLeft"); !ok {
		t.Fatal("fixture: CampaignLeft not listed in the hub's menu")
	}
	e := NewExplorer(1.0, NewGreedy(0))
	rng := rand.New(rand.NewSource(1))
	for range 50 {
		if k := acts[e.Choose(m, acts, rng)].Key(); k.Type == "CampaignLeft" {
			t.Fatal("explorer took CampaignLeft")
		}
	}
}

// Quit to title would end the campaign: not even a random step takes it.
func TestGreedy_NeverTakesCampaignLeft(t *testing.T) {
	m := combatAt(t, repoContent(t)).Model()
	m.Menu = model.Menu{Open: true}
	acts := tea.Actions(m, 0)
	if _, ok := find(acts, "CampaignLeft"); !ok {
		t.Fatal("fixture: CampaignLeft not listed in the combat menu")
	}
	g := NewGreedy(1.0)
	for seed := range int64(200) {
		if k := acts[g.Choose(m, acts, rand.New(rand.NewSource(seed)))].Key(); k.Type == "CampaignLeft" {
			t.Fatalf("seed %d: greedy(1.0) took CampaignLeft", seed)
		}
	}
}

// The bot closes a menu it opened and backs out of a confirm.
func TestGreedy_ClosesMenu(t *testing.T) {
	base := combatAt(t, repoContent(t)).Model()
	tests := []struct {
		name string
		menu model.Menu
		want string
	}{
		{"menu open", model.Menu{Open: true}, "MenuClosed"},
		{"abandon confirm", model.Menu{Open: true, Confirm: model.ConfirmAbandon}, "ConfirmCanceled"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := base
			m.Menu = tt.menu
			acts := tea.Actions(m, 0)
			if k := acts[NewGreedy(0).Choose(m, acts, rand.New(rand.NewSource(1)))].Key().Type; k != tt.want {
				t.Errorf("greedy took %s, want %s", k, tt.want)
			}
		})
	}
}
