package template

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"

	"github.com/sblinch/kdl-go"
)

// Unit tests for parsing helpers (inline KDL strings)

func TestParseTags(t *testing.T) {
	kdlStr := `tags "weapon" "energy" "laser"`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	tags := parseTags(doc.Nodes[0])
	if len(tags) != 3 {
		t.Fatalf("expected 3 tags, got %d", len(tags))
	}
	if tags[0] != "weapon" || tags[1] != "energy" || tags[2] != "laser" {
		t.Errorf("unexpected tags: %v", tags)
	}
}

func TestParseAttributes(t *testing.T) {
	kdlStr := `attributes {
		attribute name="hp" base=100 min=0 max=200
		attribute name="speed" base=5
	}`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	attrs, err := parseAttributes(doc.Nodes[0], "test.kdl")
	if err != nil {
		t.Fatalf("parseAttributes: %v", err)
	}

	if len(attrs) != 2 {
		t.Fatalf("expected 2 attributes, got %d", len(attrs))
	}

	hp, ok := attrs["hp"]
	if !ok {
		t.Fatal("missing hp attribute")
	}
	if hp.Name != "hp" || hp.Base != 100 || hp.Min != 0 || hp.Max != 200 {
		t.Errorf("unexpected hp attribute: %+v", hp)
	}

	speed, ok := attrs["speed"]
	if !ok {
		t.Fatal("missing speed attribute")
	}
	if speed.Name != "speed" || speed.Base != 5 || speed.Min != 0 || speed.Max != 0 {
		t.Errorf("unexpected speed attribute: %+v", speed)
	}
}

func TestParseCondition(t *testing.T) {
	kdlStr := `condition type="attr_gte" attribute="ammo" value=1`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	cond, err := parseCondition(doc.Nodes[0], "test.kdl")
	if err != nil {
		t.Fatalf("parseCondition: %v", err)
	}

	if cond.Type != core.ConditionAttrGTE {
		t.Errorf("expected attr_gte, got %v", cond.Type)
	}
	if cond.Params["attribute"] != "ammo" {
		t.Errorf("expected attribute=ammo, got %v", cond.Params["attribute"])
	}
	if cond.Params["value"] != 1 {
		t.Errorf("expected value=1, got %v", cond.Params["value"])
	}
}

func TestParseTrigger(t *testing.T) {
	kdlStr := `trigger event="on_activate" effect_name="deal_damage" priority=5 {
		params damage=10 target="enemy"
	}`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	trigger, err := parseTrigger(doc.Nodes[0], "test.kdl")
	if err != nil {
		t.Fatalf("parseTrigger: %v", err)
	}

	if trigger.Event != core.EventOnActivate {
		t.Errorf("expected on_activate, got %v", trigger.Event)
	}
	if trigger.EffectName != "deal_damage" {
		t.Errorf("expected deal_damage, got %v", trigger.EffectName)
	}
	if trigger.Priority != 5 {
		t.Errorf("expected priority 5, got %d", trigger.Priority)
	}
	if trigger.Params["damage"] != 10 {
		t.Errorf("expected damage=10, got %v", trigger.Params["damage"])
	}
	if trigger.Params["target"] != "enemy" {
		t.Errorf("expected target=enemy, got %v", trigger.Params["target"])
	}
}

func TestParseTrigger_WithTargetConditions(t *testing.T) {
	kdlStr := `trigger event="on_activate" effect_name="deal_damage" {
		params damage=5 target="enemy"
		target_conditions {
			condition type="attr_gte" attribute="health" value=1
		}
	}`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	trigger, err := parseTrigger(doc.Nodes[0], "test.kdl")
	if err != nil {
		t.Fatalf("parseTrigger: %v", err)
	}

	if len(trigger.TargetConditions) != 1 {
		t.Fatalf("expected 1 target condition, got %d", len(trigger.TargetConditions))
	}
	if trigger.TargetConditions[0].Type != core.ConditionAttrGTE {
		t.Errorf("expected attr_gte, got %v", trigger.TargetConditions[0].Type)
	}
	if trigger.TargetConditions[0].Params["attribute"] != "health" {
		t.Errorf("expected attribute=health, got %v", trigger.TargetConditions[0].Params["attribute"])
	}
	if trigger.TargetConditions[0].Params["value"] != 1 {
		t.Errorf("expected value=1, got %v", trigger.TargetConditions[0].Params["value"])
	}
}

