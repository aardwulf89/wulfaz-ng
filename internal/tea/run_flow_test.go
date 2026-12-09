package tea

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// interModel is a between-fights model after fight 1 of testContent's
// 4-fight route.
func interModel(choice model.ChoiceType) Model {
	return Model{
		Version:      1,
		Phase:        model.PhaseInterCombat,
		Seed:         11,
		FightNumber:  1,
		Content:      testContent(),
		PlayerRoster: damagedRoster(),
		ChoiceType:   choice,
	}
}

// fightCardModel is interModel on the next-fight card for fight 2.
func fightCardModel() Model {
	m := interModel(model.ChoiceFight)
	m.CurrentEncounterID = "z1_a"
	m, _ = m.Update(DrawNextFight(m.Content, m.Seed, 2, 1, "z1_a")())
	return m
}

// combatModel is a model fighting fight n of testContent.
func combatModel(n int) Model {
	m := interModel(model.ChoiceFight)
	m.Phase = model.PhaseCombat
	m.FightNumber = n
	m.CurrentEncounterID = "z1_a"
	m.Combat.PlayerUnits = damagedRoster()
	return m
}

func setHealth(u entity.Unit, hp int) entity.Unit {
	attr := u.Attributes["health"]
	attr.Base = hp
	return withAttribute(u, "health", attr)
}

func TestRunStarted_DrawsFirstFightCard(t *testing.T) {
	m := Model{Version: 1, Phase: model.PhaseMenu, Seed: 3}
	m, cmd := m.Update(model.RunStarted{Content: testContent(), Roster: damagedRoster()})
	if len(m.PlayerRoster) != 3 || len(m.Content.Encounters) != 5 {
		t.Fatal("RunStarted must store roster and content")
	}
	if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceFight || m.FightNumber != 0 {
		t.Fatalf("got phase=%d choice=%d fight=%d, want the fight card before fight 1", m.Phase, m.ChoiceType, m.FightNumber)
	}
	f := nextFight(t, cmd)
	if f.Fight != 1 || f.Boss || (f.EncounterID != "z1_a" && f.EncounterID != "z1_b") {
		t.Errorf("first card = %+v, want a normal Zone One fight 1", f)
	}
}

func TestNextFightDrawn_ThenChoiceStartsCombat(t *testing.T) {
	m := fightCardModel()
	if !m.HasNextFight || m.NextFight.Fight != 2 {
		t.Fatalf("NextFight = %+v (has %v), want fight 2", m.NextFight, m.HasNextFight)
	}
	want := m.NextFight
	m, cmd := m.Update(model.ChoiceSelected{Index: 0})
	started, ok := cmd().(model.CombatStarted)
	if !ok {
		t.Fatalf("expected CombatStarted, got %T", cmd())
	}
	if started.EncounterID != want.EncounterID || len(started.Combat.EnemyUnits) != len(want.EnemyUnits) || len(started.Combat.PlayerUnits) != 3 {
		t.Errorf("combat for %s with %d enemies, want %s with %d", started.EncounterID, len(started.Combat.EnemyUnits), want.EncounterID, len(want.EnemyUnits))
	}
	if m.HasNextFight {
		t.Error("the fight card must be cleared")
	}
	m, _ = m.Update(started)
	if m.FightNumber != 2 || m.CurrentEncounterID != want.EncounterID || m.Phase != model.PhaseCombat {
		t.Errorf("got fight=%d encounter=%s phase=%d", m.FightNumber, m.CurrentEncounterID, m.Phase)
	}
}

func TestChoiceSelected_FightCardOnlyIndex0(t *testing.T) {
	m := fightCardModel()
	for _, idx := range []int{1, 2, -1} {
		if got, cmd := m.Update(model.ChoiceSelected{Index: idx}); !reflect.DeepEqual(got, m) || cmd != nil {
			t.Errorf("index %d on the fight card must be a no-op", idx)
		}
	}
}

func TestCombatEnded_RewardParity(t *testing.T) {
	for fight, want := range map[int]string{1: model.KindLevelUp, 2: model.KindItem} {
		c := lineContent()
		m := combatModel(fight)
		m.Content = c
		m.Content.Route = testContent().Route
		m.PlayerRoster = lineRoster(c, "alpha", "beta")
		m.Combat.PlayerUnits = m.PlayerRoster
		m, cmd := m.Update(model.CombatEnded{Victor: model.VictorPlayer})
		if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceReward {
			t.Fatalf("fight %d: got phase=%d choice=%d", fight, m.Phase, m.ChoiceType)
		}
		if kinds := optionKinds(cmd()); len(kinds) == 0 || kinds[0] != want {
			t.Errorf("fight %d: reward kinds %v, want %s", fight, kinds, want)
		}
	}
}

