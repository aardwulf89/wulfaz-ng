package renderer

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

func endModel(r model.RunResult) tea.Model {
	zones := []template.Zone{}
	for _, z := range []string{"Borderlands", "Barrow Downs", "Sunken Mire", "Frostpeaks", "Black Keep"} {
		zones = append(zones, template.Zone{ID: strings.ToLower(z), Name: z, Fights: 4})
	}
	return tea.Model{
		Phase: model.PhaseRunEnded,
		Seed:  99,
		Content: template.Content{
			Route: template.Route{ID: "classic", Zones: zones},
			Lines: map[string]template.UnitLine{
				"warrior_3": {Role: "warrior", Level: 3},
				"cleric_2":  {Role: "cleric", Level: 2},
			},
		},
		PlayerRoster: []entity.Unit{
			{ID: "player_cmd", TemplateID: "warlord", Tags: []core.Tag{"command"}},
			{ID: "player_1", TemplateID: "warrior_3"},
			{ID: "player_2", TemplateID: "cleric_2"},
		},
		Result: r,
	}
}

func TestEndScreenLines_Defeat(t *testing.T) {
	m := endModel(model.RunResult{Victory: false, Fight: 13, ZoneName: "Frostpeaks", LostTo: "Ogre Band"})
	want := []string{"DEFEAT", "Fight 13/20 — Frostpeaks", "Lost to: Ogre Band", "Final party:", "Warrior L3  Cleric L2", "Seed: 99"}
	if got := EndScreenLines(m); !reflect.DeepEqual(got, want) {
		t.Errorf("EndScreenLines = %q\nwant %q", got, want)
	}
}

func TestEndScreenLines_Victory(t *testing.T) {
	got := EndScreenLines(endModel(model.RunResult{Victory: true, Fight: 20, ZoneName: "Black Keep"}))
	if len(got) == 0 || got[0] != "VICTORY" {
		t.Fatalf("EndScreenLines = %q, want VICTORY first", got)
	}
	if slices.ContainsFunc(got, func(l string) bool { return strings.HasPrefix(l, "Lost to:") }) {
		t.Errorf("victory lines %q contain a Lost to line", got)
	}
	if got[1] != "Fight 20/20 — Black Keep" {
		t.Errorf("label line = %q", got[1])
	}
}
