package template

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
)

// loadRealContent loads the shipped templates from data/templates.
func loadRealContent(t *testing.T) *Registry {
	t.Helper()
	reg := NewRegistry()
	if err := LoadUnitsFromDir("../../data/templates/units", reg); err != nil {
		t.Fatalf("units: %v", err)
	}
	if err := LoadEncountersFromDir("../../data/templates/encounters", reg); err != nil {
		t.Fatalf("encounters: %v", err)
	}
	if err := LoadItemsFromDir("../../data/templates/items", reg); err != nil {
		t.Fatalf("items: %v", err)
	}
	if err := LoadRoutesFromDir("../../data/templates/routes", reg); err != nil {
		t.Fatalf("routes: %v", err)
	}
	return reg
}

func TestRealContent(t *testing.T) {
	reg := loadRealContent(t)
	if err := ValidateContent(reg); err != nil {
		t.Fatalf("ValidateContent: %v", err)
	}
	snap := reg.Snapshot()

	wantZones := []Zone{
		{ID: "marches", Name: "Borderlands", Fights: 4},
		{ID: "barrows", Name: "Barrow Downs", Fights: 4},
		{ID: "mire", Name: "Sunken Mire", Fights: 4},
		{ID: "peaks", Name: "Frostpeaks", Fights: 4},
		{ID: "keep", Name: "Black Keep", Fights: 4},
	}
	if !reflect.DeepEqual(snap.Route.Zones, wantZones) || snap.Route.Length() != 20 {
		t.Errorf("route = %+v, want the five 4-fight zones of spec H", snap.Route)
	}
	normal, boss := map[string]int{}, map[string]int{}
	for _, e := range snap.Encounters {
		if e.Boss {
			boss[e.Zone]++
		} else {
			normal[e.Zone]++
		}
	}
	for _, z := range wantZones {
		if normal[z.ID] < 3 || normal[z.ID] > 4 || boss[z.ID] < 1 {
			t.Errorf("zone %s: %d normal, %d boss encounters; want 3-4 normal and at least 1 boss", z.ID, normal[z.ID], boss[z.ID])
		}
	}
	enemies := map[string]bool{}
	for _, e := range snap.Encounters {
		if strings.HasPrefix(e.ID, "filler_") {
			t.Errorf("encounter %s: H1.2 filler left in", e.ID)
		}
		for _, tid := range append([]string{e.Command}, e.Units...) {
			switch tid {
			case "goblin", "orc", "ogre", "warchief":
			default:
				enemies[tid] = true
			}
		}
	}
	if len(enemies) < 6 {
		t.Errorf("%d enemy templates beyond goblin/orc/ogre/warchief, want at least 6", len(enemies))
	}

	wantItems := map[string][]ItemEffect{
		"padded_jerkin": {{Kind: ItemMaxHP, Amount: 1}},
		"tower_shield":  {{Kind: ItemSetSide, Side: "left", Type: "shield", Value: 4}},
		"troll_heart":   {{Kind: ItemSetSide, Side: "middle", Type: "heal", Value: 7}},
		"mandrake_root": {{Kind: ItemSetSide, Match: "blank", Type: "heal", Value: 1}},
		"amber_ring":    {{Kind: ItemAddPips, Side: "rightmost", Amount: 1}},
		"bark_armour":   {{Kind: ItemMaxHP, Amount: 2}, {Kind: ItemAddPips, Side: "all", Amount: -1}},
	}
	if len(snap.Items) != len(wantItems) {
		t.Errorf("want %d items, got %d", len(wantItems), len(snap.Items))
	}
	for id, want := range wantItems {
		it, found := snap.Items[id]
		if !found || !reflect.DeepEqual(it.Effects, want) || it.Name == "" || it.Description == "" {
			t.Errorf("item %s = %+v, want effects %+v with a name and description", id, it, want)
		}
	}

	heavy, ok := reg.GetEncounter("ogre_band")
	if !ok || heavy.Name != "Ogre Band" || heavy.Zone == "" ||
		len(heavy.Units) != 4 || heavy.Units[0] != "ogre" || heavy.Command != "dark_priest" {
		t.Errorf("ogre_band mismatch: %+v", heavy)
	}

	for _, id := range []string{"warlord", "warchief", "dark_priest"} {
		u, found := reg.GetUnit(id)
		if !found {
			t.Errorf("%s missing", id)
			continue
		}
		for _, attr := range []string{"health", "max_health", "shields"} {
			if _, has := u.Attributes[attr]; has {
				t.Errorf("%s: commander has %s, want none (spec E Q1)", id, attr)
			}
		}
		if len(u.Dice) != 1 {
			t.Errorf("%s: want 1 die, got %d", id, len(u.Dice))
		}
	}

	// orc: one die, a brute with a shield face (spec H, H1.6).
	mm, ok := reg.GetUnit("orc")
	if !ok {
		t.Fatal("orc missing")
	}
	if len(mm.Dice) != 1 {
		t.Errorf("orc: %d dice, want 1", len(mm.Dice))
	} else {
		checkFaces(t, "orc", mm.Dice[0],
			[]entity.DieFace{face("D", 2), face("D", 2), face("D", 3), face("S", 2), face("-", 0), face("-", 0)})
	}
}

