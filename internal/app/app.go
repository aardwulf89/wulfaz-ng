package app

import (
	"bytes"
	"fmt"
	"image"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
	"wulfaz/ui/audio"
	"wulfaz/ui/layout"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	kdl "github.com/sblinch/kdl-go"
)

// App implements ebiten.Game and drives the TEA runtime
type App struct {
	rt              *tea.Runtime          // the only path to the model (spec J)
	held            tea.Model             // the fight as it ended, shown while its schedule plays (J1.13a)
	registry        *template.Registry    // Immutable after init; for shop/rewards later
	hitRegions      []renderer.HitRegion  // Updated each frame for input handling
	gameUI          *layout.GameUI        // 3-column UI layout
	hoveredUnitID   string                // Currently hovered unit for stats display
	hoveredItemID   string                // Hovered or dragged item between fights (wins over the unit)
	appliedSettings model.Settings        // Last-applied settings for change detection
	diceTween       *renderer.DiceTweener // View-only dice lock tween state (spec B)
	impact          *audio.Impact         // Impact sound; silent until the asset is embedded
	impacts         impactTracker         // Counts newly passed action impacts
	shots           *shooter              // Dev screenshot sequence; nil unless WULFAZ_SHOT is set
	bagScroll       int                   // Party view bag scroll, in rows (spec G Q13: view state, not Model)
	pointer         image.Point           // the mouse between fights, which the drag ghost follows (J1.13c: view state)
	wheelAcc        float64               // Wheel offset not yet scrolled (touchpads send fractions)
	exit            bool                  // ESC on the title or end screen: Update ends the game
	debug           debugState            // WULFAZ_DEBUG=1 cheat keys and overlay (J1.12)
	intent          *intentState          // Per-unit arrow strength (spec M: view state, not Model)
	panels          lightPanels           // Open explanation and die panels (spec M G5: view state, not Model)
	buttonPressed   bool                  // The left button went down on the target button and is down still
	clicks          clickTracker          // Presses waiting for their release; this frame's clicks (spec P)
	input           inputSource           // Keyboard and mouse for combat; nil reads Ebitengine (see in)
	savePath        string                // Where the campaign is saved; "" = saving is off (title.go)
	title           titleState            // The title screen's view of the save (view state, not Model)
	titleLoaded     bool                  // title was read for the current visit to the title
}

// nextSeed is a new run's seed: WULFAZ_SEED when it parses as an int64,
// else the clock.
func nextSeed() int64 {
	if s, err := strconv.ParseInt(os.Getenv("WULFAZ_SEED"), 10, 64); err == nil {
		return s
	}
	return time.Now().UnixNano()
}

// startCampaign starts a campaign with a fresh seed, the loaded content and
// the starting roster; it opens on the hub. It resets the impact tracker:
// action Seqs restart in every combat, so the last campaign's fight 1 count
// would silence this one's fight 1.
func (a *App) startCampaign() {
	a.impacts = impactTracker{}
	a.titleLoaded = false // the next visit to the title reads the save afresh
	if err := a.rt.Send(model.CampaignStarted{Seed: nextSeed(), Content: a.registry.Snapshot(), Roster: a.buildInitialRoster(), SavePath: a.savePath}); err != nil {
		log.Fatalf("start campaign: %v", err)
	}
}

// New creates a new App with units loaded from templates
func New() *App {
	reg, err := template.LoadContentDir("data/templates")
	if err != nil {
		log.Fatal(err)
	}

	settings := loadSettings()

	// Apply initial window state (before RunGame)
	w, h := settings.WindowSize()
	ebiten.SetWindowSize(w, h)
	ebiten.SetFullscreen(settings.Fullscreen)
	ebiten.SetVsyncEnabled(settings.VSync)

	a := &App{
		rt: tea.NewRuntime(tea.Model{
			Version:  1,
			Phase:    model.PhaseMenu,
			Settings: settings,
		}),
		registry:        reg,
		gameUI:          layout.NewGameUI(renderer.GetFace(), renderer.GetMonoFace(), w),
		appliedSettings: settings,
		diceTween:       renderer.NewDiceTweener(),
		impact:          audio.NewImpact(),
		debug:           newDebug(),
		intent:          newIntentState(),
	}
	if path, err := savePath(); err != nil {
		log.Printf("saving is off: %v", err)
	} else {
		a.savePath = path
	}
	// Keep the fight as it ended: the rules leave combat at once, the view
	// plays its last actions from this copy.
	a.rt.SetObserver(func(msg model.Msg) {
		if _, ok := msg.(model.CombatEnded); ok {
			a.held = a.rt.Model()
		}
	})
	return a
}

// Update handles input and game logic (implements ebiten.Game)
func (a *App) Update() error {
	// Update hover state before syncing UI
	a.updateHoveredUnit()

	// Sync UI state from model
	a.syncTitle()
	a.syncUIState()

	// Update stats display based on hover
	a.syncStatsDisplay(time.Now().UnixNano())

	// Update ebitenui
	a.gameUI.Update()

	// Every frame, so a release during the hold clears its press rather than
	// clicking once input returns.
	a.trackClicks()
	if _, holding := a.presentingNow(); !holding {
		a.pollInput() // no input while the last fight's ending still plays
		a.pollDebugKeys()
	}
	if a.shots != nil {
		// Click through the enemy-intent preview, as a player would.
		if a.shown().Phase == model.PhaseCombat && a.shown().Combat.DicePhase == model.DicePhasePreview {
			a.do(tea.KeyFor[model.PreviewDone](tea.ActionKey{}))
		}
		if a.runShotAction(a.shots.step()) {
			return ebiten.Termination
		}
	}
	now := time.Now().UnixNano()
	a.syncIntent(now)
	if a.shown().Phase == model.PhaseCombat {
		for range a.impacts.Due(fightID(a.shown()), a.shown().Combat.Schedule, now) {
			a.impact.Play()
		}
	}
	a.reconcileSettings()

	if a.exit {
		return ebiten.Termination
	}

	return nil
}

