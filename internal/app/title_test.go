package app

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/layout"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
)

// clock is the tests' time: each tick is a second after the last, past the
// confirm's double-press guard.
var clock int64

func tick() int64 {
	clock += int64(time.Second)
	return clock
}

// titleApp is an App on the title screen whose saves go to a fresh temp file.
func titleApp(t *testing.T) *App {
	t.Helper()
	a := &App{
		rt:       tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseMenu}),
		registry: testRegistry(t),
		savePath: filepath.Join(t.TempDir(), "campaign.json"),
	}
	a.syncTitle()
	return a
}

// writeUsableSave writes a save of a fresh campaign with expeditions taken.
func writeUsableSave(t *testing.T, a *App, expeditions int) tea.Model {
	t.Helper()
	roster, err := tea.StartingRoster(a.registry.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	m, _ := tea.Model{Version: 1, Phase: model.PhaseMenu}.Update(model.CampaignStarted{Seed: 77, Content: a.registry.Snapshot(), Roster: roster})
	m.Campaign.Expeditions = expeditions
	data, err := m.EncodeSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a.savePath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return m
}

func fileBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestLoadTitle(t *testing.T) {
	a := titleApp(t)
	c := a.registry.Snapshot()
	if got := loadTitle("", c); !reflect.DeepEqual(got, titleState{}) {
		t.Errorf("no path: %+v, want zero", got)
	}
	if got := loadTitle(a.savePath, c); !reflect.DeepEqual(got, titleState{}) {
		t.Errorf("no file: %+v, want zero", got)
	}
	writeUsableSave(t, a, 2)
	file := fileBytes(t, a.savePath)
	if got := loadTitle(a.savePath, c); !got.canContinue || !got.hasFile || got.notice != "" || !bytes.Equal(got.data, file) {
		t.Errorf("usable save: canContinue %v hasFile %v notice %q data equal %v", got.canContinue, got.hasFile, got.notice, bytes.Equal(got.data, file))
	}
	for name, data := range map[string]string{
		"another build": `{"shape": "0000000000000000", "model": {}}`,
		"corrupt":       "{",
		"wrong types":   `{"shape": "` + tea.SaveShape() + `", "model": 3}`,
	} {
		if err := os.WriteFile(a.savePath, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		got := loadTitle(a.savePath, c)
		if !got.hasFile || got.canContinue || !strings.HasPrefix(got.notice, "Saved campaign can't be loaded: ") || strings.Contains(got.notice, "json") {
			t.Errorf("%s: %+v", name, got)
		}
		if name == "another build" && got.notice != "Saved campaign can't be loaded: save from another build" {
			t.Errorf("another build: notice %q", got.notice)
		}
		if !bytes.Equal(fileBytes(t, a.savePath), []byte(data)) {
			t.Errorf("%s: loadTitle changed the file", name)
		}
	}
}

func TestChooseTitle_NoSaveStartsAtOnce(t *testing.T) {
	a := titleApp(t)
	a.chooseTitle(titleNew, tick())
	if a.rt.Model().Phase != model.PhaseHub {
		t.Fatalf("phase %d, want the hub", a.rt.Model().Phase)
	}
	if _, err := os.Stat(a.savePath); err != nil {
		t.Errorf("no autosave after New Campaign: %v", err)
	}
}

func TestChooseTitle_NewOverSaveConfirms(t *testing.T) {
	a := titleApp(t)
	writeUsableSave(t, a, 3)
	a.titleLoaded = false
	a.syncTitle()
	old := fileBytes(t, a.savePath)
	a.chooseTitle(titleNew, tick())
	if a.rt.Model().Phase != model.PhaseMenu || !a.title.confirm || !bytes.Equal(fileBytes(t, a.savePath), old) {
		t.Fatalf("first press: phase %d confirm %v; the save must be untouched", a.rt.Model().Phase, a.title.confirm)
	}
	a.chooseTitle(titleNew, tick())
	if a.rt.Model().Phase != model.PhaseHub {
		t.Fatalf("second press: phase %d, want the hub", a.rt.Model().Phase)
	}
	s, err := tea.DecodeSave(fileBytes(t, a.savePath), a.registry.Snapshot())
	if err != nil || s.Campaign.Expeditions != 0 {
		t.Errorf("save after replace: expeditions %d (%v), want a new campaign", s.Campaign.Expeditions, err)
	}
}

func TestChooseTitle_UnusableSaveConfirms(t *testing.T) {
	a := titleApp(t)
	if err := os.WriteFile(a.savePath, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.titleLoaded = false
	a.syncTitle()
	a.chooseTitle(titleContinue, tick()) // no Continue on an unusable save
	a.chooseTitle(titleNew, tick())
	if a.rt.Model().Phase != model.PhaseMenu || !a.title.confirm || string(fileBytes(t, a.savePath)) != "{" {
		t.Fatalf("first press: phase %d confirm %v; the file must be untouched", a.rt.Model().Phase, a.title.confirm)
	}
	a.chooseTitle(titleNew, tick())
	if a.rt.Model().Phase != model.PhaseHub {
		t.Errorf("second press: phase %d, want the hub", a.rt.Model().Phase)
	}
}

func TestChooseTitle_CancelClearsConfirm(t *testing.T) {
	a := titleApp(t)
	writeUsableSave(t, a, 1)
	a.titleLoaded = false
	a.syncTitle()
	a.chooseTitle(titleNew, tick())
	a.chooseTitle(titleCancel, tick())
	if a.title.confirm || a.rt.Model().Phase != model.PhaseMenu {
		t.Errorf("confirm %v phase %d, want the plain title", a.title.confirm, a.rt.Model().Phase)
	}
}

func TestChooseTitle_ContinueResumes(t *testing.T) {
	a := titleApp(t)
	s := writeUsableSave(t, a, 4)
	a.titleLoaded = false
	a.syncTitle()
	a.chooseTitle(titleContinue, tick())
	m := a.rt.Model()
	if m.Phase != model.PhaseHub || m.Campaign.Expeditions != s.Campaign.Expeditions || m.Seed != s.Seed || m.SavePath != a.savePath {
		t.Errorf("phase %d expeditions %d seed %d path %q, want the saved campaign in the hub", m.Phase, m.Campaign.Expeditions, m.Seed, m.SavePath)
	}
}

// Leaving the hub keeps the campaign: the title offers Continue, which
// brings back the same party.
func TestCampaignSmoke_LeaveAndContinue(t *testing.T) {
	a := titleApp(t)
	a.startCampaign()
	party := a.rt.Model().PlayerRoster
	a.do(escapeAction(a.rt.Model())) // CampaignLeft
	if a.rt.Model().Phase != model.PhaseMenu {
		t.Fatalf("phase %d after ESC in the hub, want the title", a.rt.Model().Phase)
	}
	a.syncTitle()
	if !a.title.canContinue {
		t.Fatalf("title %+v after leaving the hub, want Continue", a.title)
	}
	a.chooseTitle(titleContinue, tick())
	if m := a.rt.Model(); m.Phase != model.PhaseHub || !reflect.DeepEqual(m.PlayerRoster, party) {
		t.Errorf("phase %d; party restored %v", m.Phase, reflect.DeepEqual(m.PlayerRoster, party))
	}
}

func TestTitleSidebar(t *testing.T) {
	for _, tc := range []struct {
		name string
		t    titleState
		want sidebarText
	}{
		{"no save", titleState{}, sidebarText{Round: "WULFAZ", Keys: "SPACE=New Campaign  ESC=Quit"}},
		{"usable save", titleState{canContinue: true, hasFile: true}, sidebarText{Round: "WULFAZ", Keys: "SPACE=Continue  N=New Campaign  ESC=Quit"}},
		{"confirm", titleState{canContinue: true, hasFile: true, confirm: true}, sidebarText{Round: "WULFAZ", Keys: "SPACE=Replace save  ESC=Cancel"}},
		{"unusable", titleState{hasFile: true, notice: "Saved campaign can't be loaded: x"}, sidebarText{Round: "WULFAZ", Keys: "SPACE=New Campaign  ESC=Quit", Hint: "Saved campaign can't be loaded: x"}},
	} {
		if got := titleSidebar(tc.t); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// Final review Important 1: a double-click on New Campaign must not get past
// the confirm it arms.
func TestChooseTitle_DoublePressKeepsSave(t *testing.T) {
	a := titleApp(t)
	writeUsableSave(t, a, 3)
	a.titleLoaded = false
	a.syncTitle()
	old := fileBytes(t, a.savePath)
	t0 := tick()
	a.chooseTitle(titleNew, t0)
	a.chooseTitle(titleNew, t0+int64(100*time.Millisecond))
	if a.rt.Model().Phase != model.PhaseMenu || !a.title.confirm || !bytes.Equal(fileBytes(t, a.savePath), old) {
		t.Fatalf("double press: phase %d confirm %v; the save must be untouched", a.rt.Model().Phase, a.title.confirm)
	}
	a.chooseTitle(titleNew, t0+int64(time.Second))
	if a.rt.Model().Phase != model.PhaseHub {
		t.Errorf("a deliberate second press: phase %d, want the hub", a.rt.Model().Phase)
	}
}

// titleCards are the title's Continue (0) and New Campaign (1) cards.
var titleCards = []renderer.HitRegion{
	{Rect: image.Rect(0, 0, 100, 100), Type: "card", Index: 0, DieIndex: -1},
	{Rect: image.Rect(200, 0, 300, 100), Type: "card", Index: 1, DieIndex: -1},
}

// A title card chooses on release over it, not on the press (spec P, Click
// on release).
func TestPollTitleInput_CardOnRelease(t *testing.T) {
	a := titleApp(t)
	in := newFakeInput()
	a.input, a.gameUI, a.hitRegions = in, &layout.GameUI{CenterRect: image.Rect(0, 0, 1000, 1000)}, titleCards
	in.press(ebiten.MouseButtonLeft, image.Pt(250, 50))
	a.trackClicks()
	a.pollTitleInput()
	if a.rt.Model().Phase != model.PhaseMenu {
		t.Fatalf("phase %d after a press alone, want the title", a.rt.Model().Phase)
	}
	in.frame()
	in.release(ebiten.MouseButtonLeft)
	a.trackClicks()
	a.pollTitleInput()
	if a.rt.Model().Phase == model.PhaseMenu {
		t.Error("still on the title after a click on New Campaign")
	}
}

// The results card closes the results on release, not on the press.
func TestPollInput_ResultsCardOnRelease(t *testing.T) {
	in := newFakeInput()
	a := &App{
		rt:         tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseExpeditionEnded}),
		gameUI:     &layout.GameUI{CenterRect: image.Rect(0, 0, 1000, 1000)},
		hitRegions: titleCards[:1],
		input:      in,
	}
	in.press(ebiten.MouseButtonLeft, image.Pt(50, 50))
	a.trackClicks()
	a.pollInput()
	if a.rt.Model().Phase != model.PhaseExpeditionEnded {
		t.Fatalf("phase %d after a press alone, want the results", a.rt.Model().Phase)
	}
	in.frame()
	in.release(ebiten.MouseButtonLeft)
	a.trackClicks()
	a.pollInput()
	if a.rt.Model().Phase != model.PhaseHub {
		t.Errorf("phase %d after a click, want the hub", a.rt.Model().Phase)
	}
}

// The victory card returns to the title on release, not on the press.
func TestPollInput_VictoryCardOnRelease(t *testing.T) {
	in := newFakeInput()
	a := &App{
		rt:         tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseCampaignWon}),
		gameUI:     &layout.GameUI{CenterRect: image.Rect(0, 0, 1000, 1000)},
		hitRegions: titleCards[:1],
		input:      in,
	}
	in.press(ebiten.MouseButtonLeft, image.Pt(50, 50))
	a.trackClicks()
	a.pollInput()
	if a.rt.Model().Phase != model.PhaseCampaignWon {
		t.Fatalf("phase %d after a press alone, want victory", a.rt.Model().Phase)
	}
	in.frame()
	in.release(ebiten.MouseButtonLeft)
	a.trackClicks()
	a.pollInput()
	if a.rt.Model().Phase != model.PhaseMenu {
		t.Errorf("phase %d after a click, want the title", a.rt.Model().Phase)
	}
}

// intoFight starts a campaign on a and plays into its first fight until
// the round's schedule holds actions, aiming dice at enemies.
func intoFight(t *testing.T, a *App) {
	t.Helper()
	a.startCampaign()
	zone := a.registry.Snapshot().Route.HubOrder()[0].ID
	if !a.do(tea.KeyFor[model.ZoneSelected](tea.ActionKey{Zone: zone})) {
		t.Fatal("no zone listed")
	}
	for i := 0; len(a.rt.Model().Combat.Schedule) == 0; i++ {
		m := a.rt.Model()
		if i == 200 {
			t.Fatalf("no schedule after %d actions (phase %d)", i, m.Phase)
		}
		enemy := map[string]bool{}
		for _, u := range m.Combat.EnemyUnits {
			enemy[u.ID] = true
		}
		var best tea.Action
		bestRank := -1
		for _, act := range tea.Actions(m, tick()) {
			if act.Category() != tea.CategoryPlay {
				continue
			}
			rank := 1
			if hit, ok := act.Msg().(model.DiceActivated); ok && enemy[hit.TargetUnitID] {
				rank = 2
			}
			if rank > bestRank {
				best, bestRank = act, rank
			}
		}
		if bestRank < 0 {
			t.Fatalf("step %d: no play action (phase %d)", i, m.Phase)
		}
		a.rt.Do(best)
	}
	if a.rt.Model().Phase != model.PhaseCombat {
		t.Fatalf("phase %d, want a fight", a.rt.Model().Phase)
	}
}

// continueApp is a fresh app on a's save path, Continued from the title.
func continueApp(t *testing.T, a *App) *App {
	t.Helper()
	b := titleApp(t)
	b.savePath = a.savePath
	b.titleLoaded = false
	b.syncTitle()
	if !b.title.canContinue {
		t.Fatalf("title %+v, want Continue", b.title)
	}
	b.chooseTitle(titleContinue, tick())
	return b
}

func TestResumeCampaign_PrimesImpacts(t *testing.T) {
	a := titleApp(t)
	intoFight(t, a)
	b := continueApp(t, a)
	m := b.rt.Model()
	var far int64
	for _, e := range m.Combat.Schedule {
		far = max(far, e.Impact()+1)
	}
	if n := b.impacts.Due(fightID(m), m.Combat.Schedule, far); n != 0 {
		t.Errorf("%d stale impacts due after Continue, want 0", n)
	}
}

// Closing the game mid-fight keeps the fight: Continue opens it paused,
// otherwise as it was.
func TestCampaignSmoke_CloseMidFightAndContinue(t *testing.T) {
	a := titleApp(t)
	intoFight(t, a)
	b := continueApp(t, a)
	m := b.rt.Model()
	if m.Phase != model.PhaseCombat || m.Combat.Phase != model.CombatPaused {
		t.Fatalf("phase %d combat phase %d, want the fight paused", m.Phase, m.Combat.Phase)
	}
	orig := a.rt.Model()
	orig.Combat.Phase, orig.Combat.PauseMenuCursor = model.CombatPaused, 0
	want, err := orig.EncodeSave()
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.EncodeSave()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("the continued fight differs from the one closed")
	}
}

// A screenshot run plays a campaign of its own: the player's save stays.
func TestEnableShots_LeavesTheSaveAlone(t *testing.T) {
	a := titleApp(t)
	writeUsableSave(t, a, 3)
	before := fileBytes(t, a.savePath)
	path := a.savePath
	a.EnableShots(filepath.Join(t.TempDir(), "shot"))
	if !bytes.Equal(fileBytes(t, path), before) {
		t.Error("screenshot mode rewrote the player's save")
	}
}
