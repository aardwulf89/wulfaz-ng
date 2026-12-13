package template

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func twoZoneRoute() Route {
	return Route{ID: "classic", Zones: []Zone{{ID: "a", Name: "A", Fights: 4}, {ID: "b", Name: "B", Fights: 1}}}
}

func TestRoute_FightAt(t *testing.T) {
	r := twoZoneRoute()
	if got := r.Length(); got != 5 {
		t.Fatalf("Length = %d, want 5", got)
	}
	cases := []struct {
		n      int
		zone   string
		boss   bool
		wantOK bool
	}{
		{1, "a", false, true},
		{3, "a", false, true},
		{4, "a", true, true},
		{5, "b", true, true}, // a 1-fight zone is all boss
		{0, "", false, false},
		{6, "", false, false},
	}
	for _, c := range cases {
		zone, boss, ok := r.FightAt(c.n)
		if ok != c.wantOK || zone.ID != c.zone || boss != c.boss {
			t.Errorf("FightAt(%d) = (%q, %v, %v), want (%q, %v, %v)", c.n, zone.ID, boss, ok, c.zone, c.boss, c.wantOK)
		}
	}
}

func TestParseRoute(t *testing.T) {
	node := parseFirstNode(t, `route id="classic" {
		zone id="a" name="A" fights=4
		zone id="b" name="B" fights=1
	}`)
	got, err := parseRoute(node, "test.kdl")
	if err != nil {
		t.Fatalf("parseRoute: %v", err)
	}
	if want := twoZoneRoute(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseRoute_NameDefaultsToID(t *testing.T) {
	node := parseFirstNode(t, `route id="r" {
		zone id="a" fights=2
	}`)
	got, err := parseRoute(node, "test.kdl")
	if err != nil {
		t.Fatalf("parseRoute: %v", err)
	}
	if got.Zones[0].Name != "a" {
		t.Errorf("zone name = %q, want %q", got.Zones[0].Name, "a")
	}
}

func TestParseRoute_ZoneWithoutFights(t *testing.T) {
	node := parseFirstNode(t, `route id="r" {
		zone id="a"
	}`)
	_, err := parseRoute(node, "test.kdl")
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Field != "fights" {
		t.Fatalf("got %v, want *ParseError on fights", err)
	}
}

func TestLoadRoutesFromDir(t *testing.T) {
	dir := t.TempDir()
	src := "route id=\"classic\" {\n    zone id=\"a\" name=\"A\" fights=4\n    zone id=\"b\" name=\"B\" fights=1\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "r.kdl"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	reg := NewRegistry()
	if err := LoadRoutesFromDir(dir, reg); err != nil {
		t.Fatalf("LoadRoutesFromDir: %v", err)
	}
	if got := reg.Snapshot().Route; !reflect.DeepEqual(got, twoZoneRoute()) {
		t.Errorf("snapshot route = %+v", got)
	}
}

func TestParseEncounter_ZoneAndBoss(t *testing.T) {
	node := parseFirstNode(t, `encounter id="x" name="X" zone="a" boss=true {
		unit template="goblin"
	}`)
	got, err := parseEncounter(node, "test.kdl")
	if err != nil {
		t.Fatalf("parseEncounter: %v", err)
	}
	if got.Zone != "a" || !got.Boss {
		t.Errorf("got zone %q boss %v, want a, true", got.Zone, got.Boss)
	}
	node = parseFirstNode(t, `encounter id="y" zone="a" {
		unit template="goblin"
	}`)
	if got, _ = parseEncounter(node, "test.kdl"); got.Boss {
		t.Error("boss must default to false")
	}
}

func TestParseEncounter_RejectsLegacyDifficultyKey(t *testing.T) {
	node := parseFirstNode(t, `encounter id="x" zone="a" tier="easy" {
		unit template="goblin"
	}`)
	_, err := parseEncounter(node, "test.kdl")
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Field != "tier" {
		t.Fatalf("got %v, want *ParseError on tier", err)
	}
}

func TestParseEncounter_RequiresZone(t *testing.T) {
	node := parseFirstNode(t, `encounter id="x" {
		unit template="goblin"
	}`)
	_, err := parseEncounter(node, "test.kdl")
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Field != "zone" {
		t.Fatalf("got %v, want *ParseError on zone", err)
	}
}

func TestValidateContent_Route(t *testing.T) {
	cases := map[string]struct {
		breakIt func(*Registry)
		want    string
	}{
		"no route": {func(r *Registry) { r.routes = map[string]Route{} }, "want exactly 1 route, got 0"},
		"two routes": {func(r *Registry) {
			r.RegisterRoute(Route{ID: "other", Zones: []Zone{{ID: "z", Fights: 1}}})
		}, "want exactly 1 route, got 2"},
		"duplicate zone": {func(r *Registry) {
			r.RegisterRoute(Route{ID: "t", Zones: []Zone{{ID: "z", Fights: 2}, {ID: "z", Fights: 1}}})
		}, `duplicate zone "z"`},
		"zero fights": {func(r *Registry) {
			r.RegisterRoute(Route{ID: "t", Zones: []Zone{{ID: "z", Fights: 2}, {ID: "y", Fights: 0}}})
		}, `zone "y": fights 0, want >= 1`},
		"unknown zone": {func(r *Registry) {
			r.RegisterEncounter(EncounterTemplate{ID: "x", Name: "X", Zone: "zz", Units: []string{"small_mech"}})
		}, `encounter "x": unknown zone "zz"`},
		"no normal encounter": {func(r *Registry) {
			delete(r.encounters, "ok")
			delete(r.encounters, "med")
		}, `zone "z": no normal encounter`},
		"no boss encounter": {func(r *Registry) { delete(r.encounters, "hard") }, `zone "z": no boss encounter`},
		"no zones":          {func(r *Registry) { r.RegisterRoute(Route{ID: "t"}) }, `route "t": no zones`},
	}
	for name, c := range cases {
		reg := validContent()
		c.breakIt(reg)
		err := ValidateContent(reg)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error containing %q", name, err, c.want)
		}
	}
}

// A 1-fight zone is only its boss fight, so it needs no normal encounter.
func TestValidateContent_OneFightZoneNeedsNoNormal(t *testing.T) {
	reg := validContent()
	reg.RegisterRoute(Route{ID: "t", Zones: []Zone{{ID: "z", Fights: 1}}})
	delete(reg.encounters, "ok")
	delete(reg.encounters, "med")
	if err := ValidateContent(reg); err != nil {
		t.Errorf("got %v, want valid", err)
	}
}

// Final review minor: a snapshot's route must not share its zones with the
// registry or with other snapshots (P4).
func TestSnapshot_RouteZonesNotShared(t *testing.T) {
	reg := validContent()
	a := reg.Snapshot()
	a.Route.Zones[0].Name = "changed"
	if b := reg.Snapshot(); b.Route.Zones[0].Name != "Zed" {
		t.Errorf("second snapshot zone name = %q, want Zed", b.Route.Zones[0].Name)
	}
}

// treeRoute is spec N's unlock shape: a opens b and c; either opens d; d opens e.
func treeRoute() Route {
	return Route{ID: "t", Zones: []Zone{
		{ID: "a", Name: "A", Fights: 4},
		{ID: "b", Name: "B", Fights: 4, Requires: []string{"a"}},
		{ID: "c", Name: "C", Fights: 4, Requires: []string{"a"}},
		{ID: "d", Name: "D", Fights: 4, Requires: []string{"b", "c"}, AnyOf: true},
		{ID: "e", Name: "E", Fights: 4, Requires: []string{"d"}},
	}}
}

func TestParseRoute_Requires(t *testing.T) {
	node := parseFirstNode(t, `route id="t" {
		zone id="a" fights=4
		zone id="b" fights=4 requires="a"
		zone id="d" fights=4 requires-any="b c"
	}`)
	got, err := parseRoute(node, "test.kdl")
	if err != nil {
		t.Fatalf("parseRoute: %v", err)
	}
	if z := got.Zones[0]; z.Requires != nil || z.AnyOf {
		t.Errorf("start zone = %+v, want no requirements", z)
	}
	if z := got.Zones[1]; !reflect.DeepEqual(z.Requires, []string{"a"}) || z.AnyOf {
		t.Errorf("all-of zone = %+v, want Requires [a], AnyOf false", z)
	}
	if z := got.Zones[2]; !reflect.DeepEqual(z.Requires, []string{"b", "c"}) || !z.AnyOf {
		t.Errorf("any-of zone = %+v, want Requires [b c], AnyOf true", z)
	}
}

func TestParseRoute_RequiresErrors(t *testing.T) {
	cases := map[string]string{
		"both properties": `route id="t" {
			zone id="a" fights=4 requires="x" requires-any="y"
		}`,
		"empty requires": `route id="t" {
			zone id="a" fights=4 requires=""
		}`,
		"empty requires-any": `route id="t" {
			zone id="a" fights=4 requires-any=" "
		}`,
	}
	for name, src := range cases {
		_, err := parseRoute(parseFirstNode(t, src), "test.kdl")
		var pe *ParseError
		if !errors.As(err, &pe) || pe.Field != "requires" {
			t.Errorf("%s: got %v, want *ParseError on requires", name, err)
		}
	}
}

func TestRoute_Zone(t *testing.T) {
	r := treeRoute()
	if z, ok := r.Zone("c"); !ok || z.Name != "C" {
		t.Errorf("Zone(c) = %+v, %v", z, ok)
	}
	if _, ok := r.Zone("nope"); ok {
		t.Error("Zone(nope) found a zone")
	}
}

func TestRoute_Tier(t *testing.T) {
	r := treeRoute()
	for id, want := range map[string]int{"a": 0, "b": 1, "c": 1, "d": 2, "e": 3, "nope": -1} {
		if got := r.Tier(id); got != want {
			t.Errorf("Tier(%s) = %d, want %d", id, got, want)
		}
	}
	// all-of takes the deepest prerequisite, any-of the shallowest.
	for _, anyOf := range []bool{false, true} {
		r := treeRoute()
		r.Zones = append(r.Zones, Zone{ID: "x", Fights: 1, Requires: []string{"a", "b"}, AnyOf: anyOf})
		want := 2
		if anyOf {
			want = 1
		}
		if got := r.Tier("x"); got != want {
			t.Errorf("anyOf=%v: Tier(x) = %d, want %d", anyOf, got, want)
		}
	}
	cyc := Route{Zones: []Zone{{ID: "p", Requires: []string{"q"}}, {ID: "q", Requires: []string{"p"}}}}
	if got := cyc.Tier("p"); got != -1 {
		t.Errorf("cycle: Tier(p) = %d, want -1", got)
	}
}

func TestRoute_Unlocked(t *testing.T) {
	r := treeRoute()
	r.Zones = append(r.Zones, Zone{ID: "x", Fights: 1, Requires: []string{"a", "b"}})
	set := func(ids ...string) map[string]bool {
		m := map[string]bool{}
		for _, id := range ids {
			m[id] = true
		}
		return m
	}
	cases := []struct {
		id      string
		cleared map[string]bool
		want    bool
	}{
		{"a", set(), true},
		{"b", set(), false},
		{"b", set("a"), true},
		{"d", set("a", "b"), true},
		{"d", set("a"), false},
		{"e", set("a", "b"), false},
		{"e", set("d"), true},
		{"x", set("a"), false},
		{"x", set("a", "b"), true},
		{"nope", set("a"), false},
	}
	for _, c := range cases {
		if got := r.Unlocked(c.id, c.cleared); got != c.want {
			t.Errorf("Unlocked(%s, %v) = %v, want %v", c.id, c.cleared, got, c.want)
		}
	}
}

func TestRoute_HubOrder(t *testing.T) {
	ids := func(zs []Zone) []string {
		var out []string
		for _, z := range zs {
			out = append(out, z.ID)
		}
		return out
	}
	if got := ids(treeRoute().HubOrder()); !reflect.DeepEqual(got, []string{"a", "b", "c", "d", "e"}) {
		t.Errorf("HubOrder = %v", got)
	}
	r := Route{Zones: []Zone{{ID: "b", Requires: []string{"a"}}, {ID: "a"}}}
	if got := ids(r.HubOrder()); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("HubOrder = %v, want [a b]", got)
	}
}

