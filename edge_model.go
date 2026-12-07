package main

import "encoding/json"

// EdgePoint is one librarian-selected ink sampling point in source PNG pixel
// coordinates. Suspect marks a point that may be omitted as a mis-click onto a
// neighbouring ink line.
type EdgePoint struct {
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Suspect bool    `json:"suspect,omitempty"`
	ID      string  `json:"id,omitempty"`
}

// EdgeGroup is one known paper edge. Orientation is "horizontal" for a paper
// horizontal edge and "vertical" for a paper vertical edge.
type EdgeGroup struct {
	ID          string      `json:"id,omitempty"`
	Orientation string      `json:"orientation"`
	Tolerance   float64     `json:"tolerance"`
	Points      []EdgePoint `json:"points"`
}

// EdgeWorkOrder is the shared straight-edge calibration request. The two
// candidate lists are finite coefficient choices; every Cartesian combination
// is tried with one common paper rotation.
type EdgeWorkOrder struct {
	Groups       []EdgeGroup `json:"groups"`
	MaxRemovals  int         `json:"maxRemovals"`
	K1Candidates []float64   `json:"k1Candidates"`
	K2Candidates []float64   `json:"k2Candidates"`
}

type EdgeLine struct {
	Orientation string  `json:"orientation"`
	Fixed       float64 `json:"fixed"`
	From        Point   `json:"from"`
	To          Point   `json:"to"`
}

type RectF struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type EdgePointResult struct {
	Group           int    `json:"group"`
	Index           int    `json:"index"`
	ID              string `json:"id,omitempty"`
	Source          Point  `json:"source"`
	RadialCorrected Point  `json:"radialCorrected"`
	Proof           Point  `json:"proof"`
	Suspect         bool   `json:"suspect"`
	Removed         bool   `json:"removed"`
	Status          string `json:"status"`
}

type EdgeGroupResult struct {
	Index          int               `json:"index"`
	ID             string            `json:"id,omitempty"`
	Orientation    string            `json:"orientation"`
	Tolerance      float64           `json:"tolerancePixels"`
	HalfBandPixels float64           `json:"halfBandPixels"`
	Ratio          float64           `json:"ratio"`
	Midline        EdgeLine          `json:"midline"`
	Band           RectF             `json:"band"`
	Retained       []int             `json:"retained"`
	Removed        []int             `json:"removed"`
	Points         []EdgePointResult `json:"points"`
}

// EdgePlan is the selected common interpretation. All coordinates in
// EdgePointResult.Proof and EdgeGroupResult.Midline/Band are coordinates in
// the uncropped rotated proof raster's pixel-index system.
type EdgePlan struct {
	Model           Model             `json:"model"`
	AngleRadians    float64           `json:"angleRadians"`
	AngleDegrees    float64           `json:"angleDegrees"`
	CanonicalAxis   Point             `json:"canonicalPaperAxisSource"`
	RemovalCount    int               `json:"removalCount"`
	Budget          int               `json:"removalBudget"`
	Objective       float64           `json:"objective"`
	ModelDistance   float64           `json:"modelDistance"`
	CandidateCombos int               `json:"candidateCombinations"`
	Crop            Box               `json:"crop"`
	ProofSize       Box               `json:"proofSize"`
	Groups          []EdgeGroupResult `json:"groups"`
	Points          []EdgePointResult `json:"points"`
}

