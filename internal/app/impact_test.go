package app

import (
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

func twoEntries() []model.ScheduledAction {
	return []model.ScheduledAction{
		{Seq: 1, PlayAt: 1000},
		{Seq: 2, PlayAt: 5000},
	}
}

func TestImpactTracker_OncePerEntry(t *testing.T) {
	var tr impactTracker
	s := twoEntries()
	first, second := s[0].Impact(), s[1].Impact()
	if n := tr.Due(1, s, first-1); n != 0 {
		t.Fatalf("before first impact: got %d", n)
	}
	if n := tr.Due(1, s, first); n != 1 {
		t.Fatalf("at first impact: got %d", n)
	}
	if n := tr.Due(1, s, first); n != 0 {
		t.Fatalf("same now again: got %d", n)
	}
	if n := tr.Due(1, s, second+1); n != 1 {
		t.Fatalf("after second impact: got %d", n)
	}
}

func TestImpactTracker_UndoneEntryNeverPlays(t *testing.T) {
	var tr impactTracker
	s := twoEntries()
	if n := tr.Due(1, s, s[0].Impact()); n != 1 {
		t.Fatalf("got %d", n)
	}
	// Second entry undone before its impact.
	if n := tr.Due(1, s[:1], s[1].Impact()+1); n != 0 {
		t.Fatalf("undone entry played: got %d", n)
	}
}

func TestImpactTracker_ResetsOnNewFight(t *testing.T) {
	var tr impactTracker
	s := []model.ScheduledAction{{Seq: 1, PlayAt: 1}, {Seq: 2, PlayAt: 1}, {Seq: 3, PlayAt: 1}}
	if n := tr.Due(1, s, 1<<60); n != 3 {
		t.Fatalf("fight 1: got %d", n)
	}
	s2 := []model.ScheduledAction{{Seq: 1, PlayAt: 1}}
	if n := tr.Due(2, s2, 1<<60); n != 1 {
		t.Fatalf("fight 2: got %d", n)
	}
}

// Final review Important 1: fight 1 retried in a new expedition is a new
// fight; its impacts play again.
func TestImpactTracker_FightRetriedInNewExpedition(t *testing.T) {
	var tr impactTracker
	s := twoEntries()
	end := s[1].Impact() + 1
	first := tea.Model{FightNumber: 1, Campaign: model.Campaign{Expeditions: 1}}
	retry := tea.Model{FightNumber: 1, Campaign: model.Campaign{Expeditions: 2}}
	tr.Due(fightID(first), s, end)
	if n := tr.Due(fightID(retry), s, end); n != 2 {
		t.Errorf("retried fight 1: %d impacts, want 2", n)
	}
}
