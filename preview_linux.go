package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	sample()
	selected = 5
	N = 720
	for j := 0; j < 320; j++ {
		t := float64(j) / 20
		down = [256]bool{}
		demoMotion(t)
		frame(t)
		out := make([]uint32, 360*360)
		resolve(out)
		im := image.NewRGBA(image.Rect(0, 0, 360, 360))
		for i, c := range out {
			im.SetRGBA(i%360, i/360, color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), byte(c >> 24)})
		}
		f, _ := os.Create(fmt.Sprintf("/tmp/soft%03d.png", j))
		png.Encode(f, im)
		f.Close()
	}
}
