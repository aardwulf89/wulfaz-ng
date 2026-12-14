package tea

import (
	"testing"

	"wulfaz/internal/model"
)

// The end-turn prompt blocks every input but its answer: Escape cancels it
// before the menu can open (spec P, P3b).
func TestEndTurnPrompt_BlocksMenuAndAbandon(t *testing.T) {
	locked := lockedModel()
	locked.Campaign = model.Campaign{ZoneID: "z1", HasSnapshot: true}
	m, _ := locked.Update(model.EndTurnRequested{UsableDiceCount: 1})
	if !m.Combat.EndTurnConfirmPending {
		t.Fatal("setup: no prompt")
	}
	for _, msg := range []model.Msg{model.MenuOpened{}, model.ExpeditionAbandoned{}} {
		if Accepts(m, msg) {
			t.Errorf("%T accepted while the end-turn prompt shows", msg)
		}
	}
	for _, a := range Actions(m, 1) {
		switch a.Msg().(type) {
		case model.EndTurnConfirmed, model.EndTurnCanceled:
		case model.UndoRequested, model.UnlockAllDiceRequested: // spec R: undo acts under the prompt
		default:
			t.Errorf("%s listed while the end-turn prompt shows", a.Label())
		}
	}
}
