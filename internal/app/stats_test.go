package app

import (
	"testing"

	"wulfaz/internal/model"
)

func TestStatusLine(t *testing.T) {
	if got := statusLine(model.UnitStatus{}); got != "" {
		t.Errorf("statusLine(none) = %q, want empty", got)
	}
	st := model.UnitStatus{
		Poison: 2, Regen: 1, PermaBoost: 1, Petrified: []int{0, 2, -1},
		Timed: []model.TimedStatus{
			{Kind: model.StatusWeaken, Value: 3, SkipTick: true},
			{Kind: model.StatusExert, SkipTick: true},
			{Kind: model.StatusInflictPain},
			{Kind: model.StatusBoost, Value: 1},
		},
	}
	want := "Statuses: poison 2, regen 1, weaken 3 (next turn), boost 1, perma boost 1, petrified 2, exerted (next turn), inflict pain"
	if got := statusLine(st); got != want {
		t.Errorf("statusLine =\n%q\nwant\n%q", got, want)
	}
}
