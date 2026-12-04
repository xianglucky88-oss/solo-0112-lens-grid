package main

import "fmt"

func report(in Input, c Correction) Result {
	o := Result{Metrics: []Metric{{"K1", num(c.Model.K1)}, {"K2", num(c.Model.K2)}, {"有效像素", fmt.Sprintf("%.1f%%", c.Coverage*100)}, {"标定 RMSE", num(c.RMSE)}, {"交付尺寸", fmt.Sprintf("%d × %d", c.Crop.W, c.Crop.H)}}, Columns: []string{"标定点", "偏差"}, Rows: make([][]string, 0, len(c.Residuals)), Preview: visualize(in, c)}
	for i, r := range c.Residuals {
		o.Rows = append(o.Rows, []string{fmt.Sprint(i + 1), num(r)})
	}
	o.Artifacts = []Artifact{artifact("rectified.png", "image/png", encodeRaster(c.Raster, c.Crop)), jsonArtifact("calibration.json", map[string]any{"model": c.Model, "crop": c.Crop, "coverage": c.Coverage, "residuals": c.Residuals})}
	return o
}