func TestCombatEnded_LastFightNoReward(t *testing.T) {
	m := combatModel(4) // testContent's route has 4 fights
	m, cmd := m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if cmd != nil {
		t.Errorf("winning the last fight must draw nothing, got %T", cmd())
	}
	if m.Phase != model.PhaseRunEnded {
		t.Errorf("phase = %d, want PhaseRunEnded after the last fight", m.Phase)
	}
}

func TestCombatEnded_Win_RestoresAllUnits(t *testing.T) {
	m := combatModel(1)
	r := damagedRoster()
	m.Combat.PlayerUnits = []entity.Unit{r[0], setHealth(r[1], 0), setHealth(r[2], 1)}

	m, _ = m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if len(m.PlayerRoster) != 3 || m.PlayerRoster[1].ID != "player_1" || m.PlayerRoster[2].ID != "player_2" {
		t.Fatalf("roster = %+v, want player_cmd, player_1, player_2", m.PlayerRoster)
	}
	if got := health(m.PlayerRoster[1]); got != 4 {
		t.Errorf("player_1 (died, max 8) HP = %d, want 4", got)
	}
	if got := health(m.PlayerRoster[2]); got != 4 {
		t.Errorf("player_2 (survived, max 4) HP = %d, want 4", got)
	}
	if want := map[string]bool{"player_1": true, "player_2": false}; !reflect.DeepEqual(m.DiedLastFight, want) {
		t.Errorf("DiedLastFight = %v, want %v", m.DiedLastFight, want)
	}
}

func TestRewardPicked_DrawsNextFight(t *testing.T) {
	m := interModel(model.ChoiceReward)
	m.CurrentEncounterID = "z1_a"
	m.Bag = []string{"a_item"}
	m.RewardOptions = []model.RewardOption{{Kind: model.KindItem, ItemID: "b_item", Label: "B"}}
	roster := DeepCopyUnits(m.PlayerRoster)

	m2, cmd := m.Update(model.ChoiceSelected{Index: 0})
	if !reflect.DeepEqual(m2.Bag, []string{"a_item", "b_item"}) {
		t.Errorf("Bag = %v, want [a_item b_item]", m2.Bag)
	}
	if !reflect.DeepEqual(m.Bag, []string{"a_item"}) {
		t.Errorf("previous model's Bag = %v, want [a_item]", m.Bag)
	}
	if !reflect.DeepEqual(m2.PlayerRoster, roster) {
		t.Error("an item pick changed the roster")
	}
	if m2.ChoiceType != model.ChoiceFight || m2.RewardOptions != nil || m2.HasNextFight {
		t.Errorf("want the fight card pending, got choice=%d options=%v has=%v", m2.ChoiceType, m2.RewardOptions, m2.HasNextFight)
	}
	if f := nextFight(t, cmd); f.Fight != 2 || !f.Boss {
		t.Errorf("next card = %+v, want fight 2, the Zone One boss", f)
	}
}

func TestRewardSkip_GoesToNextFight(t *testing.T) {
	m := interModel(model.ChoiceReward)
	m, cmd := m.Update(model.RewardOptionsDrawn{})
	if m.ChoiceType != model.ChoiceFight {
		t.Fatalf("an empty reward screen must go to the fight card, got choice=%d", m.ChoiceType)
	}
	if f := nextFight(t, cmd); f.Fight != 2 {
		t.Errorf("next card fight = %d, want 2", f.Fight)
	}
}

func TestRewardOptionsDrawn_NothingEligibleReachesFight(t *testing.T) {
	m := interModel(model.ChoiceReward)
	m.Content.Items = nil
	none := []entity.Unit{runUnit("cmd", 3, 12, 12, true, dmgDie(0))}
	for range 5 {
		none = append(none, runUnit("m", 2, 8, 8, false, dmgDie(0)))
	}
	m.PlayerRoster = none
	r := &Runtime{model: m}
	r.dispatch(model.RewardOptionsDrawn{})
	if r.model.ChoiceType != model.ChoiceFight || !r.model.HasNextFight {
		t.Errorf("flow must reach the fight card, got choice=%d has=%v", r.model.ChoiceType, r.model.HasNextFight)
	}
}

func TestChoiceSelected_IndexOutOfRange(t *testing.T) {
	m := interModel(model.ChoiceReward)
	m.RewardOptions = []model.RewardOption{{Kind: model.KindItem, ItemID: "a_item", Label: "A Item — +1 max HP"}}
	for _, idx := range []int{2, 1, -1} {
		got, cmd := m.Update(model.ChoiceSelected{Index: idx})
		if !reflect.DeepEqual(got, m) || cmd != nil {
			t.Errorf("index %d must be a no-op", idx)
		}
	}
	f := interModel(model.ChoiceFight) // no fight card yet
	if got, cmd := f.Update(model.ChoiceSelected{Index: 0}); !reflect.DeepEqual(got, f) || cmd != nil {
		t.Error("selecting before the fight card is drawn must be a no-op")
	}
}

