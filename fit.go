package main

import (
	"fmt"
	"math"
)

func fit(obs []Observation) (Model, error) {
	var aa, ab, bb, ay, by float64
	for _, o := range obs {
		r2 := radius2(o.Ideal)
		if r2 < 1e-8 {
			continue
		}
		a, b := r2, r2*r2
		y := (o.Measured.X*o.Ideal.X+o.Measured.Y*o.Ideal.Y)/r2 - 1
		aa += a * a
		ab += a * b
		bb += b * b
		ay += a * y
		by += b * y
	}
	det := aa*bb - ab*ab
	if math.Abs(det) < 1e-9 {
		return Model{}, fmt.Errorf("calibration observations lack different radii")
	}
	return Model{(ay*bb - by*ab) / det, (by*aa - ay*ab) / det}, nil
}
