package model

import (
	"slices"
	"testing"

	"wulfaz/internal/entity"
)

func TestCopyStatuses(t *testing.T) {
	orig := map[string]UnitStatus{"h1": {
		Poison:    2,
		Petrified: []int{0, 2},
		Timed: []TimedStatus{
			{Kind: StatusDuplicate, Copy: entity.DieFace{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordCleave}}},
		},
	}}
	cp := CopyStatuses(orig)
	s := cp["h1"]
	s.Petrified[0] = 9
	s.Timed[0].Copy.Keywords[0] = entity.KeywordPain
	s.Timed[0].Value = 7
	cp["h1"] = s
	cp["h2"] = UnitStatus{Poison: 1}
	o := orig["h1"]
	if o.Petrified[0] != 0 || o.Timed[0].Copy.Keywords[0] != entity.KeywordCleave || o.Timed[0].Value != 0 {
		t.Errorf("copy shares backing arrays with the original: %+v", o)
	}
	if _, ok := orig["h2"]; ok {
		t.Error("copy shares its map with the original")
	}
	if CopyStatuses(nil) == nil {
		t.Error("CopyStatuses(nil) is nil, want an empty map")
	}
}

func TestUnitStatus_TotalHas(t *testing.T) {
	s := UnitStatus{Timed: []TimedStatus{
		{Kind: StatusWeaken, Value: 1},
		{Kind: StatusBoost, Value: 2},
		{Kind: StatusWeaken, Value: 3, SkipTick: true},
	}}
	if got := s.Total(StatusWeaken); got != 4 {
		t.Errorf("Total(weaken) = %d, want 4", got)
	}
	if !s.Has(StatusBoost) || s.Has(StatusExert) {
		t.Errorf("Has: boost %v exert %v, want true false", s.Has(StatusBoost), s.Has(StatusExert))
	}
}

func TestStatusKind_String(t *testing.T) {
	for k, want := range map[StatusKind]string{
		StatusPoison: "poison", StatusInflictPain: "inflict pain", StatusPermaBoost: "perma boost",
		StatusPetrify: "petrify", StatusInvalid: "invalid", StatusKind(99): "invalid",
	} {
		if got := k.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", int(k), got, want)
		}
	}
}

func TestUnitStatus_Entries(t *testing.T) {
	if got := (UnitStatus{}).Entries(); len(got) != 0 {
		t.Errorf("UnitStatus{}.Entries() = %v, want empty", got)
	}
	st := UnitStatus{
		Poison: 2, Regen: 1, PermaBoost: 1, Petrified: []int{0, 2, -1},
		Timed: []TimedStatus{
			{Kind: StatusWeaken, Value: 3, SkipTick: true},
			{Kind: StatusExert, SkipTick: true},
			{Kind: StatusInflictPain},
			{Kind: StatusBoost, Value: 1},
		},
	}
	want := []StatusEntry{
		{Kind: StatusPoison, Value: 2},
		{Kind: StatusRegen, Value: 1},
		{Kind: StatusWeaken, Value: 3, SkipTick: true},
		{Kind: StatusBoost, Value: 1},
		{Kind: StatusPermaBoost, Value: 1},
		{Kind: StatusPetrify, Value: 2},
		{Kind: StatusExert, SkipTick: true},
		{Kind: StatusInflictPain},
	}
	if got := st.Entries(); !slices.Equal(got, want) {
		t.Errorf("Entries() =\n%v\nwant\n%v", got, want)
	}
}
