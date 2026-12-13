package template

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sblinch/kdl-go/document"
)

// Zone is one expedition's ground (specs H, N): Fights fights, the last of
// which is the zone's boss fight. Requires lists the zones whose clearing
// opens it: all of them, or any one when AnyOf is set. A zone with no
// Requires is a start zone, open from the campaign's start.
type Zone struct {
	ID       string
	Name     string
	Fights   int
	Requires []string
	AnyOf    bool
}

// Route is the campaign's zones and the tree of prerequisites that unlocks
// them (spec N). The last declared zone is the final zone: beating its boss
// wins the campaign.
type Route struct {
	ID    string
	Zones []Zone
}

// Zone returns the zone with the given id.
func (r Route) Zone(id string) (Zone, bool) {
	i := slices.IndexFunc(r.Zones, func(z Zone) bool { return z.ID == id })
	if i < 0 {
		return Zone{}, false
	}
	return r.Zones[i], true
}

// Tier is a zone's depth in the unlock tree: 0 for a start zone, else 1 +
// the deepest prerequisite (all-of) or the shallowest (any-of). It is -1 for
// an unknown zone or one on a cycle.
func (r Route) Tier(id string) int {
	return r.tier(id, len(r.Zones))
}

// tier walks at most budget prerequisite links, so a cycle ends at -1.
func (r Route) tier(id string, budget int) int {
	z, ok := r.Zone(id)
	if !ok || budget < 0 {
		return -1
	}
	if len(z.Requires) == 0 {
		return 0
	}
	best := -1
	for _, req := range z.Requires {
		t := r.tier(req, budget-1)
		switch {
		case t < 0 && !z.AnyOf:
			return -1
		case t < 0:
		case best < 0, z.AnyOf && t < best, !z.AnyOf && t > best:
			best = t
		}
	}
	if best < 0 {
		return -1
	}
	return best + 1
}

// Unlocked reports whether zone id is open, given the zones cleared so far:
// a start zone always is; else all prerequisites (or one, for any-of) must
// be cleared.
func (r Route) Unlocked(id string, cleared map[string]bool) bool {
	z, ok := r.Zone(id)
	if !ok {
		return false
	}
	if len(z.Requires) == 0 {
		return true
	}
	if z.AnyOf {
		return slices.ContainsFunc(z.Requires, func(req string) bool { return cleared[req] })
	}
	return !slices.ContainsFunc(z.Requires, func(req string) bool { return !cleared[req] })
}

// HubOrder returns the zones as the hub lists them: by tier, route order
// breaking ties.
func (r Route) HubOrder() []Zone {
	zs := slices.Clone(r.Zones)
	slices.SortStableFunc(zs, func(a, b Zone) int { return r.Tier(a.ID) - r.Tier(b.ID) })
	return zs
}

// FinalZone returns the last declared zone, whose boss ends the campaign.
func (r Route) FinalZone() (Zone, bool) {
	if len(r.Zones) == 0 {
		return Zone{}, false
	}
	return r.Zones[len(r.Zones)-1], true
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
func (r Route) FightAt(n int) (zone Zone, boss, ok bool) {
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
		z := Zone{ID: zid, Name: getOptStringProp(zn, "name", zid), Fights: fights}
		if z.Requires, z.AnyOf, err = parseRequires(zn); err != nil {
			return Route{}, perr("requires", fmt.Sprintf("zone %q: %v", zid, err))
		}
		r.Zones = append(r.Zones, z)
	}
	return r, nil
}

// parseRequires reads a zone's requires="a b" (all-of) or requires-any="a b"
// (any-of) property.
func parseRequires(zn *document.Node) (reqs []string, anyOf bool, err error) {
	all, hasAll := zn.Properties["requires"]
	anyProp, hasAny := zn.Properties["requires-any"]
	if hasAll && hasAny {
		return nil, false, fmt.Errorf("both requires and requires-any")
	}
	if !hasAll && !hasAny {
		return nil, false, nil
	}
	name, val := "requires", all
	if hasAny {
		name, val, anyOf = "requires-any", anyProp, true
	}
	s, ok := val.Value.(string)
	if !ok {
		return nil, false, fmt.Errorf("property %q is not a string", name)
	}
	if reqs = strings.Fields(s); len(reqs) == 0 {
		return nil, false, fmt.Errorf("property %q lists no zones", name)
	}
	return reqs, anyOf, nil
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
	errs = append(errs, validateTree(r, zones)...)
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

// validateTree checks the unlock tree (spec N): known prerequisites, no
// cycle, at least one start zone, and nothing requiring the final zone.
func validateTree(r Route, zones map[string]Zone) []string {
	var errs []string
	final, _ := r.FinalZone()
	start := false
	for _, z := range r.Zones {
		if len(z.Requires) == 0 {
			start = true
		}
		known := true
		for _, req := range z.Requires {
			if _, ok := zones[req]; !ok {
				errs = append(errs, fmt.Sprintf("zone %q: requires unknown zone %q", z.ID, req))
				known = false
			}
			if req == final.ID {
				errs = append(errs, fmt.Sprintf("zone %q: requires the final zone %q", z.ID, req))
			}
		}
		if known && r.Tier(z.ID) < 0 {
			errs = append(errs, fmt.Sprintf("zone %q: prerequisites form a cycle", z.ID))
		}
	}
	if len(r.Zones) > 0 && !start {
		errs = append(errs, fmt.Sprintf("route %q: no start zone", r.ID))
	}
	return errs
}
