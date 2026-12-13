package renderer

import (
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

// campaignContent: z1 (start, 2 fights), z2 (needs z1), any (needs z1 or
// z2), all (needs z1 and z2); two items; two unit lines.
func campaignContent() template.Content {
	return template.Content{
		Route: template.Route{ID: "t", Zones: []template.Zone{
			{ID: "z1", Name: "Zone One", Fights: 2},
			{ID: "z2", Name: "Zone Two", Fights: 2, Requires: []string{"z1"}},
			{ID: "any", Name: "Any Zone", Fights: 1, Requires: []string{"z1", "z2"}, AnyOf: true},
			{ID: "all", Name: "All Zone", Fights: 1, Requires: []string{"z1", "z2"}},
		}},
		Items: map[string]template.ItemTemplate{
			"a_item": {ID: "a_item", Name: "A Item"},
			"b_item": {ID: "b_item", Name: "B Item"},
		},
		Lines: map[string]template.UnitLine{
			"warrior_3": {Role: "warrior", Level: 3},
			"cleric_2":  {Role: "cleric", Level: 2},
		},
	}
}

func endModel() tea.Model {
	return tea.Model{
		Seed:    3,
		Content: campaignContent(),
		PlayerRoster: []entity.Unit{
			{ID: "player_1", TemplateID: "warrior_3"},
			{ID: "player_2", TemplateID: "cleric_2"},
		},
	}
}

func TestHubCardLines(t *testing.T) {
	c := campaignContent()
	zone := func(id string) template.Zone { z, _ := c.Route.Zone(id); return z }
	for _, tc := range []struct {
		name    string
		zone    string
		cleared map[string]bool
		want    []string
	}{
		{"open new", "z1", map[string]bool{}, []string{"Zone One", "Tier 0", "New", "2 fights"}},
		{"cleared", "z1", map[string]bool{"z1": true}, []string{"Zone One", "Tier 0", "Cleared", "2 fights"}},
		{"locked", "z2", map[string]bool{}, []string{"Zone Two", "Tier 1", "Locked", "Needs: Zone One"}},
		{"locked any-of", "any", map[string]bool{}, []string{"Any Zone", "Tier 1", "Locked", "Needs: Zone One or Zone Two"}},
		{"locked all-of", "all", map[string]bool{"z1": true}, []string{"All Zone", "Tier 2", "Locked", "Needs: Zone One and Zone Two"}},
		{"one fight", "any", map[string]bool{"z1": true}, []string{"Any Zone", "Tier 1", "New", "1 fight"}},
	} {
		if got := HubCardLines(c, zone(tc.zone), tc.cleared); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: HubCardLines = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestExpeditionResultLines(t *testing.T) {
	up := []model.LevelUpChange{{UnitID: "player_1", From: "warrior", To: "veteran"}}
	for _, tc := range []struct {
		name string
		res  model.ExpeditionResult
		want []string
	}{
		{
			"cleared",
			model.ExpeditionResult{Outcome: model.OutcomeCleared, ZoneID: "z1", Fight: 2, Unlocked: []string{"z2"}, LevelUps: up, Items: []string{"a_item"}},
			[]string{"CLEARED — Zone One", "Unlocked: Zone Two", "Levels gained:", "player_1: Warrior → Veteran", "Items found: A Item"},
		},
		{
			"defeated",
			model.ExpeditionResult{Outcome: model.OutcomeDefeated, ZoneID: "z1", Fight: 2, LostTo: "Ogre Chief", Items: []string{"a_item", "b_item"}},
			[]string{"DEFEATED — Zone One", "Fight 2/2: lost to Ogre Chief", "Items lost: A Item, B Item"},
		},
		{
			"abandoned",
			model.ExpeditionResult{Outcome: model.OutcomeAbandoned, ZoneID: "z1", Fight: 1, LevelUps: up},
			[]string{"ABANDONED — Zone One", "Levels lost:", "player_1: Warrior → Veteran"},
		},
	} {
		m := endModel()
		m.Phase, m.Expedition = model.PhaseExpeditionEnded, tc.res
		if got := ExpeditionResultLines(m); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: lines = %q\nwant %q", tc.name, got, tc.want)
		}
	}
}

func TestCampaignWonLines(t *testing.T) {
	m := endModel()
	m.Phase = model.PhaseCampaignWon
	m.Campaign.Expeditions = 7
	want := []string{"CAMPAIGN WON", "Expeditions: 7", "Final party:", "Warrior L3  Cleric L2", "Seed: 3"}
	if got := CampaignWonLines(m); !reflect.DeepEqual(got, want) {
		t.Errorf("CampaignWonLines = %q\nwant %q", got, want)
	}
}

func TestStripCards(t *testing.T) {
	m := endModel()
	m.Phase = model.PhaseHub
	if got := StripCards(m); got != 4 {
		t.Errorf("hub StripCards = %d, want 4 (one per zone)", got)
	}
	m.Phase = model.PhaseInterCombat
	if got := StripCards(m); got != 3 {
		t.Errorf("between fights StripCards = %d, want 3", got)
	}
}

func TestTitleCards(t *testing.T) {
	for _, tc := range []struct {
		name string
		v    TitleView
		want []TitleCard
	}{
		{"no save", TitleView{}, []TitleCard{{Index: 1, Label: "New Campaign"}}},
		{"save", TitleView{Continue: true}, []TitleCard{{Index: 0, Label: "Continue"}, {Index: 1, Label: "New Campaign"}}},
		{"confirm", TitleView{Continue: true, Confirm: true}, []TitleCard{{Index: 0, Label: "Continue"}, {Index: 1, Label: "Replace saved campaign?"}}},
		{"confirm unusable", TitleView{Confirm: true}, []TitleCard{{Index: 1, Label: "Replace saved campaign?"}}},
	} {
		if got := TitleCards(tc.v); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
