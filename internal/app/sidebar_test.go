package app

import (
	"image"
	"strings"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

func TestInterCombatHint(t *testing.T) {
	m := tea.Model{
		Phase: model.PhaseInterCombat, ChoiceType: model.ChoiceReward,
		RewardOptions: []model.RewardOption{{Label: "x"}, {Label: "y"}},
	}
	if got, want := interCombatHint(m), "Drag items between slots and bag"; got != want {
		t.Errorf("reward hint = %q, want %q", got, want)
	}
	m.ChoiceType = model.ChoiceFight
	m.NextFight, m.HasNextFight = model.FightOption{Name: "f"}, true
	if got, want := interCombatHint(m), "Drag items between slots and bag"; got != want {
		t.Errorf("fight hint = %q, want %q", got, want)
	}
	for line := range strings.SplitSeq(interCombatHint(m), "\n") {
		if strings.HasPrefix(line, "[") {
			t.Errorf("choice line %q in hint", line)
		}
	}
}

func TestHoverInfo(t *testing.T) {
	regions, m := partyFixture() // card 0, p1 slots (0 filled), bag cells (0 filled), p1 tile
	m.ChoiceType = model.ChoiceReward
	m.RewardOptions = []model.RewardOption{{Kind: model.KindItem, ItemID: "d_item"}}
	type hv struct{ unit, item string }
	for _, tc := range []struct {
		name string
		pt   image.Point
		want hv
	}{
		{"filled slot", image.Pt(20, 120), hv{"", "c_item"}},
		{"empty slot", image.Pt(20, 180), hv{"p1", ""}},
		{"filled bag cell", image.Pt(30, 230), hv{"", "a_item"}},
		{"empty bag cell", image.Pt(100, 230), hv{"", ""}},
		{"item card", image.Pt(50, 40), hv{"", "d_item"}},
		{"tile", image.Pt(70, 150), hv{"p1", ""}},
		{"nothing", image.Pt(500, 500), hv{"", ""}},
	} {
		u, it := hoverInfo(regions, tc.pt, m)
		if (hv{u, it}) != tc.want {
			t.Errorf("%s: hoverInfo = %q, %q; want %+v", tc.name, u, it, tc.want)
		}
	}
	m.RewardOptions = []model.RewardOption{{Kind: model.KindLevelUp, TargetUnitID: "p1"}}
	if u, it := hoverInfo(regions, image.Pt(50, 40), m); u != "" || it != "" {
		t.Errorf("level-up card: %q, %q; want nothing", u, it)
	}
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	if u, it := hoverInfo(regions, image.Pt(70, 150), m); u != "" || it != "a_item" {
		t.Errorf("dragging over a tile: %q, %q; want the dragged a_item", u, it)
	}
}

func TestFindUnit_InterCombatEffective(t *testing.T) {
	u := entity.Unit{ID: "p1", TemplateID: "brawler", Attributes: map[string]core.Attribute{
		"health":     {Name: "health", Base: 3},
		"max_health": {Name: "max_health", Base: 6},
	}}
	m := tea.Model{
		Phase:         model.PhaseInterCombat,
		PlayerRoster:  []entity.Unit{u},
		Equipped:      map[string][2]string{"p1": {"vest", ""}},
		DiedLastFight: map[string]bool{"p1": true},
		Content: template.Content{Items: map[string]template.ItemTemplate{
			"vest": {ID: "vest", Name: "Vest", Effects: []template.ItemEffect{{Kind: template.ItemMaxHP, Amount: 1}}},
		}},
	}
	a := &App{rt: tea.NewRuntime(m)}
	got := a.findUnit("p1", 0)
	if got == nil {
		t.Fatal("findUnit = nil")
	}
	if got.Attributes["max_health"].Base != 7 || got.Attributes["health"].Base != 3 {
		t.Errorf("max %d health %d, want 7/3", got.Attributes["max_health"].Base, got.Attributes["health"].Base)
	}
	if a.rt.Model().PlayerRoster[0].Attributes["max_health"].Base != 6 {
		t.Error("findUnit changed the roster")
	}
}

func TestScreenSidebar(t *testing.T) {
	for _, tc := range []struct {
		phase model.GamePhase
		want  sidebarText
	}{
		{model.PhaseMenu, sidebarText{Round: "WULFAZ", Keys: "SPACE=Start  ESC=Menu"}},
		{model.PhaseHub, sidebarText{Round: "HUB", Keys: "1-5=Zone  ESC=Menu", Hint: "Pick a zone. Drag items between slots and bag"}},
		{model.PhaseExpeditionEnded, sidebarText{Round: "EXPEDITION OVER", Keys: "SPACE=Hub  ESC=Menu"}},
		{model.PhaseCampaignWon, sidebarText{Round: "CAMPAIGN WON", Keys: "SPACE=Title  ESC=Menu"}},
	} {
		if got := screenSidebar(tea.Model{Phase: tc.phase}); got != tc.want {
			t.Errorf("phase %d: %+v, want %+v", tc.phase, got, tc.want)
		}
	}
}

func TestScreenSidebar_HubShowsSaveNotice(t *testing.T) {
	for _, phase := range []model.GamePhase{model.PhaseHub, model.PhaseExpeditionEnded, model.PhaseCampaignWon} {
		m := tea.Model{Phase: phase, SaveNotice: "Could not save the campaign: disk full"}
		if got := screenSidebar(m).Hint; got != m.SaveNotice {
			t.Errorf("phase %d hint %q, want the save notice", phase, got)
		}
	}
}

func TestPlayHints_ShowSaveNotice(t *testing.T) {
	const notice = "Could not save the campaign: disk full"
	inter := tea.Model{Phase: model.PhaseInterCombat, SaveNotice: notice}
	if got := interCombatHint(inter); !strings.HasPrefix(got, notice) {
		t.Errorf("between fights: hint %q, want the save notice first", got)
	}
	fight := tea.Model{Phase: model.PhaseCombat, SaveNotice: notice}
	fight.Combat.Phase, fight.Combat.DicePhase = model.CombatActive, model.DicePhaseExecution
	got := combatSidebarHint(fight, 0)
	if !strings.HasPrefix(got, notice+"\n") || !strings.Contains(got, "Click to continue") {
		t.Errorf("in a fight: hint %q, want the save notice then the phase hint", got)
	}
	fight.SaveNotice = ""
	if got := combatSidebarHint(fight, 0); got != combatHint(fight.Combat, 0, 0) {
		t.Errorf("no notice: hint %q, want the phase hint alone", got)
	}
}

func TestKeywordLines(t *testing.T) {
	texts := map[entity.Keyword]template.KeywordText{
		entity.KeywordCleave: {Name: "Cleave", Text: "Also hits the units above and below."},
		entity.KeywordEngage: {Name: "Engage", Text: "x2 against a target at full hp."},
	}
	faces := []entity.DieFace{
		{Type: entity.DieDamage, Value: 1},
		{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordCleave, entity.KeywordEngage}},
	}
	want := "Face 2: Cleave — Also hits the units above and below.; Engage — x2 against a target at full hp."
	if got := keywordLines(faces, texts); got != want {
		t.Errorf("keywordLines = %q, want %q", got, want)
	}
	if got := keywordLines(faces[:1], texts); got != "" {
		t.Errorf("keywordLines without keywords = %q, want empty", got)
	}
}

