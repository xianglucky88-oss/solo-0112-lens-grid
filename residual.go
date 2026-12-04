package main

import "math"

func residuals(obs []Observation, m Model) ([]float64, float64) {
	out := make([]float64, len(obs))
	s := 0.0
	for i, o := range obs {
		v := distort(o.Ideal, m)
		out[i] = math.Hypot(v.X-o.Measured.X, v.Y-o.Measured.Y)
		s += out[i] * out[i]
	}
	if len(out) == 0 {
		return out, 0
	}
	return out, math.Sqrt(s / float64(len(out)))
}
