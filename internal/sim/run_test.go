package sim

import (
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

func repoContent(tb testing.TB) template.Content {
	tb.Helper()
	reg, err := template.LoadContentDir("../../data/templates")
	if err != nil {
		tb.Fatal(err)
	}
	return reg.Snapshot()
}

func labels(log RunLog) []string {
	out := make([]string, len(log.Steps))
	for i, s := range log.Steps {
		out[i] = s.Label
	}
	return out
}

func TestRun_Terminates(t *testing.T) {
	cfg := Config{Seed: 1}
	log := Run(repoContent(t), cfg, NewGreedy(0.1))
	if log.Final.Phase != model.PhaseCampaignWon {
		t.Fatalf("final phase %d, want PhaseCampaignWon; violations %+v", log.Final.Phase, log.Violations)
	}
	if len(log.Fights) < 1 {
		t.Error("no fights recorded")
	}
	if len(log.Steps) >= defaultStepCap {
		t.Errorf("%d steps, hit the cap", len(log.Steps))
	}
}

func TestRun_Deterministic(t *testing.T) {
	c := repoContent(t)
	a := Run(c, Config{Seed: 3}, NewGreedy(0.1))
	b := Run(c, Config{Seed: 3}, NewGreedy(0.1))
	if !reflect.DeepEqual(labels(a), labels(b)) || !reflect.DeepEqual(a.Fights, b.Fights) {
		t.Error("same seed, different runs")
	}
}

func TestRun_NoMetaWithoutChaos(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 2}, NewGreedy(0.3))
	for _, s := range log.Steps {
		if s.Meta {
			t.Fatalf("step %d took meta action %s without chaos", s.N, s.Label)
		}
	}
}

// combatAt starts a run on c and plays to fight 1's player command phase.
func combatAt(t *testing.T, c template.Content) *tea.Runtime {
	t.Helper()
	roster, err := tea.StartingRoster(c)
	if err != nil {
		t.Fatal(err)
	}
	r := tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseMenu})
	if err := r.Send(model.CampaignStarted{Seed: 5, Content: c, Roster: roster}); err != nil {
		t.Fatal(err)
	}
	for _, k := range []tea.ActionKey{
		tea.KeyFor[model.ChoiceSelected](tea.ActionKey{}),
		tea.KeyFor[model.PreviewDone](tea.ActionKey{}),
	} {
		if !r.DoKey(k, 0) {
			t.Fatalf("%s not listed", k.Type)
		}
	}
	if r.Model().Combat.DicePhase != model.DicePhasePlayerCommand {
		t.Fatalf("dice phase %d, want player command", r.Model().Combat.DicePhase)
	}
	return r
}

func TestRun_Until(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, Until: 5}, NewGreedy(0.1))
	if len(log.Steps) != 5 || len(log.Violations) != 0 {
		t.Errorf("%d steps, %d violations, want 5 and 0", len(log.Steps), len(log.Violations))
	}
}

// abandoner takes ExpeditionAbandoned whenever it is listed, else the first action.
type abandoner struct{}

func (abandoner) Choose(_ tea.Model, acts []tea.Action, _ *rand.Rand) int {
	for i, a := range acts {
		if a.Key().Type == "ExpeditionAbandoned" {
			return i
		}
	}
	return 0
}

// An abandoned run is over (J1.10 smoke finding): the driver stops in the
// menu, the content check does not misread the menu's empty Content as a
// mutation, and the menu equals a fresh one (leak).
func TestRun_AbandonEndsTheRun(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, Chaos: true}, abandoner{})
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations)
	}
	if log.Final.Phase != model.PhaseMenu || !log.Abandoned {
		t.Errorf("final phase %d abandoned %v, want PhaseMenu and abandoned", log.Final.Phase, log.Abandoned)
	}
}

// -fight N (J1.11): the driver wins fights before N by cheat, the bot picks
// their rewards as usual, and fight N is the first one played.
func TestRun_JumpTo(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, RandomRate: 0.1, JumpTo: 5}, NewGreedy(0.1))
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations[0])
	}
	first := 0
	for _, f := range log.Fights {
		if f.Fight < 5 && !f.Cheated {
			t.Errorf("fight %d played, want it won by cheat", f.Fight)
		}
		if !f.Cheated && first == 0 {
			first = f.Fight
		}
	}
	if first != 5 {
		t.Errorf("first played fight %d, want 5", first)
	}
	rewarded := map[int]bool{}
	for _, r := range log.Rewards {
		rewarded[r.Fight] = true
	}
	for n := 1; n <= 4; n++ {
		if !rewarded[n] {
			t.Errorf("no reward recorded after cheated fight %d", n)
		}
	}
}

func firstItem(c template.Content) string {
	var ids []string
	for id := range c.Items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids[0]
}

// -cheat (J1.11): cheats apply at the first fight card, before fight 1.
func TestRun_CheatsAtFirstFightCard(t *testing.T) {
	c := repoContent(t)
	item := firstItem(c)
	log := Run(c, Config{Seed: 1, Cheats: []model.Msg{model.ItemGranted{ItemID: item}}}, NewGreedy(0.1))
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations[0])
	}
	if len(log.Fights) == 0 || !slices.Contains(log.Fights[0].Items, item) {
		t.Errorf("fight 1 items %v, want %s granted before it", log.Fights[0].Items, item)
	}
}

func TestRun_RejectedCheatIsViolation(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, Cheats: []model.Msg{model.ItemGranted{ItemID: "nope"}}}, NewGreedy(0.1))
	if len(log.Violations) == 0 || log.Violations[0].Rule != "cheat" {
		t.Errorf("violations %+v, want a cheat violation first", log.Violations)
	}
}

// An HP cheat waits for a live fight: every fight starts its units at full
// health, so between fights it would do nothing (J1 final review).
func TestRun_HealthCheatLandsInFight(t *testing.T) {
	c := repoContent(t)
	cfg := Config{Seed: 1, RandomRate: 0.1, JumpTo: 2, Cheats: []model.Msg{model.HealthSet{UnitID: "player_1", HP: 1}}}
	log := Run(c, cfg, NewGreedy(0.1))
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations[0])
	}
	at := 0
	for _, s := range log.Steps {
		if s.Label == "cheat HealthSet" {
			at = s.N
		}
	}
	if at == 0 {
		t.Fatal("no cheat HealthSet step")
	}
	cfg.Until = at
	m := Run(c, cfg, NewGreedy(0.1)).Final
	if m.Phase != model.PhaseCombat || m.FightNumber != 2 {
		t.Fatalf("cheat applied in phase %d fight %d, want fight 2 (the first played)", m.Phase, m.FightNumber)
	}
	for _, u := range m.Combat.PlayerUnits {
		if u.ID == "player_1" && u.Attributes["health"].Base != 1 {
			t.Errorf("player_1 at %d HP in the fight, want 1", u.Attributes["health"].Base)
		}
	}
}
