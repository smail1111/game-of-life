package main

type Color struct {
	r uint32
	g uint32
	b uint32
	a uint32
}

func NewColor(r, g, b, a uint32) Color {
	return Color{r, g, b, a}
}

func (c Color) RGBA() (r, g, b, a uint32) {
	return c.r * 256, c.g * 256, c.b * 256, c.a * 256
}

var Red = NewColor(255, 0, 0, 255)
var Green = NewColor(0, 255, 0, 255)
var Blue = NewColor(0, 0, 255, 255)
