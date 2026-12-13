package resolve_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// unitWith builds a unit with the attributes the templates carry. A negative
// value leaves that attribute out.
func unitWith(id string, health, maxHealth, shields int) entity.Unit {
	attrs := map[string]core.Attribute{}
	if health >= 0 {
		attrs["health"] = core.Attribute{Name: "health", Base: health, Min: 0}
	}
	if maxHealth >= 0 {
		attrs["max_health"] = core.Attribute{Name: "max_health", Base: maxHealth}
	}
	if shields >= 0 {
		attrs["shields"] = core.Attribute{Name: "shields", Base: shields, Min: 0}
	}
	return entity.Unit{ID: id, Attributes: attrs}
}

// combatWith is a fight between players and enemies with the given dice.
func combatWith(players, enemies []entity.Unit, rolled map[string]entity.RolledDie) model.CombatModel {
	return model.CombatModel{PlayerUnits: players, EnemyUnits: enemies, RolledDice: rolled}
}

// face is a rolled die showing one face.
func face(t entity.DieType, v int) entity.RolledDie {
	return entity.RolledDie{Faces: []entity.DieFace{{Type: t, Value: v}}}
}

// attr is unit id's attribute name in c, and whether it is there.
func attr(c model.CombatModel, id, name string) (core.Attribute, bool) {
	for _, u := range slices.Concat(c.PlayerUnits, c.EnemyUnits) {
		if u.ID == id {
			a, ok := u.Attributes[name]
			return a, ok
		}
	}
	return core.Attribute{}, false
}

