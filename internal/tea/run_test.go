package tea

import (
	"fmt"
	"maps"
	"reflect"
	"strings"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// ===== Test helpers =====

func dmgDie(values ...int) entity.Die {
	d := entity.Die{}
	for _, v := range values {
		if v == 0 {
			d.Faces = append(d.Faces, entity.DieFace{Type: entity.DieBlank})
		} else {
			d.Faces = append(d.Faces, entity.DieFace{Type: entity.DieDamage, Value: v})
		}
	}
	return d
}

func runUnit(id string, width, hp, maxHP int, command bool, dice ...entity.Die) entity.Unit {
	u := entity.Unit{
		ID: id, TemplateID: id,
		Attributes: map[string]core.Attribute{
			"combat_width": {Name: "combat_width", Base: width},
		},
		Dice: dice,
	}
	if command {
		u.Tags = []core.Tag{"command"} // spec E Q1: commanders have no HP (hp, maxHP ignored)
		return u
	}
	u.Attributes["health"] = core.Attribute{Name: "health", Base: hp, Min: 0}
	u.Attributes["max_health"] = core.Attribute{Name: "max_health", Base: maxHP}
	u.Attributes["shields"] = core.Attribute{Name: "shields", Base: 0, Min: 0}
	return u
}

func health(u entity.Unit) int { return u.Attributes["health"].Base }

func testContent() template.Content {
	return template.Content{
		Units: map[string]entity.Unit{
			"goblin":   runUnit("goblin", 1, 4, 4, false, dmgDie(1, 2, 2, 3, 0, 0)),
			"orc":      runUnit("orc", 2, 8, 8, false, dmgDie(1, 2, 2, 3, 0, 0), dmgDie(1, 2, 2, 3, 0, 0)),
			"ogre":     runUnit("ogre", 3, 12, 12, false, dmgDie(3, 4, 4, 5, 0, 0)),
			"warchief": runUnit("warchief", 3, 12, 12, true, dmgDie(2, 3, 0, 0, 0, 0)),
		},
		Route: template.Route{ID: "t", Zones: []template.Zone{
			{ID: "z1", Name: "Zone One", Fights: 2},
			{ID: "z2", Name: "Zone Two", Fights: 2},
		}},
		Encounters: []template.EncounterTemplate{
			{ID: "z1_a", Name: "Goblin Pair", Zone: "z1", Command: "warchief", Units: []string{"goblin", "goblin"}},
			{ID: "z1_b", Name: "Lone Orc", Zone: "z1", Command: "warchief", Units: []string{"orc"}},
			{ID: "z1_boss", Name: "Ogre Chief", Zone: "z1", Boss: true, Command: "warchief", Units: []string{"ogre", "goblin"}},
			{ID: "z2_a", Name: "Orc Pair", Zone: "z2", Command: "warchief", Units: []string{"orc", "orc"}},
			{ID: "z2_boss", Name: "Ogre Band", Zone: "z2", Boss: true, Command: "warchief", Units: []string{"ogre", "orc", "orc"}},
		},
		Items: map[string]template.ItemTemplate{
			"a_item": {ID: "a_item", Name: "A Item", Description: "+1 max HP", Effects: []template.ItemEffect{{Kind: template.ItemMaxHP, Amount: 1}}},
			"b_item": {ID: "b_item", Name: "B Item", Description: "Left side becomes Shield 4", Effects: []template.ItemEffect{{Kind: template.ItemSetSide, Side: "left", Type: "shield", Value: 4}}},
			"c_item": {ID: "c_item", Name: "C Item", Description: "+1 to all sides", Effects: []template.ItemEffect{{Kind: template.ItemAddPips, Side: "all", Amount: 1}}},
			"d_item": {ID: "d_item", Name: "D Item", Description: "Blank sides become Heal 1", Effects: []template.ItemEffect{{Kind: template.ItemSetSide, Match: "blank", Type: "heal", Value: 1}}},
		},
	}
}

// damagedRoster: command (12 max, damaged) + medium (damaged) + small. Width 3.
func damagedRoster() []entity.Unit {
	return []entity.Unit{
		runUnit("player_cmd", 3, 10, 12, true, dmgDie(2, 3, 0, 0, 0, 0)),
		runUnit("player_1", 2, 6, 8, false, dmgDie(1, 2, 2, 3, 0, 0), dmgDie(1, 2, 2, 3, 0, 0)),
		runUnit("player_2", 1, 4, 4, false, dmgDie(1, 2, 2, 3, 0, 0)),
	}
}

func encounterByID(c template.Content, id string) template.EncounterTemplate {
	for _, e := range c.Encounters {
		if e.ID == id {
			return e
		}
	}
	panic("no encounter " + id)
}

// ===== Tests =====

func TestDrawRewardOptions_Deterministic(t *testing.T) {
	c := testContent()
	roster := damagedRoster()
	a := DrawRewardOptions(c, 42, roster, false, 1, 3)()
	b := DrawRewardOptions(c, 42, roster, false, 1, 3)()
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same inputs produced different options")
	}
	differs := false
	for draw := 4; draw < 9; draw++ {
		if !reflect.DeepEqual(a, DrawRewardOptions(c, 42, roster, false, 1, draw)()) {
			differs = true
		}
	}
	if !differs {
		t.Error("draw counter never changed the options")
	}
	lc := lineContent()
	lr := lineRoster(lc, "alpha", "alpha", "beta")
	if !reflect.DeepEqual(DrawRewardOptions(lc, 42, lr, true, 1, 3)(), DrawRewardOptions(lc, 42, lr, true, 1, 3)()) {
		t.Error("same inputs produced different level-up options")
	}
}

