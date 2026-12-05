package tea

import (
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
			"health":       {Name: "health", Base: hp, Min: 0},
			"max_health":   {Name: "max_health", Base: maxHP},
			"shields":      {Name: "shields", Base: 0, Min: 0},
		},
		Dice: dice,
	}
	if command {
		u.Tags = []core.Tag{"command"}
	}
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
			{ID: "field_repairs", Name: "Field Repairs", Description: "Repair 3 HP to all units", Effect: template.EventEffect{Kind: "repair", Amount: 3}},
			{ID: "full_overhaul", Name: "Full Overhaul", Description: "Repair 6 HP to all units", Effect: template.EventEffect{Kind: "repair", Amount: 6}},
			{ID: "overcharge_cores", Name: "Overcharge Cores", Description: "+2 to a die face", Effect: template.EventEffect{Kind: "upgrade_die", Amount: 2}},
			{ID: "recruit_brawler", Name: "Recruit Brawler", Description: "Add a medium mech", Effect: template.EventEffect{Kind: "recruit", Unit: "medium_mech"}},
			{ID: "recruit_scout", Name: "Recruit Scout", Description: "Add a small mech", Effect: template.EventEffect{Kind: "recruit", Unit: "small_mech"}},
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

func TestBoardWidth_ExcludesCommand(t *testing.T) {
	if w := boardWidth(damagedRoster()); w != 3 {
		t.Errorf("want 3, got %d", w)
	}
}

func TestEligible_RecruitBoardFull(t *testing.T) {
	c := testContent()
	recruit := eventByID(c, "recruit_scout")
	full := []entity.Unit{runUnit("cmd", 3, 12, 12, true)}
	for i := 0; i < 5; i++ {
		full = append(full, runUnit("m", 2, 8, 8, false)) // 5 × 2 = 10
	}
	if eventEligible(recruit, full, c) {
		t.Error("recruit must be ineligible when board width is 10")
	}
	nine := append([]entity.Unit{runUnit("cmd", 3, 12, 12, true)}, full[1:5]...)
	nine = append(nine, runUnit("s", 1, 4, 4, false)) // 8 + 1 = 9
	if !eventEligible(recruit, nine, c) {
		t.Error("recruit small must be eligible at width 9")
	}
}

func TestEligible_RepairNeedsDamage(t *testing.T) {
	c := testContent()
	repair := eventByID(c, "field_repairs")
	healthy := []entity.Unit{runUnit("cmd", 3, 12, 12, true), runUnit("a", 2, 8, 8, false)}
	if eventEligible(repair, healthy, c) {
		t.Error("repair must be ineligible when all units are at max")
	}
	if !eventEligible(repair, damagedRoster(), c) {
		t.Error("repair must be eligible when a unit is damaged")
	}
}

func TestEligible_UpgradeNeedsNonBlank(t *testing.T) {
	c := testContent()
	upgrade := eventByID(c, "tune_actuators")
	blank := []entity.Unit{runUnit("cmd", 3, 12, 12, true, dmgDie(0, 0)), runUnit("a", 2, 8, 8, false, dmgDie(0, 0, 0))}
	if eventEligible(upgrade, blank, c) {
		t.Error("upgrade must be ineligible when all faces are blank")
	}
	if !eventEligible(upgrade, damagedRoster(), c) {
		t.Error("upgrade must be eligible with non-blank faces")
	}
}

func TestApplyRepair_CapsAtMax(t *testing.T) {
	roster := damagedRoster()
	out := applyEventOption(roster, model.EventOption{Kind: "repair", Amount: 3})
	if health(out[0]) != 12 { // 10 + 3 capped at 12
		t.Errorf("command: want 12, got %d", health(out[0]))
	}
	if health(out[1]) != 8 { // 6 + 3 capped at 8
		t.Errorf("player_1: want 8, got %d", health(out[1]))
	}
	if health(out[2]) != 4 {
		t.Errorf("player_2: want 4, got %d", health(out[2]))
	}
	if health(roster[0]) != 10 || health(roster[1]) != 6 {
		t.Error("original roster was mutated")
	}
}