func TestResolve(t *testing.T) {
	heroes := func() []entity.Unit {
		return []entity.Unit{unitWith("p1", 10, 10, 0), unitWith("p2", 6, 10, 0)}
	}
	foes := func(e1Shields int) []entity.Unit {
		return []entity.Unit{unitWith("e1", 10, 10, e1Shields), unitWith("e2", 8, 10, 0)}
	}
	die := func(id string, t entity.DieType, v int) map[string]entity.RolledDie {
		return map[string]entity.RolledDie{id: face(t, v)}
	}
	fired := face(entity.DieDamage, 3)
	fired.Fired = true
	shieldedHero := heroes()
	shieldedHero[0] = unitWith("p1", 10, 10, 1)
	bareFoe := []entity.Unit{unitWith("e1", 10, 10, -1)}

	for _, tc := range []struct {
		name   string
		combat model.CombatModel
		action model.Action
		want   []model.Event
	}{
		{
			name:   "damage face on enemy, no shields",
			combat: combatWith(heroes(), foes(0), die("p1", entity.DieDamage, 3)),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "e1"},
			want:   []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3}},
		},
		{
			name:   "damage face absorbed in part",
			combat: combatWith(heroes(), foes(1), die("p1", entity.DieDamage, 3)),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "e1"},
			want:   []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3, ShieldAbsorbed: 1}},
		},
		{
			name:   "damage face fully absorbed",
			combat: combatWith(heroes(), foes(5), die("p1", entity.DieDamage, 2)),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "e1"},
			want:   []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 2, ShieldAbsorbed: 2}},
		},
		{
			name:   "damage onto target without shields attr",
			combat: combatWith(heroes(), bareFoe, die("p1", entity.DieDamage, 3)),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "e1"},
			want:   []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3}},
		},
		{
			name:   "fired die still resolves its face",
			combat: combatWith(heroes(), foes(0), map[string]entity.RolledDie{"p1": fired}),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "e1"},
			want:   []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3}},
		},
		{
			name:   "shield face on hero",
			combat: combatWith(heroes(), foes(0), die("p1", entity.DieShield, 2)),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "p2"},
			want:   []model.Event{{Kind: model.EventShielded, TargetUnitID: "p2", Value: 2}},
		},
		{
			name:   "heal face on hero",
			combat: combatWith(heroes(), foes(0), die("p1", entity.DieHeal, 3)),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "p2"},
			want:   []model.Event{{Kind: model.EventHealed, TargetUnitID: "p2", Value: 3}},
		},
		{
			name:   "enemy damage on hero with shields",
			combat: combatWith(shieldedHero, foes(0), die("e1", entity.DieDamage, 4)),
			action: model.Action{SourceUnitID: "e1", TargetUnitID: "p1"},
			want:   []model.Event{{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 4, ShieldAbsorbed: 1}},
		},
		{
			name:   "enemy shield on ally",
			combat: combatWith(heroes(), foes(0), die("e1", entity.DieShield, 2)),
			action: model.Action{SourceUnitID: "e1", TargetUnitID: "e2"},
			want:   []model.Event{{Kind: model.EventShielded, TargetUnitID: "e2", Value: 2}},
		},
		{
			name:   "blank face",
			combat: combatWith(heroes(), foes(0), die("p1", entity.DieBlank, 0)),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "e1"},
		},
		{
			name:   "mana face gains mana through the engine",
			combat: combatWith(heroes(), foes(0), die("p1", entity.DieMana, 2)),
			action: model.Action{SourceUnitID: "p1", TargetUnitID: "p1"},
			want:   []model.Event{{Kind: model.EventManaGained, TargetUnitID: "p1", Value: 2}},
		},
		{
			name:   "burst on enemy",
			combat: combatWith(heroes(), foes(0), nil),
			action: model.Action{Spell: model.SpellBurst, TargetUnitID: "e1"},
			want:   []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: model.BurstValue}},
		},
		{
			name:   "burst on hero",
			combat: combatWith(heroes(), foes(0), nil),
			action: model.Action{Spell: model.SpellBurst, TargetUnitID: "p1"},
			want:   []model.Event{{Kind: model.EventShielded, TargetUnitID: "p1", Value: model.BurstValue}},
		},
		{
			name:   "enemy action with no target",
			combat: combatWith(heroes(), foes(0), die("e1", entity.DieShield, 2)),
			action: model.Action{SourceUnitID: "e1"},
		},
		{
			name:   "unknown spell",
			combat: combatWith(heroes(), foes(0), nil),
			action: model.Action{Spell: "x", TargetUnitID: "e1"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := effects(resolve.Resolve(tc.combat, tc.action)); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Resolve = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestApply(t *testing.T) {
	type want struct {
		attr string
		base int
		has  bool
	}
	for _, tc := range []struct {
		name   string
		target entity.Unit
		events []model.Event
		want   []want
	}{
		{
			name:   "damage through shields",
			target: unitWith("p1", 10, 10, 1),
			events: []model.Event{{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 3, ShieldAbsorbed: 1}},
			want:   []want{{"health", 8, true}, {"shields", 0, true}},
		},
		{
			name:   "overkill goes negative",
			target: unitWith("p1", 2, 10, 0),
			events: []model.Event{{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 9}},
			want:   []want{{"health", -7, true}, {"shields", 0, true}},
		},
		{
			name:   "heal adds up from negative hp",
			target: unitWith("p1", 5, 5, 0),
			events: []model.Event{
				{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 30},
				{Kind: model.EventHealed, TargetUnitID: "p1", Value: 2},
			},
			want: []want{{"health", -23, true}},
		},
		{
			name:   "died sets hp to 0 when above",
			target: unitWith("p1", 4, 10, 0),
			events: []model.Event{{Kind: model.EventDied, TargetUnitID: "p1"}},
			want:   []want{{"health", 0, true}},
		},
		{
			name:   "died keeps negative hp",
			target: unitWith("p1", 2, 10, 0),
			events: []model.Event{{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 5}, {Kind: model.EventDied, TargetUnitID: "p1"}},
			want:   []want{{"health", -3, true}},
		},
		{
			name:   "heal capped at max",
			target: unitWith("p1", 7, 8, 0),
			events: []model.Event{{Kind: model.EventHealed, TargetUnitID: "p1", Value: 3}},
			want:   []want{{"health", 8, true}},
		},
		{
			name:   "heal without max_health caps at current",
			target: unitWith("p1", 5, -1, 0),
			events: []model.Event{{Kind: model.EventHealed, TargetUnitID: "p1", Value: 3}},
			want:   []want{{"health", 5, true}},
		},
		{
			name:   "shield adds",
			target: unitWith("p1", 5, 10, 1),
			events: []model.Event{{Kind: model.EventShielded, TargetUnitID: "p1", Value: 2}},
			want:   []want{{"shields", 3, true}},
		},
		{
			name:   "shield creates attr",
			target: unitWith("p1", 5, 10, -1),
			events: []model.Event{{Kind: model.EventShielded, TargetUnitID: "p1", Value: 2}},
			want:   []want{{"shields", 2, true}},
		},
		{
			name:   "damage on a unit without shields attr absorbs nothing",
			target: unitWith("p1", 10, 10, -1),
			events: []model.Event{{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 3}},
			want:   []want{{"health", 7, true}, {"shields", 0, false}},
		},
		{
			name:   "events apply in order",
			target: unitWith("p1", 6, 10, 0),
			events: []model.Event{
				{Kind: model.EventShielded, TargetUnitID: "p1", Value: 2},
				{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 3, ShieldAbsorbed: 2},
			},
			want: []want{{"shields", 0, true}, {"health", 5, true}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := combatWith([]entity.Unit{tc.target}, []entity.Unit{unitWith("e1", 10, 10, 0)}, nil)
			got := resolve.Apply(c, tc.events)
			for _, w := range tc.want {
				a, ok := attr(got, "p1", w.attr)
				if ok != w.has || a.Base != w.base {
					t.Errorf("%s = %+v (present %v), want %d (present %v)", w.attr, a, ok, w.base, w.has)
				}
			}
		})
	}

	t.Run("shield creates attr with name and min", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 10, -1)}, nil, nil)
		got := resolve.Apply(c, []model.Event{{Kind: model.EventShielded, TargetUnitID: "p1", Value: 2}})
		if a, _ := attr(got, "p1", "shields"); a != (core.Attribute{Name: "shields", Base: 2, Min: 0}) {
			t.Errorf("shields = %+v, want {shields 2 0}", a)
		}
	})
	t.Run("unknown target", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 10, 1)}, []entity.Unit{unitWith("e1", 10, 10, 0)}, nil)
		got := resolve.Apply(c, []model.Event{{Kind: model.EventDamaged, TargetUnitID: "zz", Value: 3}})
		if !reflect.DeepEqual(got, c) {
			t.Errorf("Apply on an unknown target changed the combat: %+v", got)
		}
	})
	t.Run("invalid event", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 10, 1)}, nil, nil)
		got := resolve.Apply(c, []model.Event{{TargetUnitID: "p1", Value: 3}})
		if !reflect.DeepEqual(got, c) {
			t.Errorf("Apply of EventInvalid changed the combat: %+v", got)
		}
	})
}

