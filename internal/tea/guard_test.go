package tea

import (
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// ===== Guard tests =====
//
// A rejection test is only as good as its fixture: if the fixture already
// fails an earlier guard, the test passes no matter what the guard under test
// does. Every rejection test in this package is therefore one row of
// guardCases below: an accepting fixture plus one break. assertGuard first
// proves the fixture is accepted, then that the break alone makes Update
// reject the Msg. scripts/guard-mutants checks that every guard has a row.

// commandModel is the shared valid fixture for player-command input: a live
// combat in DicePhasePlayerCommand that every guard on that path accepts.
//
//	player: A (unlocked damage die), H (unlocked heal die)
//	enemy:  e1 (targets A)
//
// Rerolls 2, one base undo snapshot, and every map non-nil.
func commandModel() Model {
	die := func(t entity.DieType) entity.RolledDie {
		return entity.RolledDie{Faces: []entity.DieFace{{Type: t, Value: 3}}}
	}
	unit := func(id string, pos, hp int) entity.Unit {
		return entity.Unit{
			ID: id, Position: pos,
			Attributes: map[string]core.Attribute{
				"health":     {Name: "health", Base: hp, Min: 0},
				"max_health": {Name: "max_health", Base: hp},
			},
			Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}},
		}
	}
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:               model.CombatActive,
			DicePhase:           model.DicePhasePlayerCommand,
			RerollsRemaining:    2,
			PlayerUnits:         []entity.Unit{unit("A", 0, 10), unit("H", 1, 10)},
			EnemyUnits:          []entity.Unit{unit("e1", 0, 10)},
			EnemyTargets:        map[string]string{"e1": "A"},
			EnemyDefenseTargets: map[string]string{},
			RolledDice:          map[string]entity.RolledDie{"A": die(entity.DieDamage), "H": die(entity.DieHeal)},
			ActivatedDice:       map[string]bool{},
			PlayerTargets:       map[string]string{},
		},
	}
	m = m.startUndo()
	return m
}

// lockedModel is commandModel at the dice-use step: every player die locked.
func lockedModel() Model {
	m := commandModel()
	setLocked(&m, "A", true)
	setLocked(&m, "H", true)
	return m
}

// selectedModel is lockedModel with unitID's die selected.
func selectedModel(unitID string) Model {
	m := lockedModel()
	m.Combat.SelectedUnitID = unitID
	return m
}

// setLocked sets the lock on unitID's rolled die without aliasing the fixture's map.
func setLocked(m *Model, unitID string, locked bool) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	if rd, ok := m.Combat.RolledDice[unitID]; ok {
		rd.Locked = locked
		m.Combat.RolledDice[unitID] = rd
	}
}

// setDieType replaces the face type of unitID's rolled die.
func setDieType(m *Model, unitID string, t entity.DieType) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	if rd, ok := m.Combat.RolledDice[unitID]; ok {
		rd.Faces = []entity.DieFace{{Type: t, Value: 3}}
		m.Combat.RolledDice[unitID] = rd
	}
}

// setFaceKeywords sets the keywords of unitID's current rolled face.
func setFaceKeywords(m *Model, unitID string, ks ...entity.Keyword) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	if rd, ok := m.Combat.RolledDice[unitID]; ok {
		rd.Faces = entity.CopyFaces(rd.Faces)
		rd.Faces[rd.FaceIndex].Keywords = ks
		m.Combat.RolledDice[unitID] = rd
	}
}

// accepted is a Model and a Msg that Update acts on: it changes the Model or
// returns a Cmd. Build returns a fresh Model each call, so no two Updates share maps.
type accepted struct {
	build func() Model
	msg   model.Msg
}

// with returns a builder that runs build, then edit on its fresh Model.
func with(build func() Model, edit func(*Model)) func() Model {
	return func() Model {
		m := build()
		edit(&m)
		return m
	}
}

