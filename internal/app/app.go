package app

import (
	"bytes"
	"fmt"
	"image"
	"log"
	"os"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	kdl "github.com/sblinch/kdl-go"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
	"wulfaz/ui/layout"
	"wulfaz/ui/renderer"
)

// App implements ebiten.Game and drives the TEA runtime
type App struct {
	model           tea.Model
	registry        *template.Registry   // Immutable after init; for shop/rewards later
	hitRegions      []renderer.HitRegion // Updated each frame for input handling
	gameUI          *layout.GameUI       // 3-column UI layout
	hoveredUnitID   string               // Currently hovered unit for stats display
	appliedSettings model.Settings       // Last-applied settings for change detection
}

// New creates a new App with units loaded from templates
func New(seed int64) *App {
	// Load templates
	reg := template.NewRegistry()
	if err := template.LoadUnitsFromDir("data/templates/units", reg); err != nil {
		log.Fatalf("load unit templates: %v", err)
	}
	if err := template.LoadItemsFromDir("data/templates/items", reg); err != nil {
		log.Fatalf("load item templates: %v", err)
	}

	settings := loadSettings()

	// Apply initial window state (before RunGame)
	w, h := settings.WindowSize()
	ebiten.SetWindowSize(w, h)
	ebiten.SetFullscreen(settings.Fullscreen)
	ebiten.SetVsyncEnabled(settings.VSync)

	a := &App{
		model: tea.Model{
			Version:     1,
			Phase:       model.PhaseMenu,
			Seed:        seed,
			FightNumber: 0,
			Settings:    settings,
		},
		registry:        reg,
		gameUI:          layout.NewGameUI(renderer.GetFace(), renderer.GetMonoFace(), w),
		appliedSettings: settings,
	}

	// Build initial roster and store in model
	a.model.PlayerRoster = a.buildInitialRoster()

	// Build first combat from roster
	combat := a.buildCombatFromRoster()
	a.dispatch(model.CombatStarted{Combat: combat})
	return a
}

// Update handles input and game logic (implements ebiten.Game)
func (a *App) Update() error {
	// Update hover state before syncing UI
	a.updateHoveredUnit()

	// Sync UI state from model
	a.syncUIState()

	// Update stats display based on hover
	a.syncStatsDisplay()

	// Update ebitenui
	a.gameUI.Update()

	a.pollInput()
	a.reconcileSettings()

	if a.model.Phase == model.PhaseGameOver {
		return ebiten.Termination
	}

	return nil
}

// Draw renders the game state (implements ebiten.Game)
func (a *App) Draw(screen *ebiten.Image) {
	// Draw ebitenui frame first (sidebars)
	a.gameUI.Draw(screen)

	// Then render game content in center area
	a.hitRegions = renderer.RenderEbiten(screen, a.model, a.gameUI.CenterRect)
}

// Layout returns the game's logical resolution (implements ebiten.Game).
// Dynamic: logical resolution matches the actual window size.
func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	a.gameUI.ResizeSidebars(outsideWidth)
	return outsideWidth, outsideHeight
}

