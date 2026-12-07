package main

import "encoding/json"

type Report struct {
	SelectedTileIDs  []string       `json:"selectedTileIds"`
	TotalCost        int            `json:"totalCost"`
	Budget           int            `json:"budget"`
	Crop             Box            `json:"crop"`
	HasPrintableCrop bool           `json:"hasPrintableCrop"`
	CanvasSize       [2]int         `json:"canvasSize"`
	OpaquePixels     int            `json:"opaquePixels"`
	CropPixels       int            `json:"cropPixels"`
	CropColors       [][3]int       `json:"cropColors,omitempty"`
	PNG              map[string]string `json:"png"`
}

func (s *Solution) report() Report {
	rep := Report{
		SelectedTileIDs:  s.TileIDs,
		TotalCost:        s.Cost,
		Budget:           s.Job.Budget,
		Crop:             s.Crop,
		HasPrintableCrop: s.HasCrop,
		CanvasSize:       [2]int{s.Raster.Width, s.Raster.Height},
		OpaquePixels:     s.validPixelCount(),
		PNG:              map[string]string{},
	}
	if s.HasCrop {
		rep.CropPixels = s.Crop.W * s.Crop.H
		for y := 0; y < s.Crop.H; y++ {
			for x := 0; x < s.Crop.W; x++ {
				rep.CropColors = append(rep.CropColors, s.Raster.Values[y+s.Crop.Y][x+s.Crop.X])
			}
		}
	}
	return rep
}

func marshalReport(rep Report) ([]byte, error) {
	return json.MarshalIndent(rep, "", "  ")
}
