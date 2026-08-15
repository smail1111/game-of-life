package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	_ "github.com/silbinarywolf/preferdiscretegpu"
)

var g Game

func init() {
	g = Game{
		tiles:         make(TileMap),
		framesPerTick: startFramesPerTick,
		tilesize:      startTileSize,
	}
}

func main() {
	ebiten.SetWindowTitle("Game Of Life")

	ebiten.SetWindowSize(1280, 720)

	ebiten.RunGame(&g)
}
