package resolve_test

import (
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// use is a history entry of pips on target with keywords ks.
func use(pips int, target string, ks ...entity.Keyword) model.DieUse {
	return model.DieUse{UnitID: "p2", Pips: pips, Keywords: ks, TargetUnitID: target}
}

func TestFacePips_History(t *testing.T) {
	k := func(ks ...entity.Keyword) []entity.Keyword { return ks }
	tests := []struct {
		name    string
		hp      int // p1's health, max 5
		shield  int
		pips    int
		kws     []entity.Keyword
		history []model.DieUse
		want    int
	}{
		{name: "pair after the same", hp: 5, pips: 2, kws: k(entity.KeywordPair), history: []model.DieUse{use(2, "e1")}, want: 4},
		{name: "pair after a different", hp: 5, pips: 2, kws: k(entity.KeywordPair), history: []model.DieUse{use(3, "e1")}, want: 2},
		{name: "pair with no previous", hp: 5, pips: 2, kws: k(entity.KeywordPair), want: 2},
		{name: "pristine, pair", hp: 5, pips: 2, kws: k(entity.KeywordPristine, entity.KeywordPair), history: []model.DieUse{use(4, "e1")}, want: 8},
		{name: "pair, pristine", hp: 5, pips: 2, kws: k(entity.KeywordPair, entity.KeywordPristine), history: []model.DieUse{use(2, "e1")}, want: 8},
		{name: "trio after two the same", hp: 5, pips: 1, kws: k(entity.KeywordTrio), history: []model.DieUse{use(1, "e1"), use(1, "e1")}, want: 3},
		{name: "trio after one", hp: 5, pips: 1, kws: k(entity.KeywordTrio), history: []model.DieUse{use(1, "e1")}, want: 1},
		{name: "trio after a mismatch", hp: 5, pips: 1, kws: k(entity.KeywordTrio), history: []model.DieUse{use(2, "e1"), use(1, "e1")}, want: 1},
		{name: "chain sharing cleave", hp: 5, pips: 2, kws: k(entity.KeywordCleave, entity.KeywordChain), history: []model.DieUse{use(1, "e1", entity.KeywordCleave)}, want: 4},
		{name: "chain after no keywords", hp: 5, pips: 2, kws: k(entity.KeywordCleave, entity.KeywordChain), history: []model.DieUse{use(1, "e1")}, want: 2},
		{name: "chain after chain", hp: 5, pips: 2, kws: k(entity.KeywordChain), history: []model.DieUse{use(1, "e1", entity.KeywordChain)}, want: 4},
		{name: "inspired after more", hp: 5, pips: 2, kws: k(entity.KeywordInspired), history: []model.DieUse{use(3, "e1")}, want: 4},
		{name: "inspired after the same", hp: 5, pips: 2, kws: k(entity.KeywordInspired), history: []model.DieUse{use(2, "e1")}, want: 2},
		{name: "echo, no previous", hp: 5, pips: 0, kws: k(entity.KeywordEcho), want: 0},
		{name: "echo after 3", hp: 5, pips: 0, kws: k(entity.KeywordEcho), history: []model.DieUse{use(3, "e1")}, want: 3},
		{name: "echo then steel", hp: 5, shield: 1, pips: 0, kws: k(entity.KeywordEcho, entity.KeywordSteel), history: []model.DieUse{use(3, "e1")}, want: 4},
		{name: "steel before echo still echoes first", hp: 5, shield: 1, pips: 0, kws: k(entity.KeywordSteel, entity.KeywordEcho), history: []model.DieUse{use(3, "e1")}, want: 4},
		{name: "copycat copies pristine", hp: 5, shield: 1, pips: 2, kws: k(entity.KeywordSteel, entity.KeywordCopycat), history: []model.DieUse{use(1, "e1", entity.KeywordPristine)}, want: 6},
		{name: "copycat, no previous", hp: 5, shield: 1, pips: 2, kws: k(entity.KeywordSteel, entity.KeywordCopycat), want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			die := entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: tt.pips, Keywords: tt.kws}}}
			c := combatWith([]entity.Unit{unitWith("p1", tt.hp, 5, tt.shield)}, []entity.Unit{unitWith("e1", 5, 5, 0)}, map[string]entity.RolledDie{"p1": die})
			c.History = tt.history
			if got := resolve.FacePips(c, "p1", 0); got != tt.want {
				t.Errorf("FacePips = %d, want %d", got, tt.want)
			}
			if _, got := resolve.CurrentPips(c, "p1"); got != tt.want {
				t.Errorf("CurrentPips = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCopycat_Keywords(t *testing.T) {
	for _, tc := range []struct {
		name string
		face entity.RolledDie
		prev []entity.Keyword
		want []entity.Keyword
	}{
		{"steel, copycat + pristine", kwFace(entity.DieDamage, 2, entity.KeywordSteel, entity.KeywordCopycat), []entity.Keyword{entity.KeywordPristine}, []entity.Keyword{entity.KeywordSteel, entity.KeywordCopycat, entity.KeywordPristine}},
		{"effect before conditions", kwFace(entity.DieDamage, 2, entity.KeywordCopycat, entity.KeywordPristine), []entity.Keyword{entity.KeywordCleave}, []entity.Keyword{entity.KeywordCopycat, entity.KeywordCleave, entity.KeywordPristine}},
		{"target conditions last", kwFace(entity.DieDamage, 2, entity.KeywordEngage, entity.KeywordCopycat), []entity.Keyword{entity.KeywordPair}, []entity.Keyword{entity.KeywordPair, entity.KeywordEngage, entity.KeywordCopycat}},
		{"fierce onto a shield face is dropped", kwFace(entity.DieShield, 2, entity.KeywordCopycat), []entity.Keyword{entity.KeywordFierce}, []entity.Keyword{entity.KeywordCopycat}},
		{"descend onto cleave is dropped", kwFace(entity.DieDamage, 2, entity.KeywordCleave, entity.KeywordCopycat), []entity.Keyword{entity.KeywordDescend}, []entity.Keyword{entity.KeywordCleave, entity.KeywordCopycat}},
		{"duplicates are dropped", kwFace(entity.DieDamage, 2, entity.KeywordCopycat), []entity.Keyword{entity.KeywordCopycat, entity.KeywordCleave}, []entity.Keyword{entity.KeywordCopycat, entity.KeywordCleave}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)}, map[string]entity.RolledDie{"p1": tc.face})
			c.History = []model.DieUse{use(1, "e1", tc.prev...)}
			if f, _ := resolve.CurrentPips(c, "p1"); !slices.Equal(f.Keywords, tc.want) {
				t.Errorf("keywords = %v, want %v", f.Keywords, tc.want)
			}
		})
	}
	t.Run("copied cleave hits the neighbors", func(t *testing.T) {
		c := combatWith(
			[]entity.Unit{unitWith("p1", 5, 5, 0)},
			[]entity.Unit{unitWith("A", 5, 5, 0), unitWith("B", 5, 5, 0), unitWith("C", 5, 5, 0)},
			map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 1, entity.KeywordCopycat)},
		)
		c.History = []model.DieUse{use(1, "A", entity.KeywordCleave)}
		evs := resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "B"})
		if got := countKind(evs, model.EventDamaged); got != 3 {
			t.Errorf("damage events = %d, want 3: %+v", got, evs)
		}
	})
}

