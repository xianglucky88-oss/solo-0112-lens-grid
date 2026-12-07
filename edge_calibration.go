package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type edgeRuntimePoint struct {
	group     int
	index     int
	point     EdgePoint
	q         Point
	key       string
	removable bool
}

type edgeRuntimeGroup struct {
	order       int
	id          string
	orientation string
	tolerance   float64
	pointIDs    []int // runtime indices
}

type bandSpec struct {
	group       int
	orientation string
	tolerance   float64
	points      []Point
}

type bandEval struct {
	group      int
	tolerance  float64
	halfNorm   float64
	halfPixels float64
	ratio      float64
	minProj    float64
	maxProj    float64
}

type angleEval struct {
	theta    float64
	cost     float64
	bands    []bandEval
	viewport bool
}

type edgeChoice struct {
	order    int
	model    Model
	distance float64
	theta    float64
	removed  []bool
	count    int
	cost     float64
	eval     angleEval
	t        []Point
}

func normalizeEdgeAliases(in *Input) {
	if in.Edges != nil {
		return
	}
	switch {
	case in.EdgeWorkOrderAlt != nil:
		in.Edges = in.EdgeWorkOrderAlt
	case in.StraightEdges != nil:
		in.Edges = in.StraightEdges
	case len(in.EdgeGroups) > 0:
		in.Edges = &EdgeWorkOrder{Groups: in.EdgeGroups}
	}
}

func normalizeOrientation(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "h", "h ", "horizontal", "horiz", "horizontal edge", "横", "横向", "横边", "水平", "水平边":
		return "horizontal", nil
	case "v", "vertical", "vert", "vertical edge", "竖", "竖向", "竖边", "垂直", "垂直边":
		return "vertical", nil
	default:
		return "", fmt.Errorf("未知直边方向 %q（需要 horizontal 或 vertical）", s)
	}
}

func edgeFrameScale(in Input) float64 {
	w, h := len(in.Pixels[0]), len(in.Pixels)
	return math.Max(float64(w-1), float64(h-1)) / 2
}

func edgeCenterPixel(in Input) Point {
	w, h := len(in.Pixels[0]), len(in.Pixels)
	return Point{X: in.CenterX * float64(w-1), Y: in.CenterY * float64(h-1)}
}

func sourcePixelToNormalized(p Point, in Input) Point {
	c := edgeCenterPixel(in)
	s := edgeFrameScale(in)
	return Point{X: (p.X - c.X) / s, Y: (p.Y - c.Y) / s}
}

func normalizedToProofPixel(p Point, in Input) Point {
	return pixel(p, len(in.Pixels[0]), len(in.Pixels), in)
}

func rotateNormalized(p Point, theta float64) Point {
	c, s := math.Cos(theta), math.Sin(theta)
	return Point{X: p.X*c - p.Y*s, Y: p.X*s + p.Y*c}
}

func canonicalPaperAngle(theta float64) float64 {
	// Band widths have period pi. The directed paper x-axis is chosen with
	// positive dot product against source +x; at the exact perpendicular
	// boundary the clockwise (image +y) direction wins, which is theta=-pi/2
	// under rotateNormalized's pixel-coordinate convention.
	a := math.Mod(theta, math.Pi)
	if a < 0 {
		a += math.Pi
	}
	if math.Abs(a-math.Pi/2) < 1e-12 {
		return -math.Pi / 2
	}
	if a > math.Pi/2 {
		a -= math.Pi
	}
	return a
}

func pointCoordinateKey(p EdgePoint) string {
	return fmt.Sprintf("%.12f|%.12f", p.X, p.Y)
}

