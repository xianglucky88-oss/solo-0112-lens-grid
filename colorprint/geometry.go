package main

import (
	"fmt"
	"math"
)

type Point struct{ X, Y float64 }

// normalized 与既有单通道工作台一致：以 max(w-1,h-1)/2 为归一化半径。
func normalized(x, y float64, p *Plate) Point {
	scale := math.Max(float64(p.Width-1), float64(p.Height-1)) / 2
	return Point{
		X: (x - p.CenterX*float64(p.Width-1)) / scale,
		Y: (y - p.CenterY*float64(p.Height-1)) / scale,
	}
}

func denormalized(q Point, p *Plate) Point {
	scale := math.Max(float64(p.Width-1), float64(p.Height-1)) / 2
	return Point{
		X: q.X*scale + p.CenterX*float64(p.Width-1),
		Y: q.Y*scale + p.CenterY*float64(p.Height-1),
	}
}

func radius2(p Point) float64 { return p.X*p.X + p.Y*p.Y }

// distort 沿用 f = 1 + k1*r^2 + k2*r^4 的径向模型。
func distort(p Point, p2 *Plate) Point {
	r2 := radius2(p)
	f := 1 + p2.K1*r2 + p2.K2*r2*r2
	return Point{X: p.X * f, Y: p.Y * f}
}

// sourcePoint 返回画布整数像素在该色原片上的逆向取样坐标。
func sourcePoint(canvasX, canvasY int, p *Plate) Point {
	q := normalized(float64(canvasX), float64(canvasY), p)
	return denormalized(distort(q, p), p)
}

// lensMonotonic 保证视场内映射不折叠；沿用现有工作台判据。
func lensMonotonic(p *Plate) error {
	rmax2 := 0.0
	for _, x := range []float64{0, float64(p.Width - 1)} {
		for _, y := range []float64{0, float64(p.Height - 1)} {
			r2 := radius2(normalized(x, y, p))
			if r2 > rmax2 {
				rmax2 = r2
			}
		}
	}
	// g(t)=1+3k1*t+5k2*t^2, t=r^2
	g := func(t float64) float64 { return 1 + 3*p.K1*t + 5*p.K2*t*t }
	min := math.Min(g(0), g(rmax2))
	if p.K2 > 0 {
		t := -3 * p.K1 / (10 * p.K2)
		if t > 0 && t < rmax2 {
			min = math.Min(min, g(t))
		}
	}
	if min <= 0.01 || !finite(min) {
		return fmt.Errorf("色版径向映射在视场内不单调")
	}
	return nil
}