// ===== Item reward screens (spec G Q4) =====

func TestDrawItemOptions_ThreeDistinct(t *testing.T) {
	c := testContent()
	for seed := int64(1); seed <= 20; seed++ {
		opts := drawItemOptions(c, nil, newRand(seed))
		if len(opts) != 3 {
			t.Fatalf("seed %d: %d options, want 3", seed, len(opts))
		}
		seen := map[string]bool{}
		for _, o := range opts {
			it, ok := c.Items[o.ItemID]
			if o.Kind != model.KindItem || !ok || seen[o.ItemID] {
				t.Errorf("seed %d: option %+v, want a distinct item from Content.Items", seed, o)
			}
			seen[o.ItemID] = true
			if want := it.Name + " — " + it.Description; o.Label != want {
				t.Errorf("seed %d: label %q, want %q", seed, o.Label, want)
			}
		}
	}
}

func TestDrawItemOptions_Deterministic(t *testing.T) {
	c := testContent()
	a := drawItemOptions(c, nil, newRand(0))
	if !reflect.DeepEqual(a, drawItemOptions(c, nil, newRand(0))) {
		t.Fatal("same seed produced different item options")
	}
	for seed := int64(1); seed <= 20; seed++ {
		if drawItemOptions(c, nil, newRand(seed))[0].ItemID != a[0].ItemID {
			return
		}
	}
	t.Error("seeds 1..20 all gave seed 0's first item")
}

func TestDrawItemOptions_FewItems(t *testing.T) {
	c := testContent()
	c.Items = map[string]template.ItemTemplate{"a_item": c.Items["a_item"], "b_item": c.Items["b_item"]}
	if opts := drawItemOptions(c, nil, newRand(1)); len(opts) != 2 {
		t.Errorf("2 items: %d options, want 2", len(opts))
	}
	c.Items = nil
	if opts := drawItemOptions(c, nil, newRand(1)); opts != nil {
		t.Errorf("no items: options %+v, want nil", opts)
	}
}

func optionKinds(msg model.Msg) []string {
	kinds := []string{}
	for _, o := range msg.(model.RewardOptionsDrawn).Options {
		kinds = append(kinds, o.Kind)
	}
	return kinds
}

func nextFight(t *testing.T, cmd model.Cmd) model.FightOption {
	t.Helper()
	drawn, ok := cmd().(model.NextFightDrawn)
	if !ok {
		t.Fatalf("expected NextFightDrawn, got %T", cmd())
	}
	return drawn.Fight
}