// syncUIState updates the sidebar UI widgets from the current model state
func (a *App) syncUIState() {
	switch a.model.Phase {
	case model.PhaseMenu:
		a.gameUI.SetRoundText("WULFAZ")
		a.gameUI.SetKeysText("SPACE=Start  ESC=Quit")
		a.gameUI.SetHintText("")
		a.gameUI.SetLogText("")

	case model.PhaseInterCombat:
		a.gameUI.SetRoundText(fmt.Sprintf("Fight %d Complete", a.model.FightNumber))
		a.gameUI.SetKeysText("1/2/3=Select  ESC=Quit")

		// Inter-combat instructions with choice display
		var labels []string
		if a.model.ChoiceType == model.ChoiceReward {
			for _, o := range a.model.EventOptions {
				labels = append(labels, o.Label)
			}
		} else {
			for _, o := range a.model.FightOptions {
				labels = append(labels, o.Label)
			}
		}
		hint := ""
		for i, label := range labels {
			hint += fmt.Sprintf("[%d] %s\n", i+1, label)
		}
		if len(labels) > 0 {
			hint += "\n"
		}
		if a.model.ChoiceType == model.ChoiceReward {
			hint += fmt.Sprintf("Picks left: %d\n", a.model.PicksRemaining)
		}
		// Add drag instructions
		if !a.model.DragState.IsDragging {
			hint += "\nDrag units to reposition"
		} else {
			hint += "\nRelease to drop\nRClick or ESC to cancel"
		}
		a.gameUI.SetHintText(hint)
		a.gameUI.SetLogText("")

	case model.PhaseGameOver:
		a.gameUI.SetRoundText("GAME OVER")
		a.gameUI.SetKeysText("ESC=Quit")
		a.gameUI.SetHintText("")
		a.gameUI.SetLogText("")

	case model.PhaseCombat:
		combat := a.model.Combat
		a.gameUI.SetRoundText(fmt.Sprintf("Round: %d", combat.Round))
		if combat.Phase == model.CombatPaused {
			a.gameUI.SetKeysText("ESC=Resume  UP/DN  L/R")
		} else {
			a.gameUI.SetKeysText("ESC=Pause")
		}

		// Phase-specific hints
		hint := ""
		switch combat.DicePhase {
		case model.DicePhaseExecution:
			hint = "Click to continue..."
		case model.DicePhasePreview:
			hint = "Click to continue..."
		case model.DicePhasePlayerCommand:
			if combat.EndTurnConfirmPending {
				diceWord := "dice"
				if combat.UsableDiceRemaining == 1 {
					diceWord = "die"
				}
				hint = fmt.Sprintf("End turn and skip %d %s? (y/n)",
					combat.UsableDiceRemaining, diceWord)
			} else {
				allLocked := tea.AllPlayerDiceLocked(combat)
				if !allLocked {
					hint = fmt.Sprintf("LClick die to lock/unlock\nR - Reroll unlocked (%d/%d)\nENTER - Done Rolling",
						combat.RerollsRemaining, combat.InitialRerolls)
				} else {
					// Build hint based on available actions
					undoDepth := len(combat.UndoStack) - 1
					lines := []string{"LClick die to select", "LClick target to activate"}
					if combat.RerollsRemaining > 0 {
						lines = append(lines, "RClick die to unlock")
					}
					if undoDepth > 0 {
						lines = append(lines, fmt.Sprintf("BKSP - Undo (%d/%d rolls)", undoDepth, combat.InitialRerolls))
					} else if len(combat.UndoStack) >= 1 && combat.RerollsRemaining > 0 {
						lines = append(lines, "BKSP - Unlock all")
					}
					lines = append(lines, "ENTER - End turn")
					hint = strings.Join(lines, "\n")
				}
			}
		case model.DicePhaseRoundEnd:
			hint = "Click to continue..."
		case model.DicePhaseNone:
			// No hint
		}
		a.gameUI.SetHintText(hint)

		// Combat log - show last N lines that fit
		logLines := combat.Log
		maxLines := 25
		if len(logLines) > maxLines {
			logLines = logLines[len(logLines)-maxLines:]
		}
		a.gameUI.SetLogText("Combat Log:\n" + strings.Join(logLines, "\n"))
	}
}

// reconcileSettings applies any settings diffs to ebiten.
func (a *App) reconcileSettings() {
	s := a.model.Settings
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
}

