package tea

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/model"
)

// hubModel is a fresh campaign of testContent in the hub: nothing cleared,
// so only z1 is open.
func hubModel() Model {
	m, _ := titleModel().Update(model.CampaignStarted{Seed: 11, Content: testContent(), Roster: damagedRoster()})
	return m
}

// resultsModel is hubModel on the results screen.
func resultsModel() Model {
	m := hubModel()
	m.Phase = model.PhaseExpeditionEnded
	return m
}

// bossRewardModel is interModel on the reward screen after z1's boss (fight 2 of 2).
func bossRewardModel() Model {
	m := interModel(model.ChoiceReward)
	m.FightNumber = 2
	return m
}

func TestCampaignStarted_EntersHub(t *testing.T) {
	m, cmd := titleModel().Update(model.CampaignStarted{Seed: 3, Content: testContent(), Roster: damagedRoster()})
	if m.Phase != model.PhaseHub || cmd != nil {
		t.Fatalf("phase %d cmd %v, want the hub and no Cmd", m.Phase, cmd != nil)
	}
	if m.Campaign.Cleared == nil || len(m.Campaign.Cleared) != 0 || m.Campaign.Expeditions != 0 {
		t.Errorf("campaign = %+v, want nothing cleared and no expeditions", m.Campaign)
	}
	if m.Seed != 3 || len(m.PlayerRoster) != 2 || len(m.Content.Encounters) != 5 {
		t.Error("CampaignStarted must store seed, roster and content")
	}
	for _, u := range m.PlayerRoster {
		if slots, ok := m.Equipped[u.ID]; !ok || slots != [2]string{} {
			t.Errorf("%s slots = %v (%v), want an empty pair", u.ID, slots, ok)
		}
	}
}

func TestZoneSelected_StartsExpedition(t *testing.T) {
	h := hubModel()
	m, cmd := h.Update(model.ZoneSelected{ZoneID: "z1"})
	if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceFight || m.FightNumber != 0 || m.DrawCounter != 1 {
		t.Fatalf("phase %d choice %d fight %d draw %d, want fight 1's card pending", m.Phase, m.ChoiceType, m.FightNumber, m.DrawCounter)
	}
	c := m.Campaign
	if c.Expeditions != 1 || c.ZoneID != "z1" || !c.HasSnapshot || c.Replay {
		t.Errorf("campaign = %+v, want expedition 1 into z1, not a replay", c)
	}
	if !reflect.DeepEqual(c.Snapshot.Roster, h.PlayerRoster) || !reflect.DeepEqual(c.Snapshot.Equipped, h.Equipped) {
		t.Error("the snapshot must hold the party that left the hub")
	}
	if f := nextFight(t, cmd); f.Fight != 1 || f.Fights != 2 || f.Boss || f.ZoneName != "Zone One" {
		t.Errorf("first card = %+v, want fight 1 of 2 in Zone One", f)
	}
}

// P4: the snapshot shares nothing with the live party.
func TestZoneSelected_SnapshotNotShared(t *testing.T) {
	h := hubModel()
	h.Bag = []string{"a_item"}
	m, _ := h.Update(model.ZoneSelected{ZoneID: "z1"})
	m.Bag[0] = "x"
	m.Equipped["player_1"] = [2]string{"x", ""}
	m.PlayerRoster[0].TemplateID = "x"
	s := m.Campaign.Snapshot
	if s.Bag[0] != "a_item" || s.Equipped["player_1"][0] != "" || s.Roster[0].TemplateID == "x" {
		t.Errorf("snapshot %+v shares memory with the live party", s)
	}
}

func TestZoneSelected_ReplayFlag(t *testing.T) {
	h := hubModel()
	h.Campaign.Cleared = map[string]bool{"z1": true}
	if m, _ := h.Update(model.ZoneSelected{ZoneID: "z1"}); !m.Campaign.Replay {
		t.Error("an expedition into a cleared zone must be a replay")
	}
}

