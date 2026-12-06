package template

import (
	"maps"

	"wulfaz/internal/entity"
)

type Registry struct {
	units      map[string]entity.Unit
	items      map[string]ItemTemplate
	encounters map[string]EncounterTemplate
	events     map[string]EventTemplate
	lines      map[string]UnitLine
}

func NewRegistry() *Registry {
	return &Registry{
		units:      make(map[string]entity.Unit),
		items:      make(map[string]ItemTemplate),
		encounters: make(map[string]EncounterTemplate),
		events:     make(map[string]EventTemplate),
		lines:      make(map[string]UnitLine),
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

func (r *Registry) RegisterEvent(ev EventTemplate) {
	r.events[ev.ID] = ev
}

func (r *Registry) GetEvent(id string) (EventTemplate, bool) {
	e, ok := r.events[id]
	return e, ok
}

// Snapshot returns a serializable copy of unit, item, encounter, and event
// templates, with encounters and events sorted by ID.
func (r *Registry) Snapshot() Content {
	return Content{
		Units:      maps.Clone(r.units),
		Items:      maps.Clone(r.items),
		Encounters: sortedValues(r.encounters),
		Events:     sortedValues(r.events),
		Lines:      maps.Clone(r.lines),
	}
}
