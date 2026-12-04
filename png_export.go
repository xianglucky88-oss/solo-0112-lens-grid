package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

func encodeRaster(r Raster, b Box) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, b.W, b.H))
	for y := 0; y < b.H; y++ {
		for x := 0; x < b.W; x++ {
			v := uint8(r.Pixels[y+b.Y][x+b.X])
			a := uint8(255)
			if !r.Valid[y+b.Y][x+b.X] {
				a = 0
			}
			img.SetNRGBA(x, y, color.NRGBA{v, v, v, a})
		}
	}
	var out bytes.Buffer
	_ = png.Encode(&out, img)
	return out.Bytes()
}