func TestFightLabel(t *testing.T) {
	c := testContent()
	for _, tc := range []struct {
		zone string
		n    int
		want string
	}{
		{"z1", 2, "Fight 2/2 — Zone One"},
		{"z1", 3, ""},
		{"z1", 0, ""},
		{"nope", 1, ""},
	} {
		if got := FightLabel(c, tc.zone, tc.n); got != tc.want {
			t.Errorf("FightLabel(%s, %d) = %q, want %q", tc.zone, tc.n, got, tc.want)
		}
	}
}

func TestDrawNextFight_BossIsZoneLast(t *testing.T) {
	f, ok := DrawNextFight(testContent(), 11, "z1", 2, 1, "")().(model.NextFightDrawn)
	if !ok || !f.Fight.Boss || f.Fight.EncounterID != "z1_boss" || f.Fight.Fights != 2 {
		t.Errorf("fight 2 of z1 = %+v, want the z1 boss", f.Fight)
	}
	if msg := DrawNextFight(testContent(), 11, "z1", 3, 1, "")(); msg != nil {
		t.Errorf("fight 3 of a 2-fight zone = %#v, want nil", msg)
	}
	if msg := DrawNextFight(testContent(), 11, "nope", 1, 1, "")(); msg != nil {
		t.Errorf("unknown zone = %#v, want nil", msg)
	}
}

func TestRewardDueAfter(t *testing.T) {
	for _, tc := range []struct {
		fight, fights int
		replay        bool
		want          RewardDue
	}{
		{1, 4, false, DueLevelUp},
		{2, 4, false, DueItems},
		{3, 4, false, DueLevelUp},
		{4, 4, false, DueItems},
		{1, 4, true, DueNone},
		{2, 4, true, DueItemsOnly},
		{3, 4, true, DueNone},
		{4, 4, true, DueItemsOnly},
		{1, 1, false, DueItems},
		{1, 1, true, DueItemsOnly},
	} {
		if got := RewardDueAfter(tc.fight, tc.fights, tc.replay); got != tc.want {
			t.Errorf("RewardDueAfter(%d, %d, %v) = %d, want %d", tc.fight, tc.fights, tc.replay, got, tc.want)
		}
	}
}

// Review Focus 2: a replay's item reward never falls back to a level-up.
func TestDrawRewardOptions_ItemsOnlyNeverLevelsUp(t *testing.T) {
	c := lineContent()
	c.Items = nil
	roster := lineRoster(c, "alpha", "beta")
	if kinds := optionKinds(DrawRewardOptions(c, 1, roster, DueItemsOnly, 2, 1)()); len(kinds) != 0 {
		t.Errorf("DueItemsOnly with no items = %v, want no options", kinds)
	}
	kinds := optionKinds(DrawRewardOptions(c, 1, roster, DueItems, 2, 1)())
	if len(kinds) == 0 || slices.ContainsFunc(kinds, func(k string) bool { return k != model.KindLevelUp }) {
		t.Errorf("DueItems with no items = %v, want the level-up fallback", kinds)
	}
}

// Review Focus 3: each expedition rolls differently.
func TestExpeditionSeed_PerExpedition(t *testing.T) {
	m := Model{Seed: 11, FightNumber: 3, Campaign: model.Campaign{Expeditions: 2}}
	if want := int64(11 + 2*15_485_863 + 3*1_000_003); m.FightSeed() != want {
		t.Errorf("FightSeed = %d, want %d", m.FightSeed(), want)
	}
	other := m
	other.Campaign.Expeditions = 1
	if other.FightSeed() == m.FightSeed() || other.ExpeditionSeed() == m.ExpeditionSeed() {
		t.Error("expeditions 1 and 2 share a seed")
	}
}

func TestReplay_SkipsLevelUpScreen(t *testing.T) {
	m := combatModel(1)
	m.Campaign.Replay = true
	m, cmd := m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceFight {
		t.Fatalf("phase %d choice %d, want the fight card with no reward screen", m.Phase, m.ChoiceType)
	}
	if f := nextFight(t, cmd); f.Fight != 2 {
		t.Errorf("next card = fight %d, want 2", f.Fight)
	}
}

