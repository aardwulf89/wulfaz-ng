package sim

import (
	"reflect"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

func repoContent(t testing.TB) template.Content {
	t.Helper()
	reg, err := template.LoadContentDir("../../data/templates")
	if err != nil {
		t.Fatal(err)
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
	if log.Final.Phase != model.PhaseRunEnded {
		t.Fatalf("final phase %d, want PhaseRunEnded; violations %+v", log.Final.Phase, log.Violations)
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
	if err := r.Send(model.RunStarted{Seed: 5, Content: c, Roster: roster}); err != nil {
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