func TestApply_CombatKinds(t *testing.T) {
	base := func() model.CombatModel {
		c := combatWith(
			[]entity.Unit{unitWith("p1", 5, 10, 0)},
			[]entity.Unit{unitWith("e1", 10, 10, 0)},
			map[string]entity.RolledDie{"p1": {Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 2}}, Fired: true}},
		)
		c.ActivatedDice = map[string]bool{"p1": true}
		c.Mana = 1
		return c
	}
	t.Run("mana gained adds with no floor", func(t *testing.T) {
		got := resolve.Apply(base(), []model.Event{
			{Kind: model.EventManaGained, TargetUnitID: "p1", Value: 3},
			{Kind: model.EventManaGained, TargetUnitID: "p1", Value: -6},
		})
		if got.Mana != -2 {
			t.Errorf("Mana = %d, want -2", got.Mana)
		}
	})
	t.Run("layers append in order", func(t *testing.T) {
		got := resolve.Apply(base(), []model.Event{
			{Kind: model.EventPipsChanged, TargetUnitID: "p1", Face: 0, Value: 1},
			{Kind: model.EventSideBlanked, TargetUnitID: "p1", Face: 2},
			{Kind: model.EventPipsChanged, TargetUnitID: "p1", Face: model.AllFaces, Value: -1},
		})
		want := []model.SideLayer{{Face: 0, Delta: 1}, {Face: 2, Blank: true}, {Face: model.AllFaces, Delta: -1}}
		if !reflect.DeepEqual(got.SideLayers["p1"], want) {
			t.Errorf("SideLayers = %+v, want %+v", got.SideLayers["p1"], want)
		}
	})
	t.Run("die readied clears fired and activated", func(t *testing.T) {
		got := resolve.Apply(base(), []model.Event{{Kind: model.EventDieReadied, TargetUnitID: "p1"}})
		if got.RolledDice["p1"].Fired || got.ActivatedDice["p1"] {
			t.Errorf("after DieReadied: fired %v activated %v", got.RolledDice["p1"].Fired, got.ActivatedDice["p1"])
		}
	})
	t.Run("input untouched", func(t *testing.T) {
		c := base()
		c.SideLayers = map[string][]model.SideLayer{"p1": {{Face: 0, Delta: 1}}}
		before, _ := json.Marshal(c)
		resolve.Apply(c, []model.Event{
			{Kind: model.EventPipsChanged, TargetUnitID: "p1", Face: 0, Value: 1},
			{Kind: model.EventDieReadied, TargetUnitID: "p1"},
			{Kind: model.EventManaGained, TargetUnitID: "p1", Value: 2},
		})
		after, _ := json.Marshal(c)
		if string(before) != string(after) {
			t.Errorf("Apply wrote through:\nbefore %s\nafter  %s", before, after)
		}
	})
}