func validateEdgeWorkOrder(in Input) error {
	e := in.Edges
	if e == nil || len(e.Groups) == 0 {
		return nil
	}
	w, h := len(in.Pixels[0]), len(in.Pixels)
	hasH, hasV := false, false
	allKeys := map[string]int{}
	suspects := 0
	for gi, g := range e.Groups {
		orient, err := normalizeOrientation(g.Orientation)
		if err != nil {
			return fmt.Errorf("第 %d 组：%w", gi+1, err)
		}
		if orient == "horizontal" {
			hasH = true
		} else {
			hasV = true
		}
		if !finite(g.Tolerance) || g.Tolerance <= 0 {
			return fmt.Errorf("第 %d 组容差必须是正有限数", gi+1)
		}
		if len(g.Points) < 3 {
			return fmt.Errorf("第 %d 组至少需要三个采点", gi+1)
		}
		keys := map[string]bool{}
		for pi, p := range g.Points {
			if !finite(p.X) || !finite(p.Y) {
				return fmt.Errorf("第 %d 组第 %d 点坐标非有限", gi+1, pi+1)
			}
			if p.X < -1e-7 || p.Y < -1e-7 || p.X > float64(w-1)+1e-7 || p.Y > float64(h-1)+1e-7 {
				return fmt.Errorf("第 %d 组第 %d 点 (%g,%g) 超出源图 %d×%d", gi+1, pi+1, p.X, p.Y, w, h)
			}
			key := pointCoordinateKey(p)
			keys[key] = true
			allKeys[key]++
			if p.Suspect {
				suspects++
			}
		}
		if len(keys) < 3 {
			return fmt.Errorf("第 %d 组必须包含至少三个不同坐标点", gi+1)
		}
	}
	if !hasH || !hasV {
		return fmt.Errorf("直边标定至少需要一组横边和一组竖边")
	}
	if e.MaxRemovals < 0 {
		return fmt.Errorf("移除点数上限不能为负")
	}
	if len(e.K1Candidates) == 0 || len(e.K2Candidates) == 0 {
		return fmt.Errorf("两项径向系数都必须给出至少一个有限候选值")
	}
	for _, v := range e.K1Candidates {
		if !finite(v) {
			return fmt.Errorf("k1 候选值必须有限")
		}
	}
	for _, v := range e.K2Candidates {
		if !finite(v) {
			return fmt.Errorf("k2 候选值必须有限")
		}
	}
	if e.MaxRemovals > suspects {
		// A cap larger than the number of premarked suspects is harmless, but
		// pointing it out as a validation error would reject valid work orders.
		_ = allKeys
	}
	return nil
}

// inverseRadial recovers the ideal radial coordinate t from a distorted source
// normalized coordinate q. The original monotonic optical check makes the
// radial branch unique over the admitted image field.
func inverseRadial(q Point, m Model) (Point, error) {
	r := math.Hypot(q.X, q.Y)
	if r < 1e-12 {
		return Point{}, nil
	}
	forwardRadius := func(rho float64) float64 {
		t2 := rho * rho
		return rho * (1 + m.K1*t2 + m.K2*t2*t2)
	}
	lo, hi := 0.0, math.Max(r, 1e-6)
	for range 80 {
		if forwardRadius(hi) >= r {
			break
		}
		hi *= 2
		if hi > 1e6 {
			return Point{}, fmt.Errorf("径向逆映射无有限解")
		}
	}
	for i := 0; i < 120; i++ {
		mid := (lo + hi) / 2
		if forwardRadius(mid) < r {
			lo = mid
		} else {
			hi = mid
		}
	}
	rho := (lo + hi) / 2
	got := forwardRadius(rho)
	if !finite(rho) || math.Abs(got-r) > 1e-8*math.Max(1, r) {
		return Point{}, fmt.Errorf("径向逆映射残差过大")
	}
	derivative := 1 + 3*m.K1*rho*rho + 5*m.K2*rho*rho*rho*rho
	if derivative <= 1e-6 {
		return Point{}, fmt.Errorf("径向映射在采点处不唯一")
	}
	scale := rho / r
	return Point{X: q.X * scale, Y: q.Y * scale}, nil
}

func projectionAt(p Point, theta float64, orientation string) float64 {
	c, s := math.Cos(theta), math.Sin(theta)
	if orientation == "horizontal" {
		// Rotated proof y coordinate: z.y = sin(theta)*t.x + cos(theta)*t.y.
		return p.X*s + p.Y*c
	}
	// Rotated proof x coordinate: z.x = cos(theta)*t.x - sin(theta)*t.y.
	return p.X*c - p.Y*s
}

func projectionCoefficients(d Point, orientation string) (cosCoef, sinCoef float64) {
	if orientation == "horizontal" {
		return d.Y, d.X
	}
	return d.X, -d.Y
}