// pollInput checks for player input and dispatches appropriate messages
func (a *App) pollInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		// Combat: ESC toggles pause
		if a.model.Phase == model.PhaseCombat {
			if a.model.Combat.Phase == model.CombatActive {
				a.dispatch(model.PlayerPaused{})
			} else if a.model.Combat.Phase == model.CombatPaused {
				a.dispatch(model.PlayerResumed{})
			}
			return
		}
		// InterCombat: cancel drag first, then quit
		if a.model.Phase == model.PhaseInterCombat && a.model.DragState.IsDragging {
			a.dispatch(model.UnitDragCanceled{})
			return
		}
		// All other phases: quit
		a.dispatch(model.PlayerQuit{})
		return
	}

	switch a.model.Phase {
	case model.PhaseMenu:
		// Menu input handled elsewhere
	case model.PhaseCombat:
		if a.model.Combat.Phase == model.CombatActive {
			a.pollCombatInput()
		} else if a.model.Combat.Phase == model.CombatPaused {
			a.pollPauseMenuInput()
		}
	case model.PhaseInterCombat:
		a.pollInterCombatInput()
	case model.PhaseGameOver:
		// ESC handled above
	}
}

// pollPauseMenuInput handles arrow-key navigation of the pause settings menu.
func (a *App) pollPauseMenuInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		a.dispatch(model.PauseMenuNavigated{Delta: -1})
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		a.dispatch(model.PauseMenuNavigated{Delta: 1})
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) || inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		// Quit row: dispatch PlayerQuit directly
		if a.model.Combat.PauseMenuCursor == model.PauseMenuItemCount-1 {
			a.dispatch(model.PlayerQuit{})
			return
		}
		delta := 1
		if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
			delta = -1
		}
		a.dispatch(model.SettingValueCycled{Delta: delta})
	}
}

// pollInterCombatInput handles inter-combat phase input (rewards, fights, drag-drop)
func (a *App) pollInterCombatInput() {
	mx, my := ebiten.CursorPosition()

	// Active drag handling
	if a.model.DragState.IsDragging {
		a.dispatch(model.UnitDragMoved{CurrentX: mx, CurrentY: my})

		if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
			idx := a.computeInsertionIndex(mx)
			a.dispatch(model.UnitDragEnded{InsertionIndex: idx})
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			a.dispatch(model.UnitDragCanceled{})
		}
		return
	}

	// Keyboard: reward/fight selection (1/2/3)
	for i, key := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3} {
		if inpututil.IsKeyJustPressed(key) {
			// Check if this is fight selection BEFORE dispatching
			isFightSelection := a.model.ChoiceType == model.ChoiceFight

			a.dispatch(model.ChoiceSelected{Index: i})

			// If fight was selected, start combat (or end MVP game)
			if isFightSelection {
				// MVP: end game after fight 2
				if a.model.FightNumber >= 2 {
					a.dispatch(model.PlayerQuit{})
				} else {
					combat := a.buildCombatFromRoster()
					a.dispatch(model.CombatStarted{Combat: combat})
				}
			}
			return
		}
	}

	// Mouse: start drag on unit click (only in game area)
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if !a.gameUI.IsMouseInGameArea(mx, my) {
			return // Let ebitenui handle sidebar clicks
		}
		pt := image.Point{mx, my}
		for _, region := range a.hitRegions {
			if pt.In(region.Rect) && region.Type == "unit" && region.DieIndex == -1 {
				// Find roster index (excluding command unit)
				idx := a.findRosterIndex(region.UnitID)
				if idx >= 0 {
					a.dispatch(model.UnitDragStarted{
						UnitID: region.UnitID, OriginalIndex: idx,
						StartX: mx, StartY: my,
					})
				}
				return
			}
		}
	}
}

// computeInsertionIndex determines insertion point from mouse X position
func (a *App) computeInsertionIndex(mouseX int) int {
	// Account for sidebar offset
	centerRect := a.gameUI.CenterRect
	boardX := renderer.CalcBoardX(centerRect.Dx()) + float32(centerRect.Min.X)
	currentX := boardX + float32(renderer.BoardMargin)

	// Get board units (exclude command)
	boardIdx := 0
	for _, unit := range a.model.PlayerRoster {
		if unit.IsCommand() {
			continue
		}
		// Skip the dragged unit
		if unit.ID == a.model.DragState.DraggedUnitID {
			continue
		}
		cw := renderer.GetCombatWidth(unit)
		unitW := renderer.CalcUnitWidth(cw)
		midPoint := currentX + unitW/2
		if float32(mouseX) < midPoint {
			return boardIdx
		}
		currentX += unitW + float32(renderer.UnitGap)
		boardIdx++
	}
	return boardIdx // Insert at end
}