func TestApply_LeavesInputUnchanged(t *testing.T) {
	c := combatWith(
		[]entity.Unit{unitWith("p1", 10, 10, 1), unitWith("p2", 4, 10, -1)},
		[]entity.Unit{unitWith("e1", 10, 10, 2)},
		nil,
	)
	snapshot, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	resolve.Apply(c, []model.Event{
		{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 4, ShieldAbsorbed: 2},
		{Kind: model.EventShielded, TargetUnitID: "p2", Value: 3},
		{Kind: model.EventHealed, TargetUnitID: "p1", Value: 1},
		{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 2, ShieldAbsorbed: 1},
	})
	after, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(snapshot) {
		t.Errorf("Apply wrote through to its input:\nbefore %s\nafter  %s", snapshot, after)
	}
}

// sideEvents is the PipsChanged and SideBlanked events in evs, in order.
func sideEvents(evs []model.Event) []model.Event {
	var out []model.Event
	for _, ev := range evs {
		if ev.Kind == model.EventPipsChanged || ev.Kind == model.EventSideBlanked {
			out = append(out, ev)
		}
	}
	return out
}

// TestResolve_SideChanges pins the after-use side keywords (Ref §8.1 step 11)
// and that a stasis side emits none of them.
func TestResolve_SideChanges(t *testing.T) {
	pips := func(face, v int) model.Event {
		return model.Event{Kind: model.EventPipsChanged, TargetUnitID: "p1", Face: face, Value: v}
	}
	blank := model.Event{Kind: model.EventSideBlanked, TargetUnitID: "p1", Face: 0}
	for _, tc := range []struct {
		name string
		kws  []entity.Keyword
		want []model.Event
	}{
		{"growth", []entity.Keyword{entity.KeywordGrowth}, []model.Event{pips(0, 1)}},
		{"decay", []entity.Keyword{entity.KeywordDecay}, []model.Event{pips(0, -1)}},
		{"groooooowth", []entity.Keyword{entity.KeywordGroooooowth}, []model.Event{pips(model.AllFaces, 1)}},
		{"single use", []entity.Keyword{entity.KeywordSingleUse}, []model.Event{blank}},
		{"in keyword order", []entity.Keyword{entity.KeywordDecay, entity.KeywordSingleUse}, []model.Event{pips(0, -1), blank}},
		{"stasis stops growth", []entity.Keyword{entity.KeywordStasis, entity.KeywordGrowth}, nil},
		{"stasis stops decay", []entity.Keyword{entity.KeywordDecay, entity.KeywordStasis}, nil},
		{"stasis stops groooooowth", []entity.Keyword{entity.KeywordStasis, entity.KeywordGroooooowth}, nil},
		{"stasis stops single use", []entity.Keyword{entity.KeywordStasis, entity.KeywordSingleUse}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
				map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 2, tc.kws...)})
			got := sideEvents(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "e1"}))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("side events = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// A monster's die never acts twice in a round, so its rampage readies
// nothing: a DieReadied would un-fire it and Project would count its attack
// again for the rest of the round.
func TestResolve_EnemyRampageReadiesNothing(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("p1", 2, 10, 0), unitWith("p2", 10, 10, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
		map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 3, entity.KeywordRampage)})
	evs := resolve.Resolve(c, model.Action{SourceUnitID: "e1", TargetUnitID: "p1"})
	if countKind(evs, model.EventDied) != 1 {
		t.Fatalf("events = %+v, want p1 to die", evs)
	}
	if n := countKind(evs, model.EventDieReadied); n != 0 {
		t.Errorf("%d DieReadied for a monster's rampage, want 0", n)
	}
}