func evaluateAngle(theta float64, specs []bandSpec, allCorrected []Point, in Input) angleEval {
	scale := edgeFrameScale(in)
	w, h := len(in.Pixels[0]), len(in.Pixels)
	ev := angleEval{theta: theta, viewport: true}
	for _, sp := range specs {
		ps := make([]float64, len(sp.points))
		mn, mx := math.Inf(1), math.Inf(-1)
		for i, p := range sp.points {
			ps[i] = projectionAt(p, theta, sp.orientation)
			mn = math.Min(mn, ps[i])
			mx = math.Max(mx, ps[i])
		}
		halfNorm := (mx - mn) / 2
		halfPixels := halfNorm * scale
		be := bandEval{
			group:      sp.group,
			tolerance:  sp.tolerance,
			halfNorm:   halfNorm,
			halfPixels: halfPixels,
			ratio:      halfPixels / sp.tolerance,
			minProj:    mn,
			maxProj:    mx,
		}
		ev.bands = append(ev.bands, be)
		ev.cost += be.ratio * be.ratio
	}
	for _, t := range allCorrected {
		z := rotateNormalized(t, theta)
		p := normalizedToProofPixel(z, in)
		if p.X < -1e-7 || p.Y < -1e-7 || p.X > float64(w-1)+1e-7 || p.Y > float64(h-1)+1e-7 {
			ev.viewport = false
		}
	}
	return ev
}

func addAngleCandidate(set map[float64]struct{}, theta float64) {
	a := canonicalPaperAngle(theta)
	const lo, hi = -math.Pi / 2, math.Pi / 2
	if a < lo-1e-10 || a > hi+1e-10 {
		return
	}
	a = clamp(a, lo, hi)
	set[a] = struct{}{}
}

func addTrigRoots(set map[float64]struct{}, aCoef, bCoef, level float64) {
	r := math.Hypot(aCoef, bCoef)
	if r < 1e-15 || level < 0 || level > r+1e-10 {
		return
	}
	ratio := clamp(level/r, -1, 1)
	delta := math.Acos(ratio)
	phi := math.Atan2(bCoef, aCoef)
	for _, root := range []float64{phi + delta, phi - delta} {
		for k := -3; k <= 3; k++ {
			addAngleCandidate(set, root+2*math.Pi*float64(k))
		}
	}
}

func goldenCost(a, b float64, specs []bandSpec, all []Point, in Input) float64 {
	gr := (math.Sqrt(5) - 1) / 2
	x1 := b - gr*(b-a)
	x2 := a + gr*(b-a)
	f1 := evaluateAngle(x1, specs, all, in).cost
	f2 := evaluateAngle(x2, specs, all, in).cost
	for i := 0; i < 70; i++ {
		if f1 < f2 {
			b = x2
			x2 = x1
			f2 = f1
			x1 = b - gr*(b-a)
			f1 = evaluateAngle(x1, specs, all, in).cost
		} else {
			a = x1
			x1 = x2
			f1 = f2
			x2 = a + gr*(b-a)
			f2 = evaluateAngle(x2, specs, all, in).cost
		}
	}
	return (a + b) / 2
}