// face is a die face for the role table: t is "D", "S", "H" or "-" (blank).
func face(t string, v int) entity.DieFace {
	switch t {
	case "D":
		return entity.DieFace{Type: entity.DieDamage, Value: v}
	case "S":
		return entity.DieFace{Type: entity.DieShield, Value: v}
	case "H":
		return entity.DieFace{Type: entity.DieHeal, Value: v}
	case "M":
		return entity.DieFace{Type: entity.DieMana, Value: v}
	}
	return entity.DieFace{Type: entity.DieBlank}
}

// TestRealContent_RoleTemplates pins the five level-1 role templates (spec E Q3).
func TestRealContent_RoleTemplates(t *testing.T) {
	blank := face("-", 0)
	dmg := []entity.DieFace{face("D", 1), face("D", 2), face("D", 2), face("D", 3), blank, blank}
	// One die per unit (spec G, G1): mixed roles take the main die's three
	// highest faces, the secondary die's two highest, then a blank.
	want := map[string][]entity.DieFace{
		"warrior": dmg,
		"archer":  {face("D", 2), face("D", 3), face("D", 4), face("M", 1), blank, blank},
		"knight":  {face("S", 2), face("S", 2), face("S", 3), face("D", 2), face("D", 2), blank},
		"cleric":  {face("H", 2), face("H", 2), face("H", 3), face("D", 2), face("D", 2), face("M", 1)},
		"rogue":   {face("D", 2), face("D", 2), face("D", 3), face("S", 2), face("S", 2), blank},
	}
	reg := loadRealContent(t)
	for id, faces := range want {
		u, ok := reg.GetUnit(id)
		if !ok {
			t.Errorf("%s: missing", id)
			continue
		}
		if core.HasTag(u.Tags, "mech") || !core.HasTag(u.Tags, "medium") || u.IsCommand() {
			t.Errorf("%s: tags = %v, want medium and no mech", id, u.Tags)
		}
		for attr, v := range map[string]int{"combat_width": 2, "health": 8, "max_health": 8, "shields": 0} {
			if a, has := u.Attributes[attr]; !has || a.Base != v {
				t.Errorf("%s: %s = %+v, want %d", id, attr, a, v)
			}
		}
		if len(u.Dice) != 1 {
			t.Errorf("%s: %d dice, want 1", id, len(u.Dice))
			continue
		}
		checkFaces(t, id, u.Dice[0], faces)
	}
}

// checkFaces compares a die's faces by type, and by value on non-blank faces.
func checkFaces(t *testing.T, id string, d entity.Die, want []entity.DieFace) {
	t.Helper()
	if len(d.Faces) != len(want) {
		t.Errorf("%s: %d faces, want %d", id, len(d.Faces), len(want))
		return
	}
	for j, f := range d.Faces {
		if f.Type != want[j].Type || (f.Type != entity.DieBlank && f.Value != want[j].Value) {
			t.Errorf("%s face %d = %+v, want %+v", id, j, f, want[j])
		}
	}
}

// nextLevel3 adds 1 to every non-blank face (spec E Proposed, level 3).
func nextLevel3(d entity.Die) entity.Die {
	faces := slices.Clone(d.Faces)
	for i := range faces {
		if faces[i].Type != entity.DieBlank {
			faces[i].Value++
		}
	}
	return entity.Die{Faces: faces}
}

// nextLevel2 adds 1 to every non-blank face and turns the die's first blank
// face into its main type (the type of its first non-blank face) at 1.
func nextLevel2(d entity.Die) entity.Die {
	main := entity.DieBlank
	for _, f := range d.Faces {
		if f.Type != entity.DieBlank {
			main = f.Type
			break
		}
	}
	out := nextLevel3(d)
	for i, f := range out.Faces {
		if f.Type == entity.DieBlank {
			out.Faces[i] = entity.DieFace{Type: main, Value: 1}
			break
		}
	}
	return out
}