func TestBossWin_ItemRewardThenCleared(t *testing.T) {
	m := combatModel(2)
	m.CurrentEncounterID = "z1_boss"
	m, _ = m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceReward {
		t.Fatalf("phase %d choice %d, want the boss's reward screen", m.Phase, m.ChoiceType)
	}
	m, _ = m.Update(model.RewardOptionsDrawn{Options: []model.RewardOption{{Kind: model.KindItem, ItemID: "a_item", Label: "A"}}})
	m, cmd := m.Update(model.ChoiceSelected{Index: 0})
	if m.Phase != model.PhaseExpeditionEnded || cmd != nil {
		t.Fatalf("phase %d cmd %v, want the results screen", m.Phase, cmd != nil)
	}
	want := model.ExpeditionResult{Outcome: model.OutcomeCleared, ZoneID: "z1", Fight: 2, Unlocked: []string{"z2"}, Items: []string{"a_item"}}
	if !reflect.DeepEqual(m.Expedition, want) {
		t.Errorf("result = %+v, want %+v", m.Expedition, want)
	}
	if !m.Campaign.Cleared["z1"] || m.Campaign.HasSnapshot {
		t.Errorf("campaign = %+v, want z1 cleared and no snapshot", m.Campaign)
	}
	if !slices.Contains(m.Bag, "a_item") {
		t.Errorf("Bag = %v, want the boss's item kept", m.Bag)
	}
}

func TestBossReward_EmptyEndsCleared(t *testing.T) {
	m, cmd := bossRewardModel().Update(model.RewardOptionsDrawn{})
	if m.Phase != model.PhaseExpeditionEnded || m.Expedition.Outcome != model.OutcomeCleared || cmd != nil {
		t.Errorf("phase %d outcome %d, want a cleared expedition", m.Phase, m.Expedition.Outcome)
	}
}

func TestFinalZoneBossWin_WinsCampaign(t *testing.T) {
	m := combatModel(2)
	m.Campaign.ZoneID = "z2"
	m.Campaign.Cleared = map[string]bool{"z1": true}
	m.CurrentEncounterID = "z2_boss"
	m, cmd := m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if m.Phase != model.PhaseCampaignWon || cmd != nil {
		t.Fatalf("phase %d cmd %v, want the victory screen and no Cmd", m.Phase, cmd != nil)
	}
	if !m.Campaign.Cleared["z2"] || m.Campaign.HasSnapshot {
		t.Errorf("campaign = %+v, want z2 cleared and no snapshot", m.Campaign)
	}
}

