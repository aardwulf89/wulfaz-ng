package renderer

import (
	"fmt"

	"wulfaz/internal/model"
)

// The Model keeps what the rules decided; the view derives what it draws
// from that (J1.13c). Floating texts come from the schedule, so the Model
// never stores them.

// FloatingTexts derives the combat texts: every event of every scheduled
// action floats over its target from the action's impact. A text stacks
// above the texts of its unit still on screen when it starts.
func FloatingTexts(schedule []model.ScheduledAction) []model.FloatingText {
	var texts []model.FloatingText
	for _, e := range schedule {
		for i, ev := range e.Events {
			at := e.EventAt(i)
			offset := textsShowing(texts, ev.TargetUnitID, at)
			add := func(text string, color uint32) {
				texts = append(texts, model.FloatingText{UnitID: ev.TargetUnitID, Text: text, ColorRGBA: color, StartedAt: at, YOffset: offset})
				offset = min(offset+1, model.MaxTextStack)
			}
			switch ev.Kind {
			case model.EventDamaged:
				if ev.ShieldAbsorbed > 0 {
					add(fmt.Sprintf("-%d", ev.ShieldAbsorbed), model.ColorTextShield)
				}
				if health := ev.Value - ev.ShieldAbsorbed; health > 0 {
					add(fmt.Sprintf("-%d", health), model.ColorTextDamage)
				}
			case model.EventHealed:
				add(fmt.Sprintf("+%d", ev.Value), model.ColorTextHeal)
			case model.EventShielded:
				add(fmt.Sprintf("+%d", ev.Value), model.ColorTextShield)
			case model.EventManaGained:
				add(fmt.Sprintf("+%d mana", ev.Value), model.ColorTextMana)
			case model.EventDied:
				add("dies", model.ColorTextDied)
			case model.EventDieReadied:
				add("ready", model.ColorTextReady)
			case model.EventFled:
				add("flees", model.ColorTextDied)
			case model.EventStatusGained:
				net := ev.Value - ev.Blocked
				color := uint32(model.ColorTextHeal)
				if ev.Status.IsDebuff() {
					color = model.ColorTextDamage
				}
				switch {
				case !ev.Status.HasValue() && ev.Blocked > 0:
					// changes nothing: no text
				case ev.Status.HasValue() && ev.Blocked > 0 && net <= 0:
					add("cleansed", model.ColorTextHeal)
				default:
					add(ev.Status.Label(net), color)
				}
			case model.EventCleansed:
				add(fmt.Sprintf("cleanse %d", ev.Value), model.ColorTextHeal)
			case model.EventMaxHealthGained:
				add(fmt.Sprintf("+%d max hp", ev.Value), model.ColorTextHeal)
			case model.EventInvalid, model.EventPipsChanged, model.EventSideBlanked, model.EventDieUsed,
				model.EventUpkeepTicked:
				// no text: the die face shows a side change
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
