package main

const productName = "镜格校直台"
const productDescription = "依据镜头径向模型逆向取样校直图格。可由标定点拟合光学参数，检查残差、像场有效覆盖及裁切。"

var fieldLabels = map[string]string{"pixels": "输入灰度图 (0..255 二维格)", "k1": "一次径向系数", "k2": "二次径向系数", "centerX": "光心 X（比例）", "centerY": "光心 Y（比例）", "auto": "用标定观测拟合系数", "observations": "理想点与观测点（归一化坐标）", "crop": "裁切完整有效矩形"}

type Point struct{ X, Y float64 }
type Observation struct {
	Ideal    Point
	Measured Point
}
type Input struct {
	Pixels       [][]int       `json:"pixels"`
	K1           float64       `json:"k1"`
	K2           float64       `json:"k2"`
	CenterX      float64       `json:"centerX"`
	CenterY      float64       `json:"centerY"`
	Auto         bool          `json:"auto"`
	Observations []Observation `json:"observations"`
	Crop         bool          `json:"crop"`
}
type Model struct{ K1, K2 float64 }
type Box struct{ X, Y, W, H int }
type Raster struct {
	Pixels [][]int
	Valid  [][]bool
	W, H   int
}
type Correction struct {
	Model     Model
	Raster    Raster
	Crop      Box
	Coverage  float64
	Residuals []float64
	RMSE      float64
}
