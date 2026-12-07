package main

// newTrialJob 构造题面的 9×9 三色分色试单。
func newTrialJob(budget int) *Job {
	n := 9
	red := make([][]int, n)
	for y := 0; y < n; y++ {
		red[y] = make([]int, n)
		for x := range red[y] {
			red[y][x] = -1
		}
	}
	// 红片第 4 行仅第 3、4、7 列有效，灰度 80、120、200。
	red[4][3] = 80
	red[4][4] = 120
	red[4][7] = 200

	green := make([][]int, n)
	blue := make([][]int, n)
	for y := 0; y < n; y++ {
		green[y] = make([]int, n)
		blue[y] = make([]int, n)
		for x := 0; x < n; x++ {
			if y == 4 {
				green[y][x] = 90 // 绿片仅第 4 行有效
			} else {
				green[y][x] = -1
			}
			blue[y][x] = 140 // 蓝片全有效
		}
	}

	plates := map[string]*Plate{
		"red": {
			Width: n, Height: n, CenterX: 4.0 / 8, CenterY: 4.0 / 8,
			K1: 1, K2: 0, Values: red,
		},
		"green": {
			Width: n, Height: n, CenterX: .5, CenterY: .5,
			K1: 0, K2: 0, Values: green,
		},
		"blue": {
			Width: n, Height: n, CenterX: .5, CenterY: .5,
			K1: 0, K2: 0, Values: blue,
		},
	}

	// 三块单格补扫都在红片第 4 行。
	single := func(id string, x, value, cost int) *Tile {
		return &Tile{
			ID: id, Color: "red", X: x, Y: 4, Width: 1, Height: 1,
			Values: [][]int{{value}},
			Valid:  [][]bool{{true}},
			Cost:   cost,
		}
	}
	tiles := []*Tile{
		single("R2", 2, 32, 2),
		single("R5", 5, 64, 1),
		single("R6", 6, 160, 1),
	}
	return &Job{Plates: plates, Tiles: tiles, Budget: budget}
}