// Draw renders the game state (implements ebiten.Game)
func (a *App) Draw(screen *ebiten.Image) {
	// Draw ebitenui frame first (sidebars)
	a.gameUI.Draw(screen)

	// Then render game content in center area
	now := time.Now().UnixNano()
	diceOut := a.diceTween.Frame(fightID(a.shown()), a.shown().Combat, now)
	m := a.shown()
	m.Combat = renderer.PresentedCombat(a.shown().Combat, now)
	bump := renderer.BumpOffsets(a.shown().Combat.Schedule, now)
	a.hitRegions = renderer.RenderEbiten(screen, m, a.gameUI.CenterRect, diceOut, bump, renderer.PartyView{BagScroll: a.bagScroll, Pointer: a.pointer}, renderer.IntentView{
		Now:         now,
		Strength:    a.intent.strengths(now),
		Panels:      a.panels.stack,
		ButtonShown: renderer.TargetButtonShown(m.Combat, m.Settings),
	}, a.title.view())
	a.drawDebugOverlay(screen)
	if a.shots != nil {
		a.shots.take(screen)
	}
}

// Layout returns the game's logical resolution (implements ebiten.Game).
// Dynamic: logical resolution matches the actual window size.
func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	a.gameUI.ResizeSidebars(outsideWidth)
	return outsideWidth, outsideHeight
}

// interCombatKeysText lists the number keys for a choice screen of n
// options, and ESC=Abandon when the expedition can be abandoned.
func interCombatKeysText(n int, canAbandon bool) string {
	var parts []string
	if n > 0 {
		keys := make([]string, n)
		for i := range keys {
			keys[i] = fmt.Sprint(i + 1)
		}
		parts = append(parts, strings.Join(keys, "/")+"=Select")
	}
	if canAbandon {
		parts = append(parts, "ESC=Abandon")
	}
	return strings.Join(parts, "  ")
}

// interCombatSidebar is the sidebar between fights: the next fight's label
// (the boss's on its own reward screen, the expedition's last), the keys,
// and the equip hint.
func interCombatSidebar(m tea.Model) sidebarText {
	label := tea.FightLabel(m.Content, m.Campaign.ZoneID, m.FightNumber+1)
	if label == "" {
		label = tea.FightLabel(m.Content, m.Campaign.ZoneID, m.FightNumber)
	}
	// The choices are cards in the party view (spec G Q8).
	n := len(m.RewardOptions)
	if m.ChoiceType == model.ChoiceFight {
		n = 0
		if m.HasNextFight {
			n = 1
		}
	}
	return sidebarText{
		Round: label,
		Keys:  interCombatKeysText(n, canAbandon(m)),
		Hint:  interCombatHint(m),
	}
}

// interCombatHint is the left sidebar hint between fights: how to equip,
// after a failed save's notice. The choices themselves are cards.
func interCombatHint(m tea.Model) string {
	return noticeFirst(m.SaveNotice, "Drag items between slots and bag")
}

// combatSidebarHint is the sidebar hint in a fight: a failed save's notice,
// then the phase's hint. The game saves after every action, so a failure
// mid-fight must show there.
func combatSidebarHint(m tea.Model, now int64) string {
	return noticeFirst(m.SaveNotice, combatHint(m.Combat, now, tea.UndoDepth(m)))
}

// noticeFirst puts notice on a line above hint, or returns hint alone.
func noticeFirst(notice, hint string) string {
	if notice == "" {
		return hint
	}
	return notice + "\n" + hint
}

// syncUIState updates the sidebar UI widgets from the current model state
func (a *App) syncUIState() {
	switch a.shown().Phase {
	case model.PhaseInterCombat:
		s := interCombatSidebar(a.shown())
		a.gameUI.SetRoundText(s.Round)
		a.gameUI.SetKeysText(s.Keys)
		a.gameUI.SetHintText(s.Hint)
		a.gameUI.SetLogText("")

	case model.PhaseMenu, model.PhaseHub, model.PhaseExpeditionEnded, model.PhaseCampaignWon:
		s := screenSidebar(a.shown())
		if a.shown().Phase == model.PhaseMenu {
			s = titleSidebar(a.title)
		}
		a.gameUI.SetRoundText(s.Round)
		a.gameUI.SetKeysText(s.Keys)
		a.gameUI.SetHintText(s.Hint)
		a.gameUI.SetLogText("")

	case model.PhaseCombat:
		combat := a.shown().Combat
		a.gameUI.SetRoundText(fmt.Sprintf("%s  Round %d", tea.FightLabel(a.shown().Content, a.shown().Campaign.ZoneID, a.shown().FightNumber), combat.Round))
		a.gameUI.SetKeysText(combatKeysText(combat))

		// Phase-specific hints
		a.gameUI.SetHintText(combatSidebarHint(a.shown(), time.Now().UnixNano()))

		// Combat log - show last N lines that fit
		logLines := visibleLogLines(combat.Log, time.Now().UnixNano())
		maxLines := 25
		if len(logLines) > maxLines {
			logLines = logLines[len(logLines)-maxLines:]
		}
		a.gameUI.SetLogText("Combat Log:\n" + strings.Join(logLines, "\n"))
	}
}

// combatKeysText is the combat keys line: the pause menu's keys while
// paused, else pause and the targeting hold (spec M G7).
func combatKeysText(combat model.CombatModel) string {
	if combat.Phase == model.CombatPaused {
		return "ESC=Resume  UP/DN  L/R"
	}
	return "ESC=Close/Pause  TAB=Targeting"
}