func TestModel_JSONMarshal(t *testing.T) {
	m := fightCardModel()
	m.RewardOptions = DrawRewardOptions(m.Content, 1, m.PlayerRoster, false, 1, 2)().(model.RewardOptionsDrawn).Options
	if _, err := json.Marshal(m); err != nil {
		t.Errorf("json.Marshal(model): %v", err)
	}
}

// Final review Important #1: each fight must roll differently for the same roster.
func TestCombatStarted_RollsDifferPerFight(t *testing.T) {
	c := testContent()
	combat := newCombat(damagedRoster(), instantiateEncounter(encounterByID(c, "z2_boss"), c), nil, nil, nil)
	rolls := func(fightNumber int) model.RoundStarted {
		m := Model{Version: 1, Phase: model.PhaseInterCombat, Seed: 5, FightNumber: fightNumber}
		_, cmd := m.Update(model.CombatStarted{Combat: combat, EncounterID: "z2_boss"})
		return cmd().(model.RoundStarted)
	}
	if reflect.DeepEqual(rolls(0).UnitRolls, rolls(1).UnitRolls) {
		t.Error("fight 1 and fight 2 produced identical round-1 rolls")
	}
	if !reflect.DeepEqual(rolls(1).UnitRolls, rolls(1).UnitRolls) {
		t.Error("same fight number must roll deterministically")
	}
}

// Final review (declined item, ruled a finding): shields must not carry into the next fight.
func TestCombatEnded_Win_ClearsShields(t *testing.T) {
	m := combatModel(1)
	r := damagedRoster()
	sh := r[1].Attributes["shields"]
	sh.Base = 3
	m.Combat.PlayerUnits = []entity.Unit{r[0], withAttribute(r[1], "shields", sh), r[2]}

	m, _ = m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	for _, u := range m.PlayerRoster {
		if u.Attributes["shields"].Base != 0 {
			t.Errorf("%s carried %d shields out of combat", u.ID, u.Attributes["shields"].Base)
		}
	}
}

// TestRunLoop_RealContent drives the shipped templates through the Runtime
// the way the app does, winning every fight of the route: each card is the
// right fight and zone, bosses close each zone, rewards alternate level-up /
// item, and the party is fully leveled before the final boss.
func TestRunLoop_RealContent(t *testing.T) {
	content := realContent(t)
	roster, err := StartingRoster(content)
	if err != nil {
		t.Fatal(err)
	}
	last := content.Route.Length()

	r := NewRuntime(Model{Version: 1, Phase: model.PhaseMenu})
	r.dispatch(model.RunStarted{Seed: 21, Content: content, Roster: roster})
	for n := 1; n <= last; n++ {
		if r.model.Phase != model.PhaseInterCombat || !r.model.HasNextFight {
			t.Fatalf("fight %d: no fight card (phase %d)", n, r.model.Phase)
		}
		card := r.model.NextFight
		zone, boss, _ := content.Route.FightAt(n)
		if card.Fight != n || card.Boss != boss || card.ZoneName != zone.Name {
			t.Fatalf("fight %d card = %+v, want zone %s boss %v", n, card, zone.Name, boss)
		}
		r.dispatch(model.ChoiceSelected{Index: 0})
		if r.model.Phase != model.PhaseCombat || r.model.FightNumber != n {
			t.Fatalf("fight %d: phase=%d fight=%d", n, r.model.Phase, r.model.FightNumber)
		}
		r.dispatch(model.CombatEnded{Victor: model.VictorPlayer})
		if n == last {
			break
		}
		if r.model.ChoiceType != model.ChoiceReward || len(r.model.RewardOptions) == 0 {
			t.Fatalf("after fight %d: choice=%d options=%d, want a reward screen", n, r.model.ChoiceType, len(r.model.RewardOptions))
		}
		want := model.KindItem
		if n%2 == 1 {
			want = model.KindLevelUp
		}
		if got := r.model.RewardOptions[0].Kind; got != want {
			t.Fatalf("after fight %d: reward kind %s, want %s", n, got, want)
		}
		r.dispatch(model.ChoiceSelected{Index: 0})
	}
	if r.model.HasNextFight || r.model.ChoiceType == model.ChoiceReward && r.model.Phase == model.PhaseInterCombat {
		t.Error("the run must not continue past the last fight")
	}
	for _, u := range r.model.PlayerRoster {
		if !u.IsCommand() && !strings.HasSuffix(u.TemplateID, "_3") {
			t.Errorf("%s ends the run as %s, want level 3", u.ID, u.TemplateID)
		}
	}
}