var (
	acPreviewDone  = accepted{with(commandModel, func(m *Model) { m.Combat.DicePhase = model.DicePhasePreview }), model.PreviewDone{}}
	acLockToggled  = accepted{commandModel, model.DieLockToggled{UnitID: "A"}}
	acReroll       = accepted{commandModel, model.RerollRequested{Results: map[string]int{"A": 0}}}
	acSelected     = accepted{lockedModel, model.DieSelected{UnitID: "A"}}
	acManaUsed     = accepted{manaModel, model.ManaDieUsed{UnitID: "H", Timestamp: 1}}
	acSelectOnMana = accepted{manaModel, model.DieSelected{UnitID: "A"}}
	acSpellSelect  = accepted{burstModel, model.SpellSelected{Spell: model.SpellBurst}}
	acSpellCast    = accepted{with(burstModel, selectBurst), model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "e1", Timestamp: 1}}
	acSpellDesel   = accepted{with(burstModel, selectBurst), model.SpellDeselected{}}
	acRerollClick  = accepted{commandModel, model.RerollClicked{}}
	acFightWon     = accepted{commandModel, model.FightWon{}}
	acDeselected   = accepted{func() Model { return selectedModel("A") }, model.DieDeselected{}}
	acAttack       = accepted{func() Model { return selectedModel("A") }, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1}}
	acHeal         = accepted{func() Model { return selectedModel("H") }, model.DiceActivated{SourceUnitID: "H", TargetUnitID: "A", Timestamp: 1}}
	acCommandDone  = accepted{lockedModel, model.PlayerCommandDone{}}
	acCantrips     = accepted{lockedModel, model.CantripsFired{Results: []model.CantripResult{{SourceUnitID: "A", Events: []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 1}}}}, Timestamp: 1}}
	// The first roll's cantrips land in the preview (Q5).
	acInitialCantrips = accepted{func() Model { m := lockedModel(); inPreview(&m); return m }, model.CantripsFired{Results: []model.CantripResult{{SourceUnitID: "A", Events: []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 1}}}}, Initial: true, Timestamp: 1}}
	acUndo            = accepted{func() Model {
		m, _ := selectedModel("A").Update(model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
		return m
	}, model.UndoRequested{}}
	acUnlocked     = accepted{lockedModel, model.DieUnlocked{UnitID: "A"}}
	acLockOff      = accepted{lockedModel, model.DieLockToggled{UnitID: "A"}}
	eliminateModel = with(func() Model { return selectedModel("A") }, func(m *Model) {
		m.Combat.EnemyUnits = append(slices.Clone(m.Combat.EnemyUnits), setHealth(m.Combat.EnemyUnits[0], 5))
		m.Combat.EnemyUnits[1].ID = "e2"
		setFaceKeywords(m, "A", entity.KeywordEliminate)
	})
	acEliminate    = accepted{eliminateModel, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e2", Timestamp: 1}}
	acUnlockAll    = accepted{lockedModel, model.UnlockAllDiceRequested{}}
	acAllLocked    = accepted{commandModel, model.AllDiceLocked{}}
	acEndTurn      = accepted{lockedModel, model.EndTurnRequested{UsableDiceCount: 1}}
	confirmPending = with(lockedModel, func(m *Model) {
		m.Combat.EndTurnConfirmPending = true
		m.Combat.UsableDiceRemaining = 1
	})
	acEndConfirmed = accepted{confirmPending, model.EndTurnConfirmed{}}
	acEndCanceled  = accepted{confirmPending, model.EndTurnCanceled{}}
	acExecAdvance  = accepted{
		with(lockedModel, func(m *Model) { m.Combat.DicePhase = model.DicePhaseExecution }),
		model.ExecutionAdvanceClicked{Timestamp: 1},
	}
	acExecComplete  = accepted{roundEndModel, model.ExecutionComplete{}}
	roundEndModel   = with(lockedModel, func(m *Model) { m.Combat.DicePhase = model.DicePhaseRoundEnd })
	acRoundEndClick = accepted{roundEndModel, model.RoundEndClicked{}}
	acRoundEnded    = accepted{roundEndModel, model.RoundEnded{}}
	acUpkeep        = accepted{with(lockedModel, func(m *Model) { m.Combat.DicePhase = model.DicePhaseExecution }), model.UpkeepResolved{}}
	acMenuOpened    = accepted{commandModel, model.MenuOpened{}}
	acMenuClosed    = accepted{menuOpen(hubModel, model.MenuRowResolution), model.MenuClosed{}}
	acMenuNav       = accepted{menuOpen(hubModel, model.MenuRowResolution), model.MenuNavigated{Delta: 1}}
	acAbandonAsked  = accepted{menuOpen(abandonableCombat, model.MenuRowAbandon), model.AbandonRequested{}}
	acConfirmCancel = accepted{abandonConfirm, model.ConfirmCanceled{}}
	acNewCampaign   = accepted{titleModel, model.NewCampaignRequested{}}

	interReward    = func() Model { return interModel(model.ChoiceReward) }
	acRewardsDrawn = accepted{interReward, model.RewardOptionsDrawn{Options: []model.RewardOption{{}}}}
	acNextFight    = accepted{func() Model { return interModel(model.ChoiceFight) }, model.NextFightDrawn{Fight: model.FightOption{Fight: 2}}}
	acFightCard    = accepted{fightCardModel, model.ChoiceSelected{Index: 0}}
	acChoice       = accepted{with(interReward, func(m *Model) {
		m.RewardOptions = []model.RewardOption{{Kind: model.KindItem, ItemID: "a_item", Label: "x"}}
	}), model.ChoiceSelected{Index: 0}}

	acCampaignStarted = accepted{titleModel, model.CampaignStarted{Seed: 1, Content: testContent(), Roster: damagedRoster()}}
	acAbandoned       = accepted{abandonConfirm, model.ExpeditionAbandoned{}}
	acAbandonBetween  = accepted{with(interReward, func(m *Model) { m.Menu = model.Menu{Open: true, Confirm: model.ConfirmAbandon} }), model.ExpeditionAbandoned{}}
	acZone            = accepted{hubModel, model.ZoneSelected{ZoneID: "z1"}}
	acCampaignResumed = accepted{titleModel, model.CampaignResumed{Data: hubSave(), Content: testContent()}}
	acCampaignLeft    = accepted{menuOpen(hubModel, model.MenuRowQuitToTitle), model.CampaignLeft{}}
	acResultsClosed   = accepted{resultsModel, model.ResultsClosed{}}
	acTitle           = accepted{with(commandModel, func(m *Model) { m.Phase = model.PhaseCampaignWon }), model.TitleReturned{}}
	acCombatEnded     = accepted{commandModel, model.CombatEnded{Victor: model.VictorEnemy}}
	acCombatStart     = accepted{fightCardModel, model.CombatStarted{Combat: model.CombatModel{Phase: model.CombatActive}, EncounterID: "z1_a"}}
	acRoundStart      = accepted{commandModel, model.RoundStarted{Round: 2}}
	acAITargets       = accepted{commandModel, model.AITargetsComputed{Targets: map[string]string{"e1": "A"}}}
	onTitle           = func(m *Model) { m.Phase = model.PhaseMenu }
	campaignWon       = func(m *Model) { m.Phase = model.PhaseCampaignWon }

	acDragStart  = accepted{itemModel, model.ItemDragStarted{From: bagAt(0)}}
	acDrop       = accepted{dragModel, model.ItemDropped{To: slot("player_2", 0)}}
	acDragCancel = accepted{dragModel, model.ItemDragCancelled{}}

	acHealthSet    = accepted{with(commandModel, damagedA), model.HealthSet{UnitID: "A", HP: 7}}
	acItemGranted  = accepted{itemModel, model.ItemGranted{ItemID: "d_item"}}
	acItemInCombat = accepted{with(commandModel, func(m *Model) { m.Content = testContent() }), model.ItemGranted{ItemID: "a_item"}}

	acSettingCycle = accepted{menuOpen(hubModel, model.MenuRowResolution), model.SettingValueCycled{Delta: 1}}
)

// itemModel is the shared valid fixture for item drags: a reward screen with
// a bag of 2 and player_1 wearing c_item in slot 0. The unit "ghost" is not in the roster.
func itemModel() Model {
	m := interModel(model.ChoiceReward)
	m.Bag = []string{"a_item", "b_item"}
	m.Equipped = map[string][2]string{"player_1": {"c_item", ""}, "player_2": {"", ""}}
	m.RewardOptions = []model.RewardOption{{Kind: model.KindItem, ItemID: "d_item", Label: "x"}}
	return m
}

// dragModel is itemModel mid-drag of bag cell 0.
func dragModel() Model {
	m := itemModel()
	m.ItemDrag = model.ItemDragState{Active: true, From: bagAt(0)}
	return m
}

func dragActive(m *Model) { m.ItemDrag.Active = true }
func noDrag(m *Model)     { m.ItemDrag = model.ItemDragState{} }

// guardCase pins one rejection guard: ac is accepted, and ac with only
// breakModel applied (and brokenMsg sent, if set) is rejected.
type guardCase struct {
	name       string
	ac         accepted
	breakModel func(*Model)
	brokenMsg  model.Msg
}

func notInCombat(m *Model)    { m.Phase = model.PhaseInterCombat }
func paused(m *Model)         { m.Menu.Open = true }
func inPreview(m *Model)      { m.Combat.DicePhase = model.DicePhasePreview }
func inCommand(m *Model)      { m.Combat.DicePhase = model.DicePhasePlayerCommand }
func inExecution(m *Model)    { m.Combat.DicePhase = model.DicePhaseExecution }
func noRerolls(m *Model)      { m.Combat.RerollsRemaining = 0 }
func noChange(*Model)         {}
func endTurnPending(m *Model) { m.Combat.EndTurnConfirmPending = true }
func activatedA(m *Model)     { m.Combat.ActivatedDice = map[string]bool{"A": true} }
func inCombatPhase(m *Model)  { m.Phase = model.PhaseCombat }
func unlockA(m *Model)        { setLocked(m, "A", false) }
func noConfirmPending(m *Model) {
	m.Combat.EndTurnConfirmPending = false
}

var guardCases = []guardCase{
	{"ManaDieUsed/not in combat", acManaUsed, notInCombat, nil},
	{"ManaDieUsed/paused", acManaUsed, paused, nil},
	{"ManaDieUsed/not player command", acManaUsed, inPreview, nil},
	{"ManaDieUsed/dice unlocked", acManaUsed, unlockA, nil},
	{"ManaDieUsed/no mana die", acManaUsed, noChange, model.ManaDieUsed{UnitID: "A"}},
	{"ManaDieUsed/already activated", acManaUsed, func(m *Model) {
		m.Combat.ActivatedDice = map[string]bool{"H": true}
	}, nil},
	{"ManaDieUsed/end turn pending", acManaUsed, endTurnPending, nil},
	{"ManaDieUsed/enemy unit", acManaUsed, noChange, model.ManaDieUsed{UnitID: "e1"}},
	{"ManaDieUsed/unknown unit", acManaUsed, noChange, model.ManaDieUsed{UnitID: "zz"}},
	{"ManaDieUsed/dead unit", acManaUsed, func(m *Model) {
		m.Combat.PlayerUnits = withHealth(m.Combat.PlayerUnits, "H", 0)
	}, nil},
	{"DieSelected/mana-only unit", acSelectOnMana, noChange, model.DieSelected{UnitID: "H"}},

	{"SpellSelected/not in combat", acSpellSelect, notInCombat, nil},
	{"SpellSelected/paused", acSpellSelect, paused, nil},
	{"SpellSelected/not player command", acSpellSelect, inPreview, nil},
	{"SpellSelected/dice unlocked", acSpellSelect, unlockA, nil},
	{"SpellSelected/not enough mana", acSpellSelect, func(m *Model) { m.Combat.Mana = 1 }, nil},
	{"SpellSelected/unknown spell", acSpellSelect, noChange, model.SpellSelected{Spell: "x"}},
	{"SpellSelected/already selected", acSpellSelect, selectBurst, nil},
	{"SpellSelected/end turn pending", acSpellSelect, endTurnPending, nil},
	{"SpellCast/not selected", acSpellCast, func(m *Model) { m.Combat.SelectedSpell = "" }, nil},
	{"SpellCast/other spell", acSpellCast, noChange, model.SpellCast{Spell: "x", TargetUnitID: "e1", Timestamp: 1}},
	{"SpellCast/not enough mana", acSpellCast, func(m *Model) { m.Combat.Mana = 1 }, nil},
	{"SpellCast/dead target", acSpellCast, func(m *Model) {
		m.Combat.EnemyUnits = DeepCopyUnits(m.Combat.EnemyUnits)
		updateUnitHealth(m.Combat.EnemyUnits, "e1", 0)
	}, nil},
	{"SpellCast/unknown target", acSpellCast, noChange, model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "zz", Timestamp: 1}},
	{"SpellCast/dice unlocked", acSpellCast, unlockA, nil},
	{"SpellCast/not player command", acSpellCast, inPreview, nil},
	{"SpellCast/paused", acSpellCast, paused, nil},
	{"SpellCast/end turn pending", acSpellCast, endTurnPending, nil},
	{"SpellDeselected/nothing selected", acSpellDesel, func(m *Model) { m.Combat.SelectedSpell = "" }, nil},
	{"SpellDeselected/end turn pending", acSpellDesel, endTurnPending, nil},
	{"SpellDeselected/not in combat", acSpellDesel, notInCombat, nil},

	{"PreviewDone/not in combat", acPreviewDone, notInCombat, nil},
	{"PreviewDone/paused", acPreviewDone, paused, nil},
	{"PreviewDone/not preview", acPreviewDone, inCommand, nil},

	{"DieLockToggled/not in combat", acLockToggled, notInCombat, nil},
	{"DieLockToggled/paused", acLockToggled, paused, nil},
	{"DieLockToggled/not player command", acLockToggled, inPreview, nil},
	{"DieLockToggled/enemy unit", acLockToggled, noChange, model.DieLockToggled{UnitID: "e1"}},

	{"RerollRequested/not in combat", acReroll, notInCombat, nil},
	{"RerollRequested/not player command", acReroll, inPreview, nil},
	{"RerollRequested/no rerolls", acReroll, noRerolls, nil},

	{"RerollClicked/not in combat", acRerollClick, notInCombat, nil},
	{"RerollClicked/paused", acRerollClick, paused, nil},
	{"RerollClicked/not player command", acRerollClick, inPreview, nil},
	{"RerollClicked/no rerolls", acRerollClick, noRerolls, nil},
	{"RerollClicked/all locked", acRerollClick, func(m *Model) { setLocked(m, "A", true); setLocked(m, "H", true) }, nil},
	{"RerollClicked/end turn pending", acRerollClick, func(m *Model) { m.Combat.EndTurnConfirmPending = true }, nil},
	// The end-turn y/n prompt is modal: only Y/N, pause and abandon get through.
	{"DieLockToggled/end turn pending", acLockToggled, endTurnPending, nil},
	{"DieSelected/end turn pending", acSelected, endTurnPending, nil},
	{"DieDeselected/end turn pending", acDeselected, endTurnPending, nil},
	{"DiceActivated attack/end turn pending", acAttack, endTurnPending, nil},
	{"DiceActivated heal/end turn pending", acHeal, endTurnPending, nil},
	{"UndoRequested/end turn pending", acUndo, endTurnPending, nil},
	{"DieUnlocked/end turn pending", acUnlocked, endTurnPending, nil},
	{"DieUnlocked/partly used", acUnlocked, usedOnce, nil},
	{"DieLockToggled/unlock a partly used die", acLockOff, usedOnce, nil},
	{"UnlockAllDiceRequested/end turn pending", acUnlockAll, endTurnPending, nil},
	{"AllDiceLocked/end turn pending", acAllLocked, endTurnPending, nil},

	{"FightWon/not in combat", acFightWon, notInCombat, nil},

	{"HealthSet/combat unit between fights", acHealthSet, notInCombat, nil},
	{"HealthSet/no health", acHealthSet, func(m *Model) {
		m.Combat.PlayerUnits = DeepCopyUnits(m.Combat.PlayerUnits)
		delete(m.Combat.PlayerUnits[1].Attributes, "health") // H
	}, model.HealthSet{UnitID: "H", HP: 7}},
	{"HealthSet/unknown unit", acHealthSet, noChange, model.HealthSet{UnitID: "zz", HP: 7}},
	{"HealthSet/dead unit", acHealthSet, func(m *Model) { m.Combat.PlayerUnits = withHealth(m.Combat.PlayerUnits, "A", 0) }, nil},
	{"ItemGranted/unknown item", acItemGranted, noChange, model.ItemGranted{ItemID: "nope"}},
	{"ItemGranted/on title", acItemGranted, onTitle, nil},
	{"ItemGranted/hub unknown item", accepted{hubModel, model.ItemGranted{ItemID: "a_item"}}, noChange, model.ItemGranted{ItemID: "nope"}},
	{"ItemGranted/results screen", accepted{hubModel, model.ItemGranted{ItemID: "a_item"}}, func(m *Model) { m.Phase = model.PhaseExpeditionEnded }, nil},
	{"ItemGranted/campaign won", acItemGranted, campaignWon, nil},
	{"ItemGranted/combat unknown item", acItemInCombat, noChange, model.ItemGranted{ItemID: "nope"}},

	{"DieSelected/not player command", acSelected, inPreview, nil},
	{"DieSelected/no rolled die", acSelected, func(m *Model) {
		m.Combat.RolledDice = map[string]entity.RolledDie{"H": m.Combat.RolledDice["H"]}
	}, nil},
	{"DieSelected/already activated", acSelected, activatedA, nil},

	{"DieDeselected/not in combat", acDeselected, notInCombat, nil},
	{"DieDeselected/paused", acDeselected, paused, nil},

	{"CantripsFired/not player command", acCantrips, inPreview, nil},
	{"CantripsFired/not in combat", acCantrips, notInCombat, nil},
	{"CantripsFired/initial not in the preview", acInitialCantrips, inCommand, nil},
	{"DiceActivated/not player command", acAttack, inPreview, nil},
	{"DiceActivated/source not selected", acAttack, func(m *Model) { m.Combat.SelectedUnitID = "H" }, nil},
	{"DiceActivated/source has no rolled die", acAttack, func(m *Model) {
		m.Combat.RolledDice = map[string]entity.RolledDie{"H": m.Combat.RolledDice["H"]}
	}, nil},
	{"DiceActivated/uses spent", acAttack, func(m *Model) {
		setFaceKeywords(m, "A", entity.KeywordDoubleUse)
		rd := m.Combat.RolledDice["A"]
		rd.Uses, rd.Fired = 2, true
		m.Combat.RolledDice["A"] = rd
	}, nil},
	{"DiceActivated/unknown target", acAttack, noChange, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "nobody", Timestamp: 1}},
	{"DiceActivated/enemy target without damage die", acAttack, func(m *Model) { setDieType(m, "A", entity.DieHeal) }, nil},
	{"DiceActivated/friendly target without heal or shield die", acHeal, func(m *Model) { setDieType(m, "H", entity.DieDamage) }, nil},
	{"DiceActivated/not an eliminate target", acEliminate, noChange, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1}},
	{"DiceActivated/dead source", acAttack, func(m *Model) { m.Combat.PlayerUnits[0] = setHealth(m.Combat.PlayerUnits[0], 0) }, nil},
	{"DiceActivated/zero pips", acAttack, func(m *Model) { setFaceValue(m, "A", 0) }, nil},
	{"DieLockToggled/sticky die", acLockOff, func(m *Model) { setFaceKeywords(m, "A", entity.KeywordSticky) }, nil},
	{"DieUnlocked/sticky die", acUnlocked, func(m *Model) { setFaceKeywords(m, "A", entity.KeywordSticky) }, nil},
	{"EndTurnRequested/mandatory unused", acEndTurn, func(m *Model) { setFaceKeywords(m, "A", entity.KeywordMandatory) }, nil},
	{"EndTurnConfirmed/mandatory unused", acEndConfirmed, func(m *Model) { setFaceKeywords(m, "A", entity.KeywordMandatory) }, nil},
	{"DiceActivated/dead friendly target", acHeal, func(m *Model) { m.Combat.PlayerUnits[0] = setHealth(m.Combat.PlayerUnits[0], 0) }, nil},

	{"PlayerCommandDone/not player command", acCommandDone, inPreview, nil},

	{"AllDiceLocked/not in combat", acAllLocked, notInCombat, nil},
	{"AllDiceLocked/paused", acAllLocked, paused, nil},
	{"AllDiceLocked/not player command", acAllLocked, inPreview, nil},

	{"EndTurnRequested/not in combat", acEndTurn, notInCombat, nil},
	{"EndTurnRequested/paused", acEndTurn, paused, nil},
	{"EndTurnRequested/not player command", acEndTurn, inPreview, nil},
	{"EndTurnRequested/dice not all locked", acEndTurn, unlockA, nil},

	{"EndTurnConfirmed/no prompt", acEndConfirmed, noConfirmPending, nil},
	{"EndTurnCanceled/no prompt", acEndCanceled, noConfirmPending, nil},

	{"ExecutionComplete/not round end", acExecComplete, inCommand, nil},
	{"ExecutionComplete/execution, before the upkeep", acExecComplete, inExecution, nil},
	{"RoundEnded/not round end", acRoundEnded, inExecution, nil},
	{"UpkeepResolved/not execution", acUpkeep, inCommand, nil},
	{"UpkeepResolved/combat resolved", acUpkeep, func(m *Model) { m.Combat.Phase = model.CombatResolved }, nil},
	{"UpkeepResolved/not in combat", acUpkeep, notInCombat, nil},

	{"UndoRequested/not in combat", acUndo, notInCombat, nil},
	{"UndoRequested/paused", acUndo, paused, nil},
	{"UndoRequested/not player command", acUndo, inPreview, nil},
	{"UndoRequested/nothing to undo", acUndo, func(m *Model) { m.UndoLog = nil }, nil},

	{"DieUnlocked/not player command", acUnlocked, inPreview, nil},
	{"DieUnlocked/no rerolls", acUnlocked, noRerolls, nil},
	{"DieUnlocked/no rolled die", acUnlocked, func(m *Model) {
		m.Combat.RolledDice = map[string]entity.RolledDie{"H": m.Combat.RolledDice["H"]}
	}, nil},
	{"DieUnlocked/not locked", acUnlocked, unlockA, nil},
	{"DieUnlocked/already activated", acUnlocked, activatedA, nil},

	{"UnlockAllDiceRequested/not in combat", acUnlockAll, notInCombat, nil},
	{"UnlockAllDiceRequested/paused", acUnlockAll, paused, nil},
	{"UnlockAllDiceRequested/not player command", acUnlockAll, inPreview, nil},
	{"UnlockAllDiceRequested/no rerolls", acUnlockAll, noRerolls, nil},

	{"ExecutionAdvanceClicked/not execution", acExecAdvance, inCommand, nil},
	{"RoundEndClicked/not round end", acRoundEndClick, inExecution, nil},

	{"MenuOpened/menu open", acMenuOpened, paused, nil},
	{"MenuOpened/confirm up", acMenuOpened, func(m *Model) { m.Menu.Confirm = model.ConfirmAbandon }, nil},
	{"MenuOpened/end-turn pending", acMenuOpened, endTurnPending, nil},
	{"MenuOpened/combat resolved", acMenuOpened, func(m *Model) { m.Combat.Phase = model.CombatResolved }, nil},
	{"MenuOpened/item drag", accepted{itemModel, model.MenuOpened{}}, dragActive, nil},
	{"MenuClosed/menu closed", acMenuClosed, func(m *Model) { m.Menu.Open = false }, nil},
	{"MenuClosed/confirm up", acMenuClosed, func(m *Model) { m.Menu.Confirm = model.ConfirmAbandon }, nil},
	{"MenuNavigated/menu closed", acMenuNav, func(m *Model) { m.Menu.Open = false }, nil},
	{"MenuNavigated/confirm up", acMenuNav, func(m *Model) { m.Menu.Confirm = model.ConfirmAbandon }, nil},
	{"AbandonRequested/menu closed", acAbandonAsked, func(m *Model) { m.Menu.Open = false }, nil},
	{"AbandonRequested/boss reward", accepted{menuOpen(interReward, model.MenuRowAbandon), model.AbandonRequested{}}, func(m *Model) { m.FightNumber = 2 }, nil},
	{"AbandonRequested/no expedition", acAbandonAsked, func(m *Model) { m.Campaign.HasSnapshot = false }, nil},
	{"AbandonRequested/confirm up", acAbandonAsked, func(m *Model) { m.Menu.Confirm = model.ConfirmAbandon }, nil},
	{"ConfirmCanceled/no confirm", acConfirmCancel, func(m *Model) { m.Menu.Confirm = model.ConfirmNone }, nil},
	{"NewCampaignRequested/not on title", acNewCampaign, func(m *Model) { m.Phase = model.PhaseHub }, nil},
	{"NewCampaignRequested/confirm up", acNewCampaign, func(m *Model) { m.Menu.Confirm = model.ConfirmNewCampaign }, nil},
	{"NewCampaignRequested/menu open", acNewCampaign, paused, nil},
	{"DieLockToggled/confirm up", acLockToggled, func(m *Model) { m.Menu.Confirm = model.ConfirmAbandon }, nil},

	{"RewardOptionsDrawn/not inter-combat", acRewardsDrawn, inCombatPhase, nil},
	{"RewardOptionsDrawn/fight choice", acRewardsDrawn, func(m *Model) { m.ChoiceType = model.ChoiceFight }, nil},
	{"NextFightDrawn/not inter-combat", acNextFight, inCombatPhase, nil},
	{"NextFightDrawn/not fight choice", acNextFight, func(m *Model) { m.ChoiceType = model.ChoiceReward }, nil},

	{"ChoiceSelected/not inter-combat", acChoice, inCombatPhase, nil},
	{"ChoiceSelected/drag active", acChoice, dragActive, nil},
	{"ChoiceSelected/fight card without next fight", acFightCard, func(m *Model) { m.HasNextFight = false }, nil},
	{"ChoiceSelected/fight card index 1", acFightCard, noChange, model.ChoiceSelected{Index: 1}},

	{"CampaignStarted/not on title", acCampaignStarted, inCombatPhase, nil},
	{"ExpeditionAbandoned/on title", acAbandoned, onTitle, nil},
	{"ExpeditionAbandoned/campaign won", acAbandoned, campaignWon, nil},
	{"ExpeditionAbandoned/in hub", acAbandoned, func(m *Model) { m.Phase = model.PhaseHub }, nil},
	{"ExpeditionAbandoned/no confirm", acAbandoned, func(m *Model) { m.Menu.Confirm = model.ConfirmNone }, nil},
	{"ExpeditionAbandoned/no expedition", acAbandoned, func(m *Model) { m.Campaign.HasSnapshot = false }, nil},
	{"ExpeditionAbandoned/boss reward screen", acAbandonBetween, func(m *Model) { m.FightNumber = 2 }, nil},
	{"TitleReturned/not campaign won", acTitle, inCombatPhase, nil},

	{"CampaignResumed/not on title", acCampaignResumed, inCombatPhase, nil},
	{"CampaignResumed/invalid save", acCampaignResumed, noChange, model.CampaignResumed{Data: []byte("{"), Content: testContent()}},
	{"ZoneSelected/not in hub", acZone, inCombatPhase, nil},
	{"ZoneSelected/unknown zone", acZone, noChange, model.ZoneSelected{ZoneID: "nope"}},
	{"ZoneSelected/locked zone", acZone, noChange, model.ZoneSelected{ZoneID: "z2"}},
	{"ZoneSelected/drag active", acZone, dragActive, nil},
	{"CampaignLeft/menu closed", acCampaignLeft, func(m *Model) { m.Menu.Open = false }, nil},
	{"CampaignLeft/on victory", acCampaignLeft, campaignWon, nil},
	{"CampaignLeft/confirm up", acCampaignLeft, func(m *Model) { m.Menu.Confirm = model.ConfirmAbandon }, nil},
	{"ResultsClosed/not results", acResultsClosed, func(m *Model) { m.Phase = model.PhaseHub }, nil},
	{"CombatEnded/not in combat", acCombatEnded, notInCombat, nil},
	{"CombatStarted/on title", acCombatStart, onTitle, nil},
	{"CombatStarted/in combat", acCombatStart, inCombatPhase, nil},
	{"RoundStarted/on title", acRoundStart, onTitle, nil},
	{"RoundStarted/between fights", acRoundStart, notInCombat, nil},
	{"AITargetsComputed/on title", acAITargets, onTitle, nil},
	{"AITargetsComputed/between fights", acAITargets, notInCombat, nil},

	{"ItemDragStarted/not inter-combat", acDragStart, inCombatPhase, nil},
	{"ItemDragStarted/drag active", acDragStart, dragActive, nil},
	{"ItemDragStarted/none origin", acDragStart, noChange, model.ItemDragStarted{From: model.ItemLoc{Kind: model.ItemLocNone}}},
	{"ItemDragStarted/unknown kind", acDragStart, noChange, model.ItemDragStarted{From: model.ItemLoc{Kind: "shelf"}}},
	{"ItemDragStarted/bag index out of range", acDragStart, noChange, model.ItemDragStarted{From: bagAt(2)}},
	{"ItemDragStarted/negative bag index", acDragStart, noChange, model.ItemDragStarted{From: bagAt(-1)}},
	{"ItemDragStarted/unknown unit", acDragStart, noChange, model.ItemDragStarted{From: slot("ghost", 0)}},
	{"ItemDragStarted/slot out of range", acDragStart, noChange, model.ItemDragStarted{From: slot("player_1", 2)}},
	{"ItemDragStarted/empty slot", acDragStart, noChange, model.ItemDragStarted{From: slot("player_1", 1)}},
	{"ItemDropped/not inter-combat", acDrop, inCombatPhase, nil},
	{"ItemDropped/no drag", acDrop, noDrag, nil},
	{"ItemDropped/unknown kind", acDrop, noChange, model.ItemDropped{To: model.ItemLoc{Kind: "shelf"}}},
	{"ItemDropped/unknown unit", acDrop, noChange, model.ItemDropped{To: slot("ghost", 0)}},
	{"ItemDropped/slot out of range", acDrop, noChange, model.ItemDropped{To: slot("player_2", -1)}},
	{"ItemDragCancelled/not inter-combat", acDragCancel, inCombatPhase, nil},
	{"ItemDragCancelled/no drag", acDragCancel, func(m *Model) { m.ItemDrag.Active = false }, nil},

	{"SettingValueCycled/menu closed", acSettingCycle, func(m *Model) { m.Menu.Open = false }, nil},
	{"SettingValueCycled/action row", acSettingCycle, func(m *Model) { m.Menu.Cursor = 4 }, nil},
}

