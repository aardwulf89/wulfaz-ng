package template

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"

	"github.com/sblinch/kdl-go"
	"github.com/sblinch/kdl-go/document"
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
	node := parseFirstNode(t, `encounter id="scout_pair" name="Scout Pair" zone="marches" {
		unit template="small_mech"
		unit template="small_mech"
	}`)
	got, err := parseEncounter(node, "test.kdl")
	if err != nil {
		t.Fatalf("parseEncounter: %v", err)
	}
	want := EncounterTemplate{
		ID: "scout_pair", Name: "Scout Pair", Zone: "marches",
		Units: []string{"small_mech", "small_mech"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseEncounter_CommandRejected(t *testing.T) {
	node := parseFirstNode(t, `encounter id="x" name="X" zone="marches" {
		command template="x"
		unit template="small_mech"
	}`)
	_, err := parseEncounter(node, "test.kdl")
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Field != "command" {
		t.Fatalf("got %v, want *ParseError on command", err)
	}
	if !strings.Contains(err.Error(), "commanders are removed (spec L)") {
		t.Errorf("err = %q, want it to contain %q", err, "commanders are removed (spec L)")
	}
}

func widthUnit(id string, width int) entity.Unit {
	return entity.Unit{ID: id, TemplateID: id, Attributes: map[string]core.Attribute{
		"combat_width": {Name: "combat_width", Base: width},
		"health":       {Name: "health", Base: 4},
		"max_health":   {Name: "max_health", Base: 4},
	}, Die: testDie(6)}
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

// TestValidateContent_OneDie: every unit template, referenced or not,
// has exactly one die of exactly 6 faces (spec G, G1).
func TestValidateContent_OneDie(t *testing.T) {
	set := func(id string, die entity.Die) func(*Registry) {
		return func(r *Registry) {
			u := widthUnit(id, 1)
			u.Die = die
			r.RegisterUnit(id, u)
		}
	}
	cases := map[string]struct {
		breakIt func(*Registry)
		want    string
	}{
		"no dice":     {set("x", entity.Die{}), `unit template "x": 0 dice, want 1`},
		"five faces":  {set("x", testDie(5)), `unit template "x": die has 5 faces, want 6`},
		"seven faces": {set("x", testDie(7)), `unit template "x": die has 7 faces, want 6`},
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
	return reg
}

// validContent is a minimal registry that passes ValidateContent:
// a one-zone route with two normal encounters and a boss, an item.
func validContent() *Registry {
	reg := validationRegistry()
	reg.RegisterRoute(Route{ID: "t", Zones: []Zone{{ID: "z", Name: "Zed", Fights: 2}}})
	reg.RegisterEncounter(EncounterTemplate{
		ID: "ok", Name: "Ok", Zone: "z",
		Units: []string{"large_mech", "large_mech", "large_mech", "small_mech"},
	}) // width 10
	reg.RegisterEncounter(EncounterTemplate{ID: "med", Name: "Med", Zone: "z", Units: []string{"small_mech"}})
	reg.RegisterEncounter(EncounterTemplate{ID: "hard", Name: "Hard", Zone: "z", Boss: true, Units: []string{"large_mech"}})
	reg.RegisterItem(ItemTemplate{ID: "ok_item", Name: "Ok", Effects: []ItemEffect{{Kind: ItemMaxHP, Amount: 1}}})
	for _, k := range entity.AllKeywords() {
		reg.RegisterKeyword(k, KeywordText{Name: k.ID(), Text: "Text."})
	}
	return reg
}

func TestValidateContent_Rules(t *testing.T) {
	cases := map[string]func(*Registry){
		// A board unit without health never dies, so its fight can't be won.
		"board unit without health": func(r *Registry) {
			u := widthUnit("ghost_hp", 1)
			delete(u.Attributes, "health")
			r.RegisterUnit("ghost_hp", u)
			r.RegisterEncounter(EncounterTemplate{ID: "x", Name: "X", Zone: "z", Units: []string{"ghost_hp"}})
		},
		"board unit without max_health": func(r *Registry) {
			u := widthUnit("ghost_max", 1)
			delete(u.Attributes, "max_health")
			r.RegisterUnit("ghost_max", u)
			r.RegisterEncounter(EncounterTemplate{ID: "x", Name: "X", Zone: "z", Units: []string{"ghost_max"}})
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
	tooWide.RegisterEncounter(EncounterTemplate{
		ID: "wide", Name: "Wide", Zone: "z",
		Units: []string{"large_mech", "large_mech", "large_mech", "large_mech"},
	}) // width 12
	if err := ValidateContent(tooWide); err == nil || !strings.Contains(err.Error(), `encounter "wide": column height 12 exceeds 10`) {
		t.Errorf("tooWide: got %v, want column height error", err)
	}

	ghostUnit := valid()
	ghostUnit.RegisterEncounter(EncounterTemplate{
		ID: "g", Name: "G", Zone: "z",
		Units: []string{"ghost_mech"},
	})
	if err := ValidateContent(ghostUnit); err == nil {
		t.Error("expected error for unknown unit template")
	}
}

func TestSnapshot_SortedAndMarshals(t *testing.T) {
	reg := validationRegistry()
	reg.RegisterEncounter(EncounterTemplate{ID: "b", Zone: "z"})
	reg.RegisterEncounter(EncounterTemplate{ID: "a", Zone: "z"})
	reg.RegisterItem(ItemTemplate{ID: "z", Effects: []ItemEffect{{Kind: ItemMaxHP, Amount: 1}}})

	snap := reg.Snapshot()
	if snap.Encounters[0].ID != "a" || snap.Encounters[1].ID != "b" {
		t.Errorf("encounters not sorted: %+v", snap.Encounters)
	}
	if _, ok := snap.Items["z"]; !ok {
		t.Error("snapshot missing item templates")
	}
	if _, ok := snap.Units["small_mech"]; !ok {
		t.Error("snapshot missing unit templates")
	}
	if _, err := json.Marshal(snap); err != nil {
		t.Errorf("json.Marshal: %v", err)
	}
}

// An encounter with no board units could never be fought to a normal end
// (spec E: a fight is won when all enemy units die).
func TestValidateContent_EncounterWithoutBoardUnits(t *testing.T) {
	reg := validContent()
	reg.RegisterEncounter(EncounterTemplate{ID: "empty", Name: "Empty", Zone: "z"})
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

func TestValidateContent_Keywords(t *testing.T) {
	kw := func(ks ...entity.Keyword) []entity.Keyword { return ks }
	tests := []struct {
		name string
		edit func(*Registry)
		want string // "" means valid
	}{
		{
			name: "repel on a damage face",
			edit: func(r *Registry) {
				setFace0(r, entity.DieFace{Type: entity.DieDamage, Value: 1, Keywords: kw(entity.KeywordRepel)})
			},
			want: `unit template "small_mech": face 1: keyword "repel" does not fit a damage face`,
		},
		{
			name: "cleave then descend",
			edit: func(r *Registry) {
				setFace0(r, entity.DieFace{Type: entity.DieDamage, Value: 1, Keywords: kw(entity.KeywordCleave, entity.KeywordDescend)})
			},
			want: `unit template "small_mech": face 1: descend cannot be added to a side with cleave`,
		},
		{
			name: "descend then cleave",
			edit: func(r *Registry) {
				setFace0(r, entity.DieFace{Type: entity.DieDamage, Value: 1, Keywords: kw(entity.KeywordDescend, entity.KeywordCleave)})
			},
		},
		{
			name: "missing text",
			edit: func(r *Registry) { delete(r.keywords, entity.KeywordCleave) },
			want: `keyword "cleave": no text`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := validContent()
			tt.edit(reg)
			err := ValidateContent(reg)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

// setFace0 replaces face 0 of the small_mech template.
func setFace0(r *Registry, f entity.DieFace) {
	u, _ := r.GetUnit("small_mech")
	u.Die = entity.CopyDie(u.Die)
	u.Die.Faces[0] = f
	r.RegisterUnit("small_mech", u)
}