func TestDrawNextFight_NormalFight(t *testing.T) {
	f := nextFight(t, DrawNextFight(testContent(), 9, 1, 1, ""))
	if f.Fight != 1 || f.Boss || f.ZoneName != "Zone One" || (f.EncounterID != "z1_a" && f.EncounterID != "z1_b") {
		t.Errorf("fight 1 = %+v, want a normal Zone One encounter", f)
	}
	if len(f.EnemyUnits) == 0 || f.EnemyUnits[0].ID != "enemy_cmd" || !f.EnemyUnits[0].IsCommand() {
		t.Error("command must be first with ID enemy_cmd")
	}
	for j, u := range f.EnemyUnits[1:] {
		if want := "enemy_" + string(rune('1'+j)); u.ID != want {
			t.Errorf("unit %d: want %s, got %s", j, want, u.ID)
		}
	}
}

func TestDrawNextFight_BossFight(t *testing.T) {
	f := nextFight(t, DrawNextFight(testContent(), 9, 2, 1, "z1_a"))
	if f.EncounterID != "z1_boss" || !f.Boss || f.ZoneName != "Zone One" || f.Name != "Ogre Chief" || f.Fight != 2 {
		t.Errorf("fight 2 = %+v, want the Zone One boss", f)
	}
}

func TestDrawNextFight_AvoidsPrevious(t *testing.T) {
	for seed := int64(1); seed <= 50; seed++ {
		if f := nextFight(t, DrawNextFight(testContent(), seed, 1, 1, "z1_a")); f.EncounterID != "z1_b" {
			t.Fatalf("seed %d: got %s, want z1_b (z1_a was the previous fight)", seed, f.EncounterID)
		}
	}
}

func TestDrawNextFight_SingleEncounterPoolRepeats(t *testing.T) {
	if f := nextFight(t, DrawNextFight(testContent(), 3, 3, 1, "z2_a")); f.EncounterID != "z2_a" {
		t.Errorf("got %s, want z2_a: a one-encounter pool repeats", f.EncounterID)
	}
}

func TestDrawNextFight_Deterministic(t *testing.T) {
	a := nextFight(t, DrawNextFight(testContent(), 7, 1, 4, ""))
	b := nextFight(t, DrawNextFight(testContent(), 7, 1, 4, ""))
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed, fight and draw must draw the same fight")
	}
}

func TestRewardIsLevelUp(t *testing.T) {
	for fight, want := range map[int]bool{1: true, 2: false, 3: true, 18: false, 19: true} {
		if got := RewardIsLevelUp(fight); got != want {
			t.Errorf("RewardIsLevelUp(%d) = %v, want %v", fight, got, want)
		}
	}
}

func TestFightLabel(t *testing.T) {
	c := testContent()
	if got := FightLabel(c, 3); got != "Fight 3/4 — Zone Two" {
		t.Errorf("FightLabel(3) = %q", got)
	}
	if got := FightLabel(c, 5); got != "" {
		t.Errorf("FightLabel(5) = %q, want empty past the route", got)
	}
}

func TestFightLabel_RealRoute(t *testing.T) {
	if got := FightLabel(realContent(t), 3); got != "Fight 3/20 — Borderlands" {
		t.Errorf("got %q", got)
	}
}

func TestStartingHP(t *testing.T) {
	cases := []struct {
		maxHP int
		died  bool
		want  int
	}{{8, false, 8}, {8, true, 4}, {7, true, 3}, {1, true, 1}, {10, true, 5}}
	for _, c := range cases {
		if got := startingHP(c.maxHP, c.died); got != c.want {
			t.Errorf("startingHP(%d, %v) = %d, want %d", c.maxHP, c.died, got, c.want)
		}
	}
}