func TestRoute_FinalZone(t *testing.T) {
	if z, ok := treeRoute().FinalZone(); !ok || z.ID != "e" {
		t.Errorf("FinalZone = %+v, %v; want e", z, ok)
	}
	if _, ok := (Route{}).FinalZone(); ok {
		t.Error("empty route has a final zone")
	}
}

// treeRegistry is validContent with treeRoute and a normal and a boss
// encounter in every zone, so only the tree rules can fail.
func treeRegistry(r Route) *Registry {
	reg := validContent()
	reg.encounters = map[string]EncounterTemplate{}
	reg.RegisterRoute(r)
	for _, z := range r.Zones {
		reg.RegisterEncounter(EncounterTemplate{ID: z.ID + "_n", Name: "N", Zone: z.ID, Units: []string{"small_mech"}})
		reg.RegisterEncounter(EncounterTemplate{ID: z.ID + "_b", Name: "B", Zone: z.ID, Boss: true, Units: []string{"large_mech"}})
	}
	return reg
}

func TestValidateContent_RouteTree(t *testing.T) {
	if err := ValidateContent(treeRegistry(treeRoute())); err != nil {
		t.Fatalf("treeRoute: got %v, want valid", err)
	}
	edit := func(f func(*Route)) Route {
		r := treeRoute()
		r.Zones = slices.Clone(r.Zones)
		f(&r)
		return r
	}
	cases := map[string]struct {
		route Route
		want  string
	}{
		"unknown": {edit(func(r *Route) { r.Zones[1].Requires = []string{"z"} }), `requires unknown zone "z"`},
		"self":    {edit(func(r *Route) { r.Zones[1].Requires = []string{"b"} }), "cycle"},
		"cycle": {edit(func(r *Route) {
			r.Zones[0].Requires = []string{"e"}
			r.Zones[1].Requires = []string{"c"}
			r.Zones[2].Requires = []string{"b"}
		}), "cycle"},
		"no start": {edit(func(r *Route) { r.Zones[0].Requires = []string{"b"} }), "no start zone"},
		"final required": {edit(func(r *Route) {
			r.Zones = append(r.Zones, Zone{ID: "f", Name: "F", Fights: 4, Requires: []string{"e"}})
			r.Zones[4], r.Zones[5] = r.Zones[5], r.Zones[4] // f before e: e is now the final zone
		}), `requires the final zone`},
	}
	for name, c := range cases {
		err := ValidateContent(treeRegistry(c.route))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error containing %q", name, err, c.want)
		}
	}
}

// P4: a snapshot's zones must not share their Requires with the registry.
func TestSnapshot_RouteRequiresNotShared(t *testing.T) {
	reg := treeRegistry(treeRoute())
	a := reg.Snapshot()
	a.Route.Zones[1].Requires[0] = "changed"
	if b := reg.Snapshot(); b.Route.Zones[1].Requires[0] != "a" {
		t.Errorf("second snapshot requires = %v, want [a]", b.Route.Zones[1].Requires)
	}
}
