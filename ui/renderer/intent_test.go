package renderer

import (
	"image"
	"reflect"
	"testing"
	"time"

	"wulfaz/internal/core"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func faceDie(t entity.DieType, v int) entity.RolledDie {
	return entity.RolledDie{Faces: []entity.DieFace{{Type: t, Value: v}}}
}

// intentCombat has heroes A, H, Z and enemies e1 (damage 3, hits A),
// e2 (damage 45, hits A) and e3 (shield only, defends e1).
func intentCombat() model.CombatModel {
	return model.CombatModel{
		PlayerUnits: []entity.Unit{unit("A", 1, 1, true), unit("H", 1, 1, true), unit("Z", 1, 1, true)},
		EnemyUnits:  []entity.Unit{unit("e1", 1, 1, true), unit("e2", 1, 1, true), unit("e3", 1, 1, true)},
		RolledDice: map[string]entity.RolledDie{
			"e1": faceDie(entity.DieDamage, 3),
			"e2": faceDie(entity.DieDamage, 45),
			"e3": faceDie(entity.DieShield, 2),
		},
		EnemyTargets:        map[string]string{"e1": "A", "e2": "A"},
		EnemyDefenseTargets: map[string]string{"e3": "e1"},
	}
}

func TestIntentLines(t *testing.T) {
	tests := []struct {
		name     string
		strength map[string]float32
		want     []IntentLine
	}{
		{"none", map[string]float32{}, nil},
		{"enemy fading", map[string]float32{"e1": 0.5}, []IntentLine{{"e1", "A", 4, 0.5}}},
		{"hero full", map[string]float32{"A": 1}, []IntentLine{{"e1", "A", 4, 1}, {"e2", "A", 40, 1}}},
		{"both panels", map[string]float32{"e1": 1, "A": 1}, []IntentLine{{"e1", "A", 4, 1}, {"e1", "A", 4, 1}, {"e2", "A", 40, 1}}},
		{"defense never draws", map[string]float32{"e3": 1}, nil},
		{"untargeted hero", map[string]float32{"Z": 1}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IntentLines(intentCombat(), tt.strength); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("IntentLines = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestIntentLines_PrunedTarget(t *testing.T) {
	c := intentCombat()
	delete(c.EnemyTargets, "e1")
	delete(c.EnemyTargets, "e2")
	if got := IntentLines(c, map[string]float32{"e1": 1}); got != nil {
		t.Errorf("IntentLines = %+v, want none", got)
	}
}

func TestIntentLines_NoLine(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(c *model.CombatModel)
		strength map[string]float32
	}{
		{
			name:     "dead source",
			setup:    func(c *model.CombatModel) { c.EnemyUnits[0] = unit("e1", 1, 1, false) },
			strength: map[string]float32{"e1": 1},
		},
		{
			name:     "no damage die",
			setup:    func(c *model.CombatModel) { c.RolledDice["e1"] = faceDie(entity.DieShield, 3) },
			strength: map[string]float32{"e1": 1},
		},
		{
			name:     "target is not a hero",
			setup:    func(c *model.CombatModel) { c.EnemyTargets["e1"] = "e3" },
			strength: map[string]float32{"e1": 1, "e3": 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := intentCombat()
			tt.setup(&c)
			if got := IntentLines(c, tt.strength); got != nil {
				t.Errorf("IntentLines = %+v, want none", got)
			}
		})
	}
}

// IntentTicks takes no strength: ticks show whatever the panels hold.
func TestIntentTicks(t *testing.T) {
	want := []string{"e1", "e2"}
	if got := IntentTicks(intentCombat()); !reflect.DeepEqual(got, want) {
		t.Errorf("IntentTicks = %v, want %v", got, want)
	}
}

func TestIntentTicks_DeadSourceHidden(t *testing.T) {
	c := intentCombat()
	c.EnemyUnits[0] = unit("e1", 1, 1, false)
	if got, want := IntentTicks(c), []string{"e2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("IntentTicks = %v, want %v (e1 is dead)", got, want)
	}
}

// A committed target that died keeps its line: the attack still lands on
// its slot's neighbors (Ref §20).
func TestIntent_DeadTargetKept(t *testing.T) {
	c := intentCombat()
	c.PlayerUnits[0] = unit("A", 1, 1, false)
	if got, want := IntentTicks(c), []string{"e1", "e2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("IntentTicks = %v, want %v", got, want)
	}
	if got := IntentLines(c, map[string]float32{"e1": 1}); len(got) != 1 || got[0].TargetUnitID != "A" {
		t.Errorf("IntentLines = %+v, want e1's line to A", got)
	}
}

func TestVirtualScale(t *testing.T) {
	tests := []struct {
		name string
		w, h int
		want int
	}{
		{"720p", 1280, 720, 4},
		{"1080p", 1920, 1080, 6},
		{"1440p", 2560, 1440, 8},
		{"1366x768", 1366, 768, 4},
		{"portrait 720x1280", 720, 1280, 4},
		{"tiny", 200, 100, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := VirtualScale(tt.w, tt.h); got != tt.want {
				t.Errorf("VirtualScale(%d, %d) = %d, want %d", tt.w, tt.h, got, tt.want)
			}
		})
	}
}

func TestIntentDashes(t *testing.T) {
	const ms = int64(time.Millisecond)
	tests := []struct {
		name   string
		length float32
		s      int
		now    int64
		want   [][2]float32
	}{
		{"at rest", 16, 1, 0, [][2]float32{{0, 5}, {7, 12}, {14, 16}}},
		{"half a period on", 16, 1, 250 * ms, [][2]float32{{0, 1.5}, {3.5, 8.5}, {10.5, 15.5}}},
		{"a full period wraps", 16, 1, 500 * ms, [][2]float32{{0, 5}, {7, 12}, {14, 16}}},
		{"scaled", 30, 2, 0, [][2]float32{{0, 10}, {14, 24}, {28, 30}}},
		{"zero length", 0, 1, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := intentDashes(tt.length, tt.s, tt.now); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("intentDashes(%v, %d, %d) = %v, want %v", tt.length, tt.s, tt.now, got, tt.want)
			}
		})
	}
}