func TestUpdateGuards(t *testing.T) {
	for _, gc := range guardCases {
		t.Run(gc.name, func(t *testing.T) {
			msg := gc.brokenMsg
			if msg == nil {
				msg = gc.ac.msg
			}
			assertGuard(t, gc.ac, with(gc.ac.build, gc.breakModel), msg)
		})
	}
}

// assertGuard checks ac is accepted (the control: without it a rejection
// test can pass because an earlier guard fired), then that broken() is
// rejected on msg: Update returns the Model unchanged and no Cmd.
func assertGuard(t *testing.T, ac accepted, broken func() Model, msg model.Msg) {
	t.Helper()
	if got, cmd := ac.build().Update(ac.msg); cmd == nil && reflect.DeepEqual(got, ac.build()) {
		t.Fatalf("control: fixture rejects %T, so the guard under test is unreachable", ac.msg)
	}
	got, cmd := broken().Update(msg)
	if cmd != nil {
		t.Errorf("Update returned a Cmd, want %T rejected", msg)
	}
	if !reflect.DeepEqual(got, broken()) {
		t.Errorf("Update changed the Model, want %T rejected", msg)
	}
}

// ===== Guards below Update =====

func TestApplyCombatEnd_NoVictorIsNoop(t *testing.T) {
	m := commandModel()
	if _, cmd := with(commandModel, func(m *Model) {
		m.Combat.EnemyUnits[0] = setHealth(m.Combat.EnemyUnits[0], 0) // e1, the only enemy
	})().applyCombatEnd(); cmd == nil {
		t.Fatal("control: dead last enemy did not end combat")
	}
	got, cmd := m.applyCombatEnd()
	if cmd != nil || !reflect.DeepEqual(got, commandModel()) {
		t.Error("applyCombatEnd with units alive on both sides changed the Model or returned a Cmd")
	}
}

func TestPreviewDone_UsableDieWaitsForPlayer(t *testing.T) {
	allUsed := with(acPreviewDone.build, func(m *Model) {
		m.Combat.ActivatedDice = map[string]bool{"A": true, "H": true}
	})
	if _, cmd := allUsed().Update(model.PreviewDone{}); cmd == nil {
		t.Fatal("control: no usable dice did not auto-advance")
	}
	if _, cmd := acPreviewDone.build().Update(model.PreviewDone{}); cmd != nil {
		t.Error("PreviewDone auto-advanced with an unused usable die")
	}
}

// hubSave is hubModel's save file.
func hubSave() []byte {
	data, err := hubModel().EncodeSave()
	if err != nil {
		panic(err)
	}
	return data
}

func usedOnce(m *Model) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	rd := m.Combat.RolledDice["A"]
	rd.Uses = 1
	m.Combat.RolledDice["A"] = rd
}
