package main

func radius2(p Point) float64 { return p.X*p.X + p.Y*p.Y }
func distort(p Point, m Model) Point {
	r := radius2(p)
	f := 1 + m.K1*r + m.K2*r*r
	return Point{p.X * f, p.Y * f}
}
