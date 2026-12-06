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
		{`event id="field_repairs" name="Field Repairs" {
			description "Repair 3 HP to all units"
			effect kind="repair" amount=3
		}`, EventTemplate{ID: "field_repairs", Name: "Field Repairs", Description: "Repair 3 HP to all units",
			Effect: EventEffect{Kind: "repair", Amount: 3}}},
		{`event id="recruit_scout" name="Recruit Scout" {
			description "Add a small mech"
			effect kind="recruit" unit="small_mech"
		}`, EventTemplate{ID: "recruit_scout", Name: "Recruit Scout", Description: "Add a small mech",
			Effect: EventEffect{Kind: "recruit", Unit: "small_mech"}}},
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
	node := parseFirstNode(t, `event id="x" name="X" {
		effect kind="teleport"
	}`)
	_, err := parseEvent(node, "test.kdl")
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *ParseError, got %v", err)
	}
}

func widthUnit(id string, width int) entity.Unit {
	return entity.Unit{ID: id, TemplateID: id, Attributes: map[string]core.Attribute{
		"combat_width": {Name: "combat_width", Base: width},
	}}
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
// one encounter per tier, a recruit event, positive amounts.
func validContent() *Registry {
	reg := validationRegistry()
	reg.RegisterEncounter(EncounterTemplate{ID: "ok", Name: "Ok", Tier: TierEasy, Command: "enemy_command",
		Units: []string{"large_mech", "large_mech", "large_mech", "small_mech"}}) // width 10
	reg.RegisterEncounter(EncounterTemplate{ID: "med", Name: "Med", Tier: TierMedium, Command: "enemy_command", Units: []string{"small_mech"}})
	reg.RegisterEncounter(EncounterTemplate{ID: "hard", Name: "Hard", Tier: TierHard, Command: "enemy_command", Units: []string{"large_mech"}})
	reg.RegisterEvent(EventTemplate{ID: "r", Name: "R", Effect: EventEffect{Kind: EffectRecruit, Unit: "small_mech"}})
	reg.RegisterEvent(EventTemplate{ID: "rep", Name: "Rep", Effect: EventEffect{Kind: EffectRepair, Amount: 2}})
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
		"recruit of a command unit": func(r *Registry) {
			r.RegisterEvent(EventTemplate{ID: "rc", Name: "RC", Effect: EventEffect{Kind: EffectRecruit, Unit: "enemy_command"}})
		},
		"repair amount 0": func(r *Registry) {
			r.RegisterEvent(EventTemplate{ID: "r0", Name: "R0", Effect: EventEffect{Kind: EffectRepair, Amount: 0}})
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
	if err := ValidateContent(tooWide); err == nil {
		t.Error("expected error for width > 10")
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

	ghostRecruit := valid()
	ghostRecruit.RegisterEvent(EventTemplate{ID: "gr", Name: "GR", Effect: EventEffect{Kind: EffectRecruit, Unit: "ghost_mech"}})
	if err := ValidateContent(ghostRecruit); err == nil {
		t.Error("expected error for recruit of unknown unit")
	}
}

func TestSnapshot_SortedAndMarshals(t *testing.T) {
	reg := validationRegistry()
	reg.RegisterEncounter(EncounterTemplate{ID: "b", Tier: TierEasy, Command: "enemy_command"})
	reg.RegisterEncounter(EncounterTemplate{ID: "a", Tier: TierEasy, Command: "enemy_command"})
	reg.RegisterEvent(EventTemplate{ID: "z", Effect: EventEffect{Kind: EffectRepair, Amount: 1}})
	reg.RegisterEvent(EventTemplate{ID: "y", Effect: EventEffect{Kind: EffectRepair, Amount: 1}})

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
