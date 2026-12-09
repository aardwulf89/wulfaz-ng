package sim

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

func init() { ModelDir = "../model" }

func TestRunMany_WorkerCountInvariant(t *testing.T) {
	c := repoContent(t)
	cfg := Config{Seed: 1, RandomRate: 0.1, StepCap: 300} // capped: this tests ordering, not whole runs
	newPolicy := func() Policy { return NewGreedy(0.1) }
	a := Aggregate(RunMany(c, cfg, 8, 1, newPolicy), c)
	b := Aggregate(RunMany(c, cfg, 8, 4, newPolicy), c)
	ja, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	jb, _ := json.Marshal(b)
	if !bytes.Equal(ja, jb) {
		t.Error("JSON differs between 1 and 4 workers")
	}
	if a.Text(nil, 2) != b.Text(nil, 2) {
		t.Error("text differs between 1 and 4 workers")
	}
	if a.Runs != 8 || a.FirstSeed != 1 || a.LastSeed != 8 {
		t.Errorf("runs %d seeds %d..%d", a.Runs, a.FirstSeed, a.LastSeed)
	}
}

func smallContent() template.Content {
	return template.Content{
		Items:      map[string]template.ItemTemplate{"axe": {ID: "axe"}, "vest": {ID: "vest"}},
		Encounters: []template.EncounterTemplate{{ID: "X"}, {ID: "Y"}, {ID: "Z"}},
		Lines:      map[string]template.UnitLine{"knight1": {Role: "knight", Level: 1}},
	}
}

func TestAggregate_EmptyRewardScreen(t *testing.T) {
	c := smallContent()
	logs := []RunLog{{Seed: 1, Rewards: []RewardRecord{{Fight: 1, Kind: model.KindItem, Options: nil, Picked: -1}}}}
	r := Aggregate(logs, c)
	for _, it := range r.Items {
		if it.Offered != 0 || it.Picked != 0 {
			t.Errorf("item %s offered %d picked %d, want 0", it.ID, it.Offered, it.Picked)
		}
	}
}

func TestAggregate_NeverSeen(t *testing.T) {
	c := smallContent()
	logs := []RunLog{{Seed: 1, Fights: []FightRecord{{Fight: 1, Encounter: "X", Won: true}}, Final: tea.Model{}}}
	r := Aggregate(logs, c)
	if !slices.Equal(r.NeverSeen.Encounters, []string{"Y", "Z"}) {
		t.Errorf("never-seen encounters %v, want [Y Z]", r.NeverSeen.Encounters)
	}
	if !slices.Equal(r.NeverSeen.Items, []string{"axe", "vest"}) || !slices.Equal(r.NeverSeen.Roles, []string{"knight1"}) {
		t.Errorf("never seen %+v", r.NeverSeen)
	}
}

func TestReportText_Delta(t *testing.T) {
	base := Report{Runs: 20, RunWins: 6}
	cur := Report{Runs: 20, RunWins: 7}
	var line string
	for _, l := range strings.Split(cur.Text(&base, 2), "\n") {
		if strings.HasPrefix(l, "run win rate") {
			line = l
		}
	}
	if !strings.Contains(line, "+5.0▲") {
		t.Errorf("run win rate line %q, want +5.0▲", line)
	}
	if strings.Contains(cur.Text(&base, 6), "▲") {
		t.Error("a 5-point delta under threshold 6 is marked")
	}
}

// Fights won by cheat are left out of win rates (J1.11).
func TestAggregate_SkipsCheatedFights(t *testing.T) {
	c := repoContent(t)
	r := Aggregate([]RunLog{Run(c, Config{Seed: 1, RandomRate: 0.1, JumpTo: 3}, NewGreedy(0.1))}, c)
	for _, f := range r.Fights {
		if f.Fight < 3 && f.Entered != 0 {
			t.Errorf("cheated fight %d counted: entered %d", f.Fight, f.Entered)
		}
	}
}