// Review Focus 1: a defeat after a level-up and item moves restores the
// party exactly, at full HP.
func TestDefeat_RestoresSnapshotAndHeals(t *testing.T) {
	h := hubModel()
	h.Bag = []string{"a_item"}
	m, _ := h.Update(model.ZoneSelected{ZoneID: "z1"})
	snap := m.Campaign.Snapshot
	oldTemplate := m.PlayerRoster[0].TemplateID

	m.PlayerRoster = DeepCopyUnits(m.PlayerRoster)
	m.PlayerRoster[0].TemplateID = "orc"
	m.Equipped = map[string][2]string{"player_1": {"a_item", ""}, "player_2": {"", ""}}
	m.Bag = []string{"b_item"}
	m.DiedLastFight = map[string]bool{"player_1": true}
	m.Phase, m.FightNumber, m.CurrentEncounterID = model.PhaseCombat, 1, "z1_a"
	m.Combat.PlayerUnits = DeepCopyUnits(m.PlayerRoster)

	m, cmd := m.Update(model.CombatEnded{Victor: model.VictorEnemy})
	if m.Phase != model.PhaseExpeditionEnded || cmd != nil {
		t.Fatalf("phase %d cmd %v, want the results screen", m.Phase, cmd != nil)
	}
	want := model.ExpeditionResult{
		Outcome: model.OutcomeDefeated, ZoneID: "z1", Fight: 1, LostTo: "Goblin Pair",
		LevelUps: []model.LevelUpChange{{UnitID: "player_1", From: oldTemplate, To: "orc"}},
		Items:    []string{"b_item"},
	}
	if !reflect.DeepEqual(m.Expedition, want) {
		t.Errorf("result = %+v,\nwant %+v", m.Expedition, want)
	}
	if !reflect.DeepEqual(m.Bag, snap.Bag) || !reflect.DeepEqual(m.Equipped, snap.Equipped) {
		t.Errorf("bag %v equipped %v, want the snapshot's %v %v", m.Bag, m.Equipped, snap.Bag, snap.Equipped)
	}
	for i, u := range m.PlayerRoster {
		if u.TemplateID != snap.Roster[i].TemplateID {
			t.Errorf("%s is %s, want %s", u.ID, u.TemplateID, snap.Roster[i].TemplateID)
		}
		if health(u) != u.Attributes["max_health"].Base {
			t.Errorf("%s HP %d, want full %d", u.ID, health(u), u.Attributes["max_health"].Base)
		}
	}
	if m.DiedLastFight != nil || m.Campaign.Expeditions != 1 || len(m.Campaign.Cleared) != 0 || m.Campaign.HasSnapshot {
		t.Errorf("died %v campaign %+v, want nil, 1 expedition, nothing cleared, no snapshot", m.DiedLastFight, m.Campaign)
	}
}

func TestAbandon_EndsAsAbandoned(t *testing.T) {
	for _, m := range []Model{combatModel(1), interModel(model.ChoiceFight)} {
		m.Bag = []string{"c_item"}
		m.Menu = model.Menu{Open: true, Confirm: model.ConfirmAbandon}
		got, cmd := m.Update(model.ExpeditionAbandoned{})
		if got.Phase != model.PhaseExpeditionEnded || got.Expedition.Outcome != model.OutcomeAbandoned || cmd != nil {
			t.Errorf("from phase %d: phase %d outcome %d, want an abandoned expedition", m.Phase, got.Phase, got.Expedition.Outcome)
		}
		if len(got.Bag) != 0 || !reflect.DeepEqual(got.Expedition.Items, []string{"c_item"}) {
			t.Errorf("from phase %d: bag %v items %v, want the c_item undone", m.Phase, got.Bag, got.Expedition.Items)
		}
	}
}

func TestResultsClosed_ReturnsToHub(t *testing.T) {
	m := resultsModel()
	m.Expedition = model.ExpeditionResult{Outcome: model.OutcomeCleared, ZoneID: "z1"}
	m, cmd := m.Update(model.ResultsClosed{})
	if m.Phase != model.PhaseHub || !reflect.DeepEqual(m.Expedition, model.ExpeditionResult{}) || cmd != nil {
		t.Errorf("phase %d result %+v, want the hub and no result", m.Phase, m.Expedition)
	}
}

func TestCampaignLeft_FreshTitle(t *testing.T) {
	if got, _ := menuOpen(hubModel, model.MenuRowQuitToTitle)().Update(model.CampaignLeft{}); !reflect.DeepEqual(got, titleModel()) {
		t.Errorf("got %+v, want a fresh title model", got)
	}
}

func TestTitleReturned_AfterWinFreshTitle(t *testing.T) {
	m := combatModel(2)
	m.Settings = vsync
	m.Campaign.ZoneID = "z2"
	m, _ = m.Update(model.CombatEnded{Victor: model.VictorPlayer})
	if got, _ := m.Update(model.TitleReturned{}); !reflect.DeepEqual(got, titleModel()) {
		t.Errorf("got %+v, want a fresh title model", got)
	}
}

func TestItemDrag_InHub(t *testing.T) {
	m := hubModel()
	m.Bag = []string{"a_item"}
	m, _ = m.Update(model.ItemDragStarted{From: bagAt(0)})
	m, _ = m.Update(model.ItemDropped{To: slot("player_1", 0)})
	if m.Equipped["player_1"][0] != "a_item" || len(m.Bag) != 0 {
		t.Errorf("equipped %v bag %v, want a_item in player_1's slot 0", m.Equipped, m.Bag)
	}
}