// combatHint chooses the sidebar hint for the combat phase at now. Empty once
// the fight is resolved (its ending may still be playing; input waits).
func combatHint(combat model.CombatModel, now int64, undoDepth int) string {
	if combat.Phase == model.CombatResolved {
		return ""
	}
	hint := ""
	switch combat.DicePhase {
	case model.DicePhaseExecution:
		hint = "Click to continue..."
	case model.DicePhasePreview:
		hint = "LClick hero or 1-5 to lock\nClick to continue..."
	case model.DicePhasePlayerCommand:
		switch {
		case combat.EndTurnConfirmPending:
			diceWord := "dice"
			if combat.UsableDiceRemaining == 1 {
				diceWord = "die"
			}
			hint = fmt.Sprintf("End turn and skip %d %s? (y/n)",
				combat.UsableDiceRemaining, diceWord)
			if combat.UsableDiceRemaining == 0 {
				hint = "End turn? (y/n)"
			}
			if combat.Mana > model.MaxStoredMana {
				hint += fmt.Sprintf("\nYou can only keep %d max mana", model.MaxStoredMana)
			}
		case !tea.AllPlayerDiceLocked(combat):
			hint = fmt.Sprintf("LClick unit or 1-5 to lock/unlock\nR - Reroll unlocked (%d/%d)\nENTER - Done Rolling\nRClick unit - Info",
				combat.RerollsRemaining, combat.InitialRerolls)
		default:
			hint = activationHint(combat, undoDepth)
		}
	case model.DicePhaseRoundEnd:
		if scheduleDone(combat, now) {
			hint = "Click to continue..."
		}
	case model.DicePhaseNone:
		// No hint
	}
	return hint
}

// visibleLogLines returns the text of lines whose ShowAt has passed, in order.
func visibleLogLines(log []model.LogLine, now int64) []string {
	out := make([]string, 0, len(log))
	for _, l := range log {
		if l.ShowAt <= now {
			out = append(out, l.Text)
		}
	}
	return out
}

// reconcileSettings applies any settings diffs to ebiten.
func (a *App) reconcileSettings() {
	s := a.shown().Settings
	prev := a.appliedSettings
	if s == prev {
		return
	}

	if s.Fullscreen != prev.Fullscreen {
		ebiten.SetFullscreen(s.Fullscreen)
	}

	// Apply window size when: resolution changed in windowed mode,
	// OR fullscreen was just turned off (restore preset size).
	w, h := s.WindowSize()
	pw, ph := prev.WindowSize()
	if !s.Fullscreen && (w != pw || h != ph || prev.Fullscreen) {
		ebiten.SetWindowSize(w, h)
	}

	if s.VSync != prev.VSync {
		ebiten.SetVsyncEnabled(s.VSync)
	}

	a.appliedSettings = s
	if err := saveSettings(s); err != nil {
		log.Printf("save settings: %v", err)
	}
}

// saveSettings writes s to settings.kdl. The app does this on a change it
// applies, so Update does no file IO (spec J).
func saveSettings(s model.Settings) error {
	return os.WriteFile("settings.kdl", []byte(formatSettings(s)), 0o644)
}

// formatSettings renders s as the contents of settings.kdl.
func formatSettings(s model.Settings) string {
	w, h := s.WindowSize()
	return fmt.Sprintf(
		"resolution %d %d\nfullscreen %t\nvsync %t\ntargetbutton %t\n",
		w, h, s.Fullscreen, s.VSync, s.TargetButton,
	)
}

// pollInput checks for player input and dispatches appropriate messages
func (a *App) pollInput() {
	if a.in().IsKeyJustPressed(ebiten.KeyEscape) {
		// Combat: ESC closes the panels, else drops a selection, else
		// toggles pause (spec P).
		if a.shown().Phase == model.PhaseCombat {
			switch a.shown().Combat.Phase {
			case model.CombatActive:
				a.escapeCombat()
			case model.CombatPaused:
				a.do(tea.KeyFor[model.PlayerResumed](tea.ActionKey{}))
			case model.CombatSetup, model.CombatResolved:
				// ESC does nothing outside active or paused combat
			}
			return
		}
		// Title, results and victory screens: ESC exits the game (on the
		// title it first backs out of a New Campaign confirm).
		if a.shown().Phase == model.PhaseMenu && a.title.confirm {
			a.chooseTitle(titleCancel, time.Now().UnixNano())
			return
		}
		switch a.shown().Phase {
		case model.PhaseMenu, model.PhaseExpeditionEnded, model.PhaseCampaignWon:
			a.exit = true
			return
		case model.PhaseCombat, model.PhaseInterCombat, model.PhaseHub:
		}
		// Hub and between fights: cancel an item drag, else leave the
		// campaign or abandon the expedition.
		a.do(escapeAction(a.shown()))
		return
	}

	switch a.shown().Phase {
	case model.PhaseMenu:
		a.pollTitleInput()
	case model.PhaseCombat:
		switch a.shown().Combat.Phase {
		case model.CombatActive:
			a.pollCombatInput()
		case model.CombatPaused:
			a.pollPauseMenuInput()
		case model.CombatSetup, model.CombatResolved:
			// no input outside active or paused combat
		}
	case model.PhaseInterCombat, model.PhaseHub:
		a.pollPartyInput()
	case model.PhaseExpeditionEnded:
		if a.screenCardTriggered() {
			a.do(tea.KeyFor[model.ResultsClosed](tea.ActionKey{}))
		}
	case model.PhaseCampaignWon:
		if a.screenCardTriggered() {
			a.do(tea.KeyFor[model.TitleReturned](tea.ActionKey{}))
		}
	}
}

