package main

import "math"

func demo() Input {
	n := 48
	in := Input{Pixels: make([][]int, n), K1: -.12, K2: .035, CenterX: .5, CenterY: .5, Auto: true, Crop: true}
	m := Model{in.K1, in.K2}
	for _, p := range []Point{{.2, .3}, {-.6, .3}, {.8, -.5}, {-.65, -.7}, {1, .3}} {
		in.Observations = append(in.Observations, Observation{p, distort(p, m)})
	}
	for y := 0; y < n; y++ {
		in.Pixels[y] = make([]int, n)
		for x := 0; x < n; x++ {
			p := normalized(float64(x), float64(y), n, n, in)
			r := math.Sqrt(radius2(p))
			u := r
			for i := 0; i < 12 && r > 1e-10; i++ {
				u -= (u*(1+m.K1*u*u+m.K2*u*u*u*u) - r) / (1 + 3*m.K1*u*u + 5*m.K2*u*u*u*u)
			}
			q := p
			if r > 1e-10 {
				q = Point{p.X * u / r, p.Y * u / r}
			}
			v := pixel(q, n, n, in)
			if math.Abs(v.X-math.Round(v.X/6)*6) < .7 || math.Abs(v.Y-math.Round(v.Y/6)*6) < .7 {
				in.Pixels[y][x] = 35
			} else {
				in.Pixels[y][x] = 230
			}
		}
	}
	return in
}
