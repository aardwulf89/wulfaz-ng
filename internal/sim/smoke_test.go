package sim

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"

	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// The smoke (spec J): 20 normal runs (seeds 1..20), 10 chaos runs (seeds
// 21..30), 2 cheat scenario runs (seeds 31..32) and 1 loss run (seed 33),
// played once per test binary and shared by the backstops.
const (
	smokeNormal   = 20
	smokeChaos    = 10
	smokeScenario = 2
	smokeLoss     = 1
)

var smoke struct {
	once    sync.Once
	content template.Content
	logs    []RunLog
	elapsed time.Duration
}

func smokeLogs(t *testing.T) (template.Content, []RunLog) {
	t.Helper()
	smoke.once.Do(func() {
		c := repoContent(t)
		start := time.Now()
		logs := RunMany(c, Config{Seed: 1, RandomRate: 0.1}, smokeNormal, runtime.NumCPU(), func() Policy { return NewGreedy(0.1) })
		logs = append(logs, chaosRuns(c)...)
		logs = append(logs, scenarioRuns(c)...)
		logs = append(logs, lossRuns(c)...)
		smoke.content, smoke.logs, smoke.elapsed = c, logs, time.Since(start)
	})
	if smoke.logs == nil {
		t.Fatal("smoke did not run")
	}
	return smoke.content, smoke.logs
}

// chaosRuns tour action types with the explorer: the greedy bot never takes
// back a decision, so undo, cancel and settings are covered by the tour.
func chaosRuns(c template.Content) []RunLog {
	return RunMany(c, Config{Seed: 1 + smokeNormal, RandomRate: 0.3, Chaos: true}, smokeChaos, runtime.NumCPU(), func() Policy { return NewExplorer(0.3, NewGreedy(0.1)) })
}

// scenarioRuns use the cheats (J1.11): a jump past 3 expeditions, three
// items in the bag after it and a hurt unit once a fight is live, so the bag holds more
// than one item and every cheat Msg is exercised.
func scenarioRuns(c template.Content) []RunLog {
	var ids []string
	for id := range c.Items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var cheats []model.Msg
	for _, id := range ids[:min(3, len(ids))] {
		cheats = append(cheats, model.ItemGranted{ItemID: id})
	}
	cheats = append(cheats, model.HealthSet{UnitID: "player_1", HP: 1})
	cfg := Config{Seed: 1 + smokeNormal + smokeChaos, RandomRate: 0.1, JumpTo: 3, Cheats: cheats}
	return RunMany(c, cfg, smokeScenario, runtime.NumCPU(), func() Policy { return NewGreedy(0.1) })
}

// lossRuns lose on purpose (K1): the cheats drop every starting hero to 0 HP
// in the first fight, so a lost expedition (Expedition.LostTo) is covered
// however balance moves. Before this the smoke relied on a normal seed losing.
func lossRuns(c template.Content) []RunLog {
	var cheats []model.Msg
	for i := range 5 {
		cheats = append(cheats, model.HealthSet{UnitID: fmt.Sprintf("player_%d", i+1), HP: 0})
	}
	cfg := Config{Seed: 1 + smokeNormal + smokeChaos + smokeScenario, RandomRate: 0.1, Cheats: cheats}
	return RunMany(c, cfg, smokeLoss, runtime.NumCPU(), func() Policy { return NewGreedy(0.1) })
}

// Backstop 5 (live actions) is invariant (e): a dead-action is a violation,
// so 0 violations covers it.
func TestSmoke_NoViolations(t *testing.T) {
	_, logs := smokeLogs(t)
	for _, l := range logs {
		for _, v := range l.Violations {
			t.Errorf("seed %d step %d %s: %s: %s\n  %s", v.Seed, v.Step, v.Action, v.Rule, v.Detail, v.Replay())
		}
	}
	t.Logf("smoke: %d runs in %v wall", len(logs), smoke.elapsed)
}

func TestSmoke_NoFilesWritten(t *testing.T) {
	c := repoContent(t)
	dir := t.TempDir()
	t.Chdir(dir)
	chaosRuns(c)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("the sim wrote %s", e.Name())
	}
}
