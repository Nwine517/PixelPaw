package main

import "math"

type theme struct {
	name                                     string
	edge, desk, base, side, cap, accent, hit uint32
}

var styles = []theme{
	{"冰川白", 0xabb1c5, 0xe9eaf5, 0xb6bbca, 0xd5d8e3, 0xfffefd, 0xffffff, 0x36caff},
	{"樱花牛奶", 0xb76e8f, 0xffe4ec, 0xc6819c, 0xf3acc3, 0xfff7f5, 0xff96ba, 0xec2764},
	{"薄荷苏打", 0x478282, 0xc7efe4, 0x579993, 0x83cfc0, 0xf2fff9, 0x64e4c3, 0xff7842},
	{"香芋紫", 0x796395, 0xe6defe, 0x8675b3, 0xb5a1da, 0xf5edff, 0xc09aff, 0xff5599},
	{"焦糖拿铁", 0x88604a, 0xf0d6b4, 0x986451, 0xd3a682, 0xffeccb, 0xd48750, 0x00bdbb},
	{"黑曜红", 0x16131d, 0x393341, 0x120f19, 0x292231, 0x5c5065, 0xd82b46, 0xffcc54},
}
var selected int
var gazeX, gazeY float64

var strength = 1

func look(dx, dy, width, height float64) {
	x, y := 0., 0.
	if width > 0 && height > 0 {
		scale := []float64{.6, 1, 1.32}[strength]
		axis := func(v float64) float64 { return math.Tanh(2.6*v) / math.Tanh(1.3) }
		x = scale * .49 * axis(math.Max(-.5, math.Min(.5, dx/width)))
		y = scale * .31 * axis(math.Max(-.5, math.Min(.5, dy/height)))
	}
	gazeX += (x - gazeX) * .22
	gazeY += (y - gazeY) * .22
}