// optimizeAngle finds the minimum normalized squared-band objective for one
// fixed removal mask. Pair-alignment angles, piecewise stationary points,
// tolerance-boundary roots, a deterministic grid and a local golden search
// are all candidates, so narrow feasible intervals are not missed.
func optimizeAngle(specs []bandSpec, allCorrected []Point, in Input) *angleEval {
	if len(specs) == 0 {
		return nil
	}
	candidates := map[float64]struct{}{}
	add := func(theta float64) { addAngleCandidate(candidates, theta) }
	add(-math.Pi / 2)
	add(math.Pi / 2)
	add(0)

	for _, sp := range specs {
		for i := 0; i < len(sp.points); i++ {
			for j := i + 1; j < len(sp.points); j++ {
				d := Point{X: sp.points[i].X - sp.points[j].X, Y: sp.points[i].Y - sp.points[j].Y}
				if sp.orientation == "horizontal" {
					add(math.Atan2(-d.Y, d.X))
				} else {
					add(math.Atan2(d.X, d.Y))
				}
			}
		}
	}
	const gridN = 1440
	for i := 0; i <= gridN; i++ {
		add(-math.Pi/2 + math.Pi*float64(i)/gridN)
	}

	angles := make([]float64, 0, len(candidates))
	for a := range candidates {
		angles = append(angles, a)
	}
	sort.Float64s(angles)

	// Analyze each interval between projection-switch breakpoints.
	for ii := 0; ii+1 < len(angles); ii++ {
		a, b := angles[ii], angles[ii+1]
		if b-a < 1e-12 {
			continue
		}
		mid := (a + b) / 2
		var pSum, qSum float64
		for _, sp := range specs {
			projs := make([]float64, len(sp.points))
			imin, imax := 0, 0
			mn, mx := math.Inf(1), math.Inf(-1)
			for i, p := range sp.points {
				projs[i] = projectionAt(p, mid, sp.orientation)
				if projs[i] < mn {
					mn, imin = projs[i], i
				}
				if projs[i] > mx {
					mx, imax = projs[i], i
				}
			}
			d := Point{X: sp.points[imax].X - sp.points[imin].X, Y: sp.points[imax].Y - sp.points[imin].Y}
			cc, sc := projectionCoefficients(d, sp.orientation)
			sign := 1.0
			if projs[imax]-projs[imin] < 0 {
				sign = -1
			}
			// Width on this interval is positive sign*(cc cos + sc sin).
			aCoef, bCoef := sign*cc, sign*sc
			scale := edgeFrameScale(in)
			tauNorm := sp.tolerance / scale
			level := 2 * tauNorm
			addTrigRoots(candidates, aCoef, bCoef, level)
			qa, qb := aCoef/(2*tauNorm), bCoef/(2*tauNorm)
			pSum += qa * qb
			qSum += 0.5 * (qb*qb - qa*qa)
		}
		if math.Abs(pSum)+math.Abs(qSum) > 1e-15 {
			phi := math.Atan2(qSum, pSum)
			for k := -3; k <= 3; k++ {
				add((phi + math.Pi/2 + math.Pi*float64(k)) / 2)
			}
		}
		add(goldenCost(a, b, specs, allCorrected, in))
	}

	angles = angles[:0]
	for a := range candidates {
		angles = append(angles, a)
	}
	sort.Float64s(angles)

	var best *angleEval
	for _, theta := range angles {
		ev := evaluateAngle(theta, specs, allCorrected, in)
		if !ev.viewport {
			continue
		}
		feasible := true
		for _, be := range ev.bands {
			if be.halfPixels > be.tolerance+1e-8 {
				feasible = false
				break
			}
		}
		if !feasible {
			continue
		}
		if best == nil || ev.cost < best.cost-1e-15 {
			ev.theta = theta
			best = &ev
		}
	}
	return best
}

type edgeModelCandidate struct {
	model     Model
	distance  float64
	corrected []Point
}

func enumerateCombinations(items []int, k int, visit func([]int)) {
	if k < 0 || k > len(items) {
		return
	}
	current := make([]int, 0, k)
	var dfs func(start, left int)
	dfs = func(start, left int) {
		if left == 0 {
			visit(append([]int(nil), current...))
			return
		}
		for i := start; i <= len(items)-left; i++ {
			current = append(current, items[i])
			dfs(i+1, left-1)
			current = current[:len(current)-1]
		}
	}
	dfs(0, k)
}

