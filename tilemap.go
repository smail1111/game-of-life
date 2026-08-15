package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Tile struct{}

type TileMap map[Vector]Tile

func (tm TileMap) getNeighborCount(pos Vector) (count int) {
	for _, offset := range offsets {
		if _, ok := tm[Vector{pos[0] + offset[0], pos[1] + offset[1]}]; ok {
			count++
		}
	}

	return
}

func (tm TileMap) Exists(pos Vector) (exists bool) {
	_, exists = tm[pos]

	return
}

func (tm *TileMap) Add(pos Vector) {
	if !tm.Exists(pos) {
		(*tm)[pos] = Tile{}
	}
}

func (tm TileMap) Draw(screen *ebiten.Image, tilesize int, col color.Color, showgrid bool, offset FVector) {
	coord := Vector{floor(offset[0]) / tilesize, floor(offset[1]) / tilesize}

	for i := -1; i < screen.Bounds().Dx()/tilesize+1; i++ {
		for j := -1; j < screen.Bounds().Dy()/tilesize+1; j++ {
			pos := Vector{coord[0] + i, coord[1] + j}

			if _, ok := tm[pos]; ok {
				vector.FillRect(screen,
					float32(pos[0])*float32(tilesize)-float32(offset[0]),
					float32(pos[1])*float32(tilesize)-float32(offset[1]),
					float32(tilesize), float32(tilesize), col, false)
			} else if showgrid {
				vector.StrokeRect(screen,
					float32(pos[0])*float32(tilesize)-float32(offset[0]),
					float32(pos[1])*float32(tilesize)-float32(offset[1]),
					float32(tilesize), float32(tilesize), 1.0, col, false)
			}
		}
	}

}
