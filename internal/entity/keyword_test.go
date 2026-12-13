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
		"pair", "trio", "chain", "inspired", "focus", "echo", "copycat", "cantrip", "double_use", "quad_use", "fierce",
		"poison", "regen", "vulnerable", "weaken", "boost", "smith", "perma_boost", "petrify", "vitality",
		"cleanse", "self_cleanse", "exert", "duplicate", "inflict_pain", "inflict_exert", "inflict_single_use",
		"inflict_death", "plague",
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
	user := []Keyword{
		KeywordPristine, KeywordDeathwish, KeywordSteel, KeywordBloodlust, KeywordDefy, KeywordCharged, KeywordEra,
		KeywordPair, KeywordTrio, KeywordChain, KeywordInspired, KeywordPlague,
	}
	target := []Keyword{KeywordEngage, KeywordCruel, KeywordFocus}
	for _, k := range AllKeywords() {
		want := ClassEffect
		switch {
		case slices.Contains(user, k):
			want = ClassUser
		case slices.Contains(target, k):
			want = ClassTarget
		case k == KeywordCopycat:
			want = ClassCopy
		case k == KeywordEcho:
			want = ClassRewrite
		}
		info := k.Info()
		if info.Class != want {
			t.Errorf("%s: class %v, want %v", k, info.Class, want)
		}
		if (info.Class == ClassUser || info.Class == ClassTarget) != (info.Stages&StagePips != 0) {
			t.Errorf("%s: class %v disagrees with StagePips", k, info.Class)
		}
		if (info.Class == ClassCopy) != (info.Stages&StageCopy != 0) {
			t.Errorf("%s: class %v disagrees with StageCopy", k, info.Class)
		}
		if (info.Class == ClassRewrite) != (info.Stages&StageRewrite != 0) {
			t.Errorf("%s: class %v disagrees with StageRewrite", k, info.Class)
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
		{"fierce on damage", KeywordFierce, DieDamage, true},
		{"fierce on shield", KeywordFierce, DieShield, false},
		{"fierce on heal", KeywordFierce, DieHeal, false},
		{"fierce on mana", KeywordFierce, DieMana, false},
		{"copycat on mana", KeywordCopycat, DieMana, true},
		{"copycat on blank", KeywordCopycat, DieBlank, false},
		{"cantrip on heal", KeywordCantrip, DieHeal, true},
		{"cantrip on mana", KeywordCantrip, DieMana, true},
		{"cantrip on blank", KeywordCantrip, DieBlank, false},
		{"double use on shield", KeywordDoubleUse, DieShield, true},
		{"quad use on mana", KeywordQuadUse, DieMana, true},
		{"quad use on blank", KeywordQuadUse, DieBlank, false},
		{"focus on heal", KeywordFocus, DieHeal, true},
		{"focus on mana", KeywordFocus, DieMana, false},
		{"pair on mana", KeywordPair, DieMana, true},
		{"poison on damage", KeywordPoison, DieDamage, true},
		{"poison on shield", KeywordPoison, DieShield, true},
		{"poison on heal", KeywordPoison, DieHeal, true},
		{"poison on mana", KeywordPoison, DieMana, false},
		{"poison on blank", KeywordPoison, DieBlank, false},
		{"vitality on heal", KeywordVitality, DieHeal, true},
		{"cleanse on mana", KeywordCleanse, DieMana, false},
		{"petrify on damage", KeywordPetrify, DieDamage, true},
		{"inflict pain on shield", KeywordInflictPain, DieShield, true},
		{"inflict death on mana", KeywordInflictDeath, DieMana, false},
		{"self cleanse on mana", KeywordSelfCleanse, DieMana, true},
		{"self cleanse on blank", KeywordSelfCleanse, DieBlank, false},
		{"exert on mana", KeywordExert, DieMana, true},
		{"exert on blank", KeywordExert, DieBlank, false},
		{"duplicate on shield", KeywordDuplicate, DieShield, true},
		{"plague on damage", KeywordPlague, DieDamage, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.k.Fits(tt.face); got != tt.fits {
				t.Errorf("%s.Fits(%s) = %v, want %v", tt.k, tt.face, got, tt.fits)
			}
		})
	}
}

func TestKeyword_Priority(t *testing.T) {
	for _, tc := range []struct {
		k    Keyword
		want int
	}{
		{KeywordDamage, 0},
		{KeywordCopycat, 0},
		{KeywordPristine, 1},
		{KeywordEcho, 1},
		{KeywordPair, 1},
		{KeywordEngage, 2},
		{KeywordFocus, 2},
		{KeywordPlague, 1},
		{KeywordPoison, 0},
		{KeywordInflictPain, 0},
	} {
		if got := tc.k.Priority(); got != tc.want {
			t.Errorf("%s.Priority() = %d, want %d", tc.k, got, tc.want)
		}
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

func TestKeyword_Inflicted(t *testing.T) {
	for _, tc := range []struct {
		name string
		k    Keyword
		want Keyword
		ok   bool
	}{
		{"inflict pain", KeywordInflictPain, KeywordPain, true},
		{"inflict exert", KeywordInflictExert, KeywordExert, true},
		{"inflict single use", KeywordInflictSingleUse, KeywordSingleUse, true},
		{"inflict death", KeywordInflictDeath, KeywordDeath, true},
		{"poison", KeywordPoison, KeywordInvalid, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.k.Inflicted()
			if got != tc.want || ok != tc.ok {
				t.Errorf("%s.Inflicted() = %v, %v; want %v, %v", tc.k, got, ok, tc.want, tc.ok)
			}
		})
	}
}
