package main

import "fmt"

func correct(in Input) (Correction, error) {
	m := Model{in.K1, in.K2}
	if in.Auto {
		f, e := fit(in.Observations)
		if e != nil {
			return Correction{}, e
		}
		m = f
	}
	if e := monotonic(m, in); e != nil {
		return Correction{}, e
	}
	r := remap(in, m)
	crop := allBounds(r)
	if in.Crop {
		crop = largestRectangle(r)
		if crop.W == 0 || crop.H == 0 {
			return Correction{}, fmt.Errorf("no fully valid area")
		}
	}
	rr, rmse := residuals(in.Observations, m)
	return Correction{Model: m, Raster: r, Crop: crop, Coverage: coverage(r), Residuals: rr, RMSE: rmse}, nil
}
