package main

import "math"

// mergedPlate 是某色原片在一组已付费图块启用后的可读网格。
type mergedPlate struct {
	width, height int
	values        [][]int
	readable      [][]bool
	source        [][]string // original 或 tile:<id>
}

// mergeTiles 合并原片好格与已付费图块的有效读数。
// 坏格仍不可读；同一坏格在多块补扫上的灰度必须一致。
func mergeTiles(j *Job, color string, selected []*Tile) (*mergedPlate, error) {
	p := j.Plates[color]
	m := &mergedPlate{
		width:  p.Width,
		height: p.Height,
		values: make([][]int, p.Height),
		readable: make([][]bool, p.Height),
		source: make([][]string, p.Height),
	}
	for y := 0; y < p.Height; y++ {
		m.values[y] = make([]int, p.Width)
		m.readable[y] = make([]bool, p.Width)
		m.source[y] = make([]string, p.Width)
		for x := 0; x < p.Width; x++ {
			if p.Values[y][x] != -1 {
				m.values[y][x] = p.Values[y][x]
				m.readable[y][x] = true
				m.source[y][x] = "original"
			}
		}
	}
	for _, t := range selected {
		if t.Color != color {
			continue
		}
		for ty := 0; ty < t.Height; ty++ {
			for tx := 0; tx < t.Width; tx++ {
				if !t.Valid[ty][tx] {
					continue // 付费图块内的坏点仍无读数
				}
				x, y := t.X+tx, t.Y+ty
				v := t.Values[ty][tx]
				if m.readable[y][x] {
					if m.values[y][x] != v {
						return nil, errConflict(color, x, y, m.values[y][x], v, t.ID, m.source[y][x])
					}
					continue
				}
				m.values[y][x] = v
				m.readable[y][x] = true
				m.source[y][x] = "tile:" + t.ID
			}
		}
	}
	return m, nil
}

func errConflict(color string, x, y, oldV, newV int, tileID, oldSource string) error {
	return &mergeError{color: color, x: x, y: y, oldV: oldV, newV: newV, tileID: tileID, oldSource: oldSource}
}

type mergeError struct {
	color             string
	x, y              int
	oldV, newV        int
	tileID, oldSource string
}

func (e *mergeError) Error() string {
	return "同一坏格的补扫灰度不一致: " + e.color
}

// sampleChannel 按双线性取样；每个正权重角点都必须有读数，色版才有效。
// 角点可以由不同的已付费图块补齐。
func sampleChannel(m *mergedPlate, sp Point) (int, []Corner, bool) {
	const eps = 1e-8
	if sp.X < -eps || sp.Y < -eps || sp.X > float64(m.width-1)+eps || sp.Y > float64(m.height-1)+eps {
		return 0, nil, false
	}
	x := math.Min(math.Max(sp.X, 0), float64(m.width-1))
	y := math.Min(math.Max(sp.Y, 0), float64(m.height-1))
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := min(x0+1, m.width-1)
	y1 := min(y0+1, m.height-1)
	fx, fy := x-float64(x0), y-float64(y0)
	weights := [4]float64{
		(1 - fx) * (1 - fy),
		fx * (1 - fy),
		(1 - fx) * fy,
		fx * fy,
	}
	corners := [4][2]int{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}
	proof := make([]Corner, 0, 4)
	acc := 0.0
	weightSum := 0.0
	for i, w := range weights {
		if w <= eps {
			continue
		}
		cx, cy := corners[i][0], corners[i][1]
		if !m.readable[cy][cx] {
			return 0, nil, false
		}
		v := m.values[cy][cx]
		acc += w * float64(v)
		weightSum += w
		proof = append(proof, Corner{
			X: cx, Y: cy, Weight: w, Value: v, Source: m.source[cy][cx],
		})
	}
	if weightSum <= eps {
		return 0, nil, false
	}
	return int(math.Round(acc / weightSum)), proof, true
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
