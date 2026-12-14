package sim

import (
	"testing"

	"wulfaz/internal/model"
)

// msgTypeCount is the number of Msg types in internal/model. Update it when
// adding a Msg.
const msgTypeCount = 58 // Q4.6: + UpkeepResolved; Q2.11 (D18): - the two trigger-cascade Msgs; P3b final review: + QuitUnsavedRequested, ExitUnsavedRequested; P3b: - PlayerPaused, PlayerResumed, PauseMenuNavigated; + MenuOpened, MenuClosed, MenuNavigated, AbandonRequested, ConfirmCanceled, NewCampaignRequested; J1.11: + HealthSet, ItemGranted; K1: + ManaDieUsed, SpellSelected, SpellDeselected, SpellCast; N1: + ZoneSelected, ResultsClosed, CampaignLeft; N2: + CampaignResumed, CampaignSaved, SaveDeleted; Q3.6: + CantripsFired; R1.2: - DieUnlocked

func TestMsgKinds_Repo(t *testing.T) {
	kinds, err := MsgKinds("../model")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]model.Kind{
		"DieSelected":     model.KindInput,
		"CampaignStarted": model.KindSetup,
		"FightWon":        model.KindCheat,
	} {
		if kinds[name] != want {
			t.Errorf("%s = %v, want %v", name, kinds[name], want)
		}
	}
	if len(kinds) != msgTypeCount {
		t.Errorf("%d Msg types, want %d", len(kinds), msgTypeCount)
	}
}
