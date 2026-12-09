package template

import (
	"fmt"

	"github.com/sblinch/kdl-go/document"
)

// Zone is one stretch of the route (spec H): Fights fights, the last of
// which is the zone's boss fight.
type Zone struct {
	ID     string
	Name   string
	Fights int
}

// Route is the run's fixed, linear sequence of zones (spec H).
type Route struct {
	ID    string
	Zones []Zone
}

// Length is the number of fights in a run: the sum of the zones' fights.
func (r Route) Length() int {
	n := 0
	for _, z := range r.Zones {
		n += z.Fights
	}
	return n
}

// FightAt returns the zone of fight n (1-based) and whether n is that zone's
// boss fight (its last). ok is false when n is outside 1..Length.
func (r Route) FightAt(n int) (zone Zone, boss bool, ok bool) {
	if n < 1 {
		return Zone{}, false, false
	}
	end := 0
	for _, z := range r.Zones {
		end += z.Fights
		if n <= end {
			return z, n == end, true
		}
	}
	return Zone{}, false, false
}

func parseRoute(node *document.Node, filename string) (Route, error) {
	perr := func(field, msg string) error {
		return &ParseError{File: filename, Node: "route", Field: field, Message: msg}
	}
	id, err := getStringProp(node, "id")
	if err != nil {
		return Route{}, perr("id", err.Error())
	}
	r := Route{ID: id}
	for _, zn := range findChildren(node, "zone") {
		zid, err := getStringProp(zn, "id")
		if err != nil {
			return Route{}, perr("zone", err.Error())
		}
		fights, err := getIntProp(zn, "fights")
		if err != nil {
			return Route{}, perr("fights", err.Error())
		}
		r.Zones = append(r.Zones, Zone{ID: zid, Name: getOptStringProp(zn, "name", zid), Fights: fights})
	}
	return r, nil
}

// LoadRoutesFromDir loads all .kdl files from dir and registers route templates.
func LoadRoutesFromDir(dir string, reg *Registry) error {
	return loadNodesFromDir(dir, "route", func(node *document.Node, filename string) error {
		r, err := parseRoute(node, filename)
		if err != nil {
			return err
		}
		reg.RegisterRoute(r)
		return nil
	})
}

// validateRoute checks the route and the encounters' zones (spec H): exactly
// one route, unique zones of at least 1 fight, every encounter in a known
// zone, and every zone with a boss encounter and, if it has more than 1
// fight, a normal one.
func validateRoute(reg *Registry) []string {
	if len(reg.routes) != 1 {
		return []string{fmt.Sprintf("want exactly 1 route, got %d", len(reg.routes))}
	}
	var r Route
	for _, only := range reg.routes {
		r = only
	}
	var errs []string
	if len(r.Zones) == 0 {
		errs = append(errs, fmt.Sprintf("route %q: no zones", r.ID))
	}
	zones := map[string]Zone{}
	for _, z := range r.Zones {
		if _, dup := zones[z.ID]; dup {
			errs = append(errs, fmt.Sprintf("route %q: duplicate zone %q", r.ID, z.ID))
		}
		zones[z.ID] = z
		if z.Fights < 1 {
			errs = append(errs, fmt.Sprintf("route %q: zone %q: fights %d, want >= 1", r.ID, z.ID, z.Fights))
		}
	}
	normal, boss := map[string]int{}, map[string]int{}
	for _, enc := range sortedValues(reg.encounters) {
		if _, ok := zones[enc.Zone]; !ok {
			errs = append(errs, fmt.Sprintf("encounter %q: unknown zone %q", enc.ID, enc.Zone))
			continue
		}
		if enc.Boss {
			boss[enc.Zone]++
		} else {
			normal[enc.Zone]++
		}
	}
	for _, z := range r.Zones {
		if z.Fights >= 2 && normal[z.ID] == 0 {
			errs = append(errs, fmt.Sprintf("zone %q: no normal encounter", z.ID))
		}
		if boss[z.ID] == 0 {
			errs = append(errs, fmt.Sprintf("zone %q: no boss encounter", z.ID))
		}
	}
	return errs
}