// escapeCombat is Escape in active combat: it closes open panels if any;
// else it drops a selected die or spell; else it pauses (spec P).
func (a *App) escapeCombat() {
	if topOpen(a.panels.stack) >= 0 {
		a.closePanels()
		return
	}
	combat := a.shown().Combat
	if combat.SelectedSpell != "" && a.do(tea.KeyFor[model.SpellDeselected](tea.ActionKey{})) {
		return
	}
	if combat.SelectedUnitID != "" && a.do(tea.KeyFor[model.DieDeselected](tea.ActionKey{})) {
		return
	}
	a.do(tea.KeyFor[model.PlayerPaused](tea.ActionKey{}))
}

// screenCardTriggered reports SPACE, Enter, or a click on the end screen's
// one card.
func (a *App) screenCardTriggered() bool {
	if in := a.in(); in.IsKeyJustPressed(ebiten.KeySpace) || in.IsKeyJustPressed(ebiten.KeyEnter) {
		return true
	}
	_, ok := a.clickedCard()
	return ok
}

// clickedCard reports the index of the screen card the left button clicked
// this frame (on release, spec P).
func (a *App) clickedCard() (int, bool) {
	pt, ok := a.clicks.clicked(ebiten.MouseButtonLeft)
	if !ok {
		return 0, false
	}
	for _, r := range a.hitRegions {
		if r.Type == "card" && pt.In(r.Rect) {
			return r.Index, true
		}
	}
	return 0, false
}

// pollTitleInput maps the title's keys and cards to choices: SPACE/Enter
// continue when a save loads (else, or while confirming, New Campaign); N
// is New Campaign; card 0 is Continue, card 1 New Campaign.
func (a *App) pollTitleInput() {
	now := time.Now().UnixNano()
	in := a.in()
	switch {
	case in.IsKeyJustPressed(ebiten.KeySpace) || in.IsKeyJustPressed(ebiten.KeyEnter):
		if a.title.canContinue && !a.title.confirm {
			a.chooseTitle(titleContinue, now)
		} else {
			a.chooseTitle(titleNew, now)
		}
	case in.IsKeyJustPressed(ebiten.KeyN):
		a.chooseTitle(titleNew, now)
	default:
		if i, ok := a.clickedCard(); ok {
			if i == 0 {
				a.chooseTitle(titleContinue, now)
			} else {
				a.chooseTitle(titleNew, now)
			}
		}
	}
}

// pollPauseMenuInput handles arrow-key navigation of the pause settings menu.
func (a *App) pollPauseMenuInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		a.do(tea.KeyFor[model.PauseMenuNavigated](tea.ActionKey{Delta: -1}))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		a.do(tea.KeyFor[model.PauseMenuNavigated](tea.ActionKey{Delta: 1}))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) || inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		// Quit row: dispatch ExpeditionAbandoned directly
		if a.shown().Combat.PauseMenuCursor == model.PauseRowQuit {
			a.do(tea.KeyFor[model.ExpeditionAbandoned](tea.ActionKey{}))
			return
		}
		delta := 1
		if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
			delta = -1
		}
		a.do(tea.KeyFor[model.SettingValueCycled](tea.ActionKey{Delta: delta}))
	}
}

// pollPartyInput handles the party view's input in the hub and between
// fights (spec G Q8, Q12-Q14; spec N): keys 1-5 and card clicks pick a zone,
// a reward or the next fight; the mouse drags items through ItemDrag* Msgs;
// the wheel scrolls the bag over its area.
func (a *App) pollPartyInput() {
	party := renderer.PartyLayout(a.gameUI.CenterRect, a.shown().PlayerRoster, renderer.StripCards(a.shown()))
	a.bagScroll = renderer.ClampBagScroll(a.bagScroll, len(a.shown().Bag), party.BagRows)

	in := a.in()
	for i, key := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5} {
		if !in.IsKeyJustPressed(key) {
			continue
		}
		if k, ok := choiceKey(a.shown(), i); ok {
			a.do(k)
		}
		return
	}

	if a.shots != nil {
		return // the dev screenshot sequence drives the drag; the real mouse would drop it
	}
	mx, my := in.CursorPosition()
	pt := image.Pt(mx, my)
	pressed := in.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	// An item is picked up on the press; a card chooses on the click, which
	// acts on release over the same card (spec P).
	if in.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && a.gameUI.IsMouseInGameArea(mx, my) {
		if k, ok := pickupAction(a.hitRegions, pt, a.shown()); ok {
			a.do(k)
		}
	}
	if cpt, ok := a.clicks.clicked(ebiten.MouseButtonLeft); ok && a.gameUI.IsMouseInGameArea(cpt.X, cpt.Y) {
		if k, ok := cardAction(a.hitRegions, cpt, a.shown()); ok {
			a.do(k)
		}
	}
	a.pointer = pt // the drag ghost follows it
	if k, ok := releaseAction(a.hitRegions, pt, a.shown(), pressed); ok {
		a.do(k)
	}

	if !pt.In(party.BagArea) {
		a.wheelAcc = 0
		return
	}
	_, yoff := ebiten.Wheel()
	var rows int
	rows, a.wheelAcc = wheelRows(a.wheelAcc, yoff)
	a.bagScroll = renderer.ClampBagScroll(a.bagScroll-rows, len(a.shown().Bag), party.BagRows)
}

