package main

func floor(f float64) int {
	if f < 0 {
		return int(f) - 1
	} else {
		return int(f)
	}
}

func floorDiv(a, b int) int {
	return floor(float64(a) / float64(b))
}
