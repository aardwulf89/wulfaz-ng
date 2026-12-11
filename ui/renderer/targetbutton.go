package renderer

import (
	"image"
	"image/color"

	"wulfaz/internal/model"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// targetButtonHelp is the pause menu's description of the setting.
const targetButtonHelp = "Always show the red targeting button at the top to show monster targeting"

var (
	colorTargetLive = color.RGBA{220, 60, 60, 255}
	colorTargetIdle = color.RGBA{128, 128, 128, 128}
	colorReticle    = color.RGBA{255, 255, 255, 255}
)

// TargetButtonShown reports whether the target button exists: the setting is
// on, or at least two heroes live.
func TargetButtonShown(combat model.CombatModel, s model.Settings) bool {
	if s.TargetButton {
		return true
	}
	living := 0
	for _, u := range combat.PlayerUnits {
		if u.IsAlive() {
			living++
		}
	}
	return living >= 2
}

// TargetButtonLayout is the button's rectangle: a 12s square centered
// horizontally on center, its top 2s below center's top.
func TargetButtonLayout(center image.Rectangle, s int) image.Rectangle {
	x := (center.Min.X+center.Max.X)/2 - 6*s
	y := center.Min.Y + 2*s
	return image.Rect(x, y, x+12*s, y+12*s)
}

// drawTargetButton draws the button with a reticle and returns its hit region.
// live is whether pressing it does anything now.
func drawTargetButton(screen *ebiten.Image, r image.Rectangle, live bool, s int) HitRegion {
	fill := colorTargetIdle
	if live {
		fill = colorTargetLive
	}
	vector.FillRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), fill, false)

	cx := float32(r.Min.X+r.Max.X) / 2
	cy := float32(r.Min.Y+r.Max.Y) / 2
	fs := float32(s)
	vector.StrokeCircle(screen, cx, cy, 3.5*fs, fs, colorReticle, false)
	for _, d := range [4][2]float32{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		vector.StrokeLine(
			screen,
			cx+d[0]*2.5*fs, cy+d[1]*2.5*fs,
			cx+d[0]*5*fs, cy+d[1]*5*fs,
			fs, colorReticle, false,
		)
	}
	return HitRegion{Rect: r, Type: "target", DieIndex: -1}
}
