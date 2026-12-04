package main

import (
	"encoding/base64"
	"fmt"
)

func visualize(in Input, c Correction) string {
	d := picture(720, 365)
	d.rect(0, 0, 720, 365, "#edf5f7")
	d.text(20, 26, "观测格 / 校直结果", "#214250")
	orig := Raster{W: len(in.Pixels[0]), H: len(in.Pixels), Pixels: in.Pixels, Valid: make([][]bool, len(in.Pixels))}
	for i := range orig.Valid {
		orig.Valid[i] = make([]bool, orig.W)
		for j := range orig.Valid[i] {
			orig.Valid[i][j] = true
		}
	}
	for i, r := range []Raster{orig, c.Raster} {
		x := 20 + float64(i)*350
		d.rect(x, 45, 330, 280, "#cfdce0")
		fmt.Fprintf(&d.b, `<image x="%g" y="45" width="330" height="280" preserveAspectRatio="xMidYMid meet" href="data:image/png;base64,%s"/>`, x, base64.StdEncoding.EncodeToString(encodeRaster(r, allBounds(r))))
	}
	d.text(20, 348, "输入灰度", "#214250")
	d.text(370, 348, "透明处为超出原图的取样", "#214250")
	return d.done()
}
