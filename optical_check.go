package main

import (
	"fmt"
	"math"
)

func monotonic(m Model, in Input) error {
	w, h := len(in.Pixels[0]), len(in.Pixels)
	rmax := 0.0
	for _, x := range []float64{0, float64(w - 1)} {
		for _, y := range []float64{0, float64(h - 1)} {
			rmax = math.Max(rmax, radius2(normalized(x, y, w, h, in)))
		}
	}
	f := func(t float64) float64 { return 1 + 3*m.K1*t + 5*m.K2*t*t }
	min := math.Min(f(0), f(rmax))
	if m.K2 > 0 {
		t := -3 * m.K1 / (10 * m.K2)
		if t > 0 && t < rmax {
			min = math.Min(min, f(t))
		}
	}
	if min <= .01 || !finite(min) {
		return fmt.Errorf("non-monotonic lens mapping for the requested image")
	}
	return nil
}
