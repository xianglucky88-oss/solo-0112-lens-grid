package main

import (
	"fmt"
	"math"
)

const edgeAcceptanceSize = 96

var edgeAcceptanceModel = Model{K1: -0.08, K2: 0.018}
var edgeAcceptanceAngle = -12 * math.Pi / 180

// The known edges are deliberately offset from the optical center. A radial
// distortion leaves a line through the center straight under every radial
// coefficient; offset edges make the finite coefficient candidates
// distinguishable while preserving the shared-angle conflict geometry.
const (
	edgeAcceptanceHOffset    = -0.28
	edgeAcceptanceVOffset    = 0.24
	edgeAcceptanceAdjacentDy = 0.15
)

type edgeSegment struct{ a, b Point }

func edgeDistanceToSegment(p Point, seg edgeSegment) float64 {
	dx, dy := seg.b.X-seg.a.X, seg.b.Y-seg.a.Y
	len2 := dx*dx + dy*dy
	if len2 < 1e-15 {
		return math.Hypot(p.X-seg.a.X, p.Y-seg.a.Y)
	}
	t := clamp(((p.X-seg.a.X)*dx+(p.Y-seg.a.Y)*dy)/len2, 0, 1)
	q := Point{X: seg.a.X + t*dx, Y: seg.a.Y + t*dy}
	return math.Hypot(p.X-q.X, p.Y-q.Y)
}

// edgeAcceptanceInput builds the deterministic oblique drawing from the prompt:
// one horizontal and one vertical paper edge share a -12 degree rectification
// angle; the horizontal group's fifth sample is a click on a nearby parallel
// ink line. budget controls the shared removal cap; suspectMandatory changes
// that fifth point from a premarked removable suspect into a required point.
func edgeAcceptanceInput(budget int, suspectMandatory bool) Input {
	n := edgeAcceptanceSize
	in := Input{
		Pixels:  make([][]int, n),
		K1:      -0.02,
		K2:      0.004,
		CenterX: 0.5,
		CenterY: 0.5,
		Auto:    true,
		Crop:    true,
	}
	segments := []edgeSegment{
		{a: Point{X: -0.78, Y: edgeAcceptanceHOffset}, b: Point{X: 0.72, Y: edgeAcceptanceHOffset}},
		{a: Point{X: 0.34, Y: edgeAcceptanceHOffset + edgeAcceptanceAdjacentDy}, b: Point{X: 0.96, Y: edgeAcceptanceHOffset + edgeAcceptanceAdjacentDy}},
		{a: Point{X: edgeAcceptanceVOffset, Y: -0.78}, b: Point{X: edgeAcceptanceVOffset, Y: 0.78}},
	}
	for y := 0; y < n; y++ {
		in.Pixels[y] = make([]int, n)
		for x := 0; x < n; x++ {
			q := normalized(float64(x), float64(y), n, n, in)
			t, err := inverseRadial(q, edgeAcceptanceModel)
			if err != nil {
				t = q
			}
			z := rotateNormalized(t, edgeAcceptanceAngle)
			v := 235
			for _, seg := range segments {
				if edgeDistanceToSegment(z, seg) < 0.020 {
					v = 38
					break
				}
			}
			in.Pixels[y][x] = v
		}
	}
	for _, ideal := range []Point{{X: -0.55, Y: -0.35}, {X: 0.62, Y: -0.2}, {X: -0.4, Y: 0.55}, {X: 0.5, Y: 0.55}, {X: 0.1, Y: -0.62}} {
		in.Observations = append(in.Observations, Observation{Ideal: ideal, Measured: distort(ideal, edgeAcceptanceModel)})
	}

	alignedSource := func(z Point) EdgePoint {
		t := rotateNormalized(z, -edgeAcceptanceAngle)
		source := pixel(distort(t, edgeAcceptanceModel), n, n, in)
		return EdgePoint{X: source.X, Y: source.Y}
	}
	hPoints := []EdgePoint{
		alignedSource(Point{X: -0.70, Y: edgeAcceptanceHOffset}),
		alignedSource(Point{X: -0.35, Y: edgeAcceptanceHOffset}),
		alignedSource(Point{X: 0.20, Y: edgeAcceptanceHOffset}),
		alignedSource(Point{X: 0.65, Y: edgeAcceptanceHOffset}),
	}
	suspect := alignedSource(Point{X: 0.82, Y: edgeAcceptanceHOffset + edgeAcceptanceAdjacentDy})
	suspect.Suspect = !suspectMandatory
	suspect.ID = "near-adjacent-line"
	hPoints = append(hPoints, suspect)

	vPoints := []EdgePoint{
		alignedSource(Point{X: edgeAcceptanceVOffset, Y: -0.60}),
		alignedSource(Point{X: edgeAcceptanceVOffset, Y: -0.20}),
		alignedSource(Point{X: edgeAcceptanceVOffset, Y: 0.25}),
		alignedSource(Point{X: edgeAcceptanceVOffset, Y: 0.70}),
	}
	in.Edges = &EdgeWorkOrder{
		Groups: []EdgeGroup{
			{ID: "horizontal-main-edge", Orientation: "horizontal", Tolerance: 3.3, Points: hPoints},
			{ID: "vertical-main-edge", Orientation: "vertical", Tolerance: 1.2, Points: vPoints},
		},
		MaxRemovals:  budget,
		K1Candidates: []float64{-0.16, -0.08, -2.0},
		K2Candidates: []float64{0.04, 0.018, -0.1},
	}
	return in
}

