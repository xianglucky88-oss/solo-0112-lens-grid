package main

import (
	"bytes"
	"fmt"
	"image/png"
)

func runChecks() error {
	if err := checkBudget(0); err != nil {
		return err
	}
	if err := checkBudget(1); err != nil {
		return err
	}
	if err := checkBudget(2); err != nil {
		return err
	}
	if err := checkIsolatedTiles(); err != nil {
		return err
	}
	return nil
}

func checkBudget(budget int) error {
	job := newTrialJob(budget)
	sol, err := Solve(job)
	if err != nil {
		return err
	}
	switch budget {
	case 0, 1:
		if sol.Cost != 0 || len(sol.Selected) != 0 {
			return fmt.Errorf("预算 %d 应选零费用集合，实际费用 %d", budget, sol.Cost)
		}
		if !sol.HasCrop || sol.Crop != (Box{X: 4, Y: 4, W: 1, H: 1}) {
			return fmt.Errorf("预算 %d 裁框错误: %+v", budget, sol.Crop)
		}
		if rgb := sol.Raster.Values[4][4]; rgb != [3]int{120, 90, 140} {
			return fmt.Errorf("预算 %d 中心像素颜色错误: %v", budget, rgb)
		}
	case 2:
		if sol.Cost != 2 || len(sol.Selected) != 2 {
			return fmt.Errorf("预算 2 应启用两块，实际 %d 块费用 %d", len(sol.Selected), sol.Cost)
		}
		ids := map[string]bool{}
		for _, id := range sol.TileIDs {
			ids[id] = true
		}
		if !ids["R5"] || !ids["R6"] {
			return fmt.Errorf("预算 2 应选右侧 R5、R6，实际 %v", sol.TileIDs)
		}
		if !sol.HasCrop || sol.Crop != (Box{X: 4, Y: 4, W: 3, H: 1}) {
			return fmt.Errorf("预算 2 裁框应为三格 (4,4,3,1)，实际 %+v", sol.Crop)
		}
		want := [][3]int{{120, 90, 140}, {70, 90, 140}, {180, 90, 140}}
		for i, w := range want {
			if got := sol.Raster.Values[4][4+i]; got != w {
				return fmt.Errorf("预算 2 裁片第 %d 格颜色 %v，期望 %v", i, got, w)
			}
		}
		if err := checkIntegerPoint(sol); err != nil {
			return err
		}
		if err := checkTwoTileColor(sol); err != nil {
			return err
		}
		if err := checkPNGs(sol); err != nil {
			return err
		}
		if sol.validPixelCount() != 3 {
			return fmt.Errorf("未裁校样应有 3 个不透明像素，实际 %d", sol.validPixelCount())
		}
	}
	return nil
}

// checkIntegerPoint 核对整数取样点：中心列红片源点恰为整数 (4,4)，单角点权重为 1。
func checkIntegerPoint(sol *Solution) error {
	red := sol.Raster.Proof[4][4].Read["red"]
	if red.SourceX != 4 || red.SourceY != 4 {
		return fmt.Errorf("中心红片源点不是整数 (4,4): (%g,%g)", red.SourceX, red.SourceY)
	}
	if len(red.Corners) != 1 || red.Corners[0] != (Corner{X: 4, Y: 4, Weight: 1, Value: 120, Source: "original"}) {
		return fmt.Errorf("整数点角点证据错误: %+v", red.Corners)
	}
	green := sol.Raster.Proof[4][5].Read["green"]
	if green.SourceX != 5 || green.SourceY != 4 || green.Value != 90 {
		return fmt.Errorf("绿片整数取样证据错误: %+v", green)
	}
	return nil
}

// checkTwoTileColor 核对第 5 列红色由 R5、R6 两块补扫共同凑齐角点。
func checkTwoTileColor(sol *Solution) error {
	red := sol.Raster.Proof[4][5].Read["red"]
	if red.SourceX != 5.0625 || red.SourceY != 4 || red.Value != 70 {
		return fmt.Errorf("两块共补像素源点/灰度错误: %+v", red)
	}
	src := map[string]float64{}
	for _, c := range red.Corners {
		src[c.Source] += c.Weight
	}
	if len(red.Corners) != 2 || src["tile:R5"] != .9375 || src["tile:R6"] != .0625 {
		return fmt.Errorf("两块共补角点证据错误: %+v", red.Corners)
	}
	return nil
}

func checkPNGs(sol *Solution) error {
	full, err := png.Decode(bytes.NewReader(encodeFullPNG(sol.Raster)))
	if err != nil {
		return fmt.Errorf("未裁 PNG 无法解码: %w", err)
	}
	if full.Bounds().Dx() != 9 || full.Bounds().Dy() != 9 {
		return fmt.Errorf("未裁 PNG 尺寸错误: %v", full.Bounds())
	}
	opaque, transparent := 0, 0
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			_, _, _, a := full.At(x, y).RGBA()
			if a == 0 {
				transparent++
			} else if a == 0xffff {
				opaque++
			} else {
				return fmt.Errorf("未裁 PNG 出现半透明像素 (%d,%d)", x, y)
			}
		}
	}
	if opaque != 3 || transparent != 78 {
		return fmt.Errorf("未裁 PNG 透明边核对失败: 不透明 %d 透明 %d", opaque, transparent)
	}
	crop, err := png.Decode(bytes.NewReader(encodeCropPNG(sol.Raster, sol.Crop)))
	if err != nil {
		return fmt.Errorf("裁片 PNG 无法解码: %w", err)
	}
	if crop.Bounds().Dx() != 3 || crop.Bounds().Dy() != 1 {
		return fmt.Errorf("裁片 PNG 尺寸错误: %v", crop.Bounds())
	}
	for x := 0; x < 3; x++ {
		if _, _, _, a := crop.At(x, 0).RGBA(); a != 0xffff {
			return fmt.Errorf("裁片第 %d 格不是完全不透明", x)
		}
	}
	return nil
}

// checkIsolatedTiles 验证预算 1 时右侧单块只产生孤点，裁幅不增。
func checkIsolatedTiles() error {
	job := newTrialJob(1)
	for _, idx := range [][]int{{1}, {2}} { // 仅 R5 或仅 R6
		tiles := []*Tile{job.Tiles[idx[0]]}
		r, err := buildRaster(job, tiles)
		if err != nil {
			return err
		}
		b := largestRectangle(r)
		if b.W*b.H != 1 {
			return fmt.Errorf("单块 %s 不应增大裁幅，得到 %+v", tiles[0].ID, b)
		}
	}
	return nil
}
