package main

import (
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"wulfaz/internal/app"
)

func main() {
	seed := time.Now().UnixNano()

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(1120, 630, -1, -1)
	ebiten.SetWindowTitle("Wulfaz")

	a := app.New(seed)
	// Dev screenshot hook (spec E, E3): WULFAZ_SHOT=<path prefix>,
	// optional WULFAZ_SHOT_SIZE=<W>x<H> window size.
	if prefix := os.Getenv("WULFAZ_SHOT"); prefix != "" {
		a.EnableShots(prefix)
		// WULFAZ_SHOT_PARTY=1 adds the party view shots (spec G3).
		if os.Getenv("WULFAZ_SHOT_PARTY") != "" {
			a.EnablePartyShots()
		}
		if size := os.Getenv("WULFAZ_SHOT_SIZE"); size != "" {
			w, h, err := app.ParseShotSize(size)
			if err != nil {
				log.Fatal(err)
			}
			ebiten.SetFullscreen(false)
			ebiten.SetWindowSize(w, h)
		}
	}

	if err := ebiten.RunGame(a); err != nil {
		log.Fatal(err)
	}
}