// findRosterIndex returns board unit index (excluding command), -1 if not found
func (a *App) findRosterIndex(unitID string) int {
	boardIdx := 0
	for _, unit := range a.model.PlayerRoster {
		if unit.IsCommand() {
			continue
		}
		if unit.ID == unitID {
			return boardIdx
		}
		boardIdx++
	}
	return -1 // Not found or was command unit
}

// pollCombatInput handles dice phase interactions
func (a *App) pollCombatInput() {
	combat := a.model.Combat

	// PREVIEW PHASE: any click advances to PlayerCommand
	if combat.DicePhase == model.DicePhasePreview {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			a.dispatch(model.PreviewDone{})
		}
		return
	}

	// EXECUTION PHASE: click to advance
	if combat.DicePhase == model.DicePhaseExecution {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			a.dispatch(model.ExecutionAdvanceClicked{Timestamp: time.Now().UnixNano()})
		}
		return
	}

	// ROUND END PHASE: click to advance to next round
	if combat.DicePhase == model.DicePhaseRoundEnd {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			a.dispatch(model.RoundEndClicked{})
		}
		return
	}

	// PLAYER COMMAND PHASE
	if combat.DicePhase == model.DicePhasePlayerCommand {
		// Confirmation blocks all other input
		if combat.EndTurnConfirmPending {
			if inpututil.IsKeyJustPressed(ebiten.KeyY) {
				a.dispatch(model.EndTurnConfirmed{})
			}
			if inpututil.IsKeyJustPressed(ebiten.KeyN) {
				a.dispatch(model.EndTurnCanceled{})
			}
			return
		}

		// ENTER key = Done Rolling or End Turn
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			if !tea.AllPlayerDiceLocked(combat) {
				a.dispatch(model.AllDiceLocked{})
			} else {
				count := tea.CountUsablePlayerDice(combat)
				a.dispatch(model.EndTurnRequested{UsableDiceCount: count})
			}
		}

		// R key = reroll all unlocked player dice
		if inpututil.IsKeyJustPressed(ebiten.KeyR) && combat.RerollsRemaining > 0 {
			if !tea.AllPlayerDiceLocked(combat) {
				cmd := tea.RerollAllUnlockedDice(a.model.Seed+int64(combat.Round)*100, combat)
				a.dispatch(cmd())
			}
		}

		// Backspace = Undo or Unlock All (only when all dice locked)
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
			if tea.AllPlayerDiceLocked(combat) {
				if len(combat.UndoStack) >= 2 {
					a.dispatch(model.UndoRequested{})
				} else if combat.RerollsRemaining > 0 {
					a.dispatch(model.UnlockAllDiceRequested{})
				}
			}
		}

		// Left-click = lock toggle OR select/target (depending on lock state)
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			mx, my := ebiten.CursorPosition()
			a.handleLeftClick(mx, my)
		}

		// Right-click = cancel selection OR unlock die (depending on state)
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			if combat.SelectedUnitID != "" {
				// Cancel selection first (takes priority)
				a.dispatch(model.DieDeselected{})
			} else if tea.AllPlayerDiceLocked(combat) && combat.RerollsRemaining > 0 {
				// Try to unlock a die
				mx, my := ebiten.CursorPosition()
				pt := image.Point{mx, my}
				for _, region := range a.hitRegions {
					if region.Type == "die" && pt.In(region.Rect) {
						if combat.IsPlayerUnit(region.UnitID) && !combat.ActivatedDice[region.UnitID] {
							a.dispatch(model.DieUnlocked{UnitID: region.UnitID})
						}
						break
					}
				}
			}
		}
	}
}