func TestParseTrigger_BothConditionTypes(t *testing.T) {
	kdlStr := `trigger event="on_activate" effect_name="deal_damage" {
		params damage=5 target="enemy"
		conditions {
			condition type="attr_gte" attribute="health" value=1
		}
		target_conditions {
			condition type="attr_gte" attribute="health" value=1
			condition type="has_tag" tag="mech"
		}
	}`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	trigger, err := parseTrigger(doc.Nodes[0], "test.kdl")
	if err != nil {
		t.Fatalf("parseTrigger: %v", err)
	}

	if len(trigger.Conditions) != 1 {
		t.Errorf("expected 1 source condition, got %d", len(trigger.Conditions))
	}
	if len(trigger.TargetConditions) != 2 {
		t.Errorf("expected 2 target conditions, got %d", len(trigger.TargetConditions))
	}
}

func TestParseUnit(t *testing.T) {
	kdlStr := `unit id="test_mech" {
		tags "mech" "medium"
		attributes {
			attribute name="combat_width" base=2
		}
		parts {
			part id="left_arm" template_id="mech_arm" {
				tags "arm" "left"
			}
			part id="right_arm" template_id="mech_arm" {
				tags "arm" "right"
			}
		}
	}`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	unit, err := parseUnit(doc.Nodes[0], "test.kdl")
	if err != nil {
		t.Fatalf("parseUnit: %v", err)
	}

	if unit.ID != "test_mech" {
		t.Errorf("expected id=test_mech, got %v", unit.ID)
	}
	if len(unit.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(unit.Tags))
	}
	if len(unit.Parts) != 2 {
		t.Errorf("expected 2 parts, got %d", len(unit.Parts))
	}
	if _, ok := unit.Parts["left_arm"]; !ok {
		t.Error("missing left_arm part")
	}
	if _, ok := unit.Parts["right_arm"]; !ok {
		t.Error("missing right_arm part")
	}

	leftArm := unit.Parts["left_arm"]
	if leftArm.TemplateID != "mech_arm" {
		t.Errorf("expected template_id=mech_arm, got %v", leftArm.TemplateID)
	}
	if len(leftArm.Tags) != 2 {
		t.Errorf("expected 2 tags on left_arm, got %d", len(leftArm.Tags))
	}
}

// Enum validation tests