func TestResolve_DieUsed(t *testing.T) {
	t.Run("records the side before target multipliers", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 2, entity.KeywordEngage)})
		evs := resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "e1"})
		want := model.Event{Kind: model.EventDieUsed, TargetUnitID: "p1", Value: 2, ChosenTargetID: "e1", Keywords: []entity.Keyword{entity.KeywordEngage}}
		if len(evs) == 0 || !reflect.DeepEqual(evs[0], want) {
			t.Fatalf("events = %+v, want first %+v", evs, want)
		}
		if evs[1].Kind != model.EventDamaged || evs[1].Value != 4 {
			t.Errorf("hit = %+v, want damage 4", evs[1])
		}
	})
	t.Run("mana face has no target", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieMana, 2)})
		evs := resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "p1"})
		if len(evs) == 0 || evs[0].Kind != model.EventDieUsed || evs[0].ChosenTargetID != "" {
			t.Errorf("events = %+v, want a DieUsed with no chosen target first", evs)
		}
	})
	t.Run("spell records nothing", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)}, nil)
		evs := resolve.Resolve(c, model.Action{Spell: model.SpellBurst, TargetUnitID: "e1"})
		if countKind(evs, model.EventDieUsed) != 0 {
			t.Errorf("Burst recorded a use: %+v", evs)
		}
	})
	t.Run("dead source records nothing", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 0, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 2)})
		if evs := resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "e1"}); len(evs) != 0 {
			t.Errorf("events = %+v, want none", evs)
		}
	})
}

