package app

import (
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

// The inter-combat key hint lists only the number keys a screen can use: a
// level-up screen may hold 1 or 2 options (spec E Q8), and ESC=Abandon only
// where Update takes the abandon.
func TestInterCombatKeysText(t *testing.T) {
	for n, want := range map[int]string{
		0: "ESC=Abandon",
		1: "1=Select  ESC=Abandon",
		2: "1/2=Select  ESC=Abandon",
		3: "1/2/3=Select  ESC=Abandon",
	} {
		if got := interCombatKeysText(n, true); got != want {
			t.Errorf("interCombatKeysText(%d, true) = %q, want %q", n, got, want)
		}
	}
	if got := interCombatKeysText(2, false); got != "1/2=Select" {
		t.Errorf("interCombatKeysText(2, false) = %q, want 1/2=Select", got)
	}
}

// rewardScreen is the reward screen after fight n of a 2-fight zone.
func rewardScreen(n int) tea.Model {
	return tea.Model{
		Phase: model.PhaseInterCombat, ChoiceType: model.ChoiceReward, FightNumber: n,
		RewardOptions: []model.RewardOption{{Kind: model.KindItem, ItemID: "a"}, {Kind: model.KindItem, ItemID: "b"}},
		Content:       template.Content{Route: template.Route{Zones: []template.Zone{{ID: "z1", Name: "Zone One", Fights: 2}}}},
		Campaign:      model.Campaign{ZoneID: "z1", HasSnapshot: true, Cleared: map[string]bool{}},
	}
}

// Final review minors 3 and 4: the boss's reward screen names the boss
// fight and does not offer an abandon Update refuses.
func TestInterCombatSidebar(t *testing.T) {
	if got := interCombatSidebar(rewardScreen(1)); got.Round != "Fight 2/2 — Zone One" || got.Keys != "1/2=Select  ESC=Abandon" {
		t.Errorf("after fight 1: %+v", got)
	}
	if got := interCombatSidebar(rewardScreen(2)); got.Round != "Fight 2/2 — Zone One" || got.Keys != "1/2=Select" {
		t.Errorf("after the boss: %+v, want the boss's label and no ESC=Abandon", got)
	}
}