// pollCombatInput handles dice phase interactions
func (a *App) pollCombatInput() {
	combat := a.shown().Combat
	in := a.in()

	if combat.Phase == model.CombatResolved {
		return
	}

	// Clicks act on release over what was pressed (spec P, Click on release).
	leftPt, left := a.clicks.clicked(ebiten.MouseButtonLeft)
	rightPt, right := a.clicks.clicked(ebiten.MouseButtonRight)

	// Light panels take a click first in every dice phase (spec M G5), the
	// end-turn confirm included: they are view only. A click they take, or
	// one on the target button, reaches nothing else; the frame's keys
	// still act.
	clickTaken := a.routePanelClick(combat) || left && targetRegionAt(a.hitRegions, leftPt)
	// A click outside the game area (the sidebar) does nothing on the board
	// (spec P).
	leftClick := !clickTaken && left && a.gameUI.IsMouseInGameArea(leftPt.X, leftPt.Y)
	rightClick := !clickTaken && right && a.gameUI.IsMouseInGameArea(rightPt.X, rightPt.Y)

	// PREVIEW PHASE: any click advances to PlayerCommand; a click on a hero
	// also toggles its lock, as in the lock phase (spec P). A number key is a
	// click on that hero; as in player command it preempts a click this frame.
	if combat.DicePhase == model.DicePhasePreview {
		if slot, ok := slotKeyPressed(in); ok {
			if topOpen(a.panels.stack) >= 0 {
				a.closePanels()
				return
			}
			a.do(tea.KeyFor[model.PreviewDone](tea.ActionKey{}))
			shift := in.IsKeyPressed(ebiten.KeyShiftLeft)
			if k, ok := slotAction(a.shown().Combat, slot, shift, time.Now().UnixNano()); ok {
				a.do(k)
			}
			return
		}
		if leftClick {
			a.do(tea.KeyFor[model.PreviewDone](tea.ActionKey{}))
			if id, ok := lockToggleTarget(a.hitRegions, leftPt, combat); ok {
				a.do(tea.KeyFor[model.DieLockToggled](tea.ActionKey{Unit: id}))
			}
		}
		return
	}

	// EXECUTION PHASE: click to advance
	if combat.DicePhase == model.DicePhaseExecution {
		if leftClick {
			a.do(tea.KeyFor[model.ExecutionAdvanceClicked](tea.ActionKey{}))
		}
		return
	}

	// ROUND END PHASE: click to advance to next round
	if combat.DicePhase == model.DicePhaseRoundEnd {
		if leftClick && scheduleDone(combat, time.Now().UnixNano()) {
			a.do(tea.KeyFor[model.RoundEndClicked](tea.ActionKey{}))
		}
		return
	}

	// PLAYER COMMAND PHASE
	if combat.DicePhase == model.DicePhasePlayerCommand {
		// Confirmation blocks all other input
		if combat.EndTurnConfirmPending {
			if in.IsKeyJustPressed(ebiten.KeyY) {
				a.closePanels()
				a.do(tea.KeyFor[model.EndTurnConfirmed](tea.ActionKey{}))
			}
			if in.IsKeyJustPressed(ebiten.KeyN) {
				a.closePanels()
				a.do(tea.KeyFor[model.EndTurnCanceled](tea.ActionKey{}))
			}
			return
		}

		// Number keys 1–5 = act on a unit by slot (spec D).
		// One slot key per frame; it preempts the other inputs this frame.
		// Like a click on that hero (spec P): while rolling, an open panel
		// only closes; in dice use the panels close and the key acts.
		if slot, ok := slotKeyPressed(in); ok {
			rolling := !tea.AllPlayerDiceLocked(combat)
			if rolling && topOpen(a.panels.stack) >= 0 {
				a.closePanels()
				return
			}
			if !rolling {
				a.closePanels()
			}
			shift := in.IsKeyPressed(ebiten.KeyShiftLeft)
			if k, ok := slotAction(combat, slot, shift, time.Now().UnixNano()); ok {
				a.do(k)
			}
			return
		}

		// ENTER key = Done Rolling or End Turn
		if in.IsKeyJustPressed(ebiten.KeyEnter) {
			a.closePanels()
			if !tea.AllPlayerDiceLocked(combat) {
				a.do(tea.KeyFor[model.AllDiceLocked](tea.ActionKey{}))
			} else {
				a.do(tea.KeyFor[model.EndTurnRequested](tea.ActionKey{}))
			}
		}

		// Q = select or drop Burst (spec K; the reference's first spell key)
		if in.IsKeyJustPressed(ebiten.KeyQ) {
			if k, ok := spellKeyAction(combat); ok {
				a.do(k)
			}
		}

		// R key = reroll all unlocked player dice
		if in.IsKeyJustPressed(ebiten.KeyR) {
			a.do(tea.KeyFor[model.RerollClicked](tea.ActionKey{}))
		}

		// Backspace or Z = Cancel selection, else Undo or Unlock All (only when
		// all dice locked). Once all dice are locked they close the panels
		// first (spec P); both in one frame act once.
		if in.IsKeyJustPressed(ebiten.KeyBackspace) || in.IsKeyJustPressed(ebiten.KeyZ) {
			if tea.AllPlayerDiceLocked(combat) {
				a.closePanels()
			}
			if k, ok := backspaceAction(combat, tea.UndoDepth(a.shown())); ok {
				a.do(k)
			}
		}

		// Left-click = lock toggle OR select/target (depending on lock state)
		if leftClick {
			a.handleLeftClick(leftPt.X, leftPt.Y)
		}

		// Right-click = cancel selection OR unlock die (depending on state)
		if rightClick {
			if k, ok := rightClickAction(a.hitRegions, rightPt, combat); ok && a.do(k) {
				switch k.Type {
				case tea.KeyFor[model.DieUnlocked](tea.ActionKey{}).Type:
					a.closePanels() // an unlock acts: it closes the panels (spec P)
				case tea.KeyFor[model.DieDeselected](tea.ActionKey{}).Type, tea.KeyFor[model.SpellDeselected](tea.ActionKey{}).Type:
					// Spec P: deselecting on a unit also opens its die panel.
					if r, hit := regionAt(a.hitRegions, rightPt); hit && (r.Type == "unit" || r.Type == "die") && living(combat, r.UnitID) {
						a.panels.apply(panelAction{Kind: actOpenDie, UnitID: r.UnitID}, a.intent, time.Now().UnixNano())
					}
				}
			}
		}
	}
}