func edgeAcceptanceCheck() error {
	// Trial 1 / successful work order: budget one and the adjacent-line point
	// is explicitly premarked as removable. The shared angle must spend the
	// entire budget on that point.
	okInput := edgeAcceptanceInput(1, false)
	out, err := run(okInput)
	if err != nil {
		return fmt.Errorf("允许移除疑点且预算为 1 时应交付：%w", err)
	}
	p := out.Edge
	if p == nil {
		return fmt.Errorf("成功工单缺少直边方案")
	}
	if p.RemovalCount != 1 || p.Budget != 1 {
		return fmt.Errorf("应动用全稿预算移除 1 点，实际 %d/%d", p.RemovalCount, p.Budget)
	}
	if math.Abs(p.Model.K1-edgeAcceptanceModel.K1) > 1e-10 || math.Abs(p.Model.K2-edgeAcceptanceModel.K2) > 1e-10 {
		return fmt.Errorf("应选中真实候选模型，实际 %+v", p.Model)
	}
	if math.Abs(p.AngleDegrees-(-12)) > 1e-5 {
		return fmt.Errorf("共用旋正角应恢复 -12°，实际 %.8f°", p.AngleDegrees)
	}
	if len(p.Groups) != 2 || len(p.Groups[0].Removed) != 1 || p.Groups[0].Removed[0] != 4 {
		return fmt.Errorf("应只移除横组第 5 个疑点，实际 %+v", p.Groups)
	}
	if p.Groups[0].HalfBandPixels > p.Groups[0].Tolerance+1e-7 || p.Groups[1].HalfBandPixels > p.Groups[1].Tolerance+1e-7 {
		return fmt.Errorf("选中方案超出本组容差：%+v / %+v", p.Groups[0], p.Groups[1])
	}
	if p.Objective > 1e-10 {
		return fmt.Errorf("移除正确疑点后两组应近似共线，目标值过大：%.12g", p.Objective)
	}
	if len(out.Artifacts) < 4 {
		return fmt.Errorf("缺少校样/裁框/JSON 产物")
	}

	// Trial 2: zero shared removal budget. The premarked point cannot be used,
	// and the common angle has no intersection with both tolerance bands.
	zeroInput := edgeAcceptanceInput(0, false)
	if _, err := run(zeroInput); err == nil {
		return fmt.Errorf("零移除预算时不应找到共同解释")
	}

	// Trial 3: the same point is changed to mandatory. A positive budget does
	// not help because it was never marked removable.
	mandatoryInput := edgeAcceptanceInput(1, true)
	if _, err := run(mandatoryInput); err == nil {
		return fmt.Errorf("疑点改为必留后不应找到共同解释")
	}
	return nil
}
