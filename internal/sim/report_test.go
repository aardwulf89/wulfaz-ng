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
	base := Report{Runs: 20, CampaignWins: 6}
	cur := Report{Runs: 20, CampaignWins: 7}
	var line string
	for l := range strings.SplitSeq(cur.Text(&base, 2), "\n") {
		if strings.HasPrefix(l, "campaign win rate") {
			line = l
		}
	}
	if !strings.Contains(line, "+5.0▲") {
		t.Errorf("campaign win rate line %q, want +5.0▲", line)
	}
	if strings.Contains(cur.Text(&base, 6), "▲") {
		t.Error("a 5-point delta under threshold 6 is marked")
	}
}

// Fights won by cheat are left out of win rates (J1.11): the rows count
// exactly the played fights that were won or lost.
func TestAggregate_SkipsCheatedFights(t *testing.T) {
	c := repoContent(t)
	l := Run(c, Config{Seed: 1, RandomRate: 0.1, JumpTo: 2}, NewGreedy(0.1))
	want := 0
	for _, f := range l.Fights {
		if !f.Cheated && (f.Won || f.Lost) {
			want++
		}
	}
	got := 0
	for _, f := range Aggregate([]RunLog{l}, c).Fights {
		got += f.Entered
	}
	if got != want {
		t.Errorf("rows entered %d, want the %d played fights", got, want)
	}
}

// The fight an expedition was abandoned in was neither won nor lost: chaos
// reports left it in as entered-not-won (J1 final review).
func TestAggregate_SkipsAbandonedFight(t *testing.T) {
	logs := []RunLog{{Seed: 1, Fights: []FightRecord{{Fight: 1, Zone: "z", Won: true}, {Fight: 2, Zone: "z", Abandoned: true}}}}
	r := Aggregate(logs, smallContent())
	for _, f := range r.Fights {
		if f.Fight == 2 && f.Entered != 0 {
			t.Errorf("abandoned fight 2 counted: entered %d", f.Entered)
		}
		if f.Fight == 1 && (f.Entered != 1 || f.Won != 1) {
			t.Errorf("fight 1 entered %d won %d, want 1 1", f.Entered, f.Won)
		}
	}
}

// -fight past the route wins the campaign by cheat: not a campaign win (J1
// final review, spec N).
func TestAggregate_CheatedRunWinNotCounted(t *testing.T) {
	c := repoContent(t)
	l := Run(c, Config{Seed: 1, RandomRate: 0.1, JumpTo: 999}, NewGreedy(0.1))
	if l.Final.Phase != model.PhaseCampaignWon {
		t.Fatalf("setup: -fight 999 should cheat to a campaign win; phase %d, violations %+v", l.Final.Phase, l.Violations)
	}
	if r := Aggregate([]RunLog{l}, c); r.CampaignWins != 0 {
		t.Errorf("campaign wins %d, want 0: every fight was won by cheat", r.CampaignWins)
	}
}

func TestAggregate_FightRowsByZone(t *testing.T) {
	c := smallContent()
	c.Route = template.Route{Zones: []template.Zone{{ID: "marches", Fights: 4}, {ID: "barrows", Fights: 4}}}
	logs := []RunLog{{Seed: 1, Fights: []FightRecord{
		{Expedition: 2, Zone: "barrows", Fight: 1, Won: true},
		{Expedition: 1, Zone: "marches", Fight: 1, Won: true},
		{Expedition: 1, Zone: "marches", Fight: 2, Lost: true},
	}}}
	want := []FightRow{
		{Zone: "marches", Fight: 1, Entered: 1, Won: 1},
		{Zone: "marches", Fight: 2, Entered: 1, DiedAt: 1},
		{Zone: "barrows", Fight: 1, Entered: 1, Won: 1},
	}
	if got := Aggregate(logs, c).Fights; !slices.Equal(got, want) {
		t.Errorf("fight rows %+v\nwant %+v", got, want)
	}
}

func TestAggregate_CampaignWinsAndStalled(t *testing.T) {
	won := tea.Model{Phase: model.PhaseCampaignWon}
	logs := []RunLog{
		{Seed: 1, Final: won, Fights: []FightRecord{{Zone: "z", Fight: 1, Won: true}}},
		{Seed: 2, Stalled: true, Final: tea.Model{Phase: model.PhaseHub}},
		{Seed: 3, Final: won, Fights: []FightRecord{{Zone: "z", Fight: 1, Won: true, Cheated: true}}},
	}
	r := Aggregate(logs, smallContent())
	if r.CampaignWins != 1 || r.Stalled != 1 {
		t.Errorf("campaign wins %d stalled %d, want 1 and 1", r.CampaignWins, r.Stalled)
	}
	if txt := r.Text(nil, 2); !strings.Contains(txt, "stalled 1") || !strings.Contains(txt, "zone  fight  entered  win%  died") {
		t.Errorf("text misses the stalled count or the fight header:\n%s", txt)
	}
}

// Review focus 4 end to end: with nothing eligible, every reward screen is
// skipped; the bot neither sticks nor counts a pick.
func TestRun_NothingEligibleSkipsRewards(t *testing.T) {
	c := repoContent(t)
	c.Items = map[string]template.ItemTemplate{}
	lines := map[string]template.UnitLine{}
	for id, l := range c.Lines {
		if l.Level == 1 {
			lines[id] = l
		}
	}
	c.Lines = lines
	l := Run(c, Config{Seed: 1, RandomRate: 0.1}, NewGreedy(0.1))
	if len(l.Violations) != 0 {
		t.Fatalf("violations: %+v", l.Violations[0])
	}
	if len(l.Fights) < 2 {
		t.Fatalf("run reached %d fights, want past the first reward screen", len(l.Fights))
	}
	for _, rw := range l.Rewards {
		if len(rw.Options) != 0 || rw.Picked >= 0 {
			t.Errorf("fight %d: reward %+v recorded, want none (nothing eligible)", rw.Fight, rw)
		}
	}
}

// The score-coverage warning names only fields neither read nor listed as
// ignored with a reason, so a new mechanic stands out (J1 final review).
func TestSmoke_ScoreWarningEmpty(t *testing.T) {
	c, logs := smokeLogs(t)
	if w := Aggregate(logs, c).ScoreWarning; len(w) != 0 {
		t.Errorf("score warning %v: read it in Score or list it in ScoreIgnores", w)
	}
}

func TestScoreIgnores_NotStale(t *testing.T) {
	paths := FieldPaths()
	for p := range ScoreIgnores {
		ok := false
		for _, f := range paths {
			ok = ok || f == p || strings.HasPrefix(f, p+".")
		}
		if !ok {
			t.Errorf("ScoreIgnores %q names no Model field", p)
		}
	}
}

func TestAggregate_ManaAndBurst(t *testing.T) {
	logs := []RunLog{
		{Seed: 1, MsgCounts: map[string]int{"ManaDieUsed": 3, "SpellCast": 2}},
		{Seed: 2, MsgCounts: map[string]int{"ManaDieUsed": 1}},
	}
	r := Aggregate(logs, smallContent())
	if r.ManaDiceUsed != 4 || r.BurstCasts != 2 {
		t.Errorf("mana dice %d, burst casts %d; want 4, 2", r.ManaDiceUsed, r.BurstCasts)
	}
	base := Report{Runs: 2, ManaDiceUsed: 2}
	if txt := r.Text(&base, 2); !strings.Contains(txt, "mana dice used / run 2.00 +1.0") || !strings.Contains(txt, "burst casts / run 1.00") {
		t.Errorf("text misses the mana rows:\n%s", txt)
	}
}