func TestRunStarted_SetsSeedFromMsg(t *testing.T) {
	m := Model{Version: 1, Phase: model.PhaseMenu, Seed: 1}
	m, _ = m.Update(model.RunStarted{Seed: 42, Content: testContent(), Roster: damagedRoster()})
	if m.Seed != 42 {
		t.Errorf("Seed = %d, want 42", m.Seed)
	}
}

func TestCombatEnded_DefeatRecordsResult(t *testing.T) {
	m := combatModel(3)
	m.CurrentEncounterID = "z2_a"
	m, cmd := m.Update(model.CombatEnded{Victor: model.VictorEnemy})
	want := model.RunResult{Victory: false, Fight: 3, ZoneName: "Zone Two", LostTo: "Orc Pair"}
	if m.Phase != model.PhaseRunEnded || m.Result != want || cmd != nil {
		t.Errorf("phase %d result %+v cmd %v, want PhaseRunEnded %+v nil", m.Phase, m.Result, cmd != nil, want)
	}
}

func TestCombatEnded_VictoryAtRouteEnd(t *testing.T) {
	m := combatModel(4)
	m.CurrentEncounterID = "z2_boss"
	m, cmd := m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	want := model.RunResult{Victory: true, Fight: 4, ZoneName: "Zone Two"}
	if m.Phase != model.PhaseRunEnded || m.Result != want || cmd != nil {
		t.Errorf("phase %d result %+v cmd %v, want PhaseRunEnded %+v nil", m.Phase, m.Result, cmd != nil, want)
	}
}

var vsync = model.Settings{VSync: true}

func titleModel() Model { return Model{Version: 1, Phase: model.PhaseMenu, Settings: vsync} }

func TestRunAbandoned_ReturnsToFreshTitle(t *testing.T) {
	for _, m := range []Model{interModel(model.ChoiceReward), combatModel(2)} {
		m.Bag = []string{"a_item"}
		m.Equipped = map[string][2]string{"player_1": {"b_item", ""}}
		m.Settings = vsync
		if got, _ := m.Update(model.RunAbandoned{}); !reflect.DeepEqual(got, titleModel()) {
			t.Errorf("from phase %d: got %+v, want a fresh title model", m.Phase, got)
		}
	}
}

func TestTitleReturned_ReturnsToFreshTitle(t *testing.T) {
	m := combatModel(3)
	m.Settings = vsync
	m, _ = m.Update(model.CombatEnded{Victor: model.VictorEnemy})
	if got, _ := m.Update(model.TitleReturned{}); !reflect.DeepEqual(got, titleModel()) {
		t.Errorf("got %+v, want a fresh title model", got)
	}
}

func TestNewRunAfterEnd_NothingCarries(t *testing.T) {
	start := model.RunStarted{Seed: 7, Content: testContent(), Roster: damagedRoster()}
	r := &Runtime{model: titleModel()}
	r.dispatch(start)
	r.dispatch(model.ChoiceSelected{Index: 0})
	r.dispatch(model.CombatEnded{Victor: model.VictorEnemy})
	if r.model.Phase != model.PhaseRunEnded {
		t.Fatalf("phase %d after defeat, want PhaseRunEnded", r.model.Phase)
	}
	r.dispatch(model.TitleReturned{})
	r.dispatch(start)

	fresh := &Runtime{model: titleModel()}
	fresh.dispatch(start)
	if !reflect.DeepEqual(r.model, fresh.model) {
		t.Errorf("second run %+v\ndiffers from a first run %+v", r.model, fresh.model)
	}
}

func TestStaleCombatMsgsAfterAbandon(t *testing.T) {
	m, _ := combatModel(2).Update(model.RunAbandoned{})
	for _, msg := range []model.Msg{
		model.PresentationFinished{Timestamp: 1e18},
		model.CombatEnded{Victor: model.VictorPlayer},
		model.RoundStarted{Round: 2},
	} {
		if got, _ := m.Update(msg); got.Phase != model.PhaseMenu || got.FightNumber != 0 {
			t.Errorf("%T after abandon: phase %d fight %d, want title, fight 0", msg, got.Phase, got.FightNumber)
		}
	}
}

func TestRunEndedModel_Marshals(t *testing.T) {
	m, _ := combatModel(3).Update(model.CombatEnded{Victor: model.VictorEnemy})
	if _, err := json.Marshal(m); err != nil {
		t.Errorf("json.Marshal(model): %v", err)
	}
}

func TestFightWon_EndsFightAsWin(t *testing.T) {
	m := combatModel(1)
	m.Combat.Phase = model.CombatActive
	_, cmd := m.Update(model.FightWon{})
	if cmd == nil {
		t.Fatal("FightWon returned no Cmd")
	}
	if got, ok := cmd().(model.CombatEnded); !ok || got.Victor != model.VictorPlayer {
		t.Errorf("got %+v, want CombatEnded{VictorPlayer}", cmd())
	}
}