func TestApply_HistoryAndFlee(t *testing.T) {
	base := func() model.CombatModel {
		c := combatWith(
			[]entity.Unit{unitWith("p1", 5, 10, 0)},
			[]entity.Unit{unitWith("A", 10, 10, 0), unitWith("B", 10, 10, 0), unitWith("C", 10, 10, 0)},
			map[string]entity.RolledDie{"p1": {Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 2}}, Uses: 1, Fired: true}},
		)
		c.ActivatedDice = map[string]bool{"p1": true}
		return c
	}
	t.Run("die used appends history", func(t *testing.T) {
		c := base()
		got := resolve.Apply(c, []model.Event{{
			Kind: model.EventDieUsed, TargetUnitID: "p1", Value: 3, Face: 0,
			Keywords: []entity.Keyword{entity.KeywordPair}, ChosenTargetID: "A",
		}})
		want := []model.DieUse{{UnitID: "p1", Face: 0, Pips: 3, Keywords: []entity.Keyword{entity.KeywordPair}, TargetUnitID: "A"}}
		if !reflect.DeepEqual(got.History, want) {
			t.Errorf("History = %+v, want %+v", got.History, want)
		}
		if c.History != nil {
			t.Errorf("input History = %+v, want nil", c.History)
		}
	})
	t.Run("fled removes the unit and records it", func(t *testing.T) {
		got := resolve.Apply(base(), []model.Event{{Kind: model.EventFled, TargetUnitID: "B"}})
		var ids []string
		for _, u := range got.EnemyUnits {
			ids = append(ids, u.ID)
		}
		if !slices.Equal(ids, []string{"A", "C"}) {
			t.Errorf("EnemyUnits = %v, want [A C]", ids)
		}
		if len(got.Fled) != 1 || got.Fled[0].Unit.ID != "B" || got.Fled[0].Index != 1 || got.Fled[0].Hero {
			t.Errorf("Fled = %+v, want [{B 1 false}]", got.Fled)
		}
	})
	t.Run("fled hero", func(t *testing.T) {
		got := resolve.Apply(base(), []model.Event{{Kind: model.EventFled, TargetUnitID: "p1"}})
		if len(got.PlayerUnits) != 0 || len(got.Fled) != 1 || !got.Fled[0].Hero {
			t.Errorf("PlayerUnits %d Fled %+v, want 0 and a hero entry", len(got.PlayerUnits), got.Fled)
		}
	})
	t.Run("fled unknown changes nothing", func(t *testing.T) {
		c := base()
		got := resolve.Apply(c, []model.Event{{Kind: model.EventFled, TargetUnitID: "zz"}})
		if !reflect.DeepEqual(got, c) {
			t.Errorf("Apply of Fled on an unknown unit changed the combat: %+v", got)
		}
	})
	t.Run("die readied resets uses", func(t *testing.T) {
		got := resolve.Apply(base(), []model.Event{{Kind: model.EventDieReadied, TargetUnitID: "p1"}})
		if got.RolledDice["p1"].Uses != 0 {
			t.Errorf("Uses = %d, want 0", got.RolledDice["p1"].Uses)
		}
	})
	t.Run("input untouched", func(t *testing.T) {
		c := base()
		c.History = []model.DieUse{{UnitID: "p1", Pips: 1, Keywords: []entity.Keyword{entity.KeywordChain}}}
		c.Fled = []model.FledUnit{{Unit: unitWith("X", 1, 1, 0)}}
		before, _ := json.Marshal(c)
		resolve.Apply(c, []model.Event{
			{Kind: model.EventDieUsed, TargetUnitID: "p1", Value: 2, Keywords: []entity.Keyword{entity.KeywordPair}},
			{Kind: model.EventFled, TargetUnitID: "A"},
			{Kind: model.EventFled, TargetUnitID: "p1"},
		})
		after, _ := json.Marshal(c)
		if string(before) != string(after) {
			t.Errorf("Apply wrote through:\nbefore %s\nafter  %s", before, after)
		}
	})
}

// effects is evs without the history's EventDieUsed: what the action did.
func effects(evs []model.Event) []model.Event {
	var out []model.Event
	for _, ev := range evs {
		if ev.Kind != model.EventDieUsed {
			out = append(out, ev)
		}
	}
	return out
}

