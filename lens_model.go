package main

const productName = "镜格校直台"
const productDescription = "依据镜头径向模型逆向取样校直图格；支持原点标定、共享横/竖直边标定、疑点移除预算、旋正未裁校样、有效覆盖与视场裁切。"

var fieldLabels = map[string]string{"pixels": "输入灰度图 (0..255 二维格)", "k1": "一次径向系数（工单初值）", "k2": "二次径向系数（工单初值）", "centerX": "光心 X（比例）", "centerY": "光心 Y（比例）", "auto": "用标定观测拟合系数", "observations": "理想点与观测点（归一化坐标）", "crop": "裁切完整有效矩形", "edges": "直边标定工单（横/竖组、容差、疑点、共享预算、系数候选）", "edgeGroups": "顶层直边组别名（通常使用 edges）", "edgeWorkOrder": "直边工单别名", "straightEdges": "直边工单别名"}

type Point struct{ X, Y float64 }
type Observation struct {
	Ideal    Point
	Measured Point
}
type Input struct {
	Pixels       [][]int        `json:"pixels"`
	K1           float64        `json:"k1"`
	K2           float64        `json:"k2"`
	CenterX      float64        `json:"centerX"`
	CenterY      float64        `json:"centerY"`
	Auto         bool           `json:"auto"`
	Observations []Observation  `json:"observations"`
	Crop         bool           `json:"crop"`
	Edges        *EdgeWorkOrder `json:"edges,omitempty"`

	// Compatibility aliases for work orders that place the edge contract at
	// the top level. Normalized by normalizeEdgeAliases after decoding.
	EdgeGroups       []EdgeGroup    `json:"edgeGroups,omitempty"`
	EdgeWorkOrderAlt *EdgeWorkOrder `json:"edgeWorkOrder,omitempty"`
	StraightEdges    *EdgeWorkOrder `json:"straightEdges,omitempty"`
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
	Edge      *EdgePlan
}
