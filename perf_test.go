package main

import "testing"

func BenchmarkRender(b *testing.B) {
	sample()
	N = 720
	defer func() { N = 560 }()
	out := make([]uint32, 360*360)
	for _, name := range []string{"Idle", "Active"} {
		b.Run(name, func(b *testing.B) {
			for j := 0; j < b.N; j++ {
				if name == "Active" {
					down[65] = j%30 < 15
					mx = float64(j%20 - 10)
				}
				frame(float64(j) / 25)
				quickResolve(out)
			}
		})
	}
}
func TestPacing(t *testing.T) {
	resetScene(t)
	defer func() { quality = 1 }()
	for i, rate := range rates {
		quality = i
		for j, v := range rate {
			s := scheduler{}
			count := 0
			for k := 0; k < 600; k++ {
				if s.due(float64(k)/60, j == 0, k == 0) {
					count++
				}
			}
			if count < v*10-2 || count > v*10+2 {
				t.Fatal(i, v, count)
			}
		}
	}
}
func TestRestModes(t *testing.T) {
	resetScene(t)
	defer func() { restChoice = 2; manualRest = false }()
	for i, v := range restTimes {
		restChoice = i
		a := motion{}
		a.update(v-.01, false, false, 0, 0)
		if a.nod > 0 {
			t.Fatal("too early")
		}
		a.update(v+6, false, false, 0, 0)
		if (a.nap == 1) != (i > 0) {
			t.Fatal("timer", i)
		}
		manualRest = true
		a = motion{last: -v - .01}
		a.update(6, false, false, 0, 0)
		if a.nap != 1 {
			t.Fatal("manual")
		}
		a.update(6.1, false, false, 5, 0)
		if manualRest || a.wake == 0 {
			t.Fatal("wake")
		}
	}
}
func TestQuickAlpha(t *testing.T) {
	resetScene(t)
	sample()
	N = 720
	defer func() { N = 560; act = motion{} }()
	dst := make([]uint32, 360*360)
	demoMotion(8)
	frame(8)
	quickResolve(dst)
	edges := 0
	for _, c := range dst {
		a := c >> 24
		if c&255 > a || c>>8&255 > a || c>>16&255 > a {
			t.Fatal("alpha")
		}
		if a > 0 && a < 255 {
			edges++
		}
	}
	if edges < 100 {
		t.Fatal("missing edges")
	}
}
