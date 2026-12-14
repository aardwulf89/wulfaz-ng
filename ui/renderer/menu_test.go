package renderer

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

var menuSettings = model.Settings{ResolutionIndex: 0, VSync: true}

func menuModel(phase model.GamePhase, menu model.Menu) tea.Model {
	return tea.Model{Version: 1, Phase: phase, Settings: menuSettings, Menu: menu}
}

// settingsLines are the four settings rows with none under the cursor.
var settingsLines = []overlayLine{
	{Text: "  Resolution    < 1280 x 720 >", Y: 30, Type: "menurow", Index: 0},
	{Text: "  Fullscreen    < Off >", Y: 50, Type: "menurow", Index: 1},
	{Text: "  VSync         < On  >", Y: 70, Type: "menurow", Index: 2},
	{Text: "  Target button < Off >", Y: 90, Type: "menurow", Index: 3},
}

// menuWant is the menu's lines: the title, the settings rows, the extra
// rows, the footer; cursor marks one row.
func menuWant(cursor int, extra []overlayLine, tail ...overlayLine) []overlayLine {
	want := []overlayLine{{Text: "=== MENU ===", Y: 0}}
	want = append(want, settingsLines...)
	want = append(want, extra...)
	want[1+cursor].Text = "> " + want[1+cursor].Text[2:]
	footerY := want[len(want)-1].Y + 40
	want = append(want, overlayLine{Text: "ESC to close", Y: footerY})
	return append(want, tail...)
}

func TestMenuLines(t *testing.T) {
	combat := menuModel(model.PhaseCombat, model.Menu{Open: true, Cursor: 3})
	combat.Combat.Phase = model.CombatActive
	combat.Campaign.HasSnapshot = true
	tests := []struct {
		name string
		m    tea.Model
		want []overlayLine
	}{
		{
			"combat on target button", combat,
			menuWant(3, []overlayLine{
				{Text: "  Save and quit to title", Y: 110, Type: "menurow", Index: 4},
				{Text: "  Abandon expedition", Y: 130, Type: "menurow", Index: 5},
				{Text: "  Save and exit game", Y: 150, Type: "menurow", Index: 6},
			}, overlayLine{Text: targetButtonHelp, Y: 210}),
		},
		{
			"hub", menuModel(model.PhaseHub, model.Menu{Open: true}),
			menuWant(0, []overlayLine{
				{Text: "  Save and quit to title", Y: 110, Type: "menurow", Index: 4},
				{Text: "  Save and exit game", Y: 130, Type: "menurow", Index: 5},
			}),
		},
		{
			"title", menuModel(model.PhaseMenu, model.Menu{Open: true, Cursor: 4}),
			menuWant(4, []overlayLine{{Text: "  Exit game", Y: 110, Type: "menurow", Index: 4}}),
		},
		{
			"abandon confirm", menuModel(model.PhaseHub, model.Menu{Open: true, Confirm: model.ConfirmAbandon}),
			[]overlayLine{
				{Text: "Abandon the expedition?", Y: 0},
				{Text: "Its items, level-ups and progress are lost.", Y: 20},
				{Text: "ENTER = Yes    BKSP / ESC = No", Y: 50},
				{Text: "Yes", Y: 80, Type: "confirm", Index: 0},
				{Text: "No", Y: 100, Type: "confirm", Index: 1},
			},
		},
		{
			"new campaign confirm", menuModel(model.PhaseMenu, model.Menu{Confirm: model.ConfirmNewCampaign}),
			[]overlayLine{
				{Text: "Start a new campaign?", Y: 0},
				{Text: "Your saved campaign is lost.", Y: 20},
				{Text: "ENTER = Yes    BKSP / ESC = No", Y: 50},
				{Text: "Yes", Y: 80, Type: "confirm", Index: 0},
				{Text: "No", Y: 100, Type: "confirm", Index: 1},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := menuLines(tt.m); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("menuLines =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

// The rows can shrink under the cursor (Review Focus 2): no row is marked.
// Final review minor 4: a cursor past the rows (they shrank under it) marks
// the row it wraps to, the row Left/Right and Enter act on.
func TestMenuLines_CursorPastRows(t *testing.T) {
	m := menuModel(model.PhaseHub, model.Menu{Open: true, Cursor: 9})
	want := "> " + menuRowLabel(m, tea.MenuRows(m)[9%len(tea.MenuRows(m))])
	var marked []string
	for _, l := range menuLines(m) {
		if strings.HasPrefix(l.Text, "> ") {
			marked = append(marked, l.Text)
		}
	}
	if len(marked) != 1 || !strings.HasPrefix(marked[0], want) {
		t.Errorf("marked %q, want only %q", marked, want)
	}
}

// Nothing under the overlay takes a click (Review Focus 4).
func TestRenderMenu_RegionsReplacePhase(t *testing.T) {
	screen := ebiten.NewImage(1280, 720)
	center := image.Rect(200, 0, 1080, 720)
	hub := menuModel(model.PhaseHub, model.Menu{Open: true})
	regions := RenderEbiten(screen, hub, center, nil, nil, PartyView{}, IntentView{}, TitleView{})
	if len(regions) != 6 {
		t.Errorf("%d regions with the menu open, want 6", len(regions))
	}
	for _, r := range regions {
		if r.Type != "menurow" {
			t.Errorf("region %+v under the open menu, want only menurow", r)
		}
	}
	hub.Menu = model.Menu{}
	for _, r := range RenderEbiten(screen, hub, center, nil, nil, PartyView{}, IntentView{}, TitleView{}) {
		if r.Type == "menurow" {
			t.Errorf("menurow region %+v with the menu closed", r)
		}
	}
}
