package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEdgeAcceptanceThreeTrials(t *testing.T) {
	if err := edgeAcceptanceCheck(); err != nil {
		t.Fatal(err)
	}
}

func TestEdgeCanonicalPaperAngleConvention(t *testing.T) {
	cases := []struct {
		name  string
		input float64
		want  float64
	}{
		{"oblique clockwise source axis", -edgeTestPi / 180, -edgeTestPi / 180},
		{"oblique counterclockwise source axis", 12 * edgeTestPi / 180, 12 * edgeTestPi / 180},
		{"exact perpendicular chooses clockwise", edgeTestPi / 2, -edgeTestPi / 2},
		{"negative perpendicular already canonical", -edgeTestPi / 2, -edgeTestPi / 2},
		{"equivalent full rotation", 3 * edgeTestPi / 2, -edgeTestPi / 2},
		{"line period", edgeTestPi + 0.2, 0.2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := canonicalPaperAngle(tc.input)
			if edgeTestAbs(got-tc.want) > 1e-12 {
				t.Fatalf("canonicalPaperAngle(%v) = %.12f, want %.12f", tc.input, got, tc.want)
			}
		})
	}
}

const edgeTestPi = 3.14159265358979323846

func edgeTestAbs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func TestEdgePerfectAxisAlignedOrderNeedsNoRemoval(t *testing.T) {
	in := Input{
		Pixels:  make([][]int, 8),
		K1:      0,
		K2:      0,
		CenterX: 0.5,
		CenterY: 0.5,
		Crop:    false,
		Edges: &EdgeWorkOrder{
			Groups: []EdgeGroup{
				{
					ID:          "h",
					Orientation: "horizontal",
					Tolerance:   0.2,
					Points: []EdgePoint{
						{X: 1, Y: 3.5},
						{X: 3, Y: 3.5},
						{X: 6, Y: 3.5},
					},
				},
				{
					ID:          "v",
					Orientation: "vertical",
					Tolerance:   0.2,
					Points: []EdgePoint{
						{X: 3.5, Y: 1},
						{X: 3.5, Y: 3},
						{X: 3.5, Y: 6},
					},
				},
			},
			MaxRemovals:  0,
			K1Candidates: []float64{0},
			K2Candidates: []float64{0},
		},
	}
	for y := range in.Pixels {
		in.Pixels[y] = make([]int, 8)
		for x := range in.Pixels[y] {
			in.Pixels[y][x] = 210
		}
	}
	out, err := run(in)
	if err != nil {
		t.Fatalf("perfect edge order should solve: %v", err)
	}
	if out.Edge == nil {
		t.Fatal("missing edge plan")
	}
	if out.Edge.RemovalCount != 0 || out.Edge.Budget != 0 {
		t.Fatalf("perfect order should use zero removals, got %d/%d", out.Edge.RemovalCount, out.Edge.Budget)
	}
	if edgeTestAbs(out.Edge.AngleRadians) > 1e-10 || out.Edge.Objective > 1e-20 {
		t.Fatalf("expected identity angle and zero objective, got angle=%v cost=%v", out.Edge.AngleRadians, out.Edge.Objective)
	}
	for _, g := range out.Edge.Groups {
		if g.HalfBandPixels > g.Tolerance+1e-9 {
			t.Fatalf("group %d band %.12f exceeds tolerance %v", g.Index, g.HalfBandPixels, g.Tolerance)
		}
	}
}

func TestEdgeHTTPAcceptanceTrialsAndPNGMapping(t *testing.T) {
	h := routes()
	cases := []struct {
		trial      string
		wantStatus int
	}{
		{"", http.StatusOK},
		{"zero", http.StatusUnprocessableEntity},
		{"mandatory", http.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		t.Run(tc.trial, func(t *testing.T) {
			payload := edgeDemoInput(tc.trial)
			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(raw))
			h.ServeHTTP(w, req)
			if w.Code != tc.wantStatus {
				t.Fatalf("HTTP %d, want %d, body=%s", w.Code, tc.wantStatus, w.Body.String())
			}
			if tc.wantStatus != http.StatusOK {
				var failure map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &failure); err != nil || failure["error"] == "" {
					t.Fatalf("expected JSON error, body=%s", w.Body.String())
				}
				return
			}
			var out Result
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
			if out.Edge == nil || out.Edge.RemovalCount != 1 || out.Edge.Budget != 1 {
				t.Fatalf("unexpected edge plan: %+v", out.Edge)
			}
			var cropBytes []byte
			var proofBytes []byte
			for _, artifact := range out.Artifacts {
				decoded, err := base64.StdEncoding.DecodeString(artifact.Data)
				if err != nil {
					t.Fatal(err)
				}
				switch artifact.Name {
				case "edge-crop.png":
					cropBytes = decoded
				case "edge-proof.png":
					proofBytes = decoded
				}
			}
			if cropBytes == nil || proofBytes == nil {
				t.Fatalf("missing PNG artifacts: %+v", out.Artifacts)
			}
			cropImg, err := png.Decode(bytes.NewReader(cropBytes))
			if err != nil {
				t.Fatal(err)
			}
			proofImg, err := png.Decode(bytes.NewReader(proofBytes))
			if err != nil {
				t.Fatal(err)
			}
			if cropImg.Bounds().Dx() != out.Edge.Crop.W || cropImg.Bounds().Dy() != out.Edge.Crop.H {
				t.Fatalf("crop PNG size %v does not match JSON crop %+v", cropImg.Bounds(), out.Edge.Crop)
			}
			if proofImg.Bounds().Dx() != len(payload.Pixels[0]) || proofImg.Bounds().Dy() != len(payload.Pixels) {
				t.Fatalf("proof must remain original size, got %v", proofImg.Bounds())
			}
		})
	}
}

func TestEdgeWorkOrderJSONAliases(t *testing.T) {
	raw := []byte(`{
		"edge_groups": [{
			"groupId": "h1",
			"axis": "h",
			"locationTolerance": 2.5,
			"coords": [{"pixelX": 1, "pixelY": 2, "removable": true}]
		}],
		"max_removals": 2,
		"k1_values": [0.1, -0.2],
		"k2_options": [0.01]
	}`)
	var order EdgeWorkOrder
	if err := json.Unmarshal(raw, &order); err != nil {
		t.Fatal(err)
	}
	if order.MaxRemovals != 2 || len(order.K1Candidates) != 2 || len(order.K2Candidates) != 1 {
		t.Fatalf("alias fields not normalized: %+v", order)
	}
	if len(order.Groups) != 1 || order.Groups[0].Orientation != "h" || order.Groups[0].Tolerance != 2.5 {
		t.Fatalf("group aliases not normalized: %+v", order.Groups)
	}
	if len(order.Groups[0].Points) != 1 || order.Groups[0].Points[0].X != 1 || !order.Groups[0].Points[0].Suspect {
		t.Fatalf("point aliases not normalized: %+v", order.Groups[0].Points)
	}
}