func TestResolveUpgrade_LowestFaceTieFirstIndex(t *testing.T) {
	c := testContent()
	unit := runUnit("only", 1, 4, 4, false, dmgDie(2, 1, 1, 0))
	roster := []entity.Unit{unit}
	opt := resolveEventOption(eventByID(c, "overcharge_cores"), roster, c, newRand(1), "unused")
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

func TestApplyRecruit_Appends(t *testing.T) {
	c := testContent()
	roster := damagedRoster()
	msg := DrawEventOptions(template.Content{Units: c.Units, Events: []template.EventTemplate{eventByID(c, "recruit_scout")}},
		7, roster, 2, 5)().(model.EventOptionsDrawn)
	if len(msg.Options) != 1 {
		t.Fatalf("want 1 option, got %d", len(msg.Options))
	}
	opt := msg.Options[0]
	if opt.Recruit.ID != "recruit_f2_d5_o0" || opt.Recruit.TemplateID != "small_mech" {
		t.Errorf("unexpected recruit: id=%s template=%s", opt.Recruit.ID, opt.Recruit.TemplateID)
	}
	out := applyEventOption(roster, opt)
	if len(out) != 4 || out[3].ID != "recruit_f2_d5_o0" {
		t.Errorf("recruit not appended: %d units", len(out))
	}
	if len(roster) != 3 {
		t.Error("original roster was mutated")
	}
}

func TestDrawEventOptions_Deterministic(t *testing.T) {
	c := testContent()
	roster := damagedRoster()
	a := DrawEventOptions(c, 42, roster, 1, 3)()
	b := DrawEventOptions(c, 42, roster, 1, 3)()
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same inputs produced different options")
	}
	differs := false
	for draw := 4; draw < 9; draw++ {
		if !reflect.DeepEqual(a, DrawEventOptions(c, 42, roster, 1, draw)()) {
			differs = true
		}
	}
	if !differs {
		t.Error("draw counter never changed the options")
	}
}

func TestDrawEventOptions_DistinctMaxThree(t *testing.T) {
	c := testContent()
	msg := DrawEventOptions(c, 1, damagedRoster(), 1, 1)().(model.EventOptionsDrawn)
	if len(msg.Options) != 3 {
		t.Fatalf("want 3 options, got %d", len(msg.Options))
	}
	seen := map[string]bool{}
	for _, o := range msg.Options {
		if seen[o.EventID] {
			t.Errorf("duplicate option %s", o.EventID)
		}
		seen[o.EventID] = true
	}

	// Healthy, full-board roster: only the 2 upgrade events are eligible.
	full := []entity.Unit{runUnit("cmd", 3, 12, 12, true, dmgDie(2))}
	for i := 0; i < 5; i++ {
		full = append(full, runUnit("m", 2, 8, 8, false, dmgDie(1)))
	}
	if n := len(DrawEventOptions(c, 1, full, 1, 1)().(model.EventOptionsDrawn).Options); n != 2 {
		t.Errorf("want 2 options, got %d", n)
	}

	// Nothing eligible: healthy, full, all blank.
	none := []entity.Unit{runUnit("cmd", 3, 12, 12, true, dmgDie(0))}
	for i := 0; i < 5; i++ {
		none = append(none, runUnit("m", 2, 8, 8, false, dmgDie(0)))
	}
	if n := len(DrawEventOptions(c, 1, none, 1, 1)().(model.EventOptionsDrawn).Options); n != 0 {
		t.Errorf("want 0 options, got %d", n)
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

func TestEventLabel(t *testing.T) {
	c := testContent()
	roster := damagedRoster()
	repair := resolveEventOption(eventByID(c, "field_repairs"), roster, c, newRand(1), "x")
	if repair.Label != "Field Repairs — Repair 3 HP to all units" {
		t.Errorf("got %q", repair.Label)
	}
	only := []entity.Unit{runUnit("player_1", 2, 8, 8, false, dmgDie(1, 2))}
	up := resolveEventOption(eventByID(c, "tune_actuators"), only, c, newRand(1), "x")
	if up.Label != "Tune Actuators — +1 to a die face (player_1)" {
		t.Errorf("got %q", up.Label)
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
