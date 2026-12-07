package main

import "fmt"

func runEdge(in Input) (Result, error) {
	plan, err := SolveEdge(in)
	if err != nil {
		return Result{}, err
	}
	if plan == nil {
		return Result{}, fmt.Errorf("直边标定未产生方案")
	}
	if in.Auto && len(in.Observations) >= 3 {
		if _, err := fit(in.Observations); err != nil {
			return Result{}, err
		}
	}
	r := remapRotated(in, plan)
	coverage := coverage(r)
	autoCrop := largestRectangle(r)
	if autoCrop.W == 0 || autoCrop.H == 0 {
		return Result{}, fmt.Errorf("旋正稿没有可裁的完全有效区域")
	}
	plan.Crop = autoCrop

	deliveryCrop := allBounds(r)
	if in.Crop {
		deliveryCrop = autoCrop
	}
	residuals, rmse := residuals(in.Observations, plan.Model)
	c := Correction{
		Model:     plan.Model,
		Raster:    r,
		Crop:      deliveryCrop,
		Coverage:  coverage,
		Residuals: residuals,
		RMSE:      rmse,
		Edge:      plan,
	}
	return edgeReport(in, c, plan, autoCrop), nil
}
