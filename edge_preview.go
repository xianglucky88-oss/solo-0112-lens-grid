package main

import (
	"fmt"
	"math"
)

var edgeColors = []string{"#1f77b4", "#2e9d57", "#d95d35", "#8e44ad", "#008b8b", "#e67e22"}

type edgePanelLayout struct {
	x, y, w, h float64
	scale      float64
	ix, iy     float64
	iw, ih     float64
}

func edgePanelLayoutFor(panel edgePanel, w, h int) edgePanelLayout {
	contentX := panel.x + 18
	contentY := panel.y + 44
	contentW := panel.w - 36
	contentH := panel.h - 62
	scale := math.Min(contentW/float64(w), contentH/float64(h))
	iw := float64(w) * scale
	ih := float64(h) * scale
	ix := contentX + (contentW-iw)/2
	iy := contentY + (contentH-ih)/2
	return edgePanelLayout{x: panel.x, y: panel.y, w: panel.w, h: panel.h, scale: scale, ix: ix, iy: iy, iw: iw, ih: ih}
}

func (l edgePanelLayout) mapX(x float64) float64 { return l.ix + x*l.scale }
func (l edgePanelLayout) mapY(y float64) float64 { return l.iy + y*l.scale }

func edgeVisualize(in Input, r Raster, plan *EdgePlan, crop Box) string {
	w, h := len(in.Pixels[0]), len(in.Pixels)
	d := picture(1280, 780)
	d.rect(0, 0, 1280, 780, "#eef4f7")
	d.text(28, 38, "直边标定校样：每组中线、留用点与未使用疑点（标记为 SVG 叠加，不烧入 PNG）", "#214250")
	summary := fmt.Sprintf("K1=%s  K2=%s  旋正角=%+.4f°  共享移除 %d/%d  带形目标 %s  系数距离 %s",
		num(plan.Model.K1), num(plan.Model.K2), plan.AngleDegrees, plan.RemovalCount, plan.Budget, num(plan.Objective), num(plan.ModelDistance))
	d.text(28, 66, summary, "#41616d")

	original := Raster{W: w, H: h, Pixels: in.Pixels, Valid: make([][]bool, h)}
	for y := range original.Valid {
		original.Valid[y] = make([]bool, w)
		for x := range original.Valid[y] {
			original.Valid[y][x] = true
		}
	}
	origURI := pngDataURI(encodeRaster(original, allBounds(original)))
	proofURI := pngDataURI(encodeRaster(r, allBounds(r)))

	leftPanel := edgePanel{x: 40, y: 92, w: 560, h: 585, title: "源图：已知纸边采点"}
	rightPanel := edgePanel{x: 680, y: 92, w: 560, h: 585, title: "未裁旋正稿：中线与最窄带"}
	d.rectStroke(leftPanel.x, leftPanel.y, leftPanel.w, leftPanel.h, "#ffffff", "#c9d4d9", 1.5)
	d.rectStroke(rightPanel.x, rightPanel.y, rightPanel.w, rightPanel.h, "#ffffff", "#c9d4d9", 1.5)
	d.text(leftPanel.x+18, leftPanel.y+28, leftPanel.title, "#214250")
	d.text(rightPanel.x+18, rightPanel.y+28, rightPanel.title, "#214250")

	layoutL := edgePanelLayoutFor(leftPanel, w, h)
	layoutR := edgePanelLayoutFor(rightPanel, w, h)
	fmt.Fprintf(&d.b, `<image x="%.3f" y="%.3f" width="%.3f" height="%.3f" href="%s"/>`, layoutL.ix, layoutL.iy, layoutL.iw, layoutL.ih, origURI)
	fmt.Fprintf(&d.b, `<image x="%.3f" y="%.3f" width="%.3f" height="%.3f" href="%s"/>`, layoutR.ix, layoutR.iy, layoutR.iw, layoutR.ih, proofURI)

	// Recorded crop rectangle on the uncropped proof.
	cx, cy := layoutR.mapX(float64(crop.X)), layoutR.mapY(float64(crop.Y))
	cw, ch := float64(crop.W)*layoutR.scale, float64(crop.H)*layoutR.scale
	fmt.Fprintf(&d.b, `<rect x="%.3f" y="%.3f" width="%.3f" height="%.3f" fill="none" stroke="#0a7d3c" stroke-width="2.5" stroke-dasharray="9 6"/>`, cx, cy, cw, ch)
	d.text(cx+6, cy-6, fmt.Sprintf("可裁框 %d×%d → edge-crop.png", crop.W, crop.H), "#0a7d3c")

	for _, g := range plan.Groups {
		color := edgeColors[g.Index%len(edgeColors)]
		bx := layoutR.mapX(g.Band.X)
		by := layoutR.mapY(g.Band.Y)
		bw := g.Band.W * layoutR.scale
		bh := g.Band.H * layoutR.scale
		d.rectOpacity(bx, by, bw, bh, color, 0.13)
		// Band boundaries are useful evidence but are not the delivered marks.
		if g.Orientation == "horizontal" {
			d.line(bx, by, bx+bw, by, color, 1)
			d.line(bx, by+bh, bx+bw, by+bh, color, 1)
		} else {
			d.line(bx, by, bx, by+bh, color, 1)
			d.line(bx+bw, by, bx+bw, by+bh, color, 1)
		}
		x1, y1 := layoutR.mapX(g.Midline.From.X), layoutR.mapY(g.Midline.From.Y)
		x2, y2 := layoutR.mapX(g.Midline.To.X), layoutR.mapY(g.Midline.To.Y)
		d.line(x1, y1, x2, y2, color, 3.2)
		label := fmt.Sprintf("第%d组%s中线 半带宽 %.3fpx / 容差 %.3f = %.3f", g.Index+1, map[string]string{"horizontal": "横", "vertical": "竖"}[g.Orientation], g.HalfBandPixels, g.Tolerance, g.Ratio)
		d.text(math.Min(x1, x2)+4, math.Min(y1, y2)-8, label, color)
	}

	for _, p := range plan.Points {
		color := edgeColors[p.Group%len(edgeColors)]
		lx, ly := layoutL.mapX(p.Source.X), layoutL.mapY(p.Source.Y)
		rx, ry := layoutR.mapX(p.Proof.X), layoutR.mapY(p.Proof.Y)
		drawEdgeMarker(d, lx, ly, p.Status, color)
		drawEdgeMarker(d, rx, ry, p.Status, color)
		labelColor := "#214250"
		if p.Removed {
			labelColor = "#b3261e"
		}
		d.text(lx+8, ly-8, fmt.Sprintf("%d", p.Index+1), labelColor)
		d.text(rx+8, ry-8, fmt.Sprintf("%d", p.Index+1), labelColor)
	}

	legendY := 710.0
	d.circle(48, legendY, 7, "#1f77b4", "#ffffff", 2)
	d.text(62, legendY+4, "未标疑必留点", "#214250")
	d.circle(210, legendY, 7, "#ffd166", "#1f77b4", 2.5)
	d.text(224, legendY+4, "已标疑但留用点", "#214250")
	d.line(402, legendY-7, 416, legendY+7, "#b3261e", 3)
	d.line(416, legendY-7, 402, legendY+7, "#b3261e", 3)
	d.text(426, legendY+4, "移除的未使用疑点", "#214250")
	d.line(610, legendY, 650, legendY, "#1f77b4", 3.2)
	d.text(660, legendY+4, "组中线 / 最窄带", "#214250")
	d.text(40, 742, "坐标均对回未裁 PNG 像素索引；下载的 edge-proof.png 与 edge-crop.png 不含这些标记，映射见 edge-calibration.json。", "#41616d")
	return d.done()
}

type edgePanel struct {
	x, y, w, h float64
	title      string
}

func drawEdgeMarker(d *drawing, x, y float64, status, groupColor string) {
	switch status {
	case "removed-suspect":
		d.circle(x, y, 8, "#ffffff", "#b3261e", 2)
		d.line(x-6, y-6, x+6, y+6, "#b3261e", 2.6)
		d.line(x-6, y+6, x+6, y-6, "#b3261e", 2.6)
	case "retained-suspect":
		d.circle(x, y, 7.5, "#ffd166", groupColor, 2.5)
	default:
		d.circle(x, y, 6.5, groupColor, "#ffffff", 2)
	}
}