func TestFormatHPBar_FloorsAtZero(t *testing.T) {
	u := entity.Unit{Attributes: map[string]core.Attribute{"health": {Base: -3}, "max_health": {Base: 3}}}
	if got, want := formatHPBar(u), "□□□ 0/3"; got != want {
		t.Errorf("formatHPBar = %q, want %q", got, want)
	}
}

func TestShownDiceFaces(t *testing.T) {
	faces := make([]entity.DieFace, 6)
	for i := range faces {
		faces[i] = entity.DieFace{Type: entity.DieShield, Value: 1}
	}
	faces[0].Keywords = []entity.Keyword{entity.KeywordSteel}
	u := entity.Unit{ID: "A", Die: entity.Die{Faces: faces}, Attributes: map[string]core.Attribute{
		"health": {Base: 5}, "max_health": {Base: 5}, "shields": {Base: 2},
	}}
	if got := shownDiceFaces(model.CombatModel{}, false, u); got[0].Value != 1 {
		t.Errorf("between fights: face 1 = %d, want its base 1", got[0].Value)
	}
	c := model.CombatModel{PlayerUnits: []entity.Unit{u}, RolledDice: map[string]entity.RolledDie{"A": {Faces: entity.CopyFaces(faces)}}}
	got := shownDiceFaces(c, true, u)
	if got[0].Value != 3 || got[1].Value != 1 {
		t.Errorf("in combat: faces %d, %d; want 3 (steel + 2 shields), 1", got[0].Value, got[1].Value)
	}
	if faces[0].Value != 1 {
		t.Error("shownDiceFaces wrote the unit's die")
	}
}
