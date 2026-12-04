package main

func coverage(r Raster) float64 {
	n := 0
	for _, row := range r.Valid {
		for _, v := range row {
			if v {
				n++
			}
		}
	}
	return float64(n) / float64(r.W*r.H)
}
func allBounds(r Raster) Box { return Box{0, 0, r.W, r.H} }
