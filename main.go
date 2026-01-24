package main

import (
	"log"
<<<<<<< HEAD

	"gametime/internal/game"
	"gametime/pkg/config"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	g := game.New()

	ebiten.SetWindowSize(config.ScreenWidth, config.ScreenHeight)
	ebiten.SetWindowTitle("Gametime - Roguelike")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
=======
)

func main() {
	log.Println("Gametime - 2D Roguelike Game")
	log.Println("Use 'go run .' to start the game")
>>>>>>> origin/main
}
