package main

import "math"

func sample(pixels [][]int, p Point) (int, bool) {
	w, h := len(pixels[0]), len(pixels)
	if p.X < -1e-8 || p.Y < -1e-8 || p.X > float64(w-1)+1e-8 || p.Y > float64(h-1)+1e-8 {
		return 0, false
	}
	x, y := clamp(p.X, 0, float64(w-1)), clamp(p.Y, 0, float64(h-1))
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	x1, y1 := min(x0+1, w-1), min(y0+1, h-1)
	fx, fy := x-float64(x0), y-float64(y0)
	v := (1-fy)*((1-fx)*float64(pixels[y0][x0])+fx*float64(pixels[y0][x1])) + fy*((1-fx)*float64(pixels[y1][x0])+fx*float64(pixels[y1][x1]))
	return int(math.Round(v)), true
}
