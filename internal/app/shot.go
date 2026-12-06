package app

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"
)

// Dev screenshot hook (spec E, E3 verification). With WULFAZ_SHOT=<prefix>
// set, the app waits shotDelay ticks into the first fight and saves
// <prefix>-rolling.png (dice out), locks every player die, waits again, saves
// <prefix>-locked.png (dice in), and exits. Inert when the variable is unset.
// With WULFAZ_SHOT_PARTY=1 it then sends real Msgs, through dispatch, to
// reach the party view (spec G3) and saves -reward, -items, -drag and
// -equipped before exiting.

const shotDelay = 60 // ticks: lets the dice tween settle

// ParseShotSize parses "<W>x<H>" with both sides positive.
func ParseShotSize(s string) (w, h int, err error) {
	ws, hs, ok := strings.Cut(s, "x")
	if ok {
		w, err = strconv.Atoi(ws)
		if err == nil {
			h, err = strconv.Atoi(hs)
		}
	}
	if !ok || err != nil || w <= 0 || h <= 0 {
		return 0, 0, fmt.Errorf("shot size %q: want <W>x<H>, both positive", s)
	}
	return w, h, nil
}

// shotAction is what a shooter step asks the App to do.
type shotAction int

const (
	shotNone  shotAction = iota
	shotLock             // lock every player die
	shotWin              // party: win the fight (reward screen)
	shotItems            // party: pick through to a hard fight, win it (item screen)
	shotDrag             // party: take the first item card, drag bag 0 over a slot
	shotDrop             // party: drop it there
	shotQuit             // exit
)

// shotStage is one shot: the action that starts it and the file suffix.
type shotStage struct {
	action shotAction
	name   string
}

var (
	combatStages = []shotStage{{shotNone, "rolling"}, {shotLock, "locked"}}
	// With WULFAZ_SHOT_PARTY set, the party view (spec G3) follows.
	partyStages = []shotStage{{shotWin, "reward"}, {shotItems, "items"}, {shotDrag, "drag"}, {shotDrop, "equipped"}}
)

// shooter is the screenshot sequence. step runs once per App.Update; take
// runs at the end of App.Draw and saves a pending shot.
type shooter struct {
	prefix     string
	party      bool // also capture the party view stages
	tick       int
	pending    string      // path of the shot Draw should save next
	saves      int         // shots saved so far
	stage      int         // index of the stage under way; -1 before the first
	stageStart int         // tick the stage began
	dropAt     image.Point // party: where the drag stage left the pointer
}

func newShooter(prefix string) *shooter { return &shooter{prefix: prefix, stage: -1} }

func (s *shooter) stages() []shotStage {
	if s.party {
		return append(append([]shotStage{}, combatStages...), partyStages...)
	}
	return combatStages
}

// step advances one tick and returns the action the App should take: a
// stage's action on its first tick, quit once every shot is saved.
func (s *shooter) step() shotAction {
	s.tick++
	stages := s.stages()
	if s.saves >= len(stages) {
		return shotQuit
	}
	if s.stage != s.saves {
		s.stage, s.stageStart = s.saves, s.tick
		if a := stages[s.saves].action; a != shotNone {
			return a
		}
	}
	if s.pending == "" && s.tick-s.stageStart >= shotDelay {
		s.pending = s.prefix + "-" + stages[s.saves].name + ".png"
	}
	return shotNone
}

// saved records that the pending shot was handled.
func (s *shooter) saved() {
	s.pending = ""
	s.saves++
}

// take saves the pending shot from screen, if any. A failed save is reported
// and counted, so the sequence still ends.
func (s *shooter) take(screen *ebiten.Image) {
	if s.pending == "" {
		return
	}
	b := screen.Bounds()
	w, h := b.Dx(), b.Dy()
	pixels := make([]byte, 4*w*h)
	screen.ReadPixels(pixels)
	img := &image.RGBA{Pix: pixels, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)}

	if err := writePNG(s.pending, img); err != nil {
		fmt.Fprintf(os.Stderr, "shot: %s: %v\n", s.pending, err)
	} else {
		fmt.Fprintf(os.Stderr, "shot: %s %dx%d\n", s.pending, w, h)
	}
	s.saved()
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// EnableShots turns on the screenshot sequence with the given path prefix.
func (a *App) EnableShots(prefix string) { a.shots = newShooter(prefix) }

