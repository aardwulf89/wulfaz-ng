package sim

import (
	"reflect"
	"testing"

	"wulfaz/internal/template"
)

// Backstop 2: every Msg type the model declares is seen in the smoke, or the
// allowlist says why not.
func TestBackstop_MsgCoverage(t *testing.T) {
	_, logs := smokeLogs(t)
	allow := map[string]string{
		"BatchedMsgs": "a container the runtime unpacks; the observer sees its Msgs",
		// Unreachable (J1.10 finding): AdvanceDicePhase has no caller.
		"DicePhaseAdvanced":    "unreachable: AdvanceDicePhase has no caller",
		"CampaignLeft":         "the sim never leaves the campaign (spec N: a run that does is a violation); tea and app tests cover it",
		"NewCampaignRequested": "the sim starts campaigns by setup on the title; tea and app tests cover it",
		"CampaignResumed":      "the sim never saves (spec N: SavePath is empty); tea and app tests cover it",
		"CampaignSaved":        "the sim never saves (spec N: SavePath is empty); tea and app tests cover it",
		"SaveDeleted":          "the sim never saves (spec N: SavePath is empty); tea and app tests cover it",
		"QuitUnsavedRequested": "only a failed save write offers it, and the sim never saves (spec N: SavePath is empty); tea and app tests cover it",
		"ExitUnsavedRequested": "only a failed save write offers it, and the sim never saves (spec N: SavePath is empty); tea and app tests cover it",
	}
	kinds, err := MsgKinds(ModelDir)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, l := range logs {
		for name := range l.MsgCounts {
			seen[name] = true
		}
	}
	for _, name := range sortedKeys(kinds) {
		_, allowed := allow[name]
		switch {
		case !seen[name] && !allowed:
			t.Errorf("Msg %s never seen in the smoke: make the bot or the candidates reach it", name)
		case seen[name] && allowed:
			t.Errorf("Msg %s is allowlisted (%s) but the smoke sees it: drop the entry", name, allow[name])
		}
	}
	for name := range allow {
		if _, ok := kinds[name]; !ok {
			t.Errorf("allowlisted Msg %s no longer exists", name)
		}
	}
}

// Backstop 3: every Model leaf field changes in some smoke step, or the
// allowlist says why not.
func TestBackstop_FieldCoverage(t *testing.T) {
	_, logs := smokeLogs(t)
	allow := map[string]string{
		"Version": "schema version, fixed",
		// UndoBase is the combat as of PreviewDone or RerollRequested.
		"UndoBase.EndTurnConfirmPending": "no snapshot is taken while an end-turn prompt is open",
		"UndoBase.UsableDiceRemaining":   "set only while the end-turn prompt is open, which no snapshot sees (the prompt is modal)",
		"UndoBase.Victor":                "no snapshot is taken after the fight ends",
		"UndoBase.SelectedSpell":         "snapshots come at PreviewDone and rerolls; a reroll needs an unlocked die, and unlocking clears the spell (K1.3)",
		// Set once by CampaignStarted, before the first step, and reset only
		// by TitleReturned after the run (checked by the leak check) or by
		// CampaignLeft, which the sim never takes (spec N).
		"Seed":                  "set once per campaign by CampaignStarted, before the first step",
		"Content.Encounters":    "set once per campaign by CampaignStarted, before the first step",
		"Content.Items":         "set once per campaign by CampaignStarted, before the first step",
		"Content.Lines":         "set once per campaign by CampaignStarted, before the first step",
		"Content.Route.ID":      "set once per campaign by CampaignStarted, before the first step",
		"Content.Route.Zones":   "set once per campaign by CampaignStarted, before the first step",
		"Content.Units":         "set once per campaign by CampaignStarted, before the first step",
		"Content.Keywords":      "set once per campaign by CampaignStarted, before the first step",
		"Settings.TargetButton": "its row is the fourth: three MenuNavigated in one menu visit, which neither the bot (it closes the menu) nor the explorer (one tour step at a time) strings together; tea tests cycle every settings row",
		"SavePath":              "the sim never saves (spec N: SavePath is empty)",
		// No shipped side carries growth, decay, groooooowth or single use
		// (Q2 content pass); resolve's TestEffectiveFaces and TestApply cover them.
		"Combat.SideLayers":   "no shipped side changes its die (Q2 content pass)",
		"UndoBase.SideLayers": "no shipped side changes its die (Q2 content pass)",
		"SaveNotice":          "the sim never saves (spec N: SavePath is empty)",
		// Interim (Q3.2): Resolve records no uses until Q3.3, and no shipped
		// side carries fierce until the Q3.8 content pass.
		"Combat.History":   "nothing records a die use until Q3.3",
		"UndoBase.History": "nothing records a die use until Q3.3",
		"Combat.Fled":      "no shipped side carries fierce until Q3.8",
		"UndoBase.Fled":    "no shipped side carries fierce until Q3.8",
	}
	changed := map[string]bool{}
	for _, l := range logs {
		for f := range l.Changed {
			changed[f] = true
		}
	}
	paths := map[string]bool{}
	for _, f := range FieldPaths() {
		paths[f] = true
		_, allowed := allow[f]
		switch {
		case !changed[f] && !allowed:
			t.Errorf("Model.%s never changes in the smoke: make the bot reach it, or allowlist it with a reason", f)
		case changed[f] && allowed:
			t.Errorf("Model.%s is allowlisted (%s) but the smoke changes it: drop the entry", f, allow[f])
		}
	}
	for f := range allow {
		if !paths[f] {
			t.Errorf("allowlisted field %s no longer exists", f)
		}
	}
}

// Backstop 4: every Content field maps to a report section the smoke fills.
func TestBackstop_ContentCoverage(t *testing.T) {
	c, logs := smokeLogs(t)
	r := Aggregate(logs, c)
	ct := reflect.TypeFor[template.Content]()
	for field := range ct.Fields() {
		name := field.Name
		section, ok := ContentSections[name]
		if !ok {
			t.Errorf("Content.%s has no ContentSections entry: say which report section shows it", name)
			continue
		}
		if !r.SectionSeen(section) {
			t.Errorf("Content.%s: report section %q is empty in the smoke", name, section)
		}
	}
	for name := range ContentSections {
		if _, ok := ct.FieldByName(name); !ok {
			t.Errorf("ContentSections names Content.%s, which no longer exists", name)
		}
	}
}