// TestRealContent_RoleLines pins the level-up lines (spec E Q7): one template
// per (role, level), levels 2 and 3 following the Proposed progression.
func TestRealContent_RoleLines(t *testing.T) {
	reg := loadRealContent(t)
	snap := reg.Snapshot()
	for _, role := range []string{"warrior", "archer", "knight", "cleric", "rogue"} {
		ids := []string{role, role + "_2", role + "_3"}
		for i, id := range ids {
			if got := snap.Pool(role, i+1); !reflect.DeepEqual(got, []string{id}) {
				t.Errorf("Pool(%s, %d) = %v, want [%s]", role, i+1, got, id)
			}
		}
		l1, ok1 := reg.GetUnit(ids[0])
		l2, ok2 := reg.GetUnit(ids[1])
		l3, ok3 := reg.GetUnit(ids[2])
		if !ok1 || !ok2 || !ok3 {
			t.Errorf("%s: missing a level template", role)
			continue
		}
		for lvl, u := range map[int]entity.Unit{2: l2, 3: l3} {
			hp := 6 + 2*lvl
			for attr, v := range map[string]int{"combat_width": 2, "health": hp, "max_health": hp, "shields": 0} {
				if a, has := u.Attributes[attr]; !has || a.Base != v {
					t.Errorf("%s: %s = %+v, want %d", u.ID, attr, a, v)
				}
			}
			if !reflect.DeepEqual(u.Tags, l1.Tags) {
				t.Errorf("%s: tags = %v, want %v", u.ID, u.Tags, l1.Tags)
			}
		}
		if len(l2.Dice) != len(l1.Dice) || len(l3.Dice) != len(l1.Dice) {
			t.Errorf("%s: dice counts %d/%d/%d, want equal", role, len(l1.Dice), len(l2.Dice), len(l3.Dice))
			continue
		}
		for i := range l1.Dice {
			if want := nextLevel2(l1.Dice[i]); !reflect.DeepEqual(l2.Dice[i], want) {
				t.Errorf("%s die %d = %+v, want %+v", l2.ID, i, l2.Dice[i], want)
			}
			if want := nextLevel3(l2.Dice[i]); !reflect.DeepEqual(l3.Dice[i], want) {
				t.Errorf("%s die %d = %+v, want %+v", l3.ID, i, l3.Dice[i], want)
			}
		}
	}
}

// encounterThreat is an encounter's total board HP and expected damage per
// round (damage faces / 6, commander included).
func encounterThreat(t *testing.T, reg *Registry, e EncounterTemplate) (hp int, ed float64) {
	t.Helper()
	for _, tid := range append([]string{e.Command}, e.Units...) {
		u, ok := reg.GetUnit(tid)
		if !ok {
			t.Fatalf("encounter %s: unknown unit %s", e.ID, tid)
		}
		if !u.IsCommand() {
			hp += u.Attributes["max_health"].Base
		}
		for _, d := range u.Dice {
			for _, f := range d.Faces {
				if f.Type == entity.DieDamage {
					ed += float64(f.Value) / 6
				}
			}
		}
	}
	return hp, ed
}

// Spec H: difficulty rises from zone to zone, and the final boss is the
// hardest fight of the run (final review Important 2).
func TestRealContent_DifficultyCurve(t *testing.T) {
	reg := loadRealContent(t)
	snap := reg.Snapshot()
	var prevHP, prevED float64
	var hardest string
	best := 0.0
	for _, z := range snap.Route.Zones {
		var sumHP, sumED float64
		n := 0
		for _, e := range snap.Encounters {
			if e.Zone != z.ID {
				continue
			}
			hp, ed := encounterThreat(t, reg, e)
			if threat := float64(hp) * ed; threat > best {
				best, hardest = threat, e.ID
			}
			if !e.Boss {
				sumHP, sumED, n = sumHP+float64(hp), sumED+ed, n+1
			}
		}
		meanHP, meanED := sumHP/float64(n), sumED/float64(n)
		if meanHP <= prevHP || meanED <= prevED {
			t.Errorf("zone %s: mean HP %.1f, eD %.2f; want both above the previous zone's %.1f, %.2f", z.ID, meanHP, meanED, prevHP, prevED)
		}
		prevHP, prevED = meanHP, meanED
	}
	last := snap.Route.Zones[len(snap.Route.Zones)-1].ID
	for _, e := range snap.Encounters {
		if e.Zone == last && e.Boss && e.ID != hardest {
			t.Errorf("hardest fight (HP × eD) is %s, want the final boss %s", hardest, e.ID)
		}
	}
}