// handleLeftClick processes left-click for lock toggle or selection/targeting
func (a *App) handleLeftClick(mx, my int) {
	// Ignore clicks outside game area (ebitenui handles sidebar clicks)
	if !a.gameUI.IsMouseInGameArea(mx, my) {
		return
	}

	combat := a.model.Combat
	pt := image.Point{mx, my}
	allLocked := tea.AllPlayerDiceLocked(combat)

	// Check dice - now any player unit die is interactive
	for _, region := range a.hitRegions {
		if region.Type != "die" || !pt.In(region.Rect) {
			continue
		}
		// Only player unit dice are interactive
		if !combat.IsPlayerUnit(region.UnitID) {
			continue
		}
		// Check if already activated
		if combat.ActivatedDice[region.UnitID] {
			continue // Can't interact with used dice
		}

		if !allLocked {
			// LOCK PHASE: toggle lock
			a.dispatch(model.DieLockToggled{UnitID: region.UnitID})
		} else {
			// ACTIVATION PHASE: check for blank before allowing selection
			rolledDice, exists := combat.RolledDice[region.UnitID]
			if !exists || !entity.HasNonBlankDie(rolledDice) {
				continue // Can't activate all-blank unit
			}
			// Skip if already fully activated
			if combat.ActivatedDice[region.UnitID] {
				continue
			}
			// Toggle selection
			if combat.SelectedUnitID == region.UnitID {
				a.dispatch(model.DieDeselected{})
			} else {
				a.dispatch(model.DieSelected{UnitID: region.UnitID})
			}
		}
		return
	}

	// Check units for targeting (only if die is selected AND all locked)
	if allLocked && combat.SelectedUnitID != "" {
		for _, region := range a.hitRegions {
			if region.Type != "unit" || !pt.In(region.Rect) {
				continue
			}
			rolledDice, exists := combat.RolledDice[combat.SelectedUnitID]
			if !exists {
				continue
			}
			// Validate target based on compatible unfired dice
			targetIsEnemy := combat.IsEnemyUnit(region.UnitID)
			targetIsPlayer := combat.IsPlayerUnit(region.UnitID)
			switch {
			case targetIsEnemy:
				if !entity.HasUnfiredDieOfType(rolledDice, entity.DieDamage) {
					continue // No unfired damage dice
				}
			case targetIsPlayer:
				if !entity.HasUnfiredDieOfType(rolledDice, entity.DieShield) && !entity.HasUnfiredDieOfType(rolledDice, entity.DieHeal) {
					continue // No unfired shield/heal dice
				}
			default:
				continue // Invalid target
			}
			a.dispatch(model.DiceActivated{
				SourceUnitID: combat.SelectedUnitID,
				TargetUnitID: region.UnitID,
				Timestamp:    time.Now().UnixNano(),
			})
			return
		}
	}

	// Clicked empty space - only deselect if unit has no unfired dice remaining
	if allLocked && combat.SelectedUnitID != "" {
		rolledDice, exists := combat.RolledDice[combat.SelectedUnitID]
		if !exists || entity.AllNonBlankFired(rolledDice) {
			a.dispatch(model.DieDeselected{})
		}
		// Otherwise keep selection (mid-split-activation)
	}
}

// dispatch sends a message through the TEA update cycle
func (a *App) dispatch(msg model.Msg) {
	// Handle batched messages (matches runtime.go behavior)
	if batch, ok := msg.(model.BatchedMsgs); ok {
		for _, m := range batch.Msgs {
			a.dispatch(m)
		}
		return
	}

	var cmd model.Cmd
	a.model, cmd = a.model.Update(msg)

	// Execute command if present
	if cmd != nil {
		result := cmd()
		if result != nil {
			a.dispatch(result)
		}
	}
}

