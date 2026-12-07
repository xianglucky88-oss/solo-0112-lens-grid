package main

import "math"

// remapRotated builds the uncropped, same-size paper-upright proof.
//
// For every finished proof pixel we first invert the common paper rotation to
// obtain the radial-corrected coordinate, apply the selected forward radial
// model to obtain the complete source position, and only then call the
// existing bilinear interpolation once. Validity comes from that source
// position, so the largest valid rectangle can be used for cropping.
func remapRotated(in Input, plan *EdgePlan) Raster {
	h, w := len(in.Pixels), len(in.Pixels[0])
	r := Raster{W: w, H: h, Pixels: make([][]int, h), Valid: make([][]bool, h)}
	c, s := math.Cos(plan.AngleRadians), math.Sin(plan.AngleRadians)
	m := plan.Model
	for y := 0; y < h; y++ {
		r.Pixels[y] = make([]int, w)
		r.Valid[y] = make([]bool, w)
		for x := 0; x < w; x++ {
			z := normalized(float64(x), float64(y), w, h, in)
			// z = R(theta) t, therefore t = R(-theta) z.
			t := Point{
				X: c*z.X + s*z.Y,
				Y: -s*z.X + c*z.Y,
			}
			source := pixel(distort(t, m), w, h, in)
			r.Pixels[y][x], r.Valid[y][x] = sample(in.Pixels, source)
		}
	}
	return r
}