func TestResolve_Fierce(t *testing.T) {
	fierce := func(v int, ks ...entity.Keyword) entity.RolledDie {
		return kwFace(entity.DieDamage, v, append([]entity.Keyword{entity.KeywordFierce}, ks...)...)
	}
	fled := func(c model.CombatModel, id string) bool {
		return slices.ContainsFunc(c.Fled, func(f model.FledUnit) bool { return f.Unit.ID == id })
	}
	run := func(die entity.RolledDie, target string, foes ...entity.Unit) ([]model.Event, model.CombatModel) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, foes, map[string]entity.RolledDie{"p1": die})
		evs := resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: target})
		return evs, resolve.Apply(c, evs)
	}
	t.Run("flees", func(t *testing.T) {
		evs, got := run(fierce(3), "e1", unitWith("e1", 4, 9, 0))
		want := []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3}, {Kind: model.EventFled, TargetUnitID: "e1"}}
		if !reflect.DeepEqual(effects(evs), want) {
			t.Errorf("events = %+v, want %+v", effects(evs), want)
		}
		if len(got.EnemyUnits) != 0 || !fled(got, "e1") {
			t.Errorf("enemies %d fled %+v, want e1 gone and fled", len(got.EnemyUnits), got.Fled)
		}
	})
	t.Run("lethal hit dies", func(t *testing.T) {
		evs, _ := run(fierce(3), "e1", unitWith("e1", 2, 9, 0))
		if countKind(evs, model.EventDied) != 1 || countKind(evs, model.EventFled) != 0 {
			t.Errorf("events = %+v, want a death and no flee", evs)
		}
	})
	t.Run("shielded hit still flees", func(t *testing.T) {
		evs, _ := run(fierce(3), "e1", unitWith("e1", 2, 9, 3))
		if countKind(evs, model.EventFled) != 1 {
			t.Errorf("events = %+v, want a flee", evs)
		}
	})
	t.Run("above N stays", func(t *testing.T) {
		evs, _ := run(fierce(3), "e1", unitWith("e1", 10, 10, 0))
		if countKind(evs, model.EventFled) != 0 {
			t.Errorf("events = %+v, want no flee", evs)
		}
	})
	t.Run("per target", func(t *testing.T) {
		evs, got := run(fierce(2, entity.KeywordCleave), "T", unitWith("X", 5, 9, 0), unitWith("T", 2, 9, 0), unitWith("Y", 4, 9, 0))
		if countKind(eventsOn(evs, "T"), model.EventDied) != 1 {
			t.Errorf("T: %+v, want it dead", eventsOn(evs, "T"))
		}
		if fled(got, "X") || !fled(got, "Y") {
			t.Errorf("fled %+v, want Y only", got.Fled)
		}
	})
	t.Run("engage value", func(t *testing.T) {
		evs, _ := run(fierce(2, entity.KeywordEngage), "e1", unitWith("e1", 6, 6, 0))
		if countKind(evs, model.EventFled) != 1 {
			t.Errorf("events = %+v, want a flee at N = 4", evs)
		}
	})
	t.Run("not a kill: rampage", func(t *testing.T) {
		evs, _ := run(fierce(3, entity.KeywordRampage), "e1", unitWith("e1", 4, 9, 0))
		if countKind(evs, model.EventFled) != 1 || countKind(evs, model.EventDieReadied) != 0 {
			t.Errorf("events = %+v, want a flee and no ready", evs)
		}
	})
	t.Run("not a kill: guilt", func(t *testing.T) {
		evs, _ := run(fierce(3, entity.KeywordGuilt), "e1", unitWith("e1", 4, 9, 0))
		if countKind(evs, model.EventFled) != 1 || countKind(eventsOn(evs, "p1"), model.EventDied) != 0 {
			t.Errorf("events = %+v, want a flee and the user alive", evs)
		}
	})
}

// statusCombat is a fight with one hero h1 (5/5) and one enemy e1, and
// h1's statuses st.
func statusCombat(st model.UnitStatus) model.CombatModel {
	c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)}, nil)
	c.Statuses = map[string]model.UnitStatus{"h1": st}
	return c
}

func gained(k model.StatusKind, v int, skip bool) model.Event {
	return model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: k, Value: v, SkipTick: skip}
}

func cleansed(v int) model.Event {
	return model.Event{Kind: model.EventCleansed, TargetUnitID: "h1", Value: v}
}

func dupOf(v int) model.Event {
	ev := gained(model.StatusDuplicate, 0, false)
	ev.CopyFace = entity.DieFace{Type: entity.DieDamage, Value: v}
	return ev
}

