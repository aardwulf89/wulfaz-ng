package sim

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

func TestInvariants_CleanRun(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, RandomRate: 0.1}, NewGreedy(0.1))
	if len(log.Violations) != 0 {
		t.Fatalf("%d violations, first %+v", len(log.Violations), log.Violations[0])
	}
	if !log.Changed["FightNumber"] || !log.Changed["Combat.Round"] {
		t.Errorf("Changed misses fields a run changes: %v", log.Changed)
	}
}

func TestInvariants_DetectsHPOverMax(t *testing.T) {
	m := tea.Model{Version: 1, Phase: model.PhaseCombat, Combat: model.CombatModel{
		PlayerUnits: []entity.Unit{{ID: "p1", Attributes: map[string]core.Attribute{
			"health": {Name: "health", Base: 9}, "max_health": {Name: "max_health", Base: 8},
		}}},
	}}
	vs := checkModel(m)
	if len(vs) != 1 || vs[0].Rule != "hp-bounds" {
		t.Fatalf("checkModel = %+v, want one hp-bounds", vs)
	}
}

func TestInvariants_AllowsDeadNegativeHP(t *testing.T) {
	m := tea.Model{Version: 1, Phase: model.PhaseCombat, Combat: model.CombatModel{
		PlayerUnits: []entity.Unit{{ID: "p1", Attributes: map[string]core.Attribute{
			"health": {Name: "health", Base: -23}, "max_health": {Name: "max_health", Base: 5},
		}}},
	}}
	if vs := checkModel(m); len(vs) != 0 {
		t.Fatalf("checkModel = %+v, want none for a dead unit at negative hp", vs)
	}
}

func TestInvariants_DetectsMutation(t *testing.T) {
	m := tea.Model{Version: 1, Bag: []string{"a"}}
	before, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := checkUnchanged(before, m); ok {
		t.Fatalf("unchanged model flagged: %+v", v)
	}
	m.Bag[0] = "b" // what an Update writing through a shared slice would do
	v, ok := checkUnchanged(before, m)
	if !ok || v.Rule != "mutation" {
		t.Fatalf("checkUnchanged = %+v,%v, want mutation", v, ok)
	}
}

func TestChangedFields(t *testing.T) {
	a := tea.Model{Version: 1}
	b := a
	b.FightNumber = 2
	b.Combat.Round = 3
	if got, want := ChangedFields(a, b), []string{"Combat.Round", "FightNumber"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ChangedFields = %v, want %v", got, want)
	}
	paths := FieldPaths()
	has := map[string]bool{}
	for _, p := range paths {
		has[p] = true
	}
	if !has["Combat.RolledDice"] || has["Combat"] || !has["Expedition.Outcome"] {
		t.Errorf("FieldPaths wrong leaves: %v", paths)
	}
}

func TestViolation_Replay(t *testing.T) {
	v := Violation{Seed: 42, Step: 17, Action: "DieSelected A", Rule: "stuck"}
	if got, want := v.Replay(), "go run ./cmd/sim -replay 42 -until 17 -dump"; got != want {
		t.Errorf("Replay = %q, want %q", got, want)
	}
}

// Settings outlive a run (player preferences); anything else that differs
// from a fresh model after the run is a leak.
func TestLeaked_KeepsSettingsCatchesState(t *testing.T) {
	fresh := tea.Model{Version: 1, Phase: model.PhaseMenu}
	title := fresh
	title.Settings.Fullscreen = !fresh.Settings.Fullscreen
	if diff := leaked(title, fresh); len(diff) != 0 {
		t.Errorf("changed settings read as a leak: %v", diff)
	}
	title.Bag = []string{"sword"}
	if diff := leaked(title, fresh); !reflect.DeepEqual(diff, []string{"Bag"}) {
		t.Errorf("leaked = %v, want [Bag]", diff)
	}
}

func TestCheckModel_ManaBounds(t *testing.T) {
	for _, tc := range []struct {
		name  string
		phase model.DicePhase
		mana  int
		rule  string
	}{
		{"over max after the turn", model.DicePhaseExecution, 4, "mana-bounds"},
		{"over max in the turn", model.DicePhasePlayerCommand, 4, ""},
		{"over max in the preview", model.DicePhasePreview, 4, ""}, // first-roll cantrips land there (Q5)
		{"negative", model.DicePhasePlayerCommand, -1, "mana-bounds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := tea.Model{Version: 1, Phase: model.PhaseCombat, Combat: model.CombatModel{DicePhase: tc.phase, Mana: tc.mana}}
			vs := checkModel(m)
			if tc.rule == "" && len(vs) != 0 || tc.rule != "" && (len(vs) != 1 || vs[0].Rule != tc.rule) {
				t.Errorf("checkModel = %+v, want rule %q", vs, tc.rule)
			}
		})
	}
}

func TestCheckModel_SpellAndDie(t *testing.T) {
	m := tea.Model{Version: 1, Phase: model.PhaseCombat, Combat: model.CombatModel{
		DicePhase: model.DicePhasePlayerCommand, SelectedSpell: model.SpellBurst, SelectedUnitID: "p1",
	}}
	if vs := checkModel(m); len(vs) != 1 || vs[0].Rule != "spell-and-die" {
		t.Errorf("checkModel = %+v, want one spell-and-die", vs)
	}
}

func TestCheckSerialize_UsesTheSaveCodec(t *testing.T) {
	m := combatAt(t, repoContent(t)).Model()
	if vs := checkSerialize(m); len(vs) != 0 {
		t.Fatalf("a valid fight: %+v", vs)
	}
	m.PlayerRoster = slices.Clone(m.PlayerRoster)
	m.PlayerRoster[0].TemplateID = "nope" // plain JSON round-trips this
	vs := checkSerialize(m)
	if len(vs) != 1 || vs[0].Rule != "serialize" || !strings.Contains(vs[0].Detail, `unknown unit template "nope"`) {
		t.Errorf("got %+v, want one serialize violation naming the template", vs)
	}
}

func TestCheckResumable(t *testing.T) {
	m := combatAt(t, repoContent(t)).Model()
	if vs := checkResumable(m); len(vs) != 0 {
		t.Fatalf("a valid fight: %+v", vs)
	}
	m.Bag = []string{"nope"}
	if vs := checkResumable(m); len(vs) != 1 || !strings.Contains(vs[0].Detail, `unknown item "nope"`) {
		t.Errorf("got %+v, want one violation naming the item", vs)
	}
}
