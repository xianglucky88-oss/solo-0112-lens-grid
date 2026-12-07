package main

import "fmt"

// Plate 是一张分色原片：Values 中 -1 表示坏格/无读数。
type Plate struct {
	Width   int     `json:"width"`
	Height  int     `json:"height"`
	CenterX float64 `json:"centerX"`
	CenterY float64 `json:"centerY"`
	K1      float64 `json:"k1"`
	K2      float64 `json:"k2"`
	Values  [][]int `json:"values"`
}

// Tile 是一块可付费启用的补扫图块，只属于一个色版。
type Tile struct {
	ID     string    `json:"id"`
	Color  string    `json:"color"` // red | green | blue
	X      int       `json:"x"`
	Y      int       `json:"y"`
	Width  int       `json:"width"`
	Height int       `json:"height"`
	Values [][]int   `json:"values"`
	Valid  [][]bool  `json:"valid"`
	Cost   int       `json:"cost"`
}

// Job 是一份补扫选购工单。
type Job struct {
	Plates map[string]*Plate `json:"plates"`
	Tiles  []*Tile           `json:"tiles"`
	Budget int               `json:"budget"`
}

// Corner 记录双线性一个正权重角点的读数来源。
type Corner struct {
	X      int     `json:"x"`
	Y      int     `json:"y"`
	Weight float64 `json:"weight"`
	Value  int     `json:"value"`
	Source string  `json:"source"` // original 或 tile:<id>
}

// ChannelProof 是一个色版取样点的完整证据。
type ChannelProof struct {
	SourceX float64  `json:"sourceX"`
	SourceY float64  `json:"sourceY"`
	Value   int      `json:"value"`
	Corners []Corner `json:"corners"`
}

// PixelProof 汇总一个画布像素三个色版的取样证据。
type PixelProof struct {
	X    int                      `json:"x"`
	Y    int                      `json:"y"`
	RGB  [3]int                   `json:"rgb"`
	Read map[string]*ChannelProof `json:"read"`
}

// Raster 是校直画布上的彩色结果。
type Raster struct {
	Width   int            `json:"-"`
	Height  int            `json:"-"`
	Values  [][][3]int     `json:"-"`
	Valid   [][]bool       `json:"-"`
	Proof   [][]*PixelProof `json:"-"`
}

// Box 是画布上的整数裁框，坐标从左上角 0 开始。
type Box struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"width"`
	H int `json:"height"`
}

// Solution 是一个已付费图块集合对应的解。
type Solution struct {
	Job       *Job           `json:"-"`
	Selected  []int          `json:"selectedTileIndexes"`
	TileIDs   []string       `json:"selectedTileIds"`
	Cost      int            `json:"totalCost"`
	Raster    *Raster        `json:"-"`
	Crop      Box            `json:"crop"`
	HasCrop   bool           `json:"hasPrintableCrop"`
}

var colorIndex = map[string]int{"red": 0, "green": 1, "blue": 2}
var colorNames = []string{"red", "green", "blue"}

func validateJob(j *Job) error {
	if len(j.Plates) != 3 {
		return fmt.Errorf("需要 red/green/blue 三张色版")
	}
	w, h := 0, 0
	for ci, name := range colorNames {
		p, ok := j.Plates[name]
		if !ok {
			return fmt.Errorf("缺少色版 %s", name)
		}
		if ci == 0 {
			w, h = p.Width, p.Height
		}
		if p.Width != w || p.Height != h {
			return fmt.Errorf("三色原片和画布必须同尺寸")
		}
		if p.Width <= 0 || p.Height <= 0 || len(p.Values) != p.Height {
			return fmt.Errorf("%s 尺寸与数据不一致", name)
		}
		for y, row := range p.Values {
			if len(row) != p.Width {
				return fmt.Errorf("%s 第 %d 行宽度错误", name, y)
			}
			for _, v := range row {
				if v != -1 && (v < 0 || v > 255) {
					return fmt.Errorf("%s 灰度必须为 0..255 或 -1(坏格)", name)
				}
			}
		}
		if !finite(p.K1) || !finite(p.K2) || !finite(p.CenterX) || !finite(p.CenterY) ||
			p.CenterX < 0 || p.CenterX > 1 || p.CenterY < 0 || p.CenterY > 1 {
			return fmt.Errorf("%s 光学参数非法", name)
		}
	}
	if len(j.Tiles) > 16 {
		return fmt.Errorf("每份工单至多 16 块补扫")
	}
	if j.Budget < 0 {
		return fmt.Errorf("预算不能为负")
	}
	for ti, t := range j.Tiles {
		if _, ok := colorIndex[t.Color]; !ok {
			return fmt.Errorf("补扫 %d 色版非法", ti)
		}
		if t.Cost <= 0 {
			return fmt.Errorf("补扫 %d 费用必须为正整数", ti)
		}
		if t.Width <= 0 || t.Height <= 0 || t.X < 0 || t.Y < 0 {
			return fmt.Errorf("补扫 %d 矩形位置非法", ti)
		}
		p := j.Plates[t.Color]
		if t.X+t.Width > p.Width || t.Y+t.Height > p.Height {
			return fmt.Errorf("补扫 %d 超出原片范围", ti)
		}
		if len(t.Values) != t.Height || len(t.Valid) != t.Height {
			return fmt.Errorf("补扫 %d 数据尺寸不符", ti)
		}
		for y := 0; y < t.Height; y++ {
			if len(t.Values[y]) != t.Width || len(t.Valid[y]) != t.Width {
				return fmt.Errorf("补扫 %d 第 %d 行宽度错误", ti, y)
			}
			for x := 0; x < t.Width; x++ {
				v := t.Values[y][x]
				if v < 0 || v > 255 {
					return fmt.Errorf("补扫 %d 灰度越界", ti)
				}
			}
		}
	}
	return nil
}

func finite(v float64) bool {
	return v == v && v > -1e300 && v < 1e300
}
