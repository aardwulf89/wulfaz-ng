package app

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
	"wulfaz/ui/renderer"
)

// The title screen (spec N, N2): Continue when a usable save exists, New
// Campaign always, and a confirm before New Campaign replaces any save file.
// This is view state, read from disk each time the title opens.

// savePath is where the campaign is saved: WULFAZ_SAVE when set, else
// wulfaz/campaign.json in the user's config directory.
func savePath() (string, error) {
	if p := os.Getenv("WULFAZ_SAVE"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locating the config dir: %w", err)
	}
	return filepath.Join(dir, "wulfaz", "campaign.json"), nil
}

// titleState is the title screen's view of the save file.
type titleState struct {
	data        []byte // the usable save file's bytes, if canContinue
	canContinue bool   // the save loads: Continue is offered
	hasFile     bool   // a save file exists, usable or not: New Campaign confirms
	confirm     bool   // New Campaign was pressed once over a save file
	armedAt     int64  // when confirm was set (unix ns), for confirmGuard
	notice      string // why the save file can't be loaded
}

func (t titleState) view() renderer.TitleView {
	return renderer.TitleView{Continue: t.canContinue, Confirm: t.confirm, Notice: t.notice}
}

// loadTitle reads the save at path. No path or no file is a title with no
// save; a file that won't load hides Continue and says why.
func loadTitle(path string, c template.Content) titleState {
	if path == "" {
		return titleState{}
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return titleState{}
	}
	if err == nil {
		if _, err = tea.DecodeSave(data, c); err == nil {
			return titleState{data: data, canContinue: true, hasFile: true}
		}
	}
	log.Printf("saved campaign %s can't be loaded: %v", path, err)
	return titleState{hasFile: true, notice: "Saved campaign can't be loaded: " + tea.SaveErrorReason(err)}
}

// titleChoice is a title-screen input.
type titleChoice int

const (
	titleChoiceUnknown titleChoice = iota
	titleContinue                  // resume the saved campaign
	titleNew                       // start a new campaign (confirmed over a save file)
	titleCancel                    // back out of the confirm
)

// confirmGuard is how long after arming the confirm a second New Campaign
// press is ignored, so a double-click can't replace the save unseen.
const confirmGuard = int64(400 * time.Millisecond)

// chooseTitle acts on a title-screen input made at now (unix ns).
func (a *App) chooseTitle(c titleChoice, now int64) {
	switch c {
	case titleContinue:
		if a.title.canContinue {
			a.resumeCampaign()
		}
	case titleNew:
		if a.title.hasFile && !a.title.confirm {
			a.title.confirm, a.title.armedAt = true, now
			return
		}
		if a.title.confirm && now-a.title.armedAt < confirmGuard {
			return
		}
		a.startCampaign()
	case titleCancel:
		a.title.confirm = false
	case titleChoiceUnknown:
	}
}

// syncTitle reloads the title's view of the save each time the model enters
// the title: at startup, after leaving the hub, and after a win.
func (a *App) syncTitle() {
	if a.rt.Model().Phase != model.PhaseMenu {
		a.titleLoaded = false
		return
	}
	if !a.titleLoaded {
		a.title = loadTitle(a.savePath, a.registry.Snapshot())
		a.titleLoaded = true
	}
}

// resumeCampaign continues the saved campaign where it was saved. The
// impact tracker starts past every action the resumed fight has already
// scheduled, so Continue plays none of their sounds.
func (a *App) resumeCampaign() {
	a.titleLoaded = false // the next visit to the title reads the save afresh
	if err := a.rt.Send(model.CampaignResumed{Data: a.title.data, Content: a.registry.Snapshot(), SavePath: a.savePath}); err != nil {
		log.Fatalf("resume campaign: %v", err)
	}
	m := a.rt.Model()
	a.impacts = impactTracker{fight: fightID(m), lastSeq: m.Combat.NextActionSeq}
}

// titleSidebar is the title screen's sidebar text.
func titleSidebar(t titleState) sidebarText {
	keys := "SPACE=New Campaign  ESC=Quit"
	switch {
	case t.confirm:
		keys = "SPACE=Replace save  ESC=Cancel"
	case t.canContinue:
		keys = "SPACE=Continue  N=New Campaign  ESC=Quit"
	}
	return sidebarText{Round: "WULFAZ", Keys: keys, Hint: t.notice}
}