func TestRosterAfterWin(t *testing.T) {
	prev := func() []entity.Unit {
		return []entity.Unit{
			runUnit("player_cmd", 3, 0, 0, true, dmgDie(2, 3, 0, 0, 0, 0)),
			runUnit("p1", 2, 8, 8, false, dmgDie(1, 2, 2, 3, 0, 0)),
			runUnit("p2", 2, 8, 8, false, dmgDie(1, 2, 2, 3, 0, 0)),
			runUnit("p3", 2, 7, 7, false, dmgDie(1, 2, 2, 3, 0, 0)),
			runUnit("p4", 2, 8, 8, false, dmgDie(1, 2, 2, 3, 0, 0)),
		}
	}
	combat := func() []entity.Unit {
		p := prev()
		p1 := setHealth(p[1], 2)
		sh := p1.Attributes["shields"]
		sh.Base = 3
		p1 = withAttribute(p1, "shields", sh)
		return []entity.Unit{p[0], p1, setHealth(p[2], 0)} // p3, p4 removed at round end
	}
	prevIn, combatIn := prev(), combat()

	roster, died := rosterAfterWin(prevIn, combatIn)

	var ids []string
	for _, u := range roster {
		ids = append(ids, u.ID)
	}
	if want := []string{"player_cmd", "p1", "p2", "p3", "p4"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for id, want := range map[string]int{"p1": 8, "p2": 4, "p3": 3, "p4": 4} {
		for _, u := range roster {
			if u.ID == id && health(u) != want {
				t.Errorf("%s HP = %d, want %d", id, health(u), want)
			}
		}
	}
	for _, u := range roster[1:] {
		if u.Attributes["shields"].Base != 0 {
			t.Errorf("%s shields = %d, want 0", u.ID, u.Attributes["shields"].Base)
		}
	}
	if want := map[string]bool{"p1": false, "p2": true, "p3": true, "p4": true}; !reflect.DeepEqual(died, want) {
		t.Errorf("died = %v, want %v", died, want)
	}
	if !reflect.DeepEqual(roster[0], prev()[0]) {
		t.Errorf("commander changed: %+v", roster[0])
	}
	if !reflect.DeepEqual(prevIn, prev()) || !reflect.DeepEqual(combatIn, combat()) {
		t.Error("rosterAfterWin mutated its inputs")
	}
}

func realContent(t *testing.T) template.Content {
	t.Helper()
	reg := template.NewRegistry()
	for dir, load := range map[string]func(string, *template.Registry) error{
		"units":      template.LoadUnitsFromDir,
		"encounters": template.LoadEncountersFromDir,
		"items":      template.LoadItemsFromDir,
		"routes":     template.LoadRoutesFromDir,
	} {
		if err := load("../../data/templates/"+dir, reg); err != nil {
			t.Fatalf("load %s: %v", dir, err)
		}
	}
	return reg.Snapshot()
}

func TestStartingRoster(t *testing.T) {
	roster, err := StartingRoster(realContent(t))
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{"player_cmd", "player_1", "player_2", "player_3", "player_4", "player_5"}
	wantTmpl := []string{"warlord", "warrior", "archer", "knight", "cleric", "rogue"}
	wantPos := []int{-1, 0, 2, 4, 6, 8}
	if len(roster) != len(wantIDs) {
		t.Fatalf("len = %d, want %d", len(roster), len(wantIDs))
	}
	for i, u := range roster {
		if u.ID != wantIDs[i] || u.TemplateID != wantTmpl[i] || u.Position != wantPos[i] {
			t.Errorf("unit %d = (%s, %s, %d), want (%s, %s, %d)", i, u.ID, u.TemplateID, u.Position, wantIDs[i], wantTmpl[i], wantPos[i])
		}
	}
	if !roster[0].IsCommand() {
		t.Error("player_cmd must be the command unit")
	}
}

func TestStartingRoster_MissingTemplate(t *testing.T) {
	c := realContent(t)
	units := maps.Clone(c.Units)
	delete(units, "rogue")
	c.Units = units
	if _, err := StartingRoster(c); err == nil || !strings.Contains(err.Error(), "rogue") {
		t.Errorf("err = %v, want an error naming rogue", err)
	}
}

// A role without max_health would start every fight after a win at 0 HP
// (rosterAfterWin), and one without health could never die.
func TestStartingRoster_RoleWithoutHP(t *testing.T) {
	for _, attr := range []string{"health", "max_health"} {
		c := realContent(t)
		units := maps.Clone(c.Units)
		g := units["archer"]
		g.Attributes = maps.Clone(g.Attributes)
		delete(g.Attributes, attr)
		units["archer"] = g
		c.Units = units
		if _, err := StartingRoster(c); err == nil || !strings.Contains(err.Error(), "archer") || !strings.Contains(err.Error(), attr) {
			t.Errorf("%s: err = %v, want an error naming archer and %s", attr, err, attr)
		}
	}
}

// Level-ups draw from a starting unit's next-level pool, so each starting role
// must be a level-1 role template (spec E Q7).
func TestStartingRoster_NotLevelOne(t *testing.T) {
	cases := map[string]func(map[string]template.UnitLine){
		"archer": func(l map[string]template.UnitLine) { l["archer"] = template.UnitLine{Role: "archer", Level: 2} },
		"cleric": func(l map[string]template.UnitLine) { delete(l, "cleric") },
	}
	for id, breakIt := range cases {
		c := realContent(t)
		lines := maps.Clone(c.Lines)
		breakIt(lines)
		c.Lines = lines
		if _, err := StartingRoster(c); err == nil || !strings.Contains(err.Error(), id) || !strings.Contains(err.Error(), "level-1") {
			t.Errorf("%s: err = %v, want an error naming %s as not a level-1 role template", id, err, id)
		}
	}
}

// ===== Level-ups (spec E Q7) =====

// lineContent is testContent plus role lines: alpha levels 1-3 (8/10/12 HP,
// dice dmgDie(1,2,0) x2, +1 per level) and beta levels 1-2 (8/10 HP, dice
// dmgDie(2,0) x2, +1 per level).
func lineContent() template.Content {
	c := testContent()
	units := maps.Clone(c.Units)
	c.Lines = map[string]template.UnitLine{}
	add := func(id, role string, level int, faces ...int) {
		d := dmgDie(faces...)
		units[id] = runUnit(id, 2, 6+2*level, 6+2*level, false, d, dmgDie(faces...))
		c.Lines[id] = template.UnitLine{Role: role, Level: level}
	}
	add("alpha", "alpha", 1, 1, 2, 0)
	add("alpha_2", "alpha", 2, 2, 3, 0)
	add("alpha_3", "alpha", 3, 3, 4, 0)
	add("beta", "beta", 1, 2, 0)
	add("beta_2", "beta", 2, 3, 0)
	c.Units = units
	return c
}

// lineRoster is player_cmd plus player_1.. instantiated from templateIDs, at
// positions 0, 2, 4, ...
func lineRoster(c template.Content, templateIDs ...string) []entity.Unit {
	cmd := runUnit("player_cmd", 3, 0, 0, true, dmgDie(2, 3, 0))
	cmd.Position = -1
	r := []entity.Unit{cmd}
	for i, tid := range templateIDs {
		u := instantiate(c, tid, fmt.Sprintf("player_%d", i+1))
		u.Position = 2 * i
		r = append(r, u)
	}
	return r
}

func unitIDs(us []entity.Unit) []string {
	ids := []string{}
	for _, u := range us {
		ids = append(ids, u.ID)
	}
	return ids
}

func levelUpOption(c template.Content, unitID, tid string) model.RewardOption {
	return model.RewardOption{Kind: model.KindLevelUp, TargetUnitID: unitID, LevelUpTemplate: instantiate(c, tid, tid)}
}

func TestRewardDraw_LevelUpDueFallsBackToItem(t *testing.T) {
	c := lineContent()
	got := optionKinds(DrawRewardOptions(c, 1, lineRoster(c, "alpha_3", "beta_2"), true, 1, 1)())
	if want := []string{model.KindItem, model.KindItem, model.KindItem}; !reflect.DeepEqual(got, want) {
		t.Errorf("kinds = %v, want %v", got, want)
	}
}

func TestRewardDraw_ItemDueFallsBackToLevelUp(t *testing.T) {
	c := lineContent()
	c.Items = nil
	got := optionKinds(DrawRewardOptions(c, 1, lineRoster(c, "alpha", "beta"), false, 1, 1)())
	if want := []string{model.KindLevelUp, model.KindLevelUp}; !reflect.DeepEqual(got, want) {
		t.Errorf("kinds = %v, want %v", got, want)
	}
}

func TestRewardDraw_NeitherEligible(t *testing.T) {
	c := lineContent()
	c.Items = nil
	for _, due := range []bool{true, false} {
		if got := optionKinds(DrawRewardOptions(c, 1, lineRoster(c, "alpha_3", "beta_2"), due, 1, 1)()); len(got) != 0 {
			t.Errorf("levelUpDue=%v: kinds = %v, want none", due, got)
		}
	}
}

func TestLevelUpEligible_LowestLevelFirst(t *testing.T) {
	c := lineContent()
	cases := []struct {
		roster []string
		want   []string
	}{
		{[]string{"alpha", "alpha_2", "beta"}, []string{"player_1", "player_3"}},
		{[]string{"alpha_2", "beta_2", "alpha_3"}, []string{"player_1"}}, // beta_2 tops its line
		{[]string{"alpha_3", "beta_2"}, []string{}},
	}
	for _, tc := range cases {
		if got := unitIDs(levelUpEligible(c, lineRoster(c, tc.roster...))); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("roster %v: eligible = %v, want %v", tc.roster, got, tc.want)
		}
	}
}

