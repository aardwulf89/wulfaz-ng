package tea

import (
	"encoding/json"
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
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
	drawn, ok := cmd().(model.EventOptionsDrawn)
	if !ok {
		t.Fatalf("expected EventOptionsDrawn, got %T", cmd())
	}
	m, _ = m.Update(drawn)
	if len(m.EventOptions) != 3 {
		t.Errorf("want 3 event options, got %d", len(m.EventOptions))
	}
}

func TestCombatEnded_ReviveCommand_Dead(t *testing.T) {
	m := interModel(model.ChoiceFight, 0)
	m.Phase = model.PhaseCombat
	m.CurrentTier = "easy"
	r := damagedRoster()
	m.Combat.PlayerUnits = []entity.Unit{setHealth(r[0], 0), setHealth(r[1], 0), r[2]}

	m, _ = m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if len(m.PlayerRoster) != 2 {
		t.Fatalf("want command + player_2, got %d units", len(m.PlayerRoster))
	}
	if !m.PlayerRoster[0].IsCommand() || health(m.PlayerRoster[0]) != 1 {
		t.Errorf("command must be first at 1 HP, got %+v", m.PlayerRoster[0].Attributes["health"])
	}
	if m.PlayerRoster[1].ID != "player_2" {
		t.Errorf("dead player_1 must be removed, got %s", m.PlayerRoster[1].ID)
	}
}

func TestCombatEnded_ReviveCommand_Missing(t *testing.T) {
	m := interModel(model.ChoiceFight, 0)
	m.Phase = model.PhaseCombat
	m.CurrentTier = "easy"
	r := damagedRoster()
	m.PlayerRoster = []entity.Unit{setHealth(r[0], 7), r[2]}
	m.Combat.PlayerUnits = []entity.Unit{r[2]} // command already removed at round end

	m, _ = m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if len(m.PlayerRoster) != 2 || m.PlayerRoster[0].ID != "player_cmd" || health(m.PlayerRoster[0]) != 1 {
		t.Errorf("command must be restored first at 1 HP, got %+v", m.PlayerRoster)
	}
}

func TestChoiceSelected_AppliesEventAndRedraws(t *testing.T) {
	m := interModel(model.ChoiceReward, 2)
	m.EventOptions = []model.EventOption{{EventID: "field_repairs", Kind: "repair", Amount: 3}}

	m, cmd := m.Update(model.ChoiceSelected{Index: 0})
	if health(m.PlayerRoster[1]) != 8 || health(m.PlayerRoster[0]) != 12 {
		t.Errorf("repair not applied: cmd=%d p1=%d", health(m.PlayerRoster[0]), health(m.PlayerRoster[1]))
	}
	if m.PicksRemaining != 1 || m.EventOptions != nil {
		t.Errorf("want picks=1 and cleared options, got %d / %v", m.PicksRemaining, m.EventOptions)
	}
	if _, ok := cmd().(model.EventOptionsDrawn); !ok {
		t.Errorf("expected EventOptionsDrawn, got %T", cmd())
	}
}

func TestChoiceSelected_LastPickDrawsFights(t *testing.T) {
	m := interModel(model.ChoiceReward, 1)
	m.EventOptions = []model.EventOption{{EventID: "field_repairs", Kind: "repair", Amount: 3}}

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

func TestEventOptionsDrawn_EmptySkips(t *testing.T) {
	m := interModel(model.ChoiceReward, 2)
	m, cmd := m.Update(model.EventOptionsDrawn{})
	if m.PicksRemaining != 1 {
		t.Fatalf("empty screen must consume a pick, got %d", m.PicksRemaining)
	}
	if _, ok := cmd().(model.EventOptionsDrawn); !ok {
		t.Fatalf("with picks left expected another event draw, got %T", cmd())
	}

	m, cmd = m.Update(model.EventOptionsDrawn{})
	if m.PicksRemaining != 0 || m.ChoiceType != model.ChoiceFight {
		t.Fatalf("got picks=%d choice=%d", m.PicksRemaining, m.ChoiceType)
	}
	if _, ok := cmd().(model.FightOptionsDrawn); !ok {
		t.Errorf("expected FightOptionsDrawn, got %T", cmd())
	}
}

func TestEventOptionsDrawn_NothingEligibleReachesFight(t *testing.T) {
	m := interModel(model.ChoiceReward, 3)
	none := []entity.Unit{runUnit("cmd", 3, 12, 12, true, dmgDie(0))}
	for i := 0; i < 5; i++ {
		none = append(none, runUnit("m", 2, 8, 8, false, dmgDie(0)))
	}
	m.PlayerRoster = none
	r := &Runtime{model: m}
	r.Dispatch(model.EventOptionsDrawn{})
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
	m.EventOptions = []model.EventOption{{EventID: "field_repairs", Kind: "repair", Amount: 3}}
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

func TestChoiceSelected_RequiresInterCombat(t *testing.T) {
	m := interModel(model.ChoiceReward, 2)
	m.Phase = model.PhaseCombat
	m.EventOptions = []model.EventOption{{EventID: "field_repairs", Kind: "repair", Amount: 3}}
	if got, cmd := m.Update(model.ChoiceSelected{Index: 0}); !reflect.DeepEqual(got, m) || cmd != nil {
		t.Error("ChoiceSelected outside PhaseInterCombat must be a no-op")
	}
}

func TestModel_JSONMarshal(t *testing.T) {
	m := interModel(model.ChoiceFight, 0)
	m.FightOptions = DrawFightOptions(m.Content, 1, 1, 1)().(model.FightOptionsDrawn).Options
	m.EventOptions = DrawEventOptions(m.Content, 1, m.PlayerRoster, 1, 2)().(model.EventOptionsDrawn).Options
	if _, err := json.Marshal(m); err != nil {
		t.Errorf("json.Marshal(model): %v", err)
	}
}

// Final review Important #1: each fight must roll differently for the same roster.
func TestCombatStarted_RollsDifferPerFight(t *testing.T) {
	c := testContent()
	combat := newCombat(damagedRoster(), instantiateEncounter(encounterByID(c, "heavy_lance"), c))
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
	reg := template.NewRegistry()
	for dir, load := range map[string]func(string, *template.Registry) error{
		"units":      template.LoadUnitsFromDir,
		"encounters": template.LoadEncountersFromDir,
		"events":     template.LoadEventsFromDir,
	} {
		if err := load("../../data/templates/"+dir, reg); err != nil {
			t.Fatalf("load %s: %v", dir, err)
		}
	}
	roster := damagedRoster()

	r := NewRuntime(21)
	r.Dispatch(model.RunStarted{Content: reg.Snapshot(), Roster: roster})
	if r.model.Phase != model.PhaseCombat || r.model.CurrentTier != "easy" || r.model.FightNumber != 1 {
		t.Fatalf("first fight: phase=%d tier=%s fight=%d", r.model.Phase, r.model.CurrentTier, r.model.FightNumber)
	}

	r.Dispatch(model.CombatEnded{Victor: model.VictorPlayer})
	if r.model.PicksRemaining != 1 || len(r.model.EventOptions) == 0 {
		t.Fatalf("after easy win: picks=%d options=%d", r.model.PicksRemaining, len(r.model.EventOptions))
	}
	r.Dispatch(model.ChoiceSelected{Index: 0})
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
	if _, err := json.Marshal(r.model); err != nil {
		t.Errorf("json.Marshal(model with real content): %v", err)
	}
}