// Review Focus 3: the same seed and choices give the same campaign.
func TestCampaign_Deterministic(t *testing.T) {
	play := func() Model {
		r := NewRuntime(titleModel())
		r.dispatch(model.CampaignStarted{Seed: 5, Content: testContent(), Roster: damagedRoster()})
		r.dispatch(model.ZoneSelected{ZoneID: "z1"})
		for range 2 {
			r.dispatch(model.ChoiceSelected{Index: 0})
			r.dispatch(model.CombatEnded{Victor: model.VictorPlayer})
			r.dispatch(model.ChoiceSelected{Index: 0})
		}
		return r.model
	}
	a, b := play(), play()
	if a.Phase != model.PhaseExpeditionEnded {
		t.Fatalf("phase %d, want z1 cleared", a.Phase)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("the same campaign played twice diverged")
	}
}

func TestModel_JSONMarshal_MidExpedition(t *testing.T) {
	m := interModel(model.ChoiceFight)
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("json.Marshal(model): %v", err)
	}
	var back struct{ Campaign model.Campaign }
	if err := json.Unmarshal(data, &back); err != nil || !reflect.DeepEqual(back.Campaign, m.Campaign) {
		t.Errorf("campaign round trip = %+v (%v), want %+v", back.Campaign, err, m.Campaign)
	}
}

// TestCampaignLoop_RealContent drives the shipped templates through the
// Runtime the way the app does: clear Borderlands, winning every fight, and
// check the cards, the reward screens and what clearing it opens.
func TestCampaignLoop_RealContent(t *testing.T) {
	content := realContent(t)
	roster, err := StartingRoster(content)
	if err != nil {
		t.Fatal(err)
	}
	r := NewRuntime(Model{Version: 1, Phase: model.PhaseMenu})
	r.dispatch(model.CampaignStarted{Seed: 21, Content: content, Roster: roster})
	r.dispatch(model.ZoneSelected{ZoneID: "marches"})
	for n := 1; n <= 4; n++ {
		if r.model.Phase != model.PhaseInterCombat || !r.model.HasNextFight {
			t.Fatalf("fight %d: no fight card (phase %d)", n, r.model.Phase)
		}
		card := r.model.NextFight
		if card.Fight != n || card.Fights != 4 || card.Boss != (n == 4) || card.ZoneName != "Borderlands" {
			t.Fatalf("fight %d card = %+v", n, card)
		}
		r.dispatch(model.ChoiceSelected{Index: 0})
		r.dispatch(model.CombatEnded{Victor: model.VictorPlayer})
		if r.model.ChoiceType != model.ChoiceReward || len(r.model.RewardOptions) == 0 {
			t.Fatalf("after fight %d: choice=%d options=%d, want a reward screen", n, r.model.ChoiceType, len(r.model.RewardOptions))
		}
		want := model.KindItem
		if n%2 == 1 {
			want = model.KindLevelUp
		}
		if got := r.model.RewardOptions[0].Kind; got != want {
			t.Fatalf("after fight %d: reward kind %s, want %s", n, got, want)
		}
		r.dispatch(model.ChoiceSelected{Index: 0})
	}
	if r.model.Phase != model.PhaseExpeditionEnded || !reflect.DeepEqual(r.model.Expedition.Unlocked, []string{"barrows", "mire"}) {
		t.Fatalf("phase %d result %+v, want Borderlands cleared opening barrows and mire", r.model.Phase, r.model.Expedition)
	}
	if n := len(r.model.Expedition.LevelUps); n != 2 {
		t.Errorf("level-ups gained = %d, want 2 (after fights 1 and 3)", n)
	}
	r.dispatch(model.ResultsClosed{})
	for zone, want := range map[string]bool{"marches": true, "barrows": true, "mire": true, "peaks": false, "keep": false} {
		if got := Accepts(r.model, model.ZoneSelected{ZoneID: zone}); got != want {
			t.Errorf("ZoneSelected %s accepted = %v, want %v", zone, got, want)
		}
	}
}

