package resolve_test

import (
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

func TestFacePips(t *testing.T) {
	k := func(ks ...entity.Keyword) []entity.Keyword { return ks }
	tests := []struct {
		name   string
		hp     int // p1's health, max 5
		shield int
		mana   int
		round  int
		foeHP  []int // enemies' health, max 5
		source string
		pips   int
		kws    []entity.Keyword
		want   int
	}{
		{name: "plain", hp: 5, pips: 3, want: 3},
		{name: "pristine at full", hp: 5, pips: 2, kws: k(entity.KeywordPristine), want: 4},
		{name: "pristine at full-1", hp: 4, pips: 2, kws: k(entity.KeywordPristine), want: 2},
		{name: "steel adds shields", hp: 5, shield: 3, pips: 1, kws: k(entity.KeywordSteel), want: 4},
		{name: "bloodlust counts living damaged foes", hp: 5, foeHP: []int{5, 4, 3, 0}, pips: 1, kws: k(entity.KeywordBloodlust), want: 3},
		{name: "charged for a hero", hp: 5, mana: 3, pips: 1, kws: k(entity.KeywordCharged), want: 4},
		{name: "charged for an enemy", hp: 5, mana: 3, source: "e1", pips: 1, kws: k(entity.KeywordCharged), want: 1},
		{name: "era on round 1", hp: 5, round: 1, pips: 1, kws: k(entity.KeywordEra), want: 1},
		{name: "era on round 3", hp: 5, round: 3, pips: 1, kws: k(entity.KeywordEra), want: 3},
		{name: "steel then pristine", hp: 5, shield: 2, pips: 1, kws: k(entity.KeywordSteel, entity.KeywordPristine), want: 6},
		{name: "pristine then steel", hp: 5, shield: 2, pips: 1, kws: k(entity.KeywordPristine, entity.KeywordSteel), want: 4},
		{name: "clamps high", hp: 5, shield: 990, pips: 20, kws: k(entity.KeywordSteel), want: 999},
		{name: "clamps low", hp: 5, pips: -1200, want: -999},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			foes := []entity.Unit{}
			for i, h := range tt.foeHP {
				foes = append(foes, unitWith("f"+string(rune('a'+i)), h, 5, 0))
			}
			e1 := unitWith("e1", 5, 5, tt.shield)
			foes = append(foes, e1)
			source := tt.source
			if source == "" {
				source = "p1"
			}
			die := entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: tt.pips, Keywords: tt.kws}}}
			c := combatWith([]entity.Unit{unitWith("p1", tt.hp, 5, tt.shield)}, foes, map[string]entity.RolledDie{source: die})
			c.Mana, c.Round = tt.mana, tt.round
			if got := resolve.FacePips(c, source, 0); got != tt.want {
				t.Errorf("FacePips = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestFacePips_Plague(t *testing.T) {
	c := combatWith(
		[]entity.Unit{unitWith("p1", 5, 5, 0)},
		[]entity.Unit{unitWith("e1", 5, 5, 0), unitWith("e2", 0, 5, 0)},
		map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 1, entity.KeywordPlague)},
	)
	c.Statuses = map[string]model.UnitStatus{"e1": {Poison: 2}, "p1": {Poison: 1}, "e2": {Poison: 4}}
	if got := resolve.FacePips(c, "p1", 0); got != 4 {
		t.Errorf("plague pips = %d, want 4 (1 + poison 2 + 1, the dead enemy's 4 left out)", got)
	}
}
