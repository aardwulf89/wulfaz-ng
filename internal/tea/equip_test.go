package tea

import (
	"encoding/json"
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// equipItems are the local items of the G2.6 tests.
func equipItems() map[string]template.ItemTemplate {
	return map[string]template.ItemTemplate{
		"shield4": {ID: "shield4", Name: "Shield 4", Effects: []template.ItemEffect{{Kind: template.ItemSetSide, Side: "left", Type: "shield", Value: 4}}},
		"vest":    {ID: "vest", Name: "Vest", Effects: []template.ItemEffect{{Kind: template.ItemMaxHP, Amount: 1}}},
		"armour":  {ID: "armour", Name: "Armour", Effects: []template.ItemEffect{{Kind: template.ItemMaxHP, Amount: 2}}},
	}
}

func unitByID(us []entity.Unit, id string) entity.Unit {
	for _, u := range us {
		if u.ID == id {
			return u
		}
	}
	panic("no unit " + id)
}

func maxHealth(u entity.Unit) int { return u.Attributes["max_health"].Base }

func TestNewCombat_FoldsEquippedItems(t *testing.T) {
	roster := damagedRoster()
	c := newCombat(roster, nil, map[string][2]string{"player_2": {"shield4", ""}}, equipItems(), nil)
	if got := unitByID(c.PlayerUnits, "player_2").Dice[0].Faces[1]; got != (entity.DieFace{Type: entity.DieShield, Value: 4}) {
		t.Errorf("combat face 1 = %v, want shield 4", got)
	}
	if got := unitByID(roster, "player_2").Dice[0].Faces[1]; got != (entity.DieFace{Type: entity.DieDamage, Value: 2}) {
		t.Errorf("roster face 1 = %v, want damage 2", got)
	}
}

func TestNewCombat_EffectiveMaxHP(t *testing.T) {
	c := newCombat(damagedRoster(), nil, map[string][2]string{"player_2": {"vest", ""}}, equipItems(), nil)
	u := unitByID(c.PlayerUnits, "player_2")
	if maxHealth(u) != 5 || health(u) != 5 {
		t.Errorf("HP %d/%d, want 5/5", health(u), maxHealth(u))
	}
}

func TestNewCombat_DiedHalvesEffectiveMax(t *testing.T) {
	c := newCombat(damagedRoster(), nil, map[string][2]string{"player_1": {"armour", ""}}, equipItems(), map[string]bool{"player_1": true})
	u := unitByID(c.PlayerUnits, "player_1")
	if maxHealth(u) != 10 || health(u) != 5 {
		t.Errorf("HP %d/%d, want 5/10", health(u), maxHealth(u))
	}
}

func TestNewCombat_CommanderNotFolded(t *testing.T) {
	cmd := runUnit("player_cmd", 3, 0, 0, true, dmgDie(2, 3, 0, 0, 0, 0))
	cmd.Position = -1
	roster := append([]entity.Unit{cmd}, damagedRoster()...)
	c := newCombat(roster, nil, map[string][2]string{"player_cmd": {"shield4", "vest"}}, equipItems(), nil)
	if !reflect.DeepEqual(unitByID(c.PlayerUnits, "player_cmd"), roster[0]) {
		t.Errorf("commander was folded: %+v", unitByID(c.PlayerUnits, "player_cmd"))
	}
}

func TestRunStarted_EquippedForRegularUnits(t *testing.T) {
	content := realContent(t)
	roster, err := StartingRoster(content)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := Model{Version: 1, Phase: model.PhaseMenu, Seed: 3}.Update(model.RunStarted{Content: content, Roster: roster})
	want := map[string][2]string{}
	for i := 1; i <= 5; i++ {
		want["player_"+string(rune('0'+i))] = [2]string{"", ""}
	}
	if !reflect.DeepEqual(m.Equipped, want) {
		t.Errorf("Equipped = %v, want %v", m.Equipped, want)
	}
	if len(m.Bag) != 0 {
		t.Errorf("Bag = %v, want empty", m.Bag)
	}
}

// startPickedFight takes the fight card that cmd draws and returns the
// CombatStarted it produces.
func startPickedFight(t *testing.T, m Model, cmd model.Cmd) (Model, model.CombatStarted) {
	t.Helper()
	drawn, ok := cmd().(model.NextFightDrawn)
	if !ok {
		t.Fatalf("expected NextFightDrawn, got %T", cmd())
	}
	m, _ = m.Update(drawn)
	m, cmd = m.Update(model.ChoiceSelected{Index: 0})
	started, ok := cmd().(model.CombatStarted)
	if !ok {
		t.Fatalf("expected CombatStarted, got %T", cmd())
	}
	return m, started
}

// Review Focus 1: equipped items follow the unit ID through a level-up.
func TestLevelUp_KeepsEquippedItems(t *testing.T) {
	c := lineContent()
	c.Items = equipItems()
	m := interModel(model.ChoiceReward)
	m.Content = c
	m.PlayerRoster = lineRoster(c, "alpha")
	m.Equipped = map[string][2]string{"player_1": {"shield4", "vest"}}
	m.RewardOptions = []model.RewardOption{levelUpOption(c, "player_1", "alpha_2")}

	m, cmd := m.Update(model.ChoiceSelected{Index: 0})
	m, started := startPickedFight(t, m, cmd)
	if !reflect.DeepEqual(m.Equipped, map[string][2]string{"player_1": {"shield4", "vest"}}) {
		t.Errorf("Equipped = %v, want player_1 kept", m.Equipped)
	}
	u := unitByID(started.Combat.PlayerUnits, "player_1")
	want := entity.CopyDiceSlice(c.Units["alpha_2"].Dice)
	want[0].Faces[1] = entity.DieFace{Type: entity.DieShield, Value: 4}
	if u.TemplateID != "alpha_2" || !reflect.DeepEqual(u.Dice, want) {
		t.Errorf("combat unit %s dice %+v, want alpha_2 with shield 4 on face 1: %+v", u.TemplateID, u.Dice, want)
	}
	// vest: the next fight's HP is the new effective max, alpha_2's 10 + 1.
	if health(u) != 11 || maxHealth(u) != 11 {
		t.Errorf("HP %d/%d, want 11/11 (alpha_2's max + vest)", health(u), maxHealth(u))
	}
}

// Spec G Q1: the roster never holds item effects.
func TestCombatEnded_RosterHoldsNoItemEffects(t *testing.T) {
	m := interModel(model.ChoiceFight)
	m.Content.Items = equipItems()
	m.Equipped = map[string][2]string{"player_2": {"shield4", "vest"}}
	m, started := startPickedFight(t, m, DrawNextFight(m.Content, m.Seed, m.FightNumber+1, 1, ""))
	if maxHealth(unitByID(started.Combat.PlayerUnits, "player_2")) != 5 {
		t.Fatal("the fight did not fold the equipped items")
	}
	m, _ = m.Update(started)
	m, _ = m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	u := unitByID(m.PlayerRoster, "player_2")
	if !reflect.DeepEqual(u.Dice, []entity.Die{dmgDie(1, 2, 2, 3, 0, 0)}) || maxHealth(u) != 4 {
		t.Errorf("roster player_2 dice %+v max %d, want the template die and max 4", u.Dice, maxHealth(u))
	}
}

func TestModel_JSONMarshal_BagAndEquipped(t *testing.T) {
	m := interModel(model.ChoiceFight)
	m.Bag = []string{"vest"}
	m.Equipped = map[string][2]string{"player_1": {"shield4", ""}}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("json.Marshal(model): %v", err)
	}
	var back Model
	if err := json.Unmarshal(b, &back); err != nil || !reflect.DeepEqual(back.Equipped, m.Equipped) || !reflect.DeepEqual(back.Bag, m.Bag) {
		t.Errorf("round trip: bag %v equipped %v (err %v)", back.Bag, back.Equipped, err)
	}
}
