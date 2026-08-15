package main

type (
	FVector [2]float64
	Vector  [2]int
)

const (
	minCellNeighborAmount = 2
	maxCellNeighborAmount = 3
	newCellNeighborAmount = 3

	startFramesPerTick = 5
	startTileSize      = 32
)

var (
	offsets = [8]Vector{{0, 1}, {1, 0}, {1, 1}, {0, -1}, {-1, 0}, {-1, -1}, {1, -1}, {-1, 1}}
)