// closePanels closes every light panel, with the close animation. The
// inputs that act call it on the press, before their action (spec P).
func (a *App) closePanels() {
	a.panels.closeAll(a.intent, time.Now().UnixNano())
}

// routePanelClick offers this frame's left (else right) click in the game
// area to the light panels and applies the action if they consume it.
func (a *App) routePanelClick(combat model.CombatModel) bool {
	if combat.DicePhase == model.DicePhaseNone {
		return false
	}
	pt, left := a.clicks.clicked(ebiten.MouseButtonLeft)
	if !left {
		var right bool
		if pt, right = a.clicks.clicked(ebiten.MouseButtonRight); !right {
			return false
		}
	}
	if !a.gameUI.IsMouseInGameArea(pt.X, pt.Y) {
		return false
	}
	act, ok := panelClick(a.hitRegions, pt, combat, a.panels.stack, !left)
	if ok {
		a.panels.apply(act, a.intent, time.Now().UnixNano())
	}
	return ok
}

// activationHint builds the hint shown once all player dice are locked.
// undoDepth is how many activations undo can take back (tea.UndoDepth); never shown.
func activationHint(combat model.CombatModel, undoDepth int) string {
	lines := []string{"LClick unit or 1-5 to select", "LClick unit or 1-5 to target"}
	if combat.SelectedUnitID != "" || combat.SelectedSpell != "" {
		lines = append(lines, "LShift - Target other side")
	}
	if tea.BurstShown(combat) {
		lines = append(lines, fmt.Sprintf("Q - Burst (%d mana)", model.BurstCost))
	}
	if combat.RerollsRemaining > 0 {
		lines = append(lines, "RClick unit to unlock")
	}
	switch {
	case combat.SelectedUnitID != "" || combat.SelectedSpell != "":
		lines = append(lines, "BKSP/Z - Cancel")
	case undoDepth > 0:
		lines = append(lines, fmt.Sprintf("BKSP/Z - Undo (%d/%d rolls)", combat.RerollsRemaining, combat.InitialRerolls))
	case combat.RerollsRemaining > 0:
		lines = append(lines, "BKSP/Z - Unlock all")
	}
	lines = append(lines, "ENTER - End turn", "RClick unit - Info")
	return strings.Join(lines, "\n")
}

// lockToggleTarget returns the player unit whose lock a lock-phase click at pt toggles.
// The panel counts as well as the die: dice move between the dice column
// (unlocked) and the panel's center (locked), so die rects alone leave the
// spot a die just left unclickable (spec B). Right-click unlock uses the same
// whole-box match (spec F Q4).
func lockToggleTarget(regions []renderer.HitRegion, pt image.Point, combat model.CombatModel) (string, bool) {
	for _, region := range regions {
		if (region.Type != "die" && region.Type != "unit") || !pt.In(region.Rect) {
			continue
		}
		if !combat.IsPlayerUnit(region.UnitID) || combat.ActivatedDice[region.UnitID] {
			continue
		}
		return region.UnitID, true
	}
	return "", false
}

// rightClickAction returns the Msg a right-click at pt sends in the
// player-command phase: cancel a selection first, else unlock the player
// unit whose box contains pt (spec F Q4).
func rightClickAction(regions []renderer.HitRegion, pt image.Point, combat model.CombatModel) (tea.ActionKey, bool) {
	if combat.SelectedSpell != "" {
		return tea.KeyFor[model.SpellDeselected](tea.ActionKey{}), true
	}
	if combat.SelectedUnitID != "" {
		return tea.KeyFor[model.DieDeselected](tea.ActionKey{}), true
	}
	if !tea.AllPlayerDiceLocked(combat) || combat.RerollsRemaining <= 0 {
		return tea.ActionKey{}, false
	}
	if id, ok := lockToggleTarget(regions, pt, combat); ok {
		return tea.KeyFor[model.DieUnlocked](tea.ActionKey{Unit: id}), true
	}
	return tea.ActionKey{}, false
}

// handleLeftClick processes left-click for lock toggle or selection/targeting
func (a *App) handleLeftClick(mx, my int) {
	// Ignore clicks outside game area (ebitenui handles sidebar clicks)
	if !a.gameUI.IsMouseInGameArea(mx, my) {
		return
	}

	combat := a.shown().Combat
	pt := image.Point{mx, my}
	allLocked := tea.AllPlayerDiceLocked(combat)

	// LOCK PHASE: click a player unit's die or card to toggle its lock
	if !allLocked {
		if unitID, ok := lockToggleTarget(a.hitRegions, pt, combat); ok {
			a.do(tea.KeyFor[model.DieLockToggled](tea.ActionKey{Unit: unitID}))
		}
		return
	}

	// DICE USE: the whole box selects, targets, switches or deselects (spec F)
	if k, ok := activationClick(a.hitRegions, pt, combat, time.Now().UnixNano()); ok {
		a.do(k)
	}
}

