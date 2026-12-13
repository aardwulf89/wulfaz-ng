package entity

import (
	"slices"
	"testing"
)

func TestKeywordTable(t *testing.T) {
	want := []string{
		"damage", "shield", "heal", "cleave", "descend", "heavy", "eliminate", "engage", "cruel",
		"pristine", "deathwish", "steel", "bloodlust", "defy", "charged", "era", "pain", "self_heal", "self_shield",
		"mana_gain", "death", "growth", "decay", "groooooowth", "single_use", "rampage", "rescue", "guilt", "repel",
		"sticky", "stasis", "mandatory",
	}
	all := AllKeywords()
	got := make([]string, 0, len(all))
	for _, k := range all {
		got = append(got, k.ID())
		if k.String() != k.ID() {
			t.Errorf("%v: String %q != ID %q", int(k), k.String(), k.ID())
		}
		back, ok := ParseKeyword(k.ID())
		if !ok || back != k {
			t.Errorf("ParseKeyword(%q) = %v, %v; want %v", k.ID(), back, ok, k)
		}
		if k.Info().Stages == 0 {
			t.Errorf("%s: no stages", k)
		}
		if k.Info().Class == ClassInvalid {
			t.Errorf("%s: no class", k)
		}
		if k.Info().Fit == FitInvalid {
			t.Errorf("%s: no fit", k)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("AllKeywords ids =\n%v\nwant\n%v", got, want)
	}
	for _, bad := range []string{"Cleave", "", "ranged"} {
		if _, ok := ParseKeyword(bad); ok {
			t.Errorf("ParseKeyword(%q) ok, want !ok", bad)
		}
	}
	if KeywordInvalid.Info().ID != "" {
		t.Errorf("KeywordInvalid has id %q", KeywordInvalid.Info().ID)
	}
}

func TestKeywordClasses(t *testing.T) {
	user := []Keyword{KeywordPristine, KeywordDeathwish, KeywordSteel, KeywordBloodlust, KeywordDefy, KeywordCharged, KeywordEra}
	target := []Keyword{KeywordEngage, KeywordCruel}
	for _, k := range AllKeywords() {
		want := ClassEffect
		switch {
		case slices.Contains(user, k):
			want = ClassUser
		case slices.Contains(target, k):
			want = ClassTarget
		}
		info := k.Info()
		if info.Class != want {
			t.Errorf("%s: class %v, want %v", k, info.Class, want)
		}
		if (info.Class == ClassUser || info.Class == ClassTarget) != (info.Stages&StagePips != 0) {
			t.Errorf("%s: class %v disagrees with StagePips", k, info.Class)
		}
	}
}

func TestKeywordFits(t *testing.T) {
	tests := []struct {
		name string
		k    Keyword
		face DieType
		fits bool
	}{
		{"cleave on damage", KeywordCleave, DieDamage, true},
		{"cleave on blank", KeywordCleave, DieBlank, false},
		{"cleave on mana", KeywordCleave, DieMana, false},
		{"repel on damage", KeywordRepel, DieDamage, false},
		{"repel on heal", KeywordRepel, DieHeal, true},
		{"rescue on mana", KeywordRescue, DieMana, false},
		{"growth on mana", KeywordGrowth, DieMana, true},
		{"stasis on blank", KeywordStasis, DieBlank, true},
		{"sticky on blank", KeywordSticky, DieBlank, true},
		{"pain on blank", KeywordPain, DieBlank, false},
		{"engage on shield", KeywordEngage, DieShield, true},
		{"death on mana", KeywordDeath, DieMana, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.k.Fits(tt.face); got != tt.fits {
				t.Errorf("%s.Fits(%s) = %v, want %v", tt.k, tt.face, got, tt.fits)
			}
		})
	}
}

func TestDieFace_HasEqual(t *testing.T) {
	f := DieFace{Type: DieDamage, Value: 2, Keywords: []Keyword{KeywordCleave, KeywordEngage}}
	if !f.Has(KeywordEngage) || f.Has(KeywordPain) {
		t.Errorf("Has wrong on %+v", f)
	}
	if !f.Equal(DieFace{Type: DieDamage, Value: 2, Keywords: []Keyword{KeywordCleave, KeywordEngage}}) {
		t.Error("equal faces not Equal")
	}
	if f.Equal(DieFace{Type: DieDamage, Value: 2, Keywords: []Keyword{KeywordEngage, KeywordCleave}}) {
		t.Error("keyword order ignored")
	}
	if !(DieFace{Type: DieBlank}).Equal(DieFace{Type: DieBlank, Keywords: []Keyword{}}) {
		t.Error("nil and empty keywords differ")
	}
}
