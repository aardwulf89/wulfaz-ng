package tea

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func interModel(choice model.ChoiceType, picks int) Model {
	return Model{
		Version:        1,
		Phase:          model.PhaseInterCombat,
		Seed:           11,
		FightNumber:    1,
		Content:        testContent(),
		PlayerRoster:   damagedRoster(),
		ChoiceType:     choice,
		PicksRemaining: picks,
	}
}

func setHealth(u entity.Unit, hp int) entity.Unit {
	attr := u.Attributes["health"]
	attr.Base = hp
	return withAttribute(u, "health", attr)
}

func TestRunStarted_StartsEasyFight(t *testing.T) {
	m := Model{Version: 1, Phase: model.PhaseMenu, Seed: 3}
	m, cmd := m.Update(model.RunStarted{Content: testContent(), Roster: damagedRoster()})
	if len(m.PlayerRoster) != 3 || len(m.Content.Encounters) != 6 {
		t.Fatal("RunStarted must store roster and content")
	}
	started, ok := cmd().(model.CombatStarted)
	if !ok {
		t.Fatalf("expected CombatStarted, got %T", cmd())
	}
	m, _ = m.Update(started)
	if m.Phase != model.PhaseCombat || m.CurrentTier != "easy" || m.FightNumber != 1 {
		t.Errorf("got phase=%d tier=%q fight=%d", m.Phase, m.CurrentTier, m.FightNumber)
	}
}

func TestCombatEnded_Win_PicksByTier(t *testing.T) {
	m := interModel(model.ChoiceFight, 0)
	m.Phase = model.PhaseCombat
	m.CurrentTier = "medium"
	m.Combat.PlayerUnits = damagedRoster()

	m, cmd := m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceReward || m.PicksRemaining != 2 {
		t.Fatalf("got phase=%d choice=%d picks=%d", m.Phase, m.ChoiceType, m.PicksRemaining)
	}
	drawn, ok := cmd().(model.RewardOptionsDrawn)
	if !ok {
		t.Fatalf("expected RewardOptionsDrawn, got %T", cmd())
	}
	m, _ = m.Update(drawn)
	if len(m.RewardOptions) != 3 {
		t.Errorf("want 3 item options, got %d", len(m.RewardOptions))
	}
}