// activationClick returns the Msg a left-click at pt sends once all player
// dice are locked (spec F). now stamps DiceActivated. A player unit's box is
// its panel or its die: with nothing selected it selects (rule 1); with a die
// selected it is targeted if the die can reach it (Q1), else it takes the
// selection (Q2) or, being the selected unit, drops it (Q3).
func activationClick(regions []renderer.HitRegion, pt image.Point, combat model.CombatModel, now int64) (tea.ActionKey, bool) {
	if spellRegionAt(regions, pt) {
		return spellKeyAction(combat)
	}
	if combat.SelectedSpell != "" {
		return spellTargetClick(regions, pt, combat)
	}
	selected := combat.SelectedUnitID
	if id := playerBoxAt(regions, pt, combat); id != "" {
		switch {
		case selected != "" && canAidTarget(combat, selected, id):
			return tea.KeyFor[model.DiceActivated](tea.ActionKey{Unit: selected, Target: id}), true
		case manaUsable(combat, id):
			return tea.KeyFor[model.ManaDieUsed](tea.ActionKey{Unit: id}), true
		case selected == "":
			if selectable(combat, id) {
				return tea.KeyFor[model.DieSelected](tea.ActionKey{Unit: id}), true
			}
			return tea.ActionKey{}, false
		case id == selected:
			return tea.KeyFor[model.DieDeselected](tea.ActionKey{}), true
		case selectable(combat, id):
			return tea.KeyFor[model.DieSelected](tea.ActionKey{Unit: id}), true
		}
		return emptySpaceClick(combat)
	}
	if selected == "" {
		return tea.ActionKey{}, false
	}
	// Enemy boxes: a selected unit with an unfired damage die targets them.
	for _, region := range regions {
		if region.Type != "unit" || !pt.In(region.Rect) || !combat.IsEnemyUnit(region.UnitID) {
			continue
		}
		if !entity.HasUnfiredDieOfType(combat.RolledDice[selected], entity.DieDamage) {
			break
		}
		return tea.KeyFor[model.DiceActivated](tea.ActionKey{Unit: selected, Target: region.UnitID}), true
	}
	return emptySpaceClick(combat)
}

// spellRegionAt reports whether pt is on the Burst button.
func spellRegionAt(regions []renderer.HitRegion, pt image.Point) bool {
	for _, region := range regions {
		if region.Type == "spell" && pt.In(region.Rect) {
			return true
		}
	}
	return false
}

// spellTargetClick casts the selected spell on the unit box at pt, either
// side; Update rejects targets Burst can't take (spec K).
func spellTargetClick(regions []renderer.HitRegion, pt image.Point, combat model.CombatModel) (tea.ActionKey, bool) {
	for _, region := range regions {
		if (region.Type == "unit" || region.Type == "die") && pt.In(region.Rect) {
			return tea.KeyFor[model.SpellCast](tea.ActionKey{Spell: combat.SelectedSpell, Target: region.UnitID}), true
		}
	}
	return tea.ActionKey{}, false
}

// spellKeyAction is what Q (or a click on the Burst button) sends: drop the
// selected spell, else select Burst once dice use has begun and Burst is on
// offer.
func spellKeyAction(combat model.CombatModel) (tea.ActionKey, bool) {
	if combat.EndTurnConfirmPending {
		return tea.ActionKey{}, false
	}
	if combat.SelectedSpell != "" {
		return tea.KeyFor[model.SpellDeselected](tea.ActionKey{}), true
	}
	if !tea.AllPlayerDiceLocked(combat) || !tea.BurstShown(combat) {
		return tea.ActionKey{}, false
	}
	return tea.KeyFor[model.SpellSelected](tea.ActionKey{Spell: model.SpellBurst}), true
}

// manaUsable reports whether player unit id's dice show only unused mana
// faces: using it pools the mana, with no target (spec K).
func manaUsable(combat model.CombatModel, id string) bool {
	return !combat.ActivatedDice[id] && tea.HasOnlyManaUnfired(combat.RolledDice[id])
}

// emptySpaceClick deselects only once the selected unit has no unfired dice
// left; mid-split activation keeps the selection.
func emptySpaceClick(combat model.CombatModel) (tea.ActionKey, bool) {
	if combat.SelectedUnitID == "" {
		return tea.ActionKey{}, false
	}
	rolledDice, exists := combat.RolledDice[combat.SelectedUnitID]
	if !exists || entity.AllNonBlankFired(rolledDice) {
		return tea.KeyFor[model.DieDeselected](tea.ActionKey{}), true
	}
	return tea.ActionKey{}, false
}

// playerBoxAt returns the player unit whose panel or die contains pt, or "".
// Activated units count: their box is still a shield/heal target.
func playerBoxAt(regions []renderer.HitRegion, pt image.Point, combat model.CombatModel) string {
	for _, region := range regions {
		if (region.Type == "die" || region.Type == "unit") && pt.In(region.Rect) && combat.IsPlayerUnit(region.UnitID) {
			return region.UnitID
		}
	}
	return ""
}

// selectable reports whether a player unit's dice can be selected: alive in
// the model, not yet activated, and holding a non-blank die.
func selectable(combat model.CombatModel, id string) bool {
	u, ok := playerUnit(combat, id)
	return ok && u.IsAlive() && !combat.ActivatedDice[id] && entity.HasNonBlankDie(combat.RolledDice[id])
}

// canAidTarget reports whether the selected unit's dice can shield or heal
// player unit id: an unfired shield or heal die, and a target that is alive.
func canAidTarget(combat model.CombatModel, selected, id string) bool {
	dice := combat.RolledDice[selected]
	if !entity.HasUnfiredDieOfType(dice, entity.DieShield) && !entity.HasUnfiredDieOfType(dice, entity.DieHeal) {
		return false
	}
	u, ok := playerUnit(combat, id)
	return ok && tea.CanTargetUnit(u)
}

// playerUnit finds a player unit by ID in the model.
func playerUnit(combat model.CombatModel, id string) (entity.Unit, bool) {
	for _, u := range combat.PlayerUnits {
		if u.ID == id {
			return u, true
		}
	}
	return entity.Unit{}, false
}

// shown is the model the view shows and input reads: the last fight while
// its ending still plays, else the runtime's model.
func (a *App) shown() tea.Model {
	m, _ := a.presentingNow()
	return m
}

func (a *App) presentingNow() (tea.Model, bool) {
	return presenting(a.held, a.rt.Model(), time.Now().UnixNano())
}