func TestApply_StatusGained(t *testing.T) {
	timed := func(k model.StatusKind, v int, skip bool) model.TimedStatus {
		return model.TimedStatus{Kind: k, Value: v, SkipTick: skip}
	}
	for _, tc := range []struct {
		name   string
		events []model.Event
		want   model.UnitStatus
	}{
		{"poison adds", []model.Event{gained(model.StatusPoison, 2, false), gained(model.StatusPoison, 3, true)}, model.UnitStatus{Poison: 5}},
		{
			"weaken merges same skip",
			[]model.Event{gained(model.StatusWeaken, 1, false), gained(model.StatusWeaken, 2, false)},
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusWeaken, 3, false)}},
		},
		{
			"weaken keeps skips apart",
			[]model.Event{gained(model.StatusWeaken, 1, false), gained(model.StatusWeaken, 2, true)},
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusWeaken, 1, false), timed(model.StatusWeaken, 2, true)}},
		},
		{
			"boost never merges",
			[]model.Event{gained(model.StatusBoost, 1, false), gained(model.StatusBoost, 1, false)},
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusBoost, 1, false), timed(model.StatusBoost, 1, false)}},
		},
		{
			"vulnerable merges",
			[]model.Event{gained(model.StatusVulnerable, 2, false), gained(model.StatusVulnerable, 2, false)},
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusVulnerable, 4, false)}},
		},
		{
			"regen and perma boost add",
			[]model.Event{gained(model.StatusRegen, 1, false), gained(model.StatusRegen, 2, false), gained(model.StatusPermaBoost, 1, false)},
			model.UnitStatus{Regen: 3, PermaBoost: 1},
		},
		{"petrify fills in order", []model.Event{gained(model.StatusPetrify, 3, false)}, model.UnitStatus{Petrified: []int{0, 2, 4}}},
		{
			"petrify past six adds empties",
			[]model.Event{gained(model.StatusPetrify, 3, false), gained(model.StatusPetrify, 4, false)},
			model.UnitStatus{Petrified: []int{0, 2, 4, 3, 5, 1, -1}},
		},
		{
			"inflict doesn't stack",
			[]model.Event{gained(model.StatusInflictPain, 0, true), gained(model.StatusInflictPain, 0, false)},
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusInflictPain, 0, true)}},
		},
		{
			"exert once per skip",
			[]model.Event{gained(model.StatusExert, 0, true), gained(model.StatusExert, 0, true)},
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusExert, 0, true)}},
		},
		{
			"duplicate replaces",
			[]model.Event{dupOf(2), dupOf(4)},
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusDuplicate, Copy: entity.DieFace{Type: entity.DieDamage, Value: 4}}}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := resolve.Apply(statusCombat(model.UnitStatus{}), tc.events).Statuses["h1"]
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("status = %+v, want %+v", got, tc.want)
			}
		})
	}
	t.Run("unknown target changes nothing", func(t *testing.T) {
		ev := gained(model.StatusPoison, 2, false)
		ev.TargetUnitID = "nobody"
		if got := resolve.Apply(statusCombat(model.UnitStatus{}), []model.Event{ev}); len(got.Statuses) != 1 {
			t.Errorf("statuses = %+v, want only h1", got.Statuses)
		}
	})
}