func TestCombatEnded_Win_RestoresAllUnits(t *testing.T) {
	m := interModel(model.ChoiceFight, 0)
	m.Phase = model.PhaseCombat
	m.CurrentTier = "easy"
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

// Spec E Q8: reward screens alternate across the whole run, starting with a
// level-up: a hard win's 3 screens are level-up, face, level-up; the next
// win's first screen is a face upgrade.
func TestRewardScreens_Alternate(t *testing.T) {
	c := lineContent()
	m := interModel(model.ChoiceFight, 0)
	m.Content = c
	m.PlayerRoster = lineRoster(c, "alpha", "alpha", "beta", "beta")
	m.Phase = model.PhaseCombat
	m.CurrentTier = "hard"
	m.Combat.PlayerUnits = m.PlayerRoster

	var kinds []string
	m, cmd := m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	for m.ChoiceType == model.ChoiceReward {
		m, _ = m.Update(cmd())
		if len(m.RewardOptions) == 0 {
			t.Fatalf("screen %d: no options", len(kinds)+1)
		}
		kinds = append(kinds, m.RewardOptions[0].Kind)
		m, cmd = m.Update(model.ChoiceSelected{Index: 0})
	}
	m, _ = m.Update(cmd())                            // FightOptionsDrawn
	m, cmd = m.Update(model.ChoiceSelected{Index: 0}) // easy fight
	m, _ = m.Update(cmd())                            // CombatStarted
	m, cmd = m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	m, _ = m.Update(cmd())
	if len(m.RewardOptions) == 0 {
		t.Fatal("screen after the easy win: no options")
	}
	kinds = append(kinds, m.RewardOptions[0].Kind)

	want := []string{model.KindLevelUp, model.KindItem, model.KindLevelUp, model.KindItem}
	if !reflect.DeepEqual(kinds, want) || m.RewardScreens != 4 {
		t.Errorf("screen kinds = %v (RewardScreens %d), want %v (4)", kinds, m.RewardScreens, want)
	}
}

func TestChoiceSelected_ItemPickAppendsToBag(t *testing.T) {
	m := interModel(model.ChoiceReward, 2)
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
	if m2.PicksRemaining != 1 || m2.RewardOptions != nil {
		t.Errorf("want picks=1 and cleared options, got %d / %v", m2.PicksRemaining, m2.RewardOptions)
	}
	if _, ok := cmd().(model.RewardOptionsDrawn); !ok {
		t.Errorf("expected RewardOptionsDrawn, got %T", cmd())
	}
}

func TestChoiceSelected_LastPickDrawsFights(t *testing.T) {
	m := interModel(model.ChoiceReward, 1)
	m.RewardOptions = []model.RewardOption{{Kind: model.KindItem, ItemID: "a_item", Label: "A Item — +1 max HP"}}

	m, cmd := m.Update(model.ChoiceSelected{Index: 0})
	if m.ChoiceType != model.ChoiceFight || m.PicksRemaining != 0 {
		t.Fatalf("got choice=%d picks=%d", m.ChoiceType, m.PicksRemaining)
	}
	drawn, ok := cmd().(model.FightOptionsDrawn)
	if !ok {
		t.Fatalf("expected FightOptionsDrawn, got %T", cmd())
	}
	m, _ = m.Update(drawn)
	if len(m.FightOptions) != 3 {
		t.Errorf("want 3 fight options, got %d", len(m.FightOptions))
	}
}

func TestRewardOptionsDrawn_EmptySkips(t *testing.T) {
	m := interModel(model.ChoiceReward, 2)
	m, cmd := m.Update(model.RewardOptionsDrawn{})
	if m.PicksRemaining != 1 {
		t.Fatalf("empty screen must consume a pick, got %d", m.PicksRemaining)
	}
	if _, ok := cmd().(model.RewardOptionsDrawn); !ok {
		t.Fatalf("with picks left expected another reward draw, got %T", cmd())
	}

	m, cmd = m.Update(model.RewardOptionsDrawn{})
	if m.PicksRemaining != 0 || m.ChoiceType != model.ChoiceFight {
		t.Fatalf("got picks=%d choice=%d", m.PicksRemaining, m.ChoiceType)
	}
	if _, ok := cmd().(model.FightOptionsDrawn); !ok {
		t.Errorf("expected FightOptionsDrawn, got %T", cmd())
	}
}

func TestRewardOptionsDrawn_NothingEligibleReachesFight(t *testing.T) {
	m := interModel(model.ChoiceReward, 3)
	m.Content.Items = nil
	none := []entity.Unit{runUnit("cmd", 3, 12, 12, true, dmgDie(0))}
	for i := 0; i < 5; i++ {
		none = append(none, runUnit("m", 2, 8, 8, false, dmgDie(0)))
	}
	m.PlayerRoster = none
	r := &Runtime{model: m}
	r.Dispatch(model.RewardOptionsDrawn{})
	if r.model.ChoiceType != model.ChoiceFight || len(r.model.FightOptions) != 3 {
		t.Errorf("flow must reach fight choice, got choice=%d fights=%d", r.model.ChoiceType, len(r.model.FightOptions))
	}
}

func TestChoiceSelected_FightStartsCombat(t *testing.T) {
	m := interModel(model.ChoiceFight, 0)
	m.FightOptions = DrawFightOptions(m.Content, 1, 1, 1)().(model.FightOptionsDrawn).Options

	m, cmd := m.Update(model.ChoiceSelected{Index: 2})
	started, ok := cmd().(model.CombatStarted)
	if !ok {
		t.Fatalf("expected CombatStarted, got %T", cmd())
	}
	if started.Tier != "hard" || len(started.Combat.EnemyUnits) != 4 || len(started.Combat.PlayerUnits) != 3 {
		t.Errorf("unexpected combat: tier=%s enemies=%d players=%d",
			started.Tier, len(started.Combat.EnemyUnits), len(started.Combat.PlayerUnits))
	}
	if m.FightOptions != nil {
		t.Error("fight options must be cleared")
	}
	m, _ = m.Update(started)
	if m.FightNumber != 2 || m.CurrentTier != "hard" || m.Phase != model.PhaseCombat {
		t.Errorf("got fight=%d tier=%s phase=%d", m.FightNumber, m.CurrentTier, m.Phase)
	}
}

func TestChoiceSelected_IndexOutOfRange(t *testing.T) {
	m := interModel(model.ChoiceReward, 2)
	m.RewardOptions = []model.RewardOption{{Kind: model.KindItem, ItemID: "a_item", Label: "A Item — +1 max HP"}}
	for _, idx := range []int{2, 1, -1} {
		got, cmd := m.Update(model.ChoiceSelected{Index: idx})
		if !reflect.DeepEqual(got, m) || cmd != nil {
			t.Errorf("index %d must be a no-op", idx)
		}
	}
	f := interModel(model.ChoiceFight, 0) // no fight options yet
	if got, cmd := f.Update(model.ChoiceSelected{Index: 0}); !reflect.DeepEqual(got, f) || cmd != nil {
		t.Error("selecting with an empty fight list must be a no-op")
	}
}

func TestModel_JSONMarshal(t *testing.T) {
	m := interModel(model.ChoiceFight, 0)
	m.FightOptions = DrawFightOptions(m.Content, 1, 1, 1)().(model.FightOptionsDrawn).Options
	m.RewardOptions = DrawRewardOptions(m.Content, 1, m.PlayerRoster, false, 1, 2)().(model.RewardOptionsDrawn).Options
	if _, err := json.Marshal(m); err != nil {
		t.Errorf("json.Marshal(model): %v", err)
	}
}

// Final review Important #1: each fight must roll differently for the same roster.
func TestCombatStarted_RollsDifferPerFight(t *testing.T) {
	c := testContent()
	combat := newCombat(damagedRoster(), instantiateEncounter(encounterByID(c, "ogre_band"), c), nil, nil, nil)
	rolls := func(fightNumber int) model.RoundStarted {
		m := Model{Version: 1, Seed: 5, FightNumber: fightNumber}
		_, cmd := m.Update(model.CombatStarted{Combat: combat, Tier: "hard"})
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
	m := interModel(model.ChoiceFight, 0)
	m.Phase = model.PhaseCombat
	m.CurrentTier = "easy"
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
// the way the app does: start → win easy → 1 pick → hard fight → win → 3 picks.
func TestRunLoop_RealContent(t *testing.T) {
	t.Skip("H1.2: the shipped data has zones, not tiers; H1.3 rewrites this test for the route")
	content := realContent(t)
	roster, err := StartingRoster(content)
	if err != nil {
		t.Fatal(err)
	}

	r := NewRuntime(21)
	r.Dispatch(model.RunStarted{Content: content, Roster: roster})
	if r.model.Phase != model.PhaseCombat || r.model.CurrentTier != "easy" || r.model.FightNumber != 1 {
		t.Fatalf("first fight: phase=%d tier=%s fight=%d", r.model.Phase, r.model.CurrentTier, r.model.FightNumber)
	}

	r.Dispatch(model.CombatEnded{Victor: model.VictorPlayer})
	if r.model.PicksRemaining != 1 || len(r.model.RewardOptions) != 2 {
		t.Fatalf("after easy win: picks=%d options=%d, want 1 pick of 2 level-ups", r.model.PicksRemaining, len(r.model.RewardOptions))
	}
	for _, o := range r.model.RewardOptions {
		if o.Kind != model.KindLevelUp {
			t.Fatalf("run's first screen: option kind %q, want %q (spec E Q8)", o.Kind, model.KindLevelUp)
		}
	}
	leveled := r.model.RewardOptions[0].TargetUnitID
	r.Dispatch(model.ChoiceSelected{Index: 0})
	for _, u := range r.model.PlayerRoster {
		if u.ID == leveled && !strings.HasSuffix(u.TemplateID, "_2") {
			t.Errorf("%s: template %s after level-up, want a level-2 template", u.ID, u.TemplateID)
		}
	}
	if r.model.ChoiceType != model.ChoiceFight || len(r.model.FightOptions) != 3 {
		t.Fatalf("fight choice: type=%d options=%d", r.model.ChoiceType, len(r.model.FightOptions))
	}
	hardEnemies := len(r.model.FightOptions[2].EnemyUnits)

	r.Dispatch(model.ChoiceSelected{Index: 2})
	if r.model.Phase != model.PhaseCombat || r.model.CurrentTier != "hard" || r.model.FightNumber != 2 {
		t.Fatalf("hard fight: phase=%d tier=%s fight=%d", r.model.Phase, r.model.CurrentTier, r.model.FightNumber)
	}
	if len(r.model.Combat.EnemyUnits) != hardEnemies {
		t.Errorf("hard fight enemies: want %d, got %d", hardEnemies, len(r.model.Combat.EnemyUnits))
	}

	r.Dispatch(model.CombatEnded{Victor: model.VictorPlayer})
	if r.model.PicksRemaining != 3 {
		t.Errorf("after hard win want 3 picks, got %d", r.model.PicksRemaining)
	}
	if r.model.Phase == model.PhaseGameOver {
		t.Error("run must continue past fight 2")
	}
	if len(r.model.RewardOptions) != 3 || r.model.RewardOptions[0].Kind != model.KindItem {
		t.Fatalf("second screen: options %+v, want 3 items", r.model.RewardOptions)
	}
	picked := r.model.RewardOptions[0].ItemID
	r.Dispatch(model.ChoiceSelected{Index: 0})
	if !reflect.DeepEqual(r.model.Bag, []string{picked}) || len(r.model.RewardOptions) != 2 || r.model.RewardOptions[0].Kind != model.KindLevelUp {
		t.Errorf("after an item pick: bag %v, next screen %+v (want [%s], 2 level-ups)", r.model.Bag, r.model.RewardOptions, picked)
	}
	if _, err := json.Marshal(r.model); err != nil {
		t.Errorf("json.Marshal(model with real content): %v", err)
	}
}
