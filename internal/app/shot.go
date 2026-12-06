package app

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Dev screenshot hook (spec E, E3 verification). With WULFAZ_SHOT=<prefix>
// set, the app waits shotDelay ticks into the first fight and saves
// <prefix>-rolling.png (dice out), locks every player die, waits again, saves
// <prefix>-locked.png (dice in), and exits. Inert when the variable is unset.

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

// shooter is the screenshot sequence. step runs once per App.Update; take
// runs at the end of App.Draw and saves a pending shot.
type shooter struct {
	prefix   string
	tick     int
	pending  string // path of the shot Draw should save next
	saves    int    // shots saved so far
	lockTick int    // tick the lock was requested; 0 before
}

func newShooter(prefix string) *shooter { return &shooter{prefix: prefix} }

// step advances one tick. lock asks the App to lock every player die; quit
// asks it to exit.
func (s *shooter) step() (lock, quit bool) {
	s.tick++
	switch s.saves {
	case 0:
		if s.pending == "" && s.tick >= shotDelay {
			s.pending = s.prefix + "-rolling.png"
		}
	case 1:
		if s.lockTick == 0 {
			s.lockTick = s.tick
			return true, false
		}
		if s.pending == "" && s.tick-s.lockTick >= shotDelay {
			s.pending = s.prefix + "-locked.png"
		}
	default:
		return false, true
	}
	return false, false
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
