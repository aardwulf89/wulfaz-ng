package template

import (
	"maps"
	"slices"

	"wulfaz/internal/entity"
)

type Registry struct {
	units      map[string]entity.Unit
	items      map[string]ItemTemplate
	encounters map[string]EncounterTemplate
	lines      map[string]UnitLine
	routes     map[string]Route
	keywords   map[entity.Keyword]KeywordText
}

// KeywordText is a keyword's player-facing name and one-sentence description,
// from keywords.kdl.
type KeywordText struct {
	Name string
	Text string
}

func NewRegistry() *Registry {
	return &Registry{
		units:      make(map[string]entity.Unit),
		items:      make(map[string]ItemTemplate),
		encounters: make(map[string]EncounterTemplate),
		lines:      make(map[string]UnitLine),
		routes:     make(map[string]Route),
		keywords:   make(map[entity.Keyword]KeywordText),
	}
}

// RegisterLine records a unit template's role line.
func (r *Registry) RegisterLine(id string, line UnitLine) {
	r.lines[id] = line
}

func (r *Registry) GetLine(id string) (UnitLine, bool) {
	l, ok := r.lines[id]
	return l, ok
}

func (r *Registry) RegisterUnit(id string, unit entity.Unit) {
	r.units[id] = unit
}

func (r *Registry) GetUnit(id string) (entity.Unit, bool) {
	u, ok := r.units[id]
	return u, ok
}

func (r *Registry) RegisterItem(it ItemTemplate) {
	r.items[it.ID] = it
}

func (r *Registry) GetItem(id string) (ItemTemplate, bool) {
	it, ok := r.items[id]
	return it, ok
}

func (r *Registry) RegisterEncounter(enc EncounterTemplate) {
	r.encounters[enc.ID] = enc
}

func (r *Registry) GetEncounter(id string) (EncounterTemplate, bool) {
	e, ok := r.encounters[id]
	return e, ok
}

// RegisterKeyword records a keyword's player text, replacing any earlier one.
func (r *Registry) RegisterKeyword(k entity.Keyword, text KeywordText) {
	r.keywords[k] = text
}

// RegisterRoute records a route template (spec H), replacing one with the same ID.
func (r *Registry) RegisterRoute(rt Route) {
	r.routes[rt.ID] = rt
}

// Snapshot returns a serializable copy of unit, item, encounter and route
// templates, with encounters sorted by ID.
func (r *Registry) Snapshot() Content {
	return Content{
		Units:      maps.Clone(r.units),
		Items:      maps.Clone(r.items),
		Encounters: sortedValues(r.encounters),
		Lines:      maps.Clone(r.lines),
		Route:      r.route(),
		Keywords:   maps.Clone(r.keywords),
	}
}

// route returns the only registered route, or the zero Route when there is
// not exactly one (ValidateContent reports that).
func (r *Registry) route() Route {
	if len(r.routes) != 1 {
		return Route{}
	}
	for _, rt := range r.routes {
		rt.Zones = slices.Clone(rt.Zones) // snapshots never share zones (P4)
		for i := range rt.Zones {
			rt.Zones[i].Requires = slices.Clone(rt.Zones[i].Requires)
		}
		return rt
	}
	return Route{}
}
