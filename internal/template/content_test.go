package template

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sblinch/kdl-go"
	"github.com/sblinch/kdl-go/document"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
)

func parseFirstNode(t *testing.T, src string) *document.Node {
	t.Helper()
	doc, err := kdl.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}
	return doc.Nodes[0]
}

func TestParseEncounter(t *testing.T) {
	node := parseFirstNode(t, `encounter id="scout_pair" name="Scout Pair" tier="easy" {
		command template="enemy_command"
		unit template="small_mech"
		unit template="small_mech"
	}`)
	got, err := parseEncounter(node, "test.kdl")
	if err != nil {
		t.Fatalf("parseEncounter: %v", err)
	}
	want := EncounterTemplate{
		ID: "scout_pair", Name: "Scout Pair", Tier: "easy",
		Command: "enemy_command", Units: []string{"small_mech", "small_mech"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseEncounter_BadTier(t *testing.T) {
	node := parseFirstNode(t, `encounter id="x" name="X" tier="brutal" {
		command template="enemy_command"
	}`)
	_, err := parseEncounter(node, "test.kdl")
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *ParseError, got %v", err)
	}
}

func TestParseEncounter_MissingCommand(t *testing.T) {
	node := parseFirstNode(t, `encounter id="x" name="X" tier="easy" {
		unit template="small_mech"
	}`)
	if _, err := parseEncounter(node, "test.kdl"); err == nil {
		t.Fatal("expected error for missing command")
	}
}

func TestParseEvent(t *testing.T) {
	cases := []struct {
		src  string
		want EventTemplate
	}{
		{`event id="tune_actuators" name="Tune Actuators" {
			description "+1 to a die face"
			effect kind="upgrade_die" amount=1
		}`, EventTemplate{ID: "tune_actuators", Name: "Tune Actuators", Description: "+1 to a die face",
			Effect: EventEffect{Kind: "upgrade_die", Amount: 1}}},
	}
	for _, c := range cases {
		got, err := parseEvent(parseFirstNode(t, c.src), "test.kdl")
		if err != nil {
			t.Fatalf("parseEvent(%s): %v", c.want.ID, err)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("got %+v, want %+v", got, c.want)
		}
	}
}

func TestParseEvent_BadKind(t *testing.T) {
	// repair and recruit were deleted in spec E (Q6): they are unknown kinds now.
	for _, kind := range []string{"teleport", "repair", "recruit"} {
		node := parseFirstNode(t, `event id="x" name="X" {
		effect kind="`+kind+`" amount=1
	}`)
		_, err := parseEvent(node, "test.kdl")
		var pe *ParseError
		if !errors.As(err, &pe) || !strings.Contains(err.Error(), "unknown effect kind") {
			t.Errorf("kind %q: expected unknown effect kind *ParseError, got %v", kind, err)
		}
	}
}

func widthUnit(id string, width int) entity.Unit {
	return entity.Unit{ID: id, TemplateID: id, Attributes: map[string]core.Attribute{
		"combat_width": {Name: "combat_width", Base: width},
		"health":       {Name: "health", Base: 4},
		"max_health":   {Name: "max_health", Base: 4},
	}, Dice: []entity.Die{testDie(6)}}
}

// testDie returns a fresh die of n faces: damage 1, then blanks past face 4.
func testDie(n int) entity.Die {
	faces := make([]entity.DieFace, n)
	for i := range faces {
		faces[i] = entity.DieFace{Type: entity.DieDamage, Value: 1}
		if i >= 4 {
			faces[i] = entity.DieFace{Type: entity.DieBlank}
		}
	}
	return entity.Die{Faces: faces}
}

// TestValidateContent_OneDie: every unit template, referenced or not and
// commanders included, has exactly one die of exactly 6 faces (spec G, G1).
func TestValidateContent_OneDie(t *testing.T) {
	set := func(id string, dice ...entity.Die) func(*Registry) {
		return func(r *Registry) {
			u := widthUnit(id, 1)
			u.Dice = dice
			r.RegisterUnit(id, u)
		}
	}
	cases := map[string]struct {
		breakIt func(*Registry)
		want    string
	}{
		"no dice":     {set("x"), `unit template "x": 0 dice, want 1`},
		"two dice":    {set("x", testDie(6), testDie(6)), `unit template "x": 2 dice, want 1`},
		"five faces":  {set("x", testDie(5)), `unit template "x": die has 5 faces, want 6`},
		"seven faces": {set("x", testDie(7)), `unit template "x": die has 7 faces, want 6`},
		"commander with two dice": {func(r *Registry) {
			u, _ := r.GetUnit("enemy_command")
			u.Dice = []entity.Die{testDie(6), testDie(6)}
			r.RegisterUnit("enemy_command", u)
		}, `unit template "enemy_command": 2 dice, want 1`},
	}
	for name, c := range cases {
		reg := validContent()
		c.breakIt(reg)
		if err := ValidateContent(reg); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", name, err, c.want)
		}
	}
}

func validationRegistry() *Registry {
	reg := NewRegistry()
	reg.RegisterUnit("small_mech", widthUnit("small_mech", 1))
	reg.RegisterUnit("large_mech", widthUnit("large_mech", 3))
	cmd := widthUnit("enemy_command", 3)
	cmd.Tags = []core.Tag{"command"}
	reg.RegisterUnit("enemy_command", cmd)
	return reg
}

// validContent is a minimal registry that passes ValidateContent:
// one encounter per tier, an upgrade event, positive amounts.
func validContent() *Registry {
	reg := validationRegistry()
	reg.RegisterEncounter(EncounterTemplate{ID: "ok", Name: "Ok", Tier: TierEasy, Command: "enemy_command",
		Units: []string{"large_mech", "large_mech", "large_mech", "small_mech"}}) // width 10
	reg.RegisterEncounter(EncounterTemplate{ID: "med", Name: "Med", Tier: TierMedium, Command: "enemy_command", Units: []string{"small_mech"}})
	reg.RegisterEncounter(EncounterTemplate{ID: "hard", Name: "Hard", Tier: TierHard, Command: "enemy_command", Units: []string{"large_mech"}})
	reg.RegisterEvent(EventTemplate{ID: "up", Name: "Up", Effect: EventEffect{Kind: EffectUpgradeDie, Amount: 1}})
	reg.RegisterItem(ItemTemplate{ID: "ok_item", Name: "Ok", Effects: []ItemEffect{{Kind: ItemMaxHP, Amount: 1}}})
	return reg
}

func TestValidateContent_Rules(t *testing.T) {
	cases := map[string]func(*Registry){
		"missing easy tier": func(r *Registry) { delete(r.encounters, "ok") },
		"command template without command tag": func(r *Registry) {
			r.RegisterEncounter(EncounterTemplate{ID: "x", Name: "X", Tier: TierEasy, Command: "small_mech"})
		},
		"command unit on the board": func(r *Registry) {
			r.RegisterEncounter(EncounterTemplate{ID: "x", Name: "X", Tier: TierEasy, Command: "enemy_command", Units: []string{"enemy_command"}})
		},
		// A board unit without health never dies, so its fight can't be won.
		"board unit without health": func(r *Registry) {
			u := widthUnit("ghost_hp", 1)
			delete(u.Attributes, "health")
			r.RegisterUnit("ghost_hp", u)
			r.RegisterEncounter(EncounterTemplate{ID: "x", Name: "X", Tier: TierEasy, Command: "enemy_command", Units: []string{"ghost_hp"}})
		},
		"board unit without max_health": func(r *Registry) {
			u := widthUnit("ghost_max", 1)
			delete(u.Attributes, "max_health")
			r.RegisterUnit("ghost_max", u)
			r.RegisterEncounter(EncounterTemplate{ID: "x", Name: "X", Tier: TierEasy, Command: "enemy_command", Units: []string{"ghost_max"}})
		},
		"upgrade_die amount 0": func(r *Registry) {
			r.RegisterEvent(EventTemplate{ID: "u0", Name: "U0", Effect: EventEffect{Kind: EffectUpgradeDie, Amount: 0}})
		},
	}
	for name, breakIt := range cases {
		reg := validContent()
		breakIt(reg)
		if err := ValidateContent(reg); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}

func TestValidateContent(t *testing.T) {
	valid := validContent
	if err := ValidateContent(valid()); err != nil {
		t.Fatalf("valid content rejected: %v", err)
	}

	tooWide := valid()
	tooWide.RegisterEncounter(EncounterTemplate{ID: "wide", Name: "Wide", Tier: TierHard, Command: "enemy_command",
		Units: []string{"large_mech", "large_mech", "large_mech", "large_mech"}}) // width 12
	if err := ValidateContent(tooWide); err == nil || !strings.Contains(err.Error(), `encounter "wide": column height 12 exceeds 10`) {
		t.Errorf("tooWide: got %v, want column height error", err)
	}

	ghostUnit := valid()
	ghostUnit.RegisterEncounter(EncounterTemplate{ID: "g", Name: "G", Tier: TierEasy, Command: "enemy_command",
		Units: []string{"ghost_mech"}})
	if err := ValidateContent(ghostUnit); err == nil {
		t.Error("expected error for unknown unit template")
	}

	ghostCmd := valid()
	ghostCmd.RegisterEncounter(EncounterTemplate{ID: "gc", Name: "GC", Tier: TierEasy, Command: "ghost_cmd"})
	if err := ValidateContent(ghostCmd); err == nil {
		t.Error("expected error for unknown command template")
	}

}

func TestSnapshot_SortedAndMarshals(t *testing.T) {
	reg := validationRegistry()
	reg.RegisterEncounter(EncounterTemplate{ID: "b", Tier: TierEasy, Command: "enemy_command"})
	reg.RegisterEncounter(EncounterTemplate{ID: "a", Tier: TierEasy, Command: "enemy_command"})
	reg.RegisterEvent(EventTemplate{ID: "z", Effect: EventEffect{Kind: EffectUpgradeDie, Amount: 1}})
	reg.RegisterEvent(EventTemplate{ID: "y", Effect: EventEffect{Kind: EffectUpgradeDie, Amount: 1}})

	snap := reg.Snapshot()
	if snap.Encounters[0].ID != "a" || snap.Encounters[1].ID != "b" {
		t.Errorf("encounters not sorted: %+v", snap.Encounters)
	}
	if snap.Events[0].ID != "y" || snap.Events[1].ID != "z" {
		t.Errorf("events not sorted: %+v", snap.Events)
	}
	if _, ok := snap.Units["small_mech"]; !ok {
		t.Error("snapshot missing unit templates")
	}
	if _, err := json.Marshal(snap); err != nil {
		t.Errorf("json.Marshal: %v", err)
	}
}

// An encounter with no board units could never be fought to a normal end
// (spec E: a fight is won when all enemy regulars die).
func TestValidateContent_EncounterWithoutBoardUnits(t *testing.T) {
	reg := validContent()
	reg.RegisterEncounter(EncounterTemplate{ID: "empty", Name: "Empty", Tier: TierEasy, Command: "enemy_command"})
	err := ValidateContent(reg)
	if err == nil || !strings.Contains(err.Error(), `encounter "empty": no board units`) {
		t.Errorf("got %v, want an error naming encounter \"empty\": no board units", err)
	}
}

func TestContentPool(t *testing.T) {
	c := Content{Lines: map[string]UnitLine{"b_2": {"a", 2}, "a_2": {"a", 2}, "a": {"a", 1}, "z": {"z", 2}}}
	if got := c.Pool("a", 2); !reflect.DeepEqual(got, []string{"a_2", "b_2"}) {
		t.Errorf("Pool(a, 2) = %v, want [a_2 b_2]", got)
	}
	if got := c.Pool("a", 3); got != nil {
		t.Errorf("Pool(a, 3) = %v, want nil", got)
	}
}

func TestValidateContent_RoleLines(t *testing.T) {
	line := func(r *Registry, id, role string, level int) {
		r.RegisterUnit(id, widthUnit(id, 2))
		r.RegisterLine(id, UnitLine{Role: role, Level: level})
	}
	valid := validContent()
	line(valid, "v", "v", 1)
	line(valid, "v_2", "v", 2)
	if err := ValidateContent(valid); err != nil {
		t.Fatalf("valid role line rejected: %v", err)
	}

	cases := map[string]struct {
		breakIt func(*Registry)
		want    string
	}{
		"command unit with a line": {func(r *Registry) {
			r.RegisterLine("enemy_command", UnitLine{Role: "c", Level: 1})
		}, `unit template "enemy_command": role line on a command unit`},
		"line without max_health": {func(r *Registry) {
			line(r, "m", "m", 1)
			u, _ := r.GetUnit("m")
			delete(u.Attributes, "max_health")
			r.RegisterUnit("m", u)
		}, `unit template "m": role-line unit has no max_health`},
		"line without health": {func(r *Registry) {
			line(r, "h", "h", 1)
			u, _ := r.GetUnit("h")
			delete(u.Attributes, "health")
			r.RegisterUnit("h", u)
		}, `unit template "h": role-line unit has no health`},
		"level gap": {func(r *Registry) {
			line(r, "r", "r", 1)
			line(r, "r_3", "r", 3)
		}, `role "r": no level 2 template`},
		"line without a unit": {func(r *Registry) {
			r.RegisterLine("ghost", UnitLine{Role: "g", Level: 1})
		}, `unit template "ghost": role line without a unit`},
		"no level 1": {func(r *Registry) {
			line(r, "s_2", "s", 2)
		}, `role "s": no level 1 template`},
	}
	for name, c := range cases {
		reg := validContent()
		c.breakIt(reg)
		if err := ValidateContent(reg); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", name, err, c.want)
		}
	}
}
