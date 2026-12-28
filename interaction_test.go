package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestRightClick(t *testing.T) {
	resetScene(t)
	var g doubleRight
	click := func(x int32, at uint32, hit bool) bool {
		g.input(4, hit, x, 50, at, 500)
		return g.input(8, hit, x, 50, at+20, 500)
	}
	if click(50, 1, true) || click(50, 800, true) || click(100, 900, true) || click(100, 950, false) || click(100, 1000, true) || !click(102, 1300, true) {
		t.Fatal("double right click")
	}
}
func TestFacing(t *testing.T) {
	resetScene(t)
	sample()
	old := N
	N = 720
	defer func() { facingRight = false; N = old; frame(0) }()
	im := image.NewRGBA(image.Rect(0, 0, 720, 360))
	for j := 0; j < 2; j++ {
		facingRight = j == 1
		for i := 0; i < 12; i++ {
			frame(1)
		}
		out := make([]uint32, 360*360)
		resolve(out)
		for i, c := range out {
			if c != 0 && (i%360 == 1 || i%360 == 358) {
				t.Fatal("clipped", j)
			}
			im.SetRGBA(i%360+j*360, i/360, color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), byte(c >> 24)})
		}
		verifyMouseButtons(t)
	}
	if os.Getenv("PREVIEW") == "1" {
		f, _ := os.Create("directions.png")
		png.Encode(f, im)
		f.Close()
	}
}
