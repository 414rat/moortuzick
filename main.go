package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"moortuzick/internal/game"
)

func main() {
	g, err := game.New()
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowTitle(game.Title)
	ebiten.SetWindowSize(game.Width, game.Height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(640, 360, -1, -1)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
