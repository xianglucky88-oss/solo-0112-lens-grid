package main

// betterSolution 先比可印像素（裁框面积），再比费用；并列时保留先遇到的方案。
func betterSolution(cand, best *Solution) bool {
	candArea, bestArea := 0, 0
	if cand.HasCrop {
		candArea = cand.Crop.W * cand.Crop.H
	}
	if best.HasCrop {
		bestArea = best.Crop.W * best.Crop.H
	}
	if candArea != bestArea {
		return candArea > bestArea
	}
	return cand.Cost < best.Cost
}

// Solve 枚举所有预算内的已付费图块组合（最多 16 块，共 65536 组）。
// 未裁校样与裁片始终使用同一组已付费图块。
func Solve(j *Job) (*Solution, error) {
	if err := validateJob(j); err != nil {
		return nil, err
	}
	for _, name := range colorNames {
		if err := lensMonotonic(j.Plates[name]); err != nil {
			return nil, err
		}
	}
	n := len(j.Tiles)
	var best *Solution
	for mask := 0; mask < (1 << n); mask++ {
		idx := []int{}
		tiles := []*Tile{}
		cost := 0
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				idx = append(idx, i)
				tiles = append(tiles, j.Tiles[i])
				cost += j.Tiles[i].Cost
			}
		}
		if cost > j.Budget {
			continue
		}
		r, err := buildRaster(j, tiles)
		if err != nil {
			return nil, err
		}
		crop := largestRectangle(r)
		sol := &Solution{
			Job:      j,
			Selected: idx,
			TileIDs:  make([]string, 0, len(idx)),
			Cost:     cost,
			Raster:   r,
			Crop:     crop,
			HasCrop:  crop.W > 0 && crop.H > 0,
		}
		for _, i := range idx {
			sol.TileIDs = append(sol.TileIDs, j.Tiles[i].ID)
		}
		if best == nil || betterSolution(sol, best) {
			best = sol
		}
	}
	return best, nil
}

// validPixelCount 统计未裁校样上三色齐全的像素数。
func (s *Solution) validPixelCount() int {
	n := 0
	for _, row := range s.Raster.Valid {
		for _, v := range row {
			if v {
				n++
			}
		}
	}
	return n
}
