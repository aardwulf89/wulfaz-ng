package renderer

import (
	"fmt"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// The Model keeps what the rules decided; the view derives what it draws
// from that (J1.13c). Floating texts come from the schedule, so the Model
// never stores them.

// FloatingTexts derives the combat texts: every result of every scheduled
// action floats over its target from the action's impact. A text stacks
// above the texts of its unit still on screen when it starts.
func FloatingTexts(schedule []model.ScheduledAction) []model.FloatingText {
	var texts []model.FloatingText
	for _, e := range schedule {
		at := e.Impact()
		for _, r := range e.Results {
			offset := textsShowing(texts, r.TargetUnitID, at)
			add := func(text string, color uint32) {
				texts = append(texts, model.FloatingText{UnitID: r.TargetUnitID, Text: text, ColorRGBA: color, StartedAt: at, YOffset: offset})
				offset = min(offset+1, model.MaxTextStack)
			}
			switch r.Effect {
			case entity.DieDamage:
				if r.ShieldAbsorbed > 0 {
					add(fmt.Sprintf("-%d", r.ShieldAbsorbed), model.ColorTextShield)
				}
				if health := r.Value - r.ShieldAbsorbed; health > 0 {
					add(fmt.Sprintf("-%d", health), model.ColorTextDamage)
				}
			case entity.DieHeal:
				add(fmt.Sprintf("+%d", r.Value), model.ColorTextHeal)
			case entity.DieShield:
				add(fmt.Sprintf("+%d", r.Value), model.ColorTextShield)
			case entity.DieBlank, entity.DieMana:
			}
		}
	}
	return texts
}

// textsShowing counts unitID's texts on screen at time at, up to MaxTextStack.
func textsShowing(texts []model.FloatingText, unitID string, at int64) int {
	n := 0
	for _, t := range texts {
		if t.UnitID == unitID && t.StartedAt <= at && at-t.StartedAt <= int64(model.CombatTextDuration) {
			n++
		}
	}
	return min(n, model.MaxTextStack)
}
