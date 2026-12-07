package main

// buildRaster 对画布每个整数像素分别逆向取样三色；三色齐全才不透明。
func buildRaster(j *Job, selected []*Tile) (*Raster, error) {
	w, h := j.Plates["red"].Width, j.Plates["red"].Height
	merged := make([]*mergedPlate, 3)
	for ci, name := range colorNames {
		m, err := mergeTiles(j, name, selected)
		if err != nil {
			return nil, err
		}
		merged[ci] = m
	}
	r := &Raster{
		Width:  w,
		Height: h,
		Values: make([][][3]int, h),
		Valid:  make([][]bool, h),
		Proof:  make([][]*PixelProof, h),
	}
	for y := 0; y < h; y++ {
		r.Values[y] = make([][3]int, w)
		r.Valid[y] = make([]bool, w)
		r.Proof[y] = make([]*PixelProof, w)
		for x := 0; x < w; x++ {
			pp := &PixelProof{X: x, Y: y, Read: map[string]*ChannelProof{}}
			allValid := true
			var rgb [3]int
			for ci, name := range colorNames {
				plate := j.Plates[name]
				sp := sourcePoint(x, y, plate)
				v, corners, ok := sampleChannel(merged[ci], sp)
				if !ok {
					allValid = false
				}
				rgb[ci] = v
				pp.Read[name] = &ChannelProof{
					SourceX: sp.X, SourceY: sp.Y, Value: v, Corners: corners,
				}
			}
			pp.RGB = rgb
			r.Values[y][x] = rgb
			r.Valid[y][x] = allValid
			r.Proof[y][x] = pp
		}
	}
	return r, nil
}

// largestRectangle 返回有效掩模中面积最大的全有效整数矩形（并列取靠上、靠左）。
func largestRectangle(r *Raster) Box {
	hist := make([]int, r.Width)
	best := Box{}
	for y := 0; y < r.Height; y++ {
		for x := 0; x < r.Width; x++ {
			if r.Valid[y][x] {
				hist[x]++
			} else {
				hist[x] = 0
			}
		}
		stack := []int{}
		for x := 0; x <= r.Width; x++ {
			cur := 0
			if x < r.Width {
				cur = hist[x]
			}
			for len(stack) > 0 {
				top := stack[len(stack)-1]
				if hist[top] <= cur {
					break
				}
				stack = stack[:len(stack)-1]
				left := 0
				if len(stack) > 0 {
					left = stack[len(stack)-1] + 1
				}
				boxH := hist[top]
				b := Box{X: left, Y: y - boxH + 1, W: x - left, H: boxH}
				if b.W*b.H > best.W*best.H {
					best = b
				}
			}
			stack = append(stack, x)
		}
	}
	return best
}
