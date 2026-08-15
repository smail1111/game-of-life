package main

import (
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	stateDrawing = iota
	stateRunning
)

type Game struct {
	tiles         TileMap
	offset        FVector
	lastmp        Vector
	state         int
	frame         int
	framesPerTick int
	tilesize      int
	showgrid      bool
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.showgrid {
		g.tilesize = max((screen.Bounds().Dx()-120)/120+1, g.tilesize)
	} else {
		g.tilesize = max((screen.Bounds().Dx()-480)/480+1, g.tilesize)
	}

	g.tiles.Draw(screen, g.tilesize, color.White, g.showgrid, g.offset)
}

func (g *Game) Layout(screenWidth int, screenHeight int) (int, int) {
	return screenWidth, screenHeight
}

func (g *Game) Update() error {
	g.frame++

	mpx, mpy := ebiten.CursorPosition()

	switch g.state {
	case stateDrawing:
		coord := Vector{floorDiv(mpx+floor(g.offset[0]), g.tilesize), floorDiv(mpy+floor(g.offset[1]), g.tilesize)}

		if ebiten.IsMouseButtonPressed(ebiten.MouseButton0) && !ebiten.IsKeyPressed(ebiten.KeyShift) {
			g.tiles.Add(coord)
		} else if ebiten.IsMouseButtonPressed(ebiten.MouseButton2) {
			delete(g.tiles, coord)
		}

		if ebiten.IsKeyPressed(ebiten.KeyR) {
			g.tiles = make(TileMap)
		}

		if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			g.state = stateRunning
		}

	case stateRunning:
		if g.frame%g.framesPerTick == 0 {
			wg := sync.WaitGroup{}

			delChan := make(chan Vector, len(g.tiles))

			addChan := make(chan Vector, len(g.tiles)*8)

			checked := sync.Map{}

			for pos := range g.tiles {
				wg.Go(func() {
					neighborCount := g.tiles.getNeighborCount(pos)
					if neighborCount < minCellNeighborAmount || neighborCount > maxCellNeighborAmount {
						delChan <- pos
					}

					for _, offset := range offsets {
						offsetCoord := Vector{pos[0] + offset[0], pos[1] + offset[1]}
						if _, ok := checked.Load(offsetCoord); !ok {
							checked.Store(offsetCoord, struct{}{})
							if neighborCount := g.tiles.getNeighborCount(offsetCoord); neighborCount == newCellNeighborAmount {
								addChan <- offsetCoord
							}
						}
					}
				})
			}

			wg.Wait()

			close(delChan)

			close(addChan)

			for pos := range delChan {
				delete(g.tiles, pos)
			}

			for pos := range addChan {
				g.tiles.Add(pos)
			}
		}

		if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			g.state = stateDrawing
		}
	}

	_, wheely := ebiten.Wheel()
	if ebiten.IsKeyPressed(ebiten.KeyShift) {
		g.framesPerTick = max(1, g.framesPerTick+max(-1.0, min(1.0, int(wheely))))

		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButton0) {
			g.lastmp = Vector{mpx, mpy}
		} else if ebiten.IsMouseButtonPressed(ebiten.MouseButton0) {
			g.offset[0] += float64(g.lastmp[0]) - float64(mpx)
			g.offset[1] += float64(g.lastmp[1]) - float64(mpy)

			g.lastmp = Vector{mpx, mpy}
		}
	} else {
		g.tilesize = g.tilesize + max(-1.0, min(1.0, int(wheely)))
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyG) {
		g.showgrid = !g.showgrid
	}

	return nil
}
