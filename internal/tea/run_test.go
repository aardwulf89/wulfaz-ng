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
			"small_mech":    runUnit("small_mech", 1, 4, 4, false, dmgDie(1, 2, 2, 3, 0, 0)),
			"medium_mech":   runUnit("medium_mech", 2, 8, 8, false, dmgDie(1, 2, 2, 3, 0, 0), dmgDie(1, 2, 2, 3, 0, 0)),
			"large_mech":    runUnit("large_mech", 3, 12, 12, false, dmgDie(3, 4, 4, 5, 0, 0)),
			"enemy_command": runUnit("enemy_command", 3, 12, 12, true, dmgDie(2, 3, 0, 0, 0, 0)),
		},
		Encounters: []template.EncounterTemplate{
			{ID: "assault_wing", Name: "Assault Wing", Tier: "hard", Command: "enemy_command", Units: []string{"large_mech", "large_mech", "small_mech"}},
			{ID: "brawler_pair", Name: "Brawler Pair", Tier: "medium", Command: "enemy_command", Units: []string{"medium_mech", "medium_mech"}},
			{ID: "heavy_lance", Name: "Heavy Lance", Tier: "hard", Command: "enemy_command", Units: []string{"large_mech", "medium_mech", "medium_mech"}},
			{ID: "lone_brawler", Name: "Lone Brawler", Tier: "easy", Command: "enemy_command", Units: []string{"medium_mech"}},
			{ID: "mixed_lance", Name: "Mixed Lance", Tier: "medium", Command: "enemy_command", Units: []string{"medium_mech", "small_mech", "small_mech"}},
			{ID: "scout_pair", Name: "Scout Pair", Tier: "easy", Command: "enemy_command", Units: []string{"small_mech", "small_mech"}},
		},
		Events: []template.EventTemplate{
			{ID: "overcharge_cores", Name: "Overcharge Cores", Description: "+2 to a die face", Effect: template.EventEffect{Kind: "upgrade_die", Amount: 2}},
			{ID: "tune_actuators", Name: "Tune Actuators", Description: "+1 to a die face", Effect: template.EventEffect{Kind: "upgrade_die", Amount: 1}},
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

func eventByID(c template.Content, id string) template.EventTemplate {
	for _, e := range c.Events {
		if e.ID == id {
			return e
		}
	}
	panic("no event " + id)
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

func TestPicksForTier(t *testing.T) {
	if PicksForTier("easy") != 1 || PicksForTier("medium") != 2 || PicksForTier("hard") != 3 || PicksForTier("x") != 0 {
		t.Error("picks per tier must be easy=1 medium=2 hard=3 unknown=0")
	}
}

func TestEligible_UpgradeNeedsNonBlank(t *testing.T) {
	c := testContent()
	upgrade := eventByID(c, "tune_actuators")
	blank := []entity.Unit{runUnit("cmd", 3, 12, 12, true, dmgDie(0, 0)), runUnit("a", 2, 8, 8, false, dmgDie(0, 0, 0))}
	if eventEligible(upgrade, blank) {
		t.Error("upgrade must be ineligible when all faces are blank")
	}
	if !eventEligible(upgrade, damagedRoster()) {
		t.Error("upgrade must be eligible with non-blank faces")
	}
}

func TestResolveUpgrade_LowestFaceTieFirstIndex(t *testing.T) {
	c := testContent()
	unit := runUnit("only", 1, 4, 4, false, dmgDie(2, 1, 1, 0))
	roster := []entity.Unit{unit}
	opt, ok := resolveEventOption(eventByID(c, "overcharge_cores"), roster, map[dieSlot]bool{}, newRand(1))
	if !ok {
		t.Fatal("no option resolved")
	}
	if opt.TargetUnitID != "only" || opt.DieIndex != 0 || opt.FaceIndex != 1 {
		t.Fatalf("want only/0/1, got %s/%d/%d", opt.TargetUnitID, opt.DieIndex, opt.FaceIndex)
	}
	out := applyEventOption(roster, opt)
	faces := out[0].Dice[0].Faces
	if faces[1].Value != 3 || faces[0].Value != 2 || faces[2].Value != 1 || faces[3].Type != entity.DieBlank {
		t.Errorf("unexpected faces after upgrade: %+v", faces)
	}
	if roster[0].Dice[0].Faces[1].Value != 1 {
		t.Error("original die was mutated")
	}
}

func TestDrawEventOptions_Deterministic(t *testing.T) {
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

func optionKinds(msg model.Msg) []string {
	kinds := []string{}
	for _, o := range msg.(model.EventOptionsDrawn).Options {
		kinds = append(kinds, o.Kind)
	}
	return kinds
}

// blankLineContent adds a role line "gamma" (levels 1-2) whose dice are all
// blank, and a roster of two gammas with a blank-die commander: nothing to
// face-upgrade.
func blankLineContent() (template.Content, []entity.Unit) {
	c := lineContent()
	units := maps.Clone(c.Units)
	lines := maps.Clone(c.Lines)
	units["gamma"] = runUnit("gamma", 2, 8, 8, false, dmgDie(0, 0))
	units["gamma_2"] = runUnit("gamma_2", 2, 10, 10, false, dmgDie(0, 0))
	lines["gamma"] = template.UnitLine{Role: "gamma", Level: 1}
	lines["gamma_2"] = template.UnitLine{Role: "gamma", Level: 2}
	c.Units, c.Lines = units, lines
	roster := lineRoster(c, "gamma", "gamma")
	roster[0].Dice = []entity.Die{dmgDie(0, 0)}
	return c, roster
}

func TestRewardDraw_LevelUpDueFallsBackToFace(t *testing.T) {
	c := lineContent()
	got := optionKinds(DrawRewardOptions(c, 1, lineRoster(c, "alpha_3", "beta_2"), true, 1, 1)())
	if want := []string{"upgrade_die", "upgrade_die", "upgrade_die"}; !reflect.DeepEqual(got, want) {
		t.Errorf("kinds = %v, want %v", got, want)
	}
}

func TestRewardDraw_FaceDueFallsBackToLevelUp(t *testing.T) {
	c, roster := blankLineContent()
	got := optionKinds(DrawRewardOptions(c, 1, roster, false, 1, 1)())
	if want := []string{model.KindLevelUp, model.KindLevelUp}; !reflect.DeepEqual(got, want) {
		t.Errorf("kinds = %v, want %v", got, want)
	}
}

func TestRewardDraw_NeitherEligible(t *testing.T) {
	c, _ := blankLineContent()
	roster := lineRoster(c, "gamma_2")
	roster[0].Dice = []entity.Die{dmgDie(0, 0)}
	for _, due := range []bool{true, false} {
		if got := optionKinds(DrawRewardOptions(c, 1, roster, due, 1, 1)()); len(got) != 0 {
			t.Errorf("levelUpDue=%v: kinds = %v, want none", due, got)
		}
	}
}

func TestDrawFightOptions_OnePerTier(t *testing.T) {
	msg := DrawFightOptions(testContent(), 9, 1, 2)().(model.FightOptionsDrawn)
	if len(msg.Options) != 3 {
		t.Fatalf("want 3 options, got %d", len(msg.Options))
	}
	for i, tier := range []string{"easy", "medium", "hard"} {
		o := msg.Options[i]
		if o.Tier != tier || o.Picks != i+1 {
			t.Errorf("option %d: want %s/%d, got %s/%d", i, tier, i+1, o.Tier, o.Picks)
		}
		if len(o.EnemyUnits) == 0 || o.EnemyUnits[0].ID != "enemy_cmd" || !o.EnemyUnits[0].IsCommand() {
			t.Errorf("option %d: command must be first with ID enemy_cmd", i)
		}
		for j, u := range o.EnemyUnits[1:] {
			if want := "enemy_" + string(rune('1'+j)); u.ID != want {
				t.Errorf("option %d unit %d: want %s, got %s", i, j, want, u.ID)
			}
		}
	}
}

func TestFightLabel(t *testing.T) {
	c := testContent()
	if got := fightLabel(encounterByID(c, "heavy_lance"), 3); got != "Hard — Heavy Lance (large mech, medium mech, medium mech) → 3 picks" {
		t.Errorf("got %q", got)
	}
	if got := fightLabel(encounterByID(c, "lone_brawler"), 1); !strings.HasSuffix(got, "→ 1 pick") {
		t.Errorf("got %q", got)
	}
}

func TestDrawFirstFight_Easy(t *testing.T) {
	msg := DrawFirstFight(testContent(), 5, damagedRoster())().(model.CombatStarted)
	if msg.Tier != "easy" {
		t.Errorf("want easy, got %s", msg.Tier)
	}
	if len(msg.Combat.PlayerUnits) != 3 || msg.Combat.EnemyUnits[0].ID != "enemy_cmd" {
		t.Error("combat not built from roster + easy encounter")
	}
	if msg.Combat.Phase != model.CombatActive {
		t.Error("combat must be active")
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
		"events":     template.LoadEventsFromDir,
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
	wantTmpl := []string{"player_command", "brawler", "gunner", "guardian", "medic", "vanguard"}
	wantPos := []int{-1, 0, 2, 4, 6, 8}
	if len(roster) != len(wantIDs) {
		t.Fatalf("len = %d, want %d", len(roster), len(wantIDs))
	}
	for i, u := range roster {
		if u.ID != wantIDs[i] || u.TemplateID != wantTmpl[i] || u.Position != wantPos[i] {
			t.Errorf("unit %d = (%s, %s, %d), want (%s, %s, %d)", i, u.ID, u.TemplateID, u.Position, wantIDs[i], wantTmpl[i], wantPos[i])
		}
		for _, p := range u.Parts {
			for _, mt := range p.Mounts {
				if len(mt.Contents) != 0 {
					t.Errorf("%s: mount %s holds %d items, want none", u.ID, mt.ID, len(mt.Contents))
				}
			}
		}
	}
	if !roster[0].IsCommand() {
		t.Error("player_cmd must be the command unit")
	}
}

func TestStartingRoster_MissingTemplate(t *testing.T) {
	c := realContent(t)
	units := maps.Clone(c.Units)
	delete(units, "vanguard")
	c.Units = units
	if _, err := StartingRoster(c); err == nil || !strings.Contains(err.Error(), "vanguard") {
		t.Errorf("err = %v, want an error naming vanguard", err)
	}
}

// A role without max_health would start every fight after a win at 0 HP
// (rosterAfterWin), and one without health could never die.
func TestStartingRoster_RoleWithoutHP(t *testing.T) {
	for _, attr := range []string{"health", "max_health"} {
		c := realContent(t)
		units := maps.Clone(c.Units)
		g := units["gunner"]
		g.Attributes = maps.Clone(g.Attributes)
		delete(g.Attributes, attr)
		units["gunner"] = g
		c.Units = units
		if _, err := StartingRoster(c); err == nil || !strings.Contains(err.Error(), "gunner") || !strings.Contains(err.Error(), attr) {
			t.Errorf("%s: err = %v, want an error naming gunner and %s", attr, err, attr)
		}
	}
}

// Level-ups draw from a starting unit's next-level pool, so each starting role
// must be a level-1 role template (spec E Q7).
func TestStartingRoster_NotLevelOne(t *testing.T) {
	cases := map[string]func(map[string]template.UnitLine){
		"gunner": func(l map[string]template.UnitLine) { l["gunner"] = template.UnitLine{Role: "gunner", Level: 2} },
		"medic":  func(l map[string]template.UnitLine) { delete(l, "medic") },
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

// partyRoster has the starting-roster shape: a commander with 1 die and five
// units with 2 dice each (11 upgradeable dice).
func partyRoster() []entity.Unit {
	r := []entity.Unit{runUnit("player_cmd", 3, 0, 0, true, dmgDie(2, 3, 0, 0, 0, 0))}
	for i := 1; i <= 5; i++ {
		r = append(r, runUnit(fmt.Sprintf("player_%d", i), 2, 8, 8, false, dmgDie(1, 2, 2, 3, 0, 0), dmgDie(2, 1, 3, 0, 0, 0)))
	}
	return r
}

func lowestNonBlank(d entity.Die) int {
	idx := -1
	for i, f := range d.Faces {
		if f.Type != entity.DieBlank && (idx < 0 || f.Value < d.Faces[idx].Value) {
			idx = i
		}
	}
	return idx
}

func TestDrawEventOptions_ThreeDistinctTargets(t *testing.T) {
	c := testContent()
	roster := partyRoster()
	units := map[string]entity.Unit{}
	for _, u := range roster {
		units[u.ID] = u
	}
	for seed := int64(1); seed <= 50; seed++ {
		opts := DrawRewardOptions(c, seed, roster, false, 1, 1)().(model.EventOptionsDrawn).Options
		if len(opts) != 3 {
			t.Fatalf("seed %d: %d options, want 3", seed, len(opts))
		}
		seen := map[dieSlot]bool{}
		for _, o := range opts {
			slot := dieSlot{o.TargetUnitID, o.DieIndex}
			if seen[slot] {
				t.Errorf("seed %d: duplicate target %v", seed, slot)
			}
			seen[slot] = true
			if want := lowestNonBlank(units[o.TargetUnitID].Dice[o.DieIndex]); o.FaceIndex != want {
				t.Errorf("seed %d: %v face %d, want lowest non-blank %d", seed, slot, o.FaceIndex, want)
			}
		}
	}
}

// A face-upgrade screen on the real starting roster targets die 0 only
// (spec G, G1: every unit has one die).
func TestDrawRewardOptions_RealRosterDieZero(t *testing.T) {
	c := realContent(t)
	roster, err := StartingRoster(c)
	if err != nil {
		t.Fatalf("StartingRoster: %v", err)
	}
	units := map[string]entity.Unit{}
	for _, u := range roster {
		units[u.ID] = u
	}
	for seed := int64(1); seed <= 50; seed++ {
		opts := DrawRewardOptions(c, seed, roster, false, 1, 1)().(model.EventOptionsDrawn).Options
		if len(opts) != 3 {
			t.Fatalf("seed %d: %d options, want 3", seed, len(opts))
		}
		for _, o := range opts {
			if o.DieIndex != 0 || o.DieIndex >= len(units[o.TargetUnitID].Dice) {
				t.Errorf("seed %d: %s die %d, want die 0 of a one-die unit", seed, o.TargetUnitID, o.DieIndex)
			}
		}
	}
}

func TestDrawEventOptions_EventsMayRepeat(t *testing.T) {
	c := testContent()
	for seed := int64(1); seed <= 50; seed++ {
		opts := DrawRewardOptions(c, seed, partyRoster(), false, 1, 1)().(model.EventOptionsDrawn).Options
		ids := map[string]int{}
		for _, o := range opts {
			ids[o.EventID]++
			if ids[o.EventID] == 2 {
				return
			}
		}
	}
	t.Error("no seed in 1..50 offered the same event twice; with 2 events and 3 options it must")
}

func TestDrawEventOptions_FewTargets(t *testing.T) {
	c := testContent()
	one := []entity.Unit{
		runUnit("player_cmd", 3, 0, 0, true, dmgDie(0, 0)),
		runUnit("player_1", 2, 8, 8, false, dmgDie(0, 0), dmgDie(0, 2, 0)),
	}
	opts := DrawRewardOptions(c, 7, one, false, 1, 1)().(model.EventOptionsDrawn).Options
	if len(opts) != 1 || opts[0].TargetUnitID != "player_1" || opts[0].DieIndex != 1 || opts[0].FaceIndex != 1 {
		t.Errorf("got %+v, want one option on player_1 die 1 face 1", opts)
	}
}

func TestDrawEventOptions_NoTargets(t *testing.T) {
	c := testContent()
	none := []entity.Unit{runUnit("player_cmd", 3, 0, 0, true, dmgDie(0))}
	for i := 0; i < 5; i++ {
		none = append(none, runUnit(fmt.Sprintf("m%d", i), 2, 8, 8, false, dmgDie(0)))
	}
	if n := len(DrawRewardOptions(c, 1, none, false, 1, 1)().(model.EventOptionsDrawn).Options); n != 0 {
		t.Errorf("want 0 options, got %d", n)
	}
}

func TestEventLabel(t *testing.T) {
	c := testContent()
	only := []entity.Unit{runUnit("player_1", 2, 8, 8, false, dmgDie(0, 0), dmgDie(1, 2))}
	up, ok := resolveEventOption(eventByID(c, "tune_actuators"), only, map[dieSlot]bool{}, newRand(1))
	if !ok || up.Label != "Tune Actuators — +1 to a die face (player_1, die 2)" {
		t.Errorf("got %q (ok=%v)", up.Label, ok)
	}
}

// ===== Face-upgrade re-application (spec E Q9) =====

func faceValues(d entity.Die) []int {
	v := make([]int, len(d.Faces))
	for i, f := range d.Faces {
		v[i] = f.Value
	}
	return v
}

// reapplyCase runs reapplyFaceUpgrades and checks that the input is untouched.
func reapplyCase(t *testing.T, dice []entity.Die, ups []model.FaceUpgrade) []entity.Die {
	t.Helper()
	before := entity.CopyDiceSlice(dice)
	out := reapplyFaceUpgrades(dice, ups)
	if !reflect.DeepEqual(dice, before) {
		t.Error("reapplyFaceUpgrades mutated its input dice")
	}
	return out
}

func TestReapplyFaceUpgrades_SameSlot(t *testing.T) {
	out := reapplyCase(t, []entity.Die{dmgDie(2, 3, 0)}, []model.FaceUpgrade{{Die: 0, Face: 1, Amount: 2}})
	if got := faceValues(out[0]); !reflect.DeepEqual(got, []int{2, 5, 0}) || out[0].Faces[2].Type != entity.DieBlank {
		t.Errorf("faces = %v, want [2 5 blank]", got)
	}
}

func TestReapplyFaceUpgrades_BlankSlotFallsToWeakest(t *testing.T) {
	out := reapplyCase(t, []entity.Die{dmgDie(3, 2, 2, 0)}, []model.FaceUpgrade{{Die: 0, Face: 3, Amount: 1}})
	if got := faceValues(out[0]); !reflect.DeepEqual(got, []int{3, 3, 2, 0}) {
		t.Errorf("faces = %v, want [3 3 2 0] (first of the tied 2s upgraded)", got)
	}
}

func TestReapplyFaceUpgrades_MissingFaceFallsToWeakest(t *testing.T) {
	out := reapplyCase(t, []entity.Die{dmgDie(4, 1)}, []model.FaceUpgrade{{Die: 0, Face: 9, Amount: 2}})
	if got := faceValues(out[0]); !reflect.DeepEqual(got, []int{4, 3}) {
		t.Errorf("faces = %v, want [4 3]", got)
	}
}

func TestReapplyFaceUpgrades_NoEffect(t *testing.T) {
	dice := []entity.Die{dmgDie(1, 2), dmgDie(0, 0)}
	out := reapplyCase(t, dice, []model.FaceUpgrade{{Die: 5, Face: 0, Amount: 1}, {Die: 1, Face: 0, Amount: 1}})
	if !reflect.DeepEqual(out, dice) {
		t.Errorf("dice = %+v, want unchanged %+v", out, dice)
	}
}

func TestReapplyFaceUpgrades_InOrder(t *testing.T) {
	out := reapplyCase(t, []entity.Die{dmgDie(1, 2, 0)}, []model.FaceUpgrade{{Die: 0, Face: 2, Amount: 2}, {Die: 0, Face: 2, Amount: 1}})
	if got := faceValues(out[0]); !reflect.DeepEqual(got, []int{3, 3, 0}) {
		t.Errorf("faces = %v, want [3 3 0]", got)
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

func levelUpOption(c template.Content, unitID, tid string) model.EventOption {
	return model.EventOption{Kind: model.KindLevelUp, TargetUnitID: unitID, LevelUpTemplate: instantiate(c, tid, tid)}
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

func TestApplyLevelUp_ReappliesUpgrades(t *testing.T) {
	c := lineContent()
	ups := map[string][]model.FaceUpgrade{"player_1": {{Die: 0, Face: 0, Amount: 2}}}
	out, ups2 := applyRewardOption(lineRoster(c, "alpha"), ups, nil, levelUpOption(c, "player_1", "alpha_2"))
	if got := out[1].Dice[0].Faces[0].Value; got != 4 {
		t.Errorf("die 0 face 0 = %d, want 4 (alpha_2's 2 + 2)", got)
	}
	if !reflect.DeepEqual(ups2, ups) {
		t.Errorf("records = %v, want them kept: %v", ups2, ups)
	}
}

func TestApplyRewardOption_LevelUpNoAliasing(t *testing.T) {
	c := lineContent()
	roster := lineRoster(c, "alpha", "beta")
	ups := map[string][]model.FaceUpgrade{"player_1": {{Die: 0, Face: 0, Amount: 1}}}
	rosterBefore, upsBefore := DeepCopyUnits(roster), map[string][]model.FaceUpgrade{"player_1": {{Die: 0, Face: 0, Amount: 1}}}
	opt := levelUpOption(c, "player_1", "alpha_2")
	optBefore := entity.CopyUnit(opt.LevelUpTemplate, opt.LevelUpTemplate.ID)
	out, _ := applyRewardOption(roster, ups, nil, opt)
	// The option stays in the previous Model's EventOptions: the new unit must
	// share neither its dice nor its attributes.
	out[1].Dice[0].Faces[0].Value = 99
	out[1].Attributes["max_health"] = core.Attribute{Name: "max_health", Base: 99}
	if !reflect.DeepEqual(roster, rosterBefore) || !reflect.DeepEqual(ups, upsBefore) {
		t.Error("applyRewardOption modified its inputs")
	}
	if !reflect.DeepEqual(opt.LevelUpTemplate, optBefore) {
		t.Error("the levelled unit shares state with the option's template")
	}
}

// An event of any other kind (e.g. a later spec's level-up, or forged content)
// is never drawn as a face upgrade.
func TestEligible_OnlyUpgradeKind(t *testing.T) {
	other := template.EventTemplate{ID: "x", Name: "X", Effect: template.EventEffect{Kind: "level_up", Amount: 1}}
	if eventEligible(other, damagedRoster()) {
		t.Error("a non-upgrade_die event must not be eligible as a face upgrade")
	}
}
