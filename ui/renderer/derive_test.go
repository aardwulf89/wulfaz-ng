package renderer

import (
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func hit(target string, effect entity.DieType, value, absorbed int) model.DiceEffectResult {
	return model.DiceEffectResult{TargetUnitID: target, Effect: effect, Value: value, ShieldAbsorbed: absorbed}
}

func TestFloatingTexts_OnePerResultAtImpact(t *testing.T) {
	e := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9, Results: []model.DiceEffectResult{
		hit("e1", entity.DieDamage, 5, 2), hit("A", entity.DieHeal, 3, 0), hit("A", entity.DieShield, 4, 0), hit("e1", entity.DieBlank, 0, 0),
	}}
	got := FloatingTexts([]model.ScheduledAction{e})
	want := []model.FloatingText{
		{UnitID: "e1", Text: "-2", ColorRGBA: model.ColorTextShield, StartedAt: e.Impact()},
		{UnitID: "e1", Text: "-3", ColorRGBA: model.ColorTextDamage, StartedAt: e.Impact(), YOffset: 1},
		{UnitID: "A", Text: "+3", ColorRGBA: model.ColorTextHeal, StartedAt: e.Impact()},
		{UnitID: "A", Text: "+4", ColorRGBA: model.ColorTextShield, StartedAt: e.Impact(), YOffset: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FloatingTexts =\n%+v\nwant\n%+v", got, want)
	}
}

// A text stacks only above texts still on screen at its start.
func TestFloatingTexts_StackIgnoresTextsNotOnScreen(t *testing.T) {
	first := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 0, Results: []model.DiceEffectResult{hit("e2", entity.DieDamage, 1, 0)}}
	showing := model.ScheduledAction{Seq: 2, SourceUnitID: "B", PlayAt: 5e9, Results: []model.DiceEffectResult{hit("e2", entity.DieDamage, 1, 0)}}
	last := model.ScheduledAction{Seq: 3, SourceUnitID: "C", PlayAt: 5e9 + 1, Results: []model.DiceEffectResult{hit("e2", entity.DieDamage, 1, 0)}}
	texts := FloatingTexts([]model.ScheduledAction{first, showing, last})
	if got := texts[len(texts)-1].YOffset; got != 1 {
		t.Errorf("YOffset = %d, want 1 (the first text has expired)", got)
	}
}
