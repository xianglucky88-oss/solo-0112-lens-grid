package main

import "math"

func normalized(x, y float64, w, h int, in Input) Point {
	scale := math.Max(float64(w-1), float64(h-1)) / 2
	return Point{(x - in.CenterX*float64(w-1)) / scale, (y - in.CenterY*float64(h-1)) / scale}
}
func pixel(p Point, w, h int, in Input) Point {
	scale := math.Max(float64(w-1), float64(h-1)) / 2
	return Point{p.X*scale + in.CenterX*float64(w-1), p.Y*scale + in.CenterY*float64(h-1)}
}
