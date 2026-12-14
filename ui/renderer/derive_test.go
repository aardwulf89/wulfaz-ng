package renderer

import (
	"reflect"
	"testing"

	"wulfaz/internal/model"
)

func hit(target string, kind model.EventKind, value, absorbed int) model.Event {
	return model.Event{Kind: kind, TargetUnitID: target, Value: value, ShieldAbsorbed: absorbed}
}

func TestFloatingTexts_OnePerResultStaggered(t *testing.T) {
	e := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9, Events: []model.Event{
		hit("e1", model.EventDamaged, 5, 2), hit("A", model.EventHealed, 3, 0), hit("A", model.EventShielded, 4, 0), hit("e1", model.EventInvalid, 0, 0),
	}}
	got := FloatingTexts([]model.ScheduledAction{e})
	want := []model.FloatingText{
		{UnitID: "e1", Text: "-2", ColorRGBA: model.ColorTextShield, StartedAt: e.Impact()},
		{UnitID: "e1", Text: "-3", ColorRGBA: model.ColorTextDamage, StartedAt: e.Impact(), YOffset: 1},
		{UnitID: "A", Text: "+3", ColorRGBA: model.ColorTextHeal, StartedAt: e.Impact() + model.EventStagger},
		{UnitID: "A", Text: "+4", ColorRGBA: model.ColorTextShield, StartedAt: e.Impact() + 2*model.EventStagger, YOffset: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FloatingTexts =\n%+v\nwant\n%+v", got, want)
	}
}

// A text stacks only above texts still on screen at its start.
func TestFloatingTexts_StackIgnoresTextsNotOnScreen(t *testing.T) {
	first := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 0, Events: []model.Event{hit("e2", model.EventDamaged, 1, 0)}}
	showing := model.ScheduledAction{Seq: 2, SourceUnitID: "B", PlayAt: 5e9, Events: []model.Event{hit("e2", model.EventDamaged, 1, 0)}}
	last := model.ScheduledAction{Seq: 3, SourceUnitID: "C", PlayAt: 5e9 + 1, Events: []model.Event{hit("e2", model.EventDamaged, 1, 0)}}
	texts := FloatingTexts([]model.ScheduledAction{first, showing, last})
	if got := texts[len(texts)-1].YOffset; got != 1 {
		t.Errorf("YOffset = %d, want 1 (the first text has expired)", got)
	}
}

func TestFloatingTexts(t *testing.T) {
	e := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9, Events: []model.Event{
		hit("e1", model.EventDamaged, 5, 0), hit("e1", model.EventDied, 0, 0), hit("A", model.EventManaGained, 2, 0),
		{Kind: model.EventPipsChanged, TargetUnitID: "A", Value: 1},
		hit("A", model.EventDieReadied, 0, 0),
		hit("A", model.EventDieUsed, 2, 0),
		hit("e2", model.EventFled, 0, 0),
	}}
	got := FloatingTexts([]model.ScheduledAction{e})
	want := []model.FloatingText{
		{UnitID: "e1", Text: "-5", ColorRGBA: model.ColorTextDamage, StartedAt: e.Impact()},
		{UnitID: "e1", Text: "dies", ColorRGBA: model.ColorTextDied, StartedAt: e.Impact() + 80_000_000, YOffset: 1},
		{UnitID: "A", Text: "+2 mana", ColorRGBA: model.ColorTextMana, StartedAt: e.Impact() + 160_000_000},
		{UnitID: "A", Text: "ready", ColorRGBA: model.ColorTextReady, StartedAt: e.Impact() + 320_000_000, YOffset: 1},
		{UnitID: "e2", Text: "flees", ColorRGBA: model.ColorTextDied, StartedAt: e.Impact() + 480_000_000},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FloatingTexts =\n%+v\nwant\n%+v", got, want)
	}
}

func TestFloatingTexts_Statuses(t *testing.T) {
	gain := func(id string, k model.StatusKind, v int) model.Event {
		return model.Event{Kind: model.EventStatusGained, TargetUnitID: id, Status: k, Value: v}
	}
	e := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9, Events: []model.Event{
		gain("e1", model.StatusPoison, 2),
		gain("A", model.StatusRegen, 1),
		gain("A", model.StatusExert, 0),
		{Kind: model.EventCleansed, TargetUnitID: "H", Value: 2},
		{Kind: model.EventMaxHealthGained, TargetUnitID: "Z", Value: 3},
		{Kind: model.EventUpkeepTicked, TargetUnitID: "Z"},
	}}
	got := FloatingTexts([]model.ScheduledAction{e})
	s := model.EventStagger
	want := []model.FloatingText{
		{UnitID: "e1", Text: "poison 2", ColorRGBA: model.ColorTextDamage, StartedAt: e.Impact()},
		{UnitID: "A", Text: "regen 1", ColorRGBA: model.ColorTextHeal, StartedAt: e.Impact() + s},
		{UnitID: "A", Text: "exert", ColorRGBA: model.ColorTextDamage, StartedAt: e.Impact() + 2*s, YOffset: 1},
		{UnitID: "H", Text: "cleanse 2", ColorRGBA: model.ColorTextHeal, StartedAt: e.Impact() + 3*s},
		{UnitID: "Z", Text: "+3 max hp", ColorRGBA: model.ColorTextHeal, StartedAt: e.Impact() + 4*s},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FloatingTexts =\n%+v\nwant\n%+v", got, want)
	}
}

func TestFloatingTexts_BlockedStatuses(t *testing.T) {
	gain := func(k model.StatusKind, v, blocked int) model.Event {
		return model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: k, Value: v, Blocked: blocked}
	}
	e := model.ScheduledAction{Seq: 1, SourceUnitID: "e1", PlayAt: 1e9, Events: []model.Event{
		gain(model.StatusPoison, 2, 2), gain(model.StatusPoison, 3, 2), gain(model.StatusInflictPain, 0, 1),
	}}
	got := FloatingTexts([]model.ScheduledAction{e})
	s := model.EventStagger
	want := []model.FloatingText{
		{UnitID: "h1", Text: "cleansed", ColorRGBA: model.ColorTextHeal, StartedAt: e.Impact()},
		{UnitID: "h1", Text: "poison 1", ColorRGBA: model.ColorTextDamage, StartedAt: e.Impact() + s, YOffset: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FloatingTexts =\n%+v\nwant\n%+v", got, want)
	}
}