func TestResolve_Focus(t *testing.T) {
	foes := func() []entity.Unit {
		return []entity.Unit{unitWith("A", 9, 9, 0), unitWith("B", 9, 9, 0), unitWith("C", 9, 9, 0)}
	}
	hitOn := func(evs []model.Event, id string) int {
		for _, ev := range eventsOn(evs, id) {
			if ev.Kind == model.EventDamaged || ev.Kind == model.EventShielded || ev.Kind == model.EventHealed {
				return ev.Value
			}
		}
		return 0
	}
	t.Run("doubles on the previous target only", func(t *testing.T) {
		for target, want := range map[string]int{"B": 4, "A": 2} {
			c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, foes(), map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 2, entity.KeywordFocus)})
			c.History = []model.DieUse{use(1, "B")}
			if got := hitOn(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: target}), target); got != want {
				t.Errorf("focus on %s = %d, want %d", target, got, want)
			}
		}
	})
	t.Run("self-targeted shield before", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, foes(), map[string]entity.RolledDie{"p1": kwFace(entity.DieShield, 2, entity.KeywordFocus)})
		c.History = []model.DieUse{{UnitID: "p1", Pips: 1, TargetUnitID: "p1"}}
		if got := hitOn(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "p1"}), "p1"); got != 4 {
			t.Errorf("focus shield = %d, want 4", got)
		}
	})
	t.Run("after a mana die nothing doubles", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, foes(), map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 2, entity.KeywordFocus)})
		c.History = []model.DieUse{use(1, "")}
		if got := hitOn(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "B"}), "B"); got != 2 {
			t.Errorf("focus = %d, want 2", got)
		}
	})
	t.Run("self amount follows the all-targets rule", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			kws  []entity.Keyword
			want int
		}{
			{"one target, focused", []entity.Keyword{entity.KeywordFocus, entity.KeywordSelfHeal}, 4},
			{"cleave, one focused", []entity.Keyword{entity.KeywordFocus, entity.KeywordSelfHeal, entity.KeywordCleave}, 2},
		} {
			c := combatWith([]entity.Unit{unitWith("p1", 1, 9, 0)}, foes(), map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 2, tc.kws...)})
			c.History = []model.DieUse{use(1, "B")}
			if got := hitOn(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "B"}), "p1"); got != tc.want {
				t.Errorf("%s: self heal = %d, want %d", tc.name, got, tc.want)
			}
		}
	})
}

func TestResolve_DoubleUsePairComparesItsOwnFirstUse(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 20, 20, 0)},
		map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 2, entity.KeywordPair, entity.KeywordGrowth, entity.KeywordDoubleUse)})
	var hits []int
	for range 2 {
		evs := resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "e1"})
		for _, ev := range eventsOn(evs, "e1") {
			if ev.Kind == model.EventDamaged {
				hits = append(hits, ev.Value)
			}
		}
		c = resolve.Apply(c, evs)
	}
	if !slices.Equal(hits, []int{2, 3}) {
		t.Errorf("hits = %v, want [2 3]", hits)
	}
}

func TestUseLimit(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 1, entity.KeywordCopycat)})
	if got := resolve.UseLimit(c, "p1"); got != 1 {
		t.Errorf("UseLimit = %d, want 1", got)
	}
	c.History = []model.DieUse{use(2, "e1", entity.KeywordDoubleUse)}
	if got := resolve.UseLimit(c, "p1"); got != 2 {
		t.Errorf("UseLimit after a double-use die = %d, want 2 (oracle 12)", got)
	}
}