// SolveEdge enumerates coefficient pairs and premarked removal subsets, then
// applies the required lexicographic selection. It returns nil plan and an
// error when no common interpretation satisfies every hard constraint.
func SolveEdge(in Input) (*EdgePlan, error) {
	normalizeEdgeAliases(&in)
	if err := validateEdgeWorkOrder(in); err != nil {
		return nil, err
	}
	e := in.Edges
	if e == nil {
		return nil, nil
	}
	if len(in.Pixels) == 0 || len(in.Pixels[0]) == 0 {
		return nil, fmt.Errorf("缺少输入图像")
	}

	rp := make([]edgeRuntimePoint, 0)
	groups := make([]edgeRuntimeGroup, 0, len(e.Groups))
	removable := make([]int, 0)
	for gi, g := range e.Groups {
		orient, _ := normalizeOrientation(g.Orientation)
		rg := edgeRuntimeGroup{order: gi, id: g.ID, orientation: orient, tolerance: g.Tolerance}
		for pi, p := range g.Points {
			rt := len(rp)
			rp = append(rp, edgeRuntimePoint{
				group: gi, index: pi, point: p,
				q:   sourcePixelToNormalized(Point{X: p.X, Y: p.Y}, in),
				key: pointCoordinateKey(p), removable: p.Suspect,
			})
			rg.pointIDs = append(rg.pointIDs, rt)
			if p.Suspect {
				removable = append(removable, rt)
			}
		}
		groups = append(groups, rg)
	}

	modelCandidates := make([]edgeModelCandidate, 0)
	modelErrors := make([]string, 0)
	for _, k1 := range e.K1Candidates {
		for _, k2 := range e.K2Candidates {
			m := Model{K1: k1, K2: k2}
			if err := monotonic(m, in); err != nil {
				modelErrors = append(modelErrors, fmt.Sprintf("候选 (%g,%g) 未通过光学检查：%v", k1, k2, err))
				continue
			}
			corrected := make([]Point, len(rp))
			modelOK := true
			for i, r := range rp {
				t, err := inverseRadial(r.q, m)
				if err != nil {
					modelErrors = append(modelErrors, fmt.Sprintf("候选 (%g,%g) 采点 %s 无法唯一回映：%v", k1, k2, r.key, err))
					modelOK = false
					break
				}
				corrected[i] = t
			}
			if modelOK {
				modelCandidates = append(modelCandidates, edgeModelCandidate{
					model:     m,
					distance:  math.Hypot(m.K1-in.K1, m.K2-in.K2),
					corrected: corrected,
				})
			}
		}
	}
	if len(modelCandidates) == 0 {
		return nil, fmt.Errorf("直边标定没有通过光学检查且可唯一回映的系数候选；%s", strings.Join(firstN(modelErrors, 3), "；"))
	}

	// The first selection criterion is the smallest shared removal count, so
	// search counts in ascending order and only compare cost/distance inside
	// the first feasible count level.
	maxRemovalCount := e.MaxRemovals
	if maxRemovalCount > len(removable) {
		maxRemovalCount = len(removable)
	}
	for removedCount := 0; removedCount <= maxRemovalCount; removedCount++ {
		choices := make([]edgeChoice, 0)
		choiceOrder := 0
		enumerateCombinations(removable, removedCount, func(removedRT []int) {
			removed := make([]bool, len(rp))
			for _, rt := range removedRT {
				removed[rt] = true
			}
			// Retention and distinct-point counts are independent of the
			// radial candidate.
			for _, rg := range groups {
				keys := map[string]bool{}
				for _, rt := range rg.pointIDs {
					if !removed[rt] {
						keys[rp[rt].key] = true
					}
				}
				if len(keys) < 3 {
					return
				}
			}
			for _, mc := range modelCandidates {
				specs := make([]bandSpec, 0, len(groups))
				for _, rg := range groups {
					retained := make([]Point, 0, len(rg.pointIDs))
					for _, rt := range rg.pointIDs {
						if !removed[rt] {
							retained = append(retained, mc.corrected[rt])
						}
					}
					specs = append(specs, bandSpec{
						group:       rg.order,
						orientation: rg.orientation,
						tolerance:   rg.tolerance,
						points:      retained,
					})
				}
				ae := optimizeAngle(specs, mc.corrected, in)
				if ae == nil {
					continue
				}
				choices = append(choices, edgeChoice{
					order:    choiceOrder,
					model:    mc.model,
					distance: mc.distance,
					theta:    ae.theta,
					removed:  removed,
					count:    removedCount,
					cost:     ae.cost,
					eval:     *ae,
					t:        mc.corrected,
				})
				choiceOrder++
			}
		})
		if len(choices) == 0 {
			continue
		}

		sort.SliceStable(choices, func(i, j int) bool {
			a, b := choices[i], choices[j]
			if a.cost != b.cost {
				return a.cost < b.cost
			}
			if a.distance != b.distance {
				return a.distance < b.distance
			}
			return a.order < b.order
		})
		best := choices[0]
		plan, err := buildEdgePlan(in, e, groups, rp, best)
		if err != nil {
			return nil, err
		}
		return plan, nil
	}

	msg := "直边标定找不到所有组共用旋正角的可交方案"
	if len(modelErrors) > 0 {
		msg += "；" + strings.Join(firstN(modelErrors, 3), "；")
	}
	return nil, fmt.Errorf("%s", msg)
}

func firstN(xs []string, n int) []string {
	if len(xs) <= n {
		return xs
	}
	return xs[:n]
}