func TestParseEventType_Valid(t *testing.T) {
	tests := []struct {
		input    string
		expected core.EventType
	}{
		{"on_damaged", core.EventOnDamaged},
		{"on_destroyed", core.EventOnDestroyed},
		{"on_turn_start", core.EventOnTurnStart},
		{"on_turn_end", core.EventOnTurnEnd},
		{"on_activate", core.EventOnActivate},
	}

	for _, tt := range tests {
		result, err := parseEventType(tt.input)
		if err != nil {
			t.Errorf("parseEventType(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("parseEventType(%q): got %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParseEventType_Invalid(t *testing.T) {
	_, err := parseEventType("invalid_event")
	if err == nil {
		t.Error("expected error for invalid event type")
	}
}

func TestParseOnUnmet_Valid(t *testing.T) {
	tests := []struct {
		input    string
		expected core.OnUnmet
	}{
		{"disabled", core.OnUnmetDisabled},
		{"cannot_mount", core.OnUnmetCannotMount},
		{"warning", core.OnUnmetWarning},
	}

	for _, tt := range tests {
		result, err := parseOnUnmet(tt.input)
		if err != nil {
			t.Errorf("parseOnUnmet(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("parseOnUnmet(%q): got %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParseModifierOp_Valid(t *testing.T) {
	tests := []struct {
		input    string
		expected core.ModifierOp
	}{
		{"add", core.ModifierOpAdd},
		{"mult", core.ModifierOpMult},
		{"set", core.ModifierOpSet},
		{"min", core.ModifierOpMin},
		{"max", core.ModifierOpMax},
	}

	for _, tt := range tests {
		result, err := parseModifierOp(tt.input)
		if err != nil {
			t.Errorf("parseModifierOp(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("parseModifierOp(%q): got %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParseScope_Valid(t *testing.T) {
	tests := []struct {
		input    string
		expected core.Scope
	}{
		{"self", core.ScopeSelf},
		{"unit", core.ScopeUnit},
		{"part", core.ScopePart},
		{"adjacent", core.ScopeAdjacent},
		{"mount", core.ScopeMount},
	}

	for _, tt := range tests {
		result, err := parseScope(tt.input)
		if err != nil {
			t.Errorf("parseScope(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("parseScope(%q): got %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParseScope_Invalid(t *testing.T) {
	_, err := parseScope("invalid_scope")
	if err == nil {
		t.Error("expected error for invalid scope")
	}
}

func TestParseConditionType_Valid(t *testing.T) {
	tests := []struct {
		input    string
		expected core.ConditionType
	}{
		{"has_tag", core.ConditionHasTag},
		{"attr_gte", core.ConditionAttrGTE},
		{"attr_lte", core.ConditionAttrLTE},
		{"attr_eq", core.ConditionAttrEQ},
	}

	for _, tt := range tests {
		result, err := parseConditionType(tt.input)
		if err != nil {
			t.Errorf("parseConditionType(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("parseConditionType(%q): got %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParseConditionType_Invalid(t *testing.T) {
	_, err := parseConditionType("invalid_condition")
	if err == nil {
		t.Error("expected error for invalid condition type")
	}
}

func TestParseMount(t *testing.T) {
	kdlStr := `mount id="weapon_slot" capacity=4 max_items=2 locked=false {
		tags "weapon" "energy"
		accepts {
			requires_all "weapon"
			requires_any "energy" "ballistic"
			forbids "oversized"
		}
	}`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	mount, err := parseMount(doc.Nodes[0], "test.kdl")
	if err != nil {
		t.Fatalf("parseMount: %v", err)
	}

	if mount.ID != "weapon_slot" {
		t.Errorf("expected id=weapon_slot, got %v", mount.ID)
	}
	if mount.Capacity != 4 {
		t.Errorf("expected capacity=4, got %d", mount.Capacity)
	}
	if mount.MaxItems != 2 {
		t.Errorf("expected max_items=2, got %d", mount.MaxItems)
	}
	if mount.Locked {
		t.Errorf("expected locked=false, got %v", mount.Locked)
	}
	if len(mount.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(mount.Tags))
	}
	if len(mount.Accepts.RequiresAll) != 1 || mount.Accepts.RequiresAll[0] != "weapon" {
		t.Errorf("unexpected requires_all: %v", mount.Accepts.RequiresAll)
	}
	if len(mount.Accepts.RequiresAny) != 2 {
		t.Errorf("expected 2 requires_any, got %d", len(mount.Accepts.RequiresAny))
	}
	if len(mount.Accepts.Forbids) != 1 || mount.Accepts.Forbids[0] != "oversized" {
		t.Errorf("unexpected forbids: %v", mount.Accepts.Forbids)
	}
}

func TestParsePart(t *testing.T) {
	kdlStr := `part id="left_arm" template_id="mech_arm" {
		tags "arm" "left"
		attributes {
			attribute name="hp" base=50
		}
		mounts {
			mount id="hand" capacity=2
		}
	}`
	doc, err := kdl.Parse(strings.NewReader(kdlStr))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}

	part, err := parsePart(doc.Nodes[0], "test.kdl")
	if err != nil {
		t.Fatalf("parsePart: %v", err)
	}

	if part.ID != "left_arm" {
		t.Errorf("expected id=left_arm, got %v", part.ID)
	}
	if part.TemplateID != "mech_arm" {
		t.Errorf("expected template_id=mech_arm, got %v", part.TemplateID)
	}
	if len(part.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(part.Tags))
	}
	if len(part.Attributes) != 1 {
		t.Errorf("expected 1 attribute, got %d", len(part.Attributes))
	}
	if len(part.Mounts) != 1 {
		t.Errorf("expected 1 mount, got %d", len(part.Mounts))
	}
	if part.Mounts[0].ID != "hand" {
		t.Errorf("expected mount id=hand, got %v", part.Mounts[0].ID)
	}
}

// Integration tests

func TestLoadUnitsFromDir(t *testing.T) {
	reg := NewRegistry()
	dir := filepath.Join("..", "..", "data", "templates", "units")
	err := LoadUnitsFromDir(dir, reg)
	if err != nil {
		t.Fatalf("LoadUnitsFromDir: %v", err)
	}

	// Check goblin loaded
	small, smallOK := reg.GetUnit("goblin")
	if !smallOK {
		t.Error("goblin not registered")
	} else {
		if small.ID != "goblin" {
			t.Errorf("goblin ID: got %q, want %q", small.ID, "goblin")
		}
		if cw, cwOK := small.Attributes["combat_width"]; !cwOK || cw.Base != 1 {
			t.Errorf("goblin combat_width: got %+v", small.Attributes["combat_width"])
		}
	}

	// Check orc loaded
	medium, mediumOK := reg.GetUnit("orc")
	if !mediumOK {
		t.Error("orc not registered")
	} else {
		if medium.ID != "orc" {
			t.Errorf("orc ID: got %q, want %q", medium.ID, "orc")
		}
		if cw, cwOK := medium.Attributes["combat_width"]; !cwOK || cw.Base != 2 {
			t.Errorf("orc combat_width: got %+v", medium.Attributes["combat_width"])
		}
	}

	// Check ogre loaded
	large, ok := reg.GetUnit("ogre")
	if !ok {
		t.Error("ogre not registered")
	} else {
		if large.ID != "ogre" {
			t.Errorf("ogre ID: got %q, want %q", large.ID, "ogre")
		}
		if cw, ok := large.Attributes["combat_width"]; !ok || cw.Base != 3 {
			t.Errorf("ogre combat_width: got %+v", large.Attributes["combat_width"])
		}
		if len(large.Parts) != 0 {
			t.Errorf("ogre parts: got %d, want 0 (spec H: no mech parts)", len(large.Parts))
		}
	}
}

func TestLoadUnitsFromDir_EmptyDir(t *testing.T) {
	// Create empty temp directory
	dir := t.TempDir()

	reg := NewRegistry()
	err := LoadUnitsFromDir(dir, reg)
	if err != nil {
		t.Errorf("LoadUnitsFromDir on empty dir: %v", err)
	}
}

func TestLoadUnitsFromDir_InvalidKDL(t *testing.T) {
	// Create temp directory with invalid KDL
	dir := t.TempDir()

	// Write invalid KDL file
	invalidKDL := `unit id="broken" { this is not valid kdl!!!`
	if writeErr := os.WriteFile(filepath.Join(dir, "broken.kdl"), []byte(invalidKDL), 0o644); writeErr != nil {
		t.Fatalf("write invalid KDL: %v", writeErr)
	}

	reg := NewRegistry()
	err := LoadUnitsFromDir(dir, reg)
	if err == nil {
		t.Error("expected error for invalid KDL, got nil")
	}
}

func TestLoadUnitsFromDir_MissingID(t *testing.T) {
	// Create temp directory with KDL missing ID
	dir := t.TempDir()

	// Write KDL file with missing ID
	missingIDKDL := `unit {
		tags "mech"
	}`
	if writeErr := os.WriteFile(filepath.Join(dir, "missing.kdl"), []byte(missingIDKDL), 0o644); writeErr != nil {
		t.Fatalf("write missing ID KDL: %v", writeErr)
	}

	reg := NewRegistry()
	err := LoadUnitsFromDir(dir, reg)
	if err == nil {
		t.Error("expected error for missing ID, got nil")
	}
}

func TestParseError_Format(t *testing.T) {
	tests := []struct {
		err      ParseError
		expected string
	}{
		{
			ParseError{File: "test.kdl", Node: "unit", Field: "id", Message: "missing"},
			"test.kdl: unit.id: missing",
		},
		{
			ParseError{File: "test.kdl", Node: "unit", Message: "invalid structure"},
			"test.kdl: unit: invalid structure",
		},
		{
			ParseError{File: "test.kdl", Message: "parse error"},
			"test.kdl: parse error",
		},
	}

	for _, tt := range tests {
		result := tt.err.Error()
		if result != tt.expected {
			t.Errorf("ParseError.Error(): got %q, want %q", result, tt.expected)
		}
	}
}

// loadUnitsSrc loads one KDL source as a units directory.
func loadUnitsSrc(t *testing.T, src string) (*Registry, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "u.kdl"), []byte(src), 0o644); err != nil {
		t.Fatalf("write KDL: %v", err)
	}
	reg := NewRegistry()
	return reg, LoadUnitsFromDir(dir, reg)
}

func TestLoadUnits_RoleLine(t *testing.T) {
	reg, err := loadUnitsSrc(t, `unit id="a_2" role="a" level=2 {
	attributes {
		attribute name="health" base=10 min=0
		attribute name="max_health" base=10
	}
}
unit id="plain" {
	tags "mech"
}`)
	if err != nil {
		t.Fatalf("LoadUnitsFromDir: %v", err)
	}
	want := map[string]UnitLine{"a_2": {Role: "a", Level: 2}}
	if got := reg.Snapshot().Lines; !reflect.DeepEqual(got, want) {
		t.Errorf("Lines = %v, want %v", got, want)
	}
}

func TestLoadUnits_RoleLineErrors(t *testing.T) {
	cases := map[string]struct{ props, field string }{
		"role without level": {`role="a"`, "level"},
		"level without role": {`level=2`, "role"},
		"level zero":         {`role="a" level=0`, "level"},
	}
	for name, c := range cases {
		_, err := loadUnitsSrc(t, `unit id="x" `+c.props+` {
	tags "mech"
}`)
		if err == nil || !strings.Contains(err.Error(), c.field) {
			t.Errorf("%s: err = %v, want an error naming %q", name, err, c.field)
		}
	}
}

func TestLoadContentDir_Repo(t *testing.T) {
	reg, err := LoadContentDir("../../data/templates")
	if err != nil {
		t.Fatal(err)
	}
	c := reg.Snapshot()
	if len(c.Route.Zones) != 5 || len(c.Encounters) == 0 {
		t.Errorf("route zones=%d encounters=%d, want 5 and >0", len(c.Route.Zones), len(c.Encounters))
	}
}

func TestLoadKeywordsFile(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"ok", `keyword "cleave" name="Cleave" text="Also hits the neighbors."`, ""},
		{"unknown id", `keyword "ranged" name="Ranged" text="x"`, `unknown keyword "ranged"`},
		{"duplicate id", "keyword \"cleave\" name=\"A\" text=\"a\"\nkeyword \"cleave\" name=\"B\" text=\"b\"", `duplicate keyword "cleave"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "keywords.kdl")
			if err := os.WriteFile(path, []byte(tt.src), 0o600); err != nil {
				t.Fatal(err)
			}
			reg := NewRegistry()
			err := LoadKeywordsFile(path, reg)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("LoadKeywordsFile: %v", err)
				}
				if got := reg.Snapshot().Keywords[entity.KeywordCleave]; got != (KeywordText{Name: "Cleave", Text: "Also hits the neighbors."}) {
					t.Errorf("cleave text = %+v", got)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
