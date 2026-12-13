package sim

import (
	"fmt"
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
	if log.Final.Phase != model.PhaseCampaignWon && !log.Stalled {
		t.Fatalf("final phase %d, want a won or stalled campaign; violations %+v", log.Final.Phase, log.Violations)
	}
	if len(log.Fights) < 1 {
		t.Error("no fights recorded")
	}
	if len(log.Steps) >= defaultStepsPerExpedition*defaultMaxExpeditions {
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

// combatAt starts a campaign on c, picks the first zone and plays to fight
// 1's player command phase.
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
		tea.KeyFor[model.ZoneSelected](tea.ActionKey{Zone: c.Route.HubOrder()[0].ID}),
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

// abandoner abandons through the menu whenever it can: ExpeditionAbandoned
// on the confirm, else AbandonRequested in the open menu, else MenuOpened
// when that menu offers Abandon; else the first action.
type abandoner struct{}

func (abandoner) Choose(_ tea.Model, acts []tea.Action, _ *rand.Rand) int {
	for _, typ := range []string{"ExpeditionAbandoned", "AbandonRequested"} {
		for i, a := range acts {
			if a.Key().Type == typ {
				return i
			}
		}
	}
	for i, a := range acts {
		if a.Key().Type != "MenuOpened" {
			continue
		}
		if offers := tea.ActionsWhere(a.Next(), 0, func(k tea.ActionKey) bool { return k.Type == "AbandonRequested" }); len(offers) > 0 {
			return i
		}
	}
	return 0
}

// Abandoning an expedition (chaos) goes to the results screen and back to
// the hub; the run goes on until the expedition cap (J1.10 smoke finding,
// spec N).
func TestRun_AbandonReturnsToHub(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, Chaos: true, MaxExpeditions: 2}, abandoner{})
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations)
	}
	if !log.Stalled || log.Final.Phase != model.PhaseHub || log.MsgCounts["ExpeditionAbandoned"] != 2 {
		t.Errorf("stalled %v phase %d abandons %d, want stalled in the hub after 2 abandons",
			log.Stalled, log.Final.Phase, log.MsgCounts["ExpeditionAbandoned"])
	}
}

func TestRun_StallsAtCap(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, MaxExpeditions: 1}, NewGreedy(0.1))
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations[0])
	}
	if !log.Stalled || log.Final.Phase != model.PhaseHub || log.Final.Campaign.Expeditions != 1 {
		t.Errorf("stalled %v phase %d expeditions %d, want stalled in the hub after 1",
			log.Stalled, log.Final.Phase, log.Final.Campaign.Expeditions)
	}
}

func TestRun_Campaign(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1}, NewGreedy(0.1))
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations[0])
	}
	if log.Final.Phase != model.PhaseCampaignWon && !log.Stalled {
		t.Errorf("final phase %d, not stalled: want a won or stalled campaign", log.Final.Phase)
	}
	if len(log.Fights) == 0 {
		t.Fatal("no fights recorded")
	}
	for _, f := range log.Fights {
		if f.Zone == "" || f.Expedition < 1 {
			t.Errorf("fight %+v lacks its zone or expedition", f)
		}
	}
}

// -fight N (J1.11, spec N): the driver wins every fight of the first N
// expeditions by cheat, the bot picks their rewards as usual, and the
// first fight of expedition N+1 is the first one played.
func TestRun_JumpTo(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, RandomRate: 0.1, JumpTo: 2}, NewGreedy(0.1))
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations[0])
	}
	played := false
	for _, f := range log.Fights {
		if (f.Expedition <= 2) != f.Cheated {
			t.Errorf("fight %d of expedition %d cheated %v, want cheated exactly through expedition 2", f.Fight, f.Expedition, f.Cheated)
		}
		played = played || !f.Cheated
	}
	if !played {
		t.Error("no fight played after the cheated expeditions")
	}
	if len(log.Rewards) == 0 {
		t.Error("no rewards recorded: the bot must still pick the cheated fights' rewards")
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
	if m.Phase != model.PhaseCombat || m.Campaign.Expeditions != 3 || m.FightNumber != 1 {
		t.Fatalf("cheat applied in phase %d expedition %d fight %d, want expedition 3's fight 1 (the first played)",
			m.Phase, m.Campaign.Expeditions, m.FightNumber)
	}
	for _, u := range m.Combat.PlayerUnits {
		if u.ID == "player_1" && u.Attributes["health"].Base != 1 {
			t.Errorf("player_1 at %d HP in the fight, want 1", u.Attributes["health"].Base)
		}
	}
}

