package main

import (
	"fmt"
	"math"
)

func domainChecks() error {
	if err := edgeAcceptanceCheck(); err != nil {
		return err
	}
	in := demo()
	c, e := correct(in)
	if e != nil || math.Abs(c.Model.K1-in.K1) > 1e-9 || c.RMSE > 1e-8 || c.Crop.W == 0 {
		return fmt.Errorf("fit failed: %v", e)
	}
	in.Auto = false
	in.K1 = 0
	in.K2 = 0
	c, e = correct(in)
	if e != nil || c.Coverage != 1 || c.Crop.W != len(in.Pixels[0]) || c.Raster.Pixels[6][7] != in.Pixels[6][7] {
		return fmt.Errorf("identity remap")
	}
	r := Raster{W: 3, H: 3, Valid: [][]bool{{false, true, true}, {true, true, true}, {true, true, false}}}
	b := largestRectangle(r)
	if b.W*b.H != 4 {
		return fmt.Errorf("rectangle %v", b)
	}
	in.K1 = -2
	if _, e := correct(in); e == nil {
		return fmt.Errorf("non-monotonic mapping accepted")
	}
	return nil
}