// EnablePartyShots extends an enabled sequence with the party view stages.
func (a *App) EnablePartyShots() {
	if a.shots != nil {
		a.shots.party = true
	}
}

// shotSkip reports a stage whose precondition does not hold; the sequence
// carries on rather than dispatching blindly.
func shotSkip(act shotAction, reason string) {
	fmt.Fprintf(os.Stderr, "shot: skip stage %d: %s\n", act, reason)
}

// runShotAction carries out a shooter action as a player would, with Msgs
// through dispatch only. It reports whether the App should exit.
func (a *App) runShotAction(act shotAction) (quit bool) {
	switch act {
	case shotNone:
	case shotQuit:
		return true
	case shotLock:
		if a.model.Phase == model.PhaseCombat && !tea.AllPlayerDiceLocked(a.model.Combat) {
			a.dispatch(model.AllDiceLocked{})
		}
	case shotWin:
		if a.model.Phase != model.PhaseCombat {
			shotSkip(act, "not in combat")
			return false
		}
		a.dispatch(model.CombatEnded{Victor: model.VictorPlayer})
	case shotItems:
		a.shotPickToHardWin(act)
	case shotDrag:
		a.shotDragToSlot(act)
	case shotDrop:
		if !a.model.ItemDrag.Active {
			shotSkip(act, "no drag under way")
			return false
		}
		a.dispatch(model.ItemDropped{To: renderer.DropTarget(a.hitRegions, a.shots.dropAt, a.model.Equipped)})
	}
	return false
}

// shotPickToHardWin takes option 0 on every reward screen, picks the hard
// fight, and wins it, so the run reaches its second reward screen (items).
func (a *App) shotPickToHardWin(act shotAction) {
	for range 5 {
		if a.model.Phase != model.PhaseInterCombat || a.model.ChoiceType != model.ChoiceReward {
			break
		}
		a.dispatch(model.ChoiceSelected{Index: 0})
	}
	if a.model.Phase != model.PhaseInterCombat || a.model.ChoiceType != model.ChoiceFight {
		shotSkip(act, "no fight choice")
		return
	}
	hard := len(a.model.FightOptions) - 1
	for i, o := range a.model.FightOptions {
		if o.Tier == "hard" {
			hard = i
		}
	}
	a.dispatch(model.ChoiceSelected{Index: hard})
	if a.model.Phase != model.PhaseCombat {
		shotSkip(act, "the fight did not start")
		return
	}
	a.dispatch(model.CombatEnded{Victor: model.VictorPlayer})
	if len(a.model.RewardOptions) == 0 || a.model.RewardOptions[0].Kind != model.KindItem {
		shotSkip(act, "the screen is not an item screen")
	}
}

// shotDragToSlot takes item card 0 into the bag and drags bag cell 0 over
// the first regular unit's slot 0, leaving the drag under way.
func (a *App) shotDragToSlot(act shotAction) {
	if len(a.model.RewardOptions) > 0 && a.model.RewardOptions[0].Kind == model.KindItem {
		a.dispatch(model.ChoiceSelected{Index: 0})
	}
	if len(a.model.Bag) == 0 {
		shotSkip(act, "the bag is empty")
		return
	}
	for _, r := range a.hitRegions {
		if r.Type == "slot" && r.Loc.Slot == 0 {
			c := r.Rect.Min.Add(r.Rect.Max).Div(2)
			a.shots.dropAt = c
			a.dispatch(model.ItemDragStarted{From: model.ItemLoc{Kind: model.ItemLocBag, BagIndex: 0}})
			a.dispatch(model.ItemDragMoved{X: c.X, Y: c.Y})
			return
		}
	}
	shotSkip(act, "no slot region drawn")
}
