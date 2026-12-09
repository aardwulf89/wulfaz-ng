package template

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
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
		command template="warchief"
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
		command template="warchief"
	}`)
	if got, _ = parseEncounter(node, "test.kdl"); got.Boss {
		t.Error("boss must default to false")
	}
}

func TestParseEncounter_RejectsLegacyDifficultyKey(t *testing.T) {
	node := parseFirstNode(t, `encounter id="x" zone="a" tier="easy" {
		command template="warchief"
	}`)
	_, err := parseEncounter(node, "test.kdl")
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Field != "tier" {
		t.Fatalf("got %v, want *ParseError on tier", err)
	}
}

func TestParseEncounter_RequiresZone(t *testing.T) {
	node := parseFirstNode(t, `encounter id="x" {
		command template="warchief"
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
			r.RegisterEncounter(EncounterTemplate{ID: "x", Name: "X", Zone: "zz", Command: "enemy_command", Units: []string{"small_mech"}})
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