func actionLabels(m Model) map[string]Category {
	out := map[string]Category{}
	for _, a := range Actions(m, 0) {
		out[a.Label()] = a.Category()
	}
	return out
}

func TestActions_Hub(t *testing.T) {
	got := actionLabels(hubModel())
	if got["ZoneSelected z1"] != CategoryPlay {
		t.Errorf("hub actions %v, want ZoneSelected z1 as play", got)
	}
	if c, ok := got["MenuOpened"]; !ok || c != CategoryMeta {
		t.Errorf("hub actions %v, want MenuOpened as meta", got)
	}
	if _, ok := got["ZoneSelected z2"]; ok {
		t.Error("the hub lists locked z2")
	}
}

func TestActions_ExpeditionEnded(t *testing.T) {
	acts := Actions(resultsModel(), 0)
	if len(acts) != 2 || acts[0].Label() != "ResultsClosed" || acts[0].Category() != CategoryPlay || acts[1].Label() != "MenuOpened" {
		t.Errorf("results actions = %v, want ResultsClosed and MenuOpened", actionKeys(resultsModel()))
	}
}

func TestActions_CampaignWon(t *testing.T) {
	m := hubModel()
	m.Phase = model.PhaseCampaignWon
	acts := Actions(m, 0)
	if len(acts) != 2 || acts[0].Label() != "TitleReturned" || acts[1].Label() != "MenuOpened" {
		t.Errorf("victory actions = %v, want TitleReturned and MenuOpened", actionKeys(m))
	}
}

func TestKeyOf_ZoneSelected(t *testing.T) {
	k := KeyOf(model.ZoneSelected{ZoneID: "z1"})
	if k.Zone != "z1" {
		t.Errorf("key = %+v, want Zone z1", k)
	}
	if got := (Action{key: k}).Label(); got != "ZoneSelected z1" {
		t.Errorf("label = %q, want %q", got, "ZoneSelected z1")
	}
}

// Final review Important 2: an item cheat lands in the hub, before the
// expedition's snapshot, so a defeat does not strip it.
func TestItemGranted_InHub(t *testing.T) {
	m, _ := hubModel().Update(model.ItemGranted{ItemID: "a_item"})
	if m.Phase != model.PhaseHub || !slices.Contains(m.Bag, "a_item") {
		t.Errorf("phase %d bag %v, want a_item in the hub bag", m.Phase, m.Bag)
	}
}

// Final review minor 1 (Review Focus 3): across several expeditions the same
// choices give the same campaign, and re-entering a zone rolls anew.
func TestCampaign_DeterministicAcrossExpeditions(t *testing.T) {
	play := func() (Model, []int64) {
		r := NewRuntime(hubModel())
		var seeds []int64
		for range 2 {
			for _, msg := range []model.Msg{
				model.ZoneSelected{ZoneID: "z1"}, model.MenuOpened{}, model.AbandonRequested{}, model.ExpeditionAbandoned{}, model.ResultsClosed{},
			} {
				if !r.DoKey(KeyOf(msg), 0) {
					t.Fatalf("%T not listed", msg)
				}
				if _, ok := msg.(model.ZoneSelected); ok {
					seeds = append(seeds, r.Model().FightSeed())
				}
			}
		}
		return r.Model(), seeds
	}
	a, seeds := play()
	b, _ := play()
	if a.Campaign.Expeditions != 2 || a.Phase != model.PhaseHub {
		t.Fatalf("expeditions %d phase %d, want 2 in the hub", a.Campaign.Expeditions, a.Phase)
	}
	if seeds[0] == seeds[1] {
		t.Errorf("both expeditions into z1 rolled seed %d, want a new roll", seeds[0])
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("the same choices gave different campaigns")
	}
}