func buildEdgePlan(in Input, e *EdgeWorkOrder, groups []edgeRuntimeGroup, rp []edgeRuntimePoint, ch edgeChoice) (*EdgePlan, error) {
	w, h := len(in.Pixels[0]), len(in.Pixels)
	plan := &EdgePlan{
		Model:           ch.model,
		AngleRadians:    ch.theta,
		AngleDegrees:    ch.theta * 180 / math.Pi,
		CanonicalAxis:   rotateNormalized(Point{X: 1, Y: 0}, -ch.theta),
		RemovalCount:    ch.count,
		Budget:          e.MaxRemovals,
		Objective:       ch.cost,
		ModelDistance:   ch.distance,
		CandidateCombos: len(e.K1Candidates) * len(e.K2Candidates),
		ProofSize:       Box{X: 0, Y: 0, W: w, H: h},
	}
	bandByGroup := map[int]bandEval{}
	for _, be := range ch.eval.bands {
		bandByGroup[be.group] = be
	}
	scale := edgeFrameScale(in)
	center := edgeCenterPixel(in)

	for _, rg := range groups {
		be, ok := bandByGroup[rg.order]
		if !ok {
			return nil, fmt.Errorf("内部错误：缺少第 %d 组带形结果", rg.order+1)
		}
		gr := EdgeGroupResult{
			Index:          rg.order,
			ID:             rg.id,
			Orientation:    rg.orientation,
			Tolerance:      rg.tolerance,
			HalfBandPixels: be.halfPixels,
			Ratio:          be.ratio,
			Retained:       []int{},
			Removed:        []int{},
			Points:         []EdgePointResult{},
		}
		var proofXs, proofYs []float64
		for _, rt := range rg.pointIDs {
			r := rp[rt]
			removed := ch.removed[rt]
			zNorm := rotateNormalized(ch.t[rt], ch.theta)
			proof := normalizedToProofPixel(zNorm, in)
			status := "required"
			if removed {
				status = "removed-suspect"
				gr.Removed = append(gr.Removed, r.index)
			} else {
				gr.Retained = append(gr.Retained, r.index)
				if r.point.Suspect {
					status = "retained-suspect"
				}
				proofXs = append(proofXs, proof.X)
				proofYs = append(proofYs, proof.Y)
			}
			epr := EdgePointResult{
				Group:           rg.order,
				Index:           r.index,
				ID:              r.point.ID,
				Source:          Point{X: r.point.X, Y: r.point.Y},
				RadialCorrected: ch.t[rt],
				Proof:           proof,
				Suspect:         r.point.Suspect,
				Removed:         removed,
				Status:          status,
			}
			gr.Points = append(gr.Points, epr)
			plan.Points = append(plan.Points, epr)
		}

		midNorm := (be.minProj + be.maxProj) / 2
		if rg.orientation == "horizontal" {
			fixedY := center.Y + scale*midNorm
			minX, maxX := minFloat(proofXs), maxFloat(proofXs)
			fromX := clamp(minX-6, 0, float64(w-1))
			toX := clamp(maxX+6, 0, float64(w-1))
			gr.Midline = EdgeLine{Orientation: "horizontal", Fixed: fixedY, From: Point{X: fromX, Y: fixedY}, To: Point{X: toX, Y: fixedY}}
			gr.Band = RectF{X: minX, Y: fixedY - be.halfPixels, W: maxX - minX, H: 2 * be.halfPixels}
		} else {
			fixedX := center.X + scale*midNorm
			minY, maxY := minFloat(proofYs), maxFloat(proofYs)
			fromY := clamp(minY-6, 0, float64(h-1))
			toY := clamp(maxY+6, 0, float64(h-1))
			gr.Midline = EdgeLine{Orientation: "vertical", Fixed: fixedX, From: Point{X: fixedX, Y: fromY}, To: Point{X: fixedX, Y: toY}}
			gr.Band = RectF{X: fixedX - be.halfPixels, Y: minY, W: 2 * be.halfPixels, H: maxY - minY}
		}
		plan.Groups = append(plan.Groups, gr)
	}
	return plan, nil
}

func minFloat(xs []float64) float64 {
	m := math.Inf(1)
	for _, x := range xs {
		m = math.Min(m, x)
	}
	return m
}

func maxFloat(xs []float64) float64 {
	m := math.Inf(-1)
	for _, x := range xs {
		m = math.Max(m, x)
	}
	return m
}
