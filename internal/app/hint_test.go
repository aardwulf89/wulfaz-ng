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
		0: "ESC=Menu",
		1: "1=Select  ESC=Menu",
		2: "1/2=Select  ESC=Menu",
		3: "1/2/3=Select  ESC=Menu",
	} {
		if got := interCombatKeysText(n); got != want {
			t.Errorf("interCombatKeysText(%d) = %q, want %q", n, got, want)
		}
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

// Final review minor 3: the boss's reward screen names the boss fight.
// Escape opens the menu on both (P3b); the menu lists Abandon only where
// Update takes it.
func TestInterCombatSidebar(t *testing.T) {
	for n := 1; n <= 2; n++ {
		if got := interCombatSidebar(rewardScreen(n)); got.Round != "Fight 2/2 — Zone One" || got.Keys != "1/2=Select  ESC=Menu" {
			t.Errorf("after fight %d: %+v", n, got)
		}
	}
}
