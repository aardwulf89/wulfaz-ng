package main

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"wulfaz/internal/app"
)

func main() {
	seed := time.Now().UnixNano()

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(1120, 630, -1, -1)
	ebiten.SetWindowTitle("Wulfaz")

	if err := ebiten.RunGame(app.New(seed)); err != nil {
		log.Fatal(err)
	}
}