func TestDrawLevelUp_TwoDistinctUnits(t *testing.T) {
	c := lineContent()
	roster := lineRoster(c, "alpha", "alpha", "beta")
	next := map[string]string{"player_1": "alpha_2", "player_2": "alpha_2", "player_3": "beta_2"}
	for seed := int64(1); seed <= 20; seed++ {
		opts := drawLevelUpOptions(c, roster, newRand(seed))
		if len(opts) != 2 || opts[0].TargetUnitID == opts[1].TargetUnitID {
			t.Fatalf("seed %d: want 2 options on distinct units, got %+v", seed, opts)
		}
		for _, o := range opts {
			if o.Kind != model.KindLevelUp || o.LevelUpTemplate.TemplateID != next[o.TargetUnitID] {
				t.Errorf("seed %d: option %s → %s (kind %s), want → %s", seed, o.TargetUnitID, o.LevelUpTemplate.TemplateID, o.Kind, next[o.TargetUnitID])
			}
		}
	}
}

func TestDrawLevelUp_LowestLevelOnly(t *testing.T) {
	c := lineContent()
	opts := drawLevelUpOptions(c, lineRoster(c, "alpha_2", "beta", "alpha_2"), newRand(1))
	if len(opts) != 1 || opts[0].TargetUnitID != "player_2" || opts[0].LevelUpTemplate.TemplateID != "beta_2" {
		t.Errorf("want one option player_2 → beta_2, got %+v", opts)
	}
	if opts := drawLevelUpOptions(c, lineRoster(c, "alpha_3", "beta_2"), newRand(1)); len(opts) != 0 {
		t.Errorf("all units at the top of their lines: want no option, got %+v", opts)
	}
}