// presenting returns held while cur has left the fight held ended and held's
// schedule has not played out at now (J1.13a: the rules end a fight at
// once; only the view waits).
func presenting(held, cur tea.Model, now int64) (tea.Model, bool) {
	if held.Phase == model.PhaseCombat && cur.Phase != model.PhaseCombat && !scheduleDone(held.Combat, now) {
		return held, true
	}
	return cur, false
}

// scheduleDone reports whether every scheduled action has played at now.
func scheduleDone(c model.CombatModel, now int64) bool {
	s := c.Schedule
	return len(s) == 0 || now >= s[len(s)-1].End()
}

// do takes the listed action with key k, if there is one: the app can only
// send what tea.Actions lists (spec J). It reports whether one was taken.
func (a *App) do(k tea.ActionKey) bool {
	return a.rt.DoKey(k, time.Now().UnixNano())
}

// buildInitialRoster creates the fixed starting party (spec E Q3):
// one unit of each level-1 role, unequipped.
func (a *App) buildInitialRoster() []entity.Unit {
	roster, err := tea.StartingRoster(a.registry.Snapshot())
	if err != nil {
		log.Fatalf("starting roster: %v", err)
	}
	return roster
}

func loadSettings() model.Settings {
	data, err := os.ReadFile("settings.kdl")
	if err != nil {
		return model.DefaultSettings()
	}
	return parseSettings(data)
}

// parseSettings reads settings.kdl contents; unparsable data gives the
// defaults, and a missing key keeps its default.
func parseSettings(data []byte) model.Settings {
	doc, err := kdl.Parse(bytes.NewReader(data))
	if err != nil {
		return model.DefaultSettings()
	}

	s := model.DefaultSettings()
	for _, node := range doc.Nodes {
		name, ok := node.Name.Value.(string)
		if !ok {
			continue
		}
		switch name {
		case "resolution":
			if len(node.Arguments) >= 2 {
				w := kdlInt(node.Arguments[0].Value)
				h := kdlInt(node.Arguments[1].Value)
				for i, preset := range model.ResolutionPresets {
					if preset[0] == w && preset[1] == h {
						s.ResolutionIndex = i
						break
					}
				}
			}
		case "fullscreen":
			if len(node.Arguments) >= 1 {
				if b, ok := node.Arguments[0].Value.(bool); ok {
					s.Fullscreen = b
				}
			}
		case "vsync":
			if len(node.Arguments) >= 1 {
				if b, ok := node.Arguments[0].Value.(bool); ok {
					s.VSync = b
				}
			}
		case "targetbutton":
			if len(node.Arguments) >= 1 {
				if b, ok := node.Arguments[0].Value.(bool); ok {
					s.TargetButton = b
				}
			}
		}
	}
	return s
}

// kdlInt converts KDL numeric values to int (same pattern as template/parse.go).
func kdlInt(v any) int {
	switch n := v.(type) {
	case int64:
		return int(n)
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

// syncIntent feeds the arrow strengths: panel closes, landing fades and
// holds in combat; everything off and no panels outside it.
func (a *App) syncIntent(now int64) {
	if a.shown().Phase != model.PhaseCombat {
		a.panels.clear()
		a.intent.leaveCombat()
		a.buttonPressed = false
		return
	}
	combat := a.shown().Combat
	a.panels.prune(fightID(a.shown()), combat, a.intent, now)
	a.intent.observe(fightID(a.shown()), combat, now)
	a.intent.setHold(holdActive(combat, a.in().IsKeyPressed(ebiten.KeyTab), a.targetButtonHeld()), combat)
}

// targetButtonHeld runs every combat frame. It reports whether the left
// mouse button is down on the target button after a press that began on it:
// dragging onto the button with the mouse already down does not hold.
func (a *App) targetButtonHeld() bool {
	in := a.in()
	onButton := targetRegionAt(a.hitRegions, image.Pt(in.CursorPosition()))
	switch {
	case in.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		a.buttonPressed = onButton
	case !in.IsMouseButtonPressed(ebiten.MouseButtonLeft):
		a.buttonPressed = false
	}
	return a.buttonPressed && onButton
}

// sidebarText is the sidebar's round, keys and hint text on a screen.
type sidebarText struct{ Round, Keys, Hint string }

// screenSidebar is the sidebar on the title, hub, results and victory
// screens (spec N).
func screenSidebar(m tea.Model) sidebarText {
	switch m.Phase {
	case model.PhaseHub:
		hint := "Pick a zone. Drag items between slots and bag"
		if m.SaveNotice != "" {
			hint = m.SaveNotice
		}
		return sidebarText{Round: "HUB", Keys: "1-5=Zone  ESC=Title", Hint: hint}
	case model.PhaseExpeditionEnded:
		return sidebarText{Round: "EXPEDITION OVER", Keys: "SPACE=Hub  ESC=Quit", Hint: m.SaveNotice}
	case model.PhaseCampaignWon:
		return sidebarText{Round: "CAMPAIGN WON", Keys: "SPACE=Title  ESC=Quit", Hint: m.SaveNotice}
	case model.PhaseMenu, model.PhaseCombat, model.PhaseInterCombat:
	}
	return sidebarText{Round: "WULFAZ", Keys: "SPACE=Start  ESC=Quit"}
}

// fightID tells fights apart for the view's per-fight trackers (impacts,
// dice tween, panels, intent): FightNumber restarts every expedition, so a
// retried fight 1 needs the expedition too (spec N).
func fightID(m tea.Model) int {
	return m.Campaign.Expeditions<<16 | m.FightNumber
}

// canAbandon reports whether the action list offers ExpeditionAbandoned.
func canAbandon(m tea.Model) bool {
	return len(tea.ActionsWhere(m, 0, func(k tea.ActionKey) bool { return k.Type == "ExpeditionAbandoned" })) > 0
}
