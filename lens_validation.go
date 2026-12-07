package main

import "fmt"

func validate(in Input) error {
	h := len(in.Pixels)
	if h < 8 || h > 160 {
		return fmt.Errorf("height must be 8..160")
	}
	w := len(in.Pixels[0])
	if w < 8 || w > 160 {
		return fmt.Errorf("width must be 8..160")
	}
	for _, row := range in.Pixels {
		if len(row) != w {
			return fmt.Errorf("raster must be rectangular")
		}
		for _, v := range row {
			if v < 0 || v > 255 {
				return fmt.Errorf("grayscale out of range")
			}
		}
	}
	if !finite(in.K1) || !finite(in.K2) || !finite(in.CenterX) || !finite(in.CenterY) || in.CenterX < 0 || in.CenterX > 1 || in.CenterY < 0 || in.CenterY > 1 || len(in.Observations) > 128 {
		return fmt.Errorf("invalid optical parameters")
	}
	for _, o := range in.Observations {
		for _, v := range []float64{o.Ideal.X, o.Ideal.Y, o.Measured.X, o.Measured.Y} {
			if !finite(v) || v < -6 || v > 6 {
				return fmt.Errorf("invalid calibration observation")
			}
		}
	}
	if in.Auto && len(in.Observations) < 3 {
		return fmt.Errorf("at least three calibration observations required")
	}
	if err := validateEdgeWorkOrder(in); err != nil {
		return err
	}
	return nil
}