// buildInitialRoster creates the starting player roster (command + units with equipment).
func (a *App) buildInitialRoster() []entity.Unit {
	// Instantiate command unit
	playerCmd, err := template.InstantiateUnit(a.registry, "player_command", "player_cmd")
	if err != nil {
		log.Fatalf("instantiate player_cmd: %v", err)
	}
	playerCmd.Position = -1

	// Instantiate player units
	player1, err := template.InstantiateUnit(a.registry, "medium_mech", "player_1")
	if err != nil {
		log.Fatalf("instantiate player_1: %v", err)
	}
	player1.Position = 0

	player2, err := template.InstantiateUnit(a.registry, "small_mech", "player_2")
	if err != nil {
		log.Fatalf("instantiate player_2: %v", err)
	}
	player2.Position = 2

	// Equip weapons
	laser1, err := template.InstantiateItem(a.registry, "medium_laser", "p1_laser_r")
	if err != nil {
		log.Fatalf("instantiate p1_laser_r: %v", err)
	}
	player1, err = template.EquipItem(player1, "right_arm", 0, laser1)
	if err != nil {
		log.Fatalf("equip player_1 right_arm: %v", err)
	}

	laser2, err := template.InstantiateItem(a.registry, "medium_laser", "p1_laser_l")
	if err != nil {
		log.Fatalf("instantiate p1_laser_l: %v", err)
	}
	player1, err = template.EquipItem(player1, "left_arm", 0, laser2)
	if err != nil {
		log.Fatalf("equip player_1 left_arm: %v", err)
	}

	laser3, err := template.InstantiateItem(a.registry, "medium_laser", "p2_laser")
	if err != nil {
		log.Fatalf("instantiate p2_laser: %v", err)
	}
	player2, err = template.EquipItem(player2, "right_arm", 0, laser3)
	if err != nil {
		log.Fatalf("equip player_2 right_arm: %v", err)
	}

	return []entity.Unit{playerCmd, player1, player2}
}

// buildCombatFromRoster creates combat using persistent roster (deep copied).
func (a *App) buildCombatFromRoster() model.CombatModel {
	// Deep copy player roster (don't mutate originals during combat)
	playerUnits := tea.DeepCopyUnits(a.model.PlayerRoster)

	// Build fresh enemy units each fight
	enemyCmd, err := template.InstantiateUnit(a.registry, "enemy_command", "enemy_cmd")
	if err != nil {
		log.Fatalf("instantiate enemy_cmd: %v", err)
	}
	enemyCmd.Position = -1

	enemy1, err := template.InstantiateUnit(a.registry, "small_mech", "enemy_1")
	if err != nil {
		log.Fatalf("instantiate enemy_1: %v", err)
	}
	enemy1.Position = 0

	enemy2, err := template.InstantiateUnit(a.registry, "medium_mech", "enemy_2")
	if err != nil {
		log.Fatalf("instantiate enemy_2: %v", err)
	}
	enemy2.Position = 1

	// Equip enemy weapons
	eLaser1, err := template.InstantiateItem(a.registry, "medium_laser", "e1_laser")
	if err != nil {
		log.Fatalf("instantiate e1_laser: %v", err)
	}
	enemy1, err = template.EquipItem(enemy1, "right_arm", 0, eLaser1)
	if err != nil {
		log.Fatalf("equip enemy_1: %v", err)
	}

	eLaser2, err := template.InstantiateItem(a.registry, "medium_laser", "e2_laser")
	if err != nil {
		log.Fatalf("instantiate e2_laser: %v", err)
	}
	enemy2, err = template.EquipItem(enemy2, "right_arm", 0, eLaser2)
	if err != nil {
		log.Fatalf("equip enemy_2: %v", err)
	}

	return model.CombatModel{
		Phase:       model.CombatActive,
		PlayerUnits: playerUnits,
		EnemyUnits:  []entity.Unit{enemyCmd, enemy1, enemy2},
		Log:         []string{"Combat started"},
	}
}

func loadSettings() model.Settings {
	data, err := os.ReadFile("settings.kdl")
	if err != nil {
		return model.DefaultSettings()
	}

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