func TestLevelUpLabel(t *testing.T) {
	c := lineContent()
	opts := drawLevelUpOptions(c, lineRoster(c, "alpha"), newRand(1))
	if len(opts) != 1 || opts[0].Label != "Level up — player_1: alpha → alpha_2 (level 2)" {
		t.Errorf("got %+v", opts)
	}
}

func TestApplyLevelUp_KeepsIdentity(t *testing.T) {
	c := lineContent()
	roster := lineRoster(c, "alpha", "beta")
	out, _ := applyRewardOption(roster, nil, nil, levelUpOption(c, "player_1", "alpha_2"))
	u := out[1]
	if u.ID != "player_1" || u.Position != 0 || u.TemplateID != "alpha_2" {
		t.Errorf("got (%s, %d, %s), want (player_1, 0, alpha_2)", u.ID, u.Position, u.TemplateID)
	}
	if health(u) != 10 || u.Attributes["max_health"].Base != 10 || u.Attributes["shields"].Base != 0 {
		t.Errorf("HP %d/%d shields %d, want 10/10 and 0", health(u), u.Attributes["max_health"].Base, u.Attributes["shields"].Base)
	}
	if !reflect.DeepEqual(u.Dice, c.Units["alpha_2"].Dice) {
		t.Errorf("dice = %+v, want alpha_2's", u.Dice)
	}
	if !reflect.DeepEqual(out[0], roster[0]) || !reflect.DeepEqual(out[2], roster[2]) {
		t.Error("other units changed")
	}
}

