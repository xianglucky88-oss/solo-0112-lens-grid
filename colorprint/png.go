package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// encodeFullPNG 导出未裁校样：无效像素 alpha=0，尺寸等于校直画布。
func encodeFullPNG(r *Raster) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, r.Width, r.Height))
	for y := 0; y < r.Height; y++ {
		for x := 0; x < r.Width; x++ {
			rgb := r.Values[y][x]
			a := uint8(0)
			if r.Valid[y][x] {
				a = 255
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(rgb[0]), G: uint8(rgb[1]), B: uint8(rgb[2]), A: a,
			})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// encodeCropPNG 导出裁片；裁框内要求全部有效（不透明）。
func encodeCropPNG(r *Raster, b Box) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, b.W, b.H))
	for y := 0; y < b.H; y++ {
		for x := 0; x < b.W; x++ {
			rgb := r.Values[y+b.Y][x+b.X]
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(rgb[0]), G: uint8(rgb[1]), B: uint8(rgb[2]), A: 255,
			})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
