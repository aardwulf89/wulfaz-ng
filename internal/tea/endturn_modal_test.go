package tea

import (
	"testing"

	"wulfaz/internal/model"
)

// The end-turn prompt blocks play input, not the pause menu or abandoning:
// a player can still step away from the prompt.
func TestEndTurnPrompt_AllowsPauseAndAbandon(t *testing.T) {
	locked := lockedModel()
	locked.Campaign = model.Campaign{ZoneID: "z1", HasSnapshot: true}
	m, _ := locked.Update(model.EndTurnRequested{UsableDiceCount: 1})
	if !m.Combat.EndTurnConfirmPending {
		t.Fatal("setup: no prompt")
	}
	for _, msg := range []model.Msg{model.PlayerPaused{}, model.ExpeditionAbandoned{}, model.EndTurnConfirmed{}, model.EndTurnCanceled{}} {
		if !Accepts(m, msg) {
			t.Errorf("%T refused while the end-turn prompt shows", msg)
		}
	}
	for _, a := range Actions(m, 1) {
		switch a.Msg().(type) {
		case model.EndTurnConfirmed, model.EndTurnCanceled, model.PlayerPaused, model.ExpeditionAbandoned:
		default:
			t.Errorf("%s listed while the end-turn prompt shows", a.Label())
		}
	}
}
