package main

import (
	"fight_landlord/common"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	game := NewGame()
	go game.StartConnect(2233)
	ebiten.SetWindowSize(1280, 720)
	err := ebiten.RunGame(game)
	common.HandleErr(err)
}
