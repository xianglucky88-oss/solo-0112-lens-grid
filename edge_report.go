package main

import (
	"encoding/base64"
	"fmt"
)

func edgeReport(in Input, c Correction, plan *EdgePlan, crop Box) Result {
	statusText := map[string]string{
		"required":         "必留",
		"retained-suspect": "疑点留用",
		"removed-suspect":  "疑点移除",
	}
	columns := []string{"组", "边向", "点号", "源 X", "源 Y", "校样 X", "校样 Y", "状态", "半带宽/容差"}
	rows := make([][]string, 0, len(plan.Points))
	ratioByGroup := map[int]float64{}
	orientationByGroup := map[int]string{}
	for _, g := range plan.Groups {
		ratioByGroup[g.Index] = g.Ratio
		orientationByGroup[g.Index] = map[string]string{"horizontal": "横边", "vertical": "竖边"}[g.Orientation]
	}
	for _, p := range plan.Points {
		rows = append(rows, []string{
			fmt.Sprintf("%d", p.Group+1),
			orientationByGroup[p.Group],
			fmt.Sprintf("%d", p.Index+1),
			num(p.Source.X),
			num(p.Source.Y),
			num(p.Proof.X),
			num(p.Proof.Y),
			statusText[p.Status],
			fmt.Sprintf("%.3f / %.3f = %.3f", groupHalf(plan, p.Group), groupTol(plan, p.Group), ratioByGroup[p.Group]),
		})
	}

	metrics := []Metric{
		{Label: "选中 K1", Value: num(plan.Model.K1)},
		{Label: "选中 K2", Value: num(plan.Model.K2)},
		{Label: "纸面旋正角", Value: fmt.Sprintf("%.4f°", plan.AngleDegrees)},
		{Label: "共享移除", Value: fmt.Sprintf("%d / %d", plan.RemovalCount, plan.Budget)},
		{Label: "带形目标", Value: num(plan.Objective)},
		{Label: "系数初值距离", Value: num(plan.ModelDistance)},
		{Label: "有效像素", Value: fmt.Sprintf("%.1f%%", c.Coverage*100)},
		{Label: "可裁尺寸", Value: fmt.Sprintf("%d × %d", crop.W, crop.H)},
		{Label: "原标定 RMSE", Value: num(c.RMSE)},
	}

	proofPNG := encodeRaster(c.Raster, allBounds(c.Raster))
	cropPNG := encodeRaster(c.Raster, crop)
	deliveryPNG := encodeRaster(c.Raster, c.Crop)
	mapping := map[string]any{
		"sourceCoordinateSystem": "PNG pixel array indices; origin at top-left",
		"proofCoordinateSystem":  "uncropped rotated proof uses the same width and height and pixel-index coordinates",
		"centerPixel":            edgeCenterPixel(in),
		"normalizedScale":        edgeFrameScale(in),
		"rotationConvention":     "z = R(theta)t with R=[[cos,-sin],[sin,cos]] in x-right/y-down pixel coordinates; proofPixel = centerPixel + scale*z",
		"angleRadians":           plan.AngleRadians,
		"cropBoxInProofPixels":   crop,
		"croppedPngMapping":      "edge-crop.png pixel (x,y) is proof pixel (crop.X+x,crop.Y+y)",
		"sourceMapping":          "for each proof pixel p: z=normalized(p); t=R(-theta)z; q=distort(t,model); source=pixel(q); then original interpolation",
		"markersBurnedIntoImage": false,
	}
	reportJSON := map[string]any{
		"edge":                plan,
		"coverage":            c.Coverage,
		"residuals":           c.Residuals,
		"rmse":                c.RMSE,
		"crop":                crop,
		"cropArtifact":        "edge-crop.png",
		"proofArtifact":       "edge-proof.png",
		"coordinateMapping":   mapping,
		"previewIsSVGOverlay": true,
	}
	artifacts := []Artifact{
		artifact("edge-proof.png", "image/png", proofPNG),
		artifact("edge-crop.png", "image/png", cropPNG),
		artifact("rectified.png", "image/png", deliveryPNG),
		jsonArtifact("edge-calibration.json", reportJSON),
		jsonArtifact("calibration.json", map[string]any{"model": c.Model, "crop": c.Crop, "coverage": c.Coverage, "residuals": c.Residuals}),
	}

	return Result{
		Metrics:   metrics,
		Columns:   columns,
		Rows:      rows,
		Preview:   edgeVisualize(in, c.Raster, plan, crop),
		Artifacts: artifacts,
		Edge:      plan,
	}
}

func groupHalf(plan *EdgePlan, group int) float64 {
	for _, g := range plan.Groups {
		if g.Index == group {
			return g.HalfBandPixels
		}
	}
	return 0
}

func groupTol(plan *EdgePlan, group int) float64 {
	for _, g := range plan.Groups {
		if g.Index == group {
			return g.Tolerance
		}
	}
	return 0
}

func pngDataURI(b []byte) string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
}