// UnmarshalJSON accepts the small set of schema aliases used by manual work
// orders while retaining the canonical lower-camel-case contract.
func (e *EdgeWorkOrder) UnmarshalJSON(data []byte) error {
	type canonical EdgeWorkOrder
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	norm := map[string]any{}
	copyRaw := func(dst, src string) {
		if v, ok := raw[src]; ok {
			norm[dst] = json.RawMessage(v)
		}
	}
	for _, key := range []string{"groups", "edgeGroups", "edge_groups", "straightEdgeGroups", "straight_edge_groups", "edgeLines", "edge_lines", "lines"} {
		copyRaw("groups", key)
	}
	for _, key := range []string{"maxRemovals", "max_removals", "removalBudget", "removal_budget", "removalLimit", "removal_limit", "maxRemoved", "max_removed", "removeBudget", "remove_budget"} {
		copyRaw("maxRemovals", key)
	}
	for _, key := range []string{"k1Candidates", "k1_candidates", "k1Options", "k1_options", "k1Values", "k1_values", "k1List", "k1_list"} {
		copyRaw("k1Candidates", key)
	}
	for _, key := range []string{"k2Candidates", "k2_candidates", "k2Options", "k2_options", "k2Values", "k2_values", "k2List", "k2_list"} {
		copyRaw("k2Candidates", key)
	}
	for key, value := range raw {
		switch key {
		case "groups", "edgeGroups", "edge_groups", "straightEdgeGroups", "straight_edge_groups", "edgeLines", "edge_lines", "lines",
			"maxRemovals", "max_removals", "removalBudget", "removal_budget", "removalLimit", "removal_limit", "maxRemoved", "max_removed", "removeBudget", "remove_budget",
			"k1Candidates", "k1_candidates", "k1Options", "k1_options", "k1Values", "k1_values", "k1List", "k1_list",
			"k2Candidates", "k2_candidates", "k2Options", "k2_options", "k2Values", "k2_values", "k2List", "k2_list":
		default:
			norm[key] = json.RawMessage(value)
		}
	}
	b, err := json.Marshal(norm)
	if err != nil {
		return err
	}
	var c canonical
	if err := json.Unmarshal(b, &c); err != nil {
		return err
	}
	*e = EdgeWorkOrder(c)
	return nil
}

func (g *EdgeGroup) UnmarshalJSON(data []byte) error {
	type canonical EdgeGroup
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	norm := map[string]any{}
	setAlias := func(dst string, keys ...string) {
		for _, key := range keys {
			if v, ok := raw[key]; ok {
				norm[dst] = json.RawMessage(v)
				return
			}
		}
	}
	setAlias("id", "id", "groupId", "group_id", "name")
	setAlias("orientation", "orientation", "axis", "direction", "type", "kind", "edgeOrientation")
	setAlias("tolerance", "tolerance", "tol", "locationTolerance", "positionTolerance", "bandTolerance", "halfBandTolerance")
	setAlias("points", "points", "samples", "coordinates", "coords", "inks", "inkPoints", "sourcePoints")
	for key, value := range raw {
		switch key {
		case "id", "groupId", "group_id", "name", "orientation", "axis", "direction", "type", "kind", "edgeOrientation",
			"tolerance", "tol", "locationTolerance", "positionTolerance", "bandTolerance", "halfBandTolerance",
			"points", "samples", "coordinates", "coords", "inks", "inkPoints", "sourcePoints":
		default:
			norm[key] = json.RawMessage(value)
		}
	}
	b, err := json.Marshal(norm)
	if err != nil {
		return err
	}
	var c canonical
	if err := json.Unmarshal(b, &c); err != nil {
		return err
	}
	*g = EdgeGroup(c)
	return nil
}

func (p *EdgePoint) UnmarshalJSON(data []byte) error {
	type canonical EdgePoint
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	norm := map[string]any{}
	setAlias := func(dst string, keys ...string) {
		for _, key := range keys {
			if v, ok := raw[key]; ok {
				norm[dst] = json.RawMessage(v)
				return
			}
		}
	}
	setAlias("x", "x", "X", "px", "pixelX", "u")
	setAlias("y", "y", "Y", "py", "pixelY", "v")
	setAlias("id", "id", "pointId", "point_id", "name", "label")
	setAlias("suspect", "suspect", "isSuspect", "is_suspect", "doubtful", "removable", "canRemove", "can_remove", "removeAllowed", "可疑", "疑点")
	for key, value := range raw {
		switch key {
		case "x", "X", "px", "pixelX", "u", "y", "Y", "py", "pixelY", "v",
			"id", "pointId", "point_id", "name", "label",
			"suspect", "isSuspect", "is_suspect", "doubtful", "removable", "canRemove", "can_remove", "removeAllowed", "可疑", "疑点":
		default:
			norm[key] = json.RawMessage(value)
		}
	}
	b, err := json.Marshal(norm)
	if err != nil {
		return err
	}
	var c canonical
	if err := json.Unmarshal(b, &c); err != nil {
		return err
	}
	*p = EdgePoint(c)
	return nil
}