func TestIntentLineEnds(t *testing.T) {
	l := Layout{Panels: map[string]image.Rectangle{
		"e1": image.Rect(600, 100, 700, 140),
		"A":  image.Rect(50, 100, 150, 140),
	}}
	x0, y0, x1, y1, ok := intentLineEnds(l, IntentLine{SourceUnitID: "e1", TargetUnitID: "A"})
	if !ok || x0 != 600 || y0 != 120 || x1 != 150 || y1 != 120 {
		t.Errorf("ends = (%v,%v)-(%v,%v) ok=%v, want (600,120)-(150,120) ok", x0, y0, x1, y1, ok)
	}
}

func TestIntentLineEnds_PastHeroDie(t *testing.T) {
	l := Layout{
		Panels: map[string]image.Rectangle{
			"e1": image.Rect(600, 100, 700, 140),
			"A":  image.Rect(50, 100, 150, 140),
		},
		Dice: map[string]DiceAnchor{"A": {In: image.Pt(82, 102), Out: image.Pt(154, 102)}},
	}
	_, _, x1, y1, ok := intentLineEnds(l, IntentLine{SourceUnitID: "e1", TargetUnitID: "A"})
	if want := float32(154 + DieBoxSize + DieGap); !ok || x1 != want || y1 != 120 {
		t.Errorf("end = (%v,%v) ok=%v, want (%v,120) ok", x1, y1, ok, want)
	}
}

func TestIntentLineEnds_EnemyTargetUnchanged(t *testing.T) {
	l := Layout{
		Panels: map[string]image.Rectangle{
			"e1": image.Rect(600, 100, 700, 140),
			"e2": image.Rect(600, 200, 700, 240),
		},
		Dice: map[string]DiceAnchor{"e2": {In: image.Pt(604, 202), Out: image.Pt(604, 202)}},
	}
	_, _, x1, _, ok := intentLineEnds(l, IntentLine{SourceUnitID: "e1", TargetUnitID: "e2"})
	if !ok || x1 != 700 {
		t.Errorf("x1 = %v ok=%v, want 700 (the panel's right edge)", x1, ok)
	}
}

func TestIntentLineEnds_ClearOfOutDice(t *testing.T) {
	l := CombatLayout(minCenter, fivePlayers(), fullEnemies())
	for _, id := range []string{"p1", "p2", "p3", "p4", "p5"} {
		out := dieRect(l.Dice[id].At(0, 1))
		_, _, x1, _, ok := intentLineEnds(l, IntentLine{SourceUnitID: "e1", TargetUnitID: id})
		if !ok || x1 < float32(out.Max.X+DieGap) {
			t.Errorf("%s: line ends at x %v ok=%v, want >= out die right %d + DieGap", id, x1, ok, out.Max.X)
		}
	}
}

func TestIncomingBadges(t *testing.T) {
	c := intentCombat()
	got := IncomingBadges(c)
	if want := map[string]int{"A": 48}; !reflect.DeepEqual(got, want) {
		t.Errorf("IncomingBadges = %v, want %v", got, want)
	}
	c.EnemyTargets = map[string]string{}
	if got := IncomingBadges(c); len(got) != 0 {
		t.Errorf("IncomingBadges with nothing queued = %v, want none", got)
	}
}

// The line width follows the computed pips: steel adds e1's 2 shields.
func TestIntentLines_ComputedPips(t *testing.T) {
	c := intentCombat()
	c.EnemyUnits[0].Attributes["shields"] = core.Attribute{Name: "shields", Base: 2}
	c.RolledDice["e1"] = entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3, Keywords: []entity.Keyword{entity.KeywordSteel}}}}
	got := IntentLines(c, map[string]float32{"e1": 1})
	if len(got) != 1 || got[0].Width != 6 {
		t.Errorf("IntentLines = %+v, want one line of width 6", got)
	}
}

// A damage face whose computed pips are 0 or less draws no intent line.
func TestIntentLines_NoLineAtZeroPips(t *testing.T) {
	c := intentCombat()
	c.RolledDice["e1"] = entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 0}}}
	if got := IntentLines(c, map[string]float32{"e1": 1}); len(got) != 0 {
		t.Errorf("IntentLines = %+v, want none for a 0-pip attack", got)
	}
}