// Spec E Proposed: the died-last-fight flag survives a level-up, so the next
// fight starts at floor(new max / 2).
func TestApplyLevelUp_DiedUsesNewMaxHalf(t *testing.T) {
	c := lineContent()
	out, _ := applyRewardOption(lineRoster(c, "alpha"), nil, map[string]bool{"player_1": true}, levelUpOption(c, "player_1", "alpha_2"))
	if got := health(out[1]); got != 5 {
		t.Errorf("HP = %d, want 5 (floor(10/2))", got)
	}
}

func TestApplyRewardOption_LevelUpNoAliasing(t *testing.T) {
	c := lineContent()
	roster := lineRoster(c, "alpha", "beta")
	bag := []string{"a_item"}
	rosterBefore := DeepCopyUnits(roster)
	opt := levelUpOption(c, "player_1", "alpha_2")
	optBefore := entity.CopyUnit(opt.LevelUpTemplate, opt.LevelUpTemplate.ID)
	out, _ := applyRewardOption(roster, bag, nil, opt)
	// The option stays in the previous Model's RewardOptions: the new unit must
	// share neither its dice nor its attributes.
	out[1].Dice[0].Faces[0].Value = 99
	out[1].Attributes["max_health"] = core.Attribute{Name: "max_health", Base: 99}
	if !reflect.DeepEqual(roster, rosterBefore) || !reflect.DeepEqual(bag, []string{"a_item"}) {
		t.Error("applyRewardOption modified its inputs")
	}
	if !reflect.DeepEqual(opt.LevelUpTemplate, optBefore) {
		t.Error("the leveled unit shares state with the option's template")
	}
}

// ===== NextFightUnit (spec G3) =====

func TestNextFightUnit_FoldsAndSetsHP(t *testing.T) {
	items := testContent().Items // a_item: max_hp +1
	u := runUnit("p1", 1, 2, 6, false, dmgDie(1, 2, 2, 3, 0, 0))
	got := NextFightUnit(u, [2]string{"a_item", ""}, items, false)
	if got.Attributes["max_health"].Base != 7 || health(got) != 7 {
		t.Fatalf("alive: max %d health %d, want 7/7", got.Attributes["max_health"].Base, health(got))
	}
	got = NextFightUnit(u, [2]string{"a_item", ""}, items, true)
	if health(got) != 3 {
		t.Fatalf("died: health %d, want 3", health(got))
	}
	if health(u) != 2 || u.Attributes["max_health"].Base != 6 {
		t.Fatalf("input changed: %+v", u.Attributes)
	}
}

func TestNextFightUnit_CommanderUnchanged(t *testing.T) {
	items := testContent().Items // c_item: +1 to all sides
	u := runUnit("cmd", 3, 0, 0, true, dmgDie(2, 3, 0, 0, 0, 0))
	got := NextFightUnit(u, [2]string{"c_item", "c_item"}, items, true)
	if !reflect.DeepEqual(got, u) {
		t.Fatalf("commander changed:\n got %+v\nwant %+v", got, u)
	}
	got.Dice[0].Faces[0].Value = 99
	if u.Dice[0].Faces[0].Value != 2 {
		t.Fatal("result aliases the input's dice")
	}
}