func TestApply_Cleanse(t *testing.T) {
	for _, tc := range []struct {
		name   string
		events []model.Event
		want   model.UnitStatus
	}{
		{
			"removes poison",
			[]model.Event{gained(model.StatusPoison, 3, false), cleansed(2)},
			model.UnitStatus{Poison: 1, Cleanse: model.CleanseBudget{Weaken: 2, Petrify: 2, Inflict: 2}},
		},
		{
			"weaken newest first",
			[]model.Event{gained(model.StatusWeaken, 2, false), gained(model.StatusWeaken, 3, true), cleansed(4)},
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusWeaken, Value: 1}}, Cleanse: model.CleanseBudget{Poison: 4, Petrify: 4, Inflict: 4}},
		},
		{
			"petrify newest first",
			[]model.Event{gained(model.StatusPetrify, 3, false), cleansed(2)},
			model.UnitStatus{Petrified: []int{0}, Cleanse: model.CleanseBudget{Poison: 2, Weaken: 2, Inflict: 2}},
		},
		{
			"surplus first",
			[]model.Event{gained(model.StatusPetrify, 5, false), gained(model.StatusPetrify, 2, false), cleansed(1)},
			model.UnitStatus{Petrified: []int{0, 2, 4, 3, 5, 1}, Cleanse: model.CleanseBudget{Poison: 1, Weaken: 1, Inflict: 1}},
		},
		{
			"inflict one point each",
			[]model.Event{gained(model.StatusInflictPain, 0, false), gained(model.StatusInflictDeath, 0, false), cleansed(1)},
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusInflictPain}}, Cleanse: model.CleanseBudget{Poison: 1, Weaken: 1, Petrify: 1}},
		},
		{
			"leftover blocks enemy poison",
			[]model.Event{cleansed(2), gained(model.StatusPoison, 3, true)},
			model.UnitStatus{Poison: 1, Cleanse: model.CleanseBudget{Weaken: 2, Petrify: 2, Inflict: 2}},
		},
		{
			"leftover blocks an inflict",
			[]model.Event{cleansed(1), gained(model.StatusInflictPain, 0, true)},
			model.UnitStatus{Cleanse: model.CleanseBudget{Poison: 1, Weaken: 1, Petrify: 1}},
		},
		{
			"two cleanses add",
			[]model.Event{gained(model.StatusPoison, 2, false), cleansed(1), cleansed(1)},
			model.UnitStatus{Cleanse: model.CleanseBudget{Weaken: 2, Petrify: 2, Inflict: 2}},
		},
		{
			"vulnerable stays",
			[]model.Event{gained(model.StatusVulnerable, 2, false), cleansed(5)},
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusVulnerable, Value: 2}}, Cleanse: model.CleanseBudget{Poison: 5, Weaken: 5, Petrify: 5, Inflict: 5}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := resolve.Apply(statusCombat(model.UnitStatus{}), tc.events).Statuses["h1"]
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("status = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestApply_UpkeepTicked(t *testing.T) {
	st := model.UnitStatus{
		Poison: 2,
		Timed: []model.TimedStatus{
			{Kind: model.StatusWeaken, Value: 1},
			{Kind: model.StatusExert, SkipTick: true},
			{Kind: model.StatusVulnerable, Value: 2},
		},
		Cleanse: model.CleanseBudget{Poison: 1, Weaken: 1, Petrify: 1, Inflict: 1},
	}
	tick := model.Event{Kind: model.EventUpkeepTicked, TargetUnitID: "h1"}
	got := resolve.Apply(statusCombat(st), []model.Event{tick})
	want := model.UnitStatus{Poison: 2, Timed: []model.TimedStatus{{Kind: model.StatusExert}}}
	if !reflect.DeepEqual(got.Statuses["h1"], want) {
		t.Errorf("after one tick %+v, want %+v", got.Statuses["h1"], want)
	}
	got = resolve.Apply(got, []model.Event{tick})
	if want := (model.UnitStatus{Poison: 2}); !reflect.DeepEqual(got.Statuses["h1"], want) {
		t.Errorf("after two ticks %+v, want %+v", got.Statuses["h1"], want)
	}
	got = resolve.Apply(statusCombat(model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusBoost, Value: 1}}}), []model.Event{tick})
	if _, ok := got.Statuses["h1"]; ok {
		t.Errorf("a unit left with no status keeps an entry: %+v", got.Statuses)
	}
}

func TestApply_MaxHealthGained(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("h1", 4, 5, 0)}, nil, nil)
	got := resolve.Apply(c, []model.Event{{Kind: model.EventMaxHealthGained, TargetUnitID: "h1", Value: 3}})
	if mh, _ := attr(got, "h1", "max_health"); mh.Base != 8 {
		t.Errorf("max_health = %d, want 8", mh.Base)
	}
	if h, _ := attr(got, "h1", "health"); h.Base != 4 {
		t.Errorf("health = %d, want 4", h.Base)
	}
}

func TestApply_LeavesStatusesUnchanged(t *testing.T) {
	c := statusCombat(model.UnitStatus{
		Petrified: []int{0},
		Timed:     []model.TimedStatus{{Kind: model.StatusWeaken, Value: 2}, {Kind: model.StatusInflictPain}},
	})
	snapshot, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	resolve.Apply(c, []model.Event{
		gained(model.StatusWeaken, 1, false), gained(model.StatusPetrify, 2, false), cleansed(1),
		{Kind: model.EventUpkeepTicked, TargetUnitID: "h1"},
	})
	after, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(snapshot) {
		t.Errorf("Apply wrote through to its input:\nbefore %s\nafter  %s", snapshot, after)
	}
}