// Final review Important 2: a granted item survives a lost expedition: the
// cheat lands in the hub, before the snapshot the defeat restores.
func TestRun_ItemCheatSurvivesDefeat(t *testing.T) {
	c := repoContent(t)
	item := firstItem(c)
	cheats := []model.Msg{model.ItemGranted{ItemID: item}}
	for i := range 5 {
		cheats = append(cheats, model.HealthSet{UnitID: fmt.Sprintf("player_%d", i+1), HP: 0})
	}
	log := Run(c, Config{Seed: 1, MaxExpeditions: 2, Cheats: cheats}, NewGreedy(0))
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations[0])
	}
	for _, f := range log.Fights {
		if f.Expedition == 2 {
			if !slices.Contains(f.Items, item) {
				t.Errorf("expedition 2 fight %d holds %v, want %s kept after the defeat", f.Fight, f.Items, item)
			}
			return
		}
	}
	t.Fatal("no fight in expedition 2")
}

// Spec N, N3: each finished expedition is recorded, the final zone's boss
// win (straight to PhaseCampaignWon) included.
func TestRun_ExpeditionRecords(t *testing.T) {
	l := Run(repoContent(t), Config{Seed: 1, RandomRate: 0.1}, NewGreedy(0.1))
	if len(l.Expeditions) != 5 {
		t.Fatalf("expedition records %d, want 5: %+v", len(l.Expeditions), l.Expeditions)
	}
	for i, e := range l.Expeditions {
		if e.Expedition != i+1 || e.Outcome != model.OutcomeCleared || e.Replay || e.Cheated {
			t.Errorf("record %d = %+v, want expedition %d cleared, not replay, not cheated", i, e, i+1)
		}
	}
	if last := l.Expeditions[4]; last.Zone != "keep" {
		t.Errorf("last record zone %q, want keep", last.Zone)
	}
}

// Expeditions -fight wins by cheat are marked; the played ones are not.
func TestRun_ExpeditionRecordsCheated(t *testing.T) {
	l := Run(repoContent(t), Config{Seed: 1, RandomRate: 0.1, JumpTo: 2}, NewGreedy(0.1))
	if len(l.Expeditions) < 3 {
		t.Fatalf("expedition records %d, want at least 3: %+v", len(l.Expeditions), l.Expeditions)
	}
	for i, e := range l.Expeditions {
		if want := i < 2; e.Cheated != want {
			t.Errorf("record %d = %+v, want Cheated %v", i, e, want)
		}
	}
}

// Review focus 4: an expedition still under way when the run stops is not
// recorded, so it never counts as a failed attempt.
func TestRun_UnfinishedExpeditionNotRecorded(t *testing.T) {
	c := repoContent(t)
	full := Run(c, Config{Seed: 1, RandomRate: 0.1}, NewGreedy(0.1))
	selected := 0
	stop := 0
	for _, s := range full.Steps {
		if s.Type == "ZoneSelected" {
			if selected++; selected == 2 {
				stop = s.N + 3
				break
			}
		}
	}
	if stop == 0 {
		t.Fatal("setup: no second ZoneSelected step")
	}
	l := Run(c, Config{Seed: 1, RandomRate: 0.1, Until: stop}, NewGreedy(0.1))
	if len(l.Expeditions) != 1 {
		t.Errorf("records %+v after stopping at step %d inside expedition 2, want only expedition 1", l.Expeditions, stop)
	}
}

// Final review minor 4: an expedition inside the -fight window is cheated
// even when it ends before any fight is recorded (a chaos abandon).
func TestRecordExpedition_CheatWindowWithoutFights(t *testing.T) {
	before := tea.Model{Phase: model.PhaseInterCombat}
	before.Campaign.Expeditions, before.Campaign.ZoneID = 1, "marches"
	after := before
	after.Phase = model.PhaseExpeditionEnded
	after.Expedition.Outcome = model.OutcomeAbandoned
	var l RunLog
	l.recordExpedition(before, after, 2)
	if len(l.Expeditions) != 1 || !l.Expeditions[0].Cheated {
		t.Errorf("records %+v, want 1 cheated record (expedition 1 is inside -fight 2)", l.Expeditions)
	}
}
