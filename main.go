package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"hunter/internal/game"
	"hunter/internal/world"
)

func main() {
	ebiten.SetWindowSize(world.W, world.H)
	ebiten.SetWindowTitle("Hunter")
	ebiten.SetTPS(30)
	if err := ebiten.RunGame(game.New()); err != nil {
		log.Fatal(err)
	}
}
