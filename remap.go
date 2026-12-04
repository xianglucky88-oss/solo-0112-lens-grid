package main

func remap(in Input, m Model) Raster {
	h, w := len(in.Pixels), len(in.Pixels[0])
	r := Raster{W: w, H: h, Pixels: make([][]int, h), Valid: make([][]bool, h)}
	for y := 0; y < h; y++ {
		r.Pixels[y] = make([]int, w)
		r.Valid[y] = make([]bool, w)
		for x := 0; x < w; x++ {
			p := pixel(distort(normalized(float64(x), float64(y), w, h, in), m), w, h, in)
			r.Pixels[y][x], r.Valid[y][x] = sample(in.Pixels, p)
		}
	}
	return r
}
