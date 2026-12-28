package main

import "testing"

func TestLiveColor(t *testing.T) {
	src := []uint32{0, 0xff3956ac, 0x80800000, 0x40404040}
	dst := make([]uint32, len(src))
	for mode, expected := range [][]uint32{{0xff00ff00, 0xff3956ac, 0xff807f00, 0xff40ff40}, {0xff0000ff, 0xff3956ac, 0xff80007f, 0xff4040ff}} {
		flattenLive(dst, src, mode == 1)
		for i, c := range dst {
			if c != expected[i] {
				t.Fatalf("mode %d pixel %d: %x", mode, i, c)
			}
		}
	}
}
func TestLiveFrames(t *testing.T) {
	resetScene(t)
	sample()
	for _, n := range []int{280, 360, 480} {
		N = 2 * n
		src, dst := make([]uint32, n*n), make([]uint32, n*n)
		for i, u := range []float64{1, 7.8, 11.8, 14.2} {
			demoMotion(u)
			frame(u)
			if i%2 == 0 {
				resolve(src)
			} else {
				quickResolve(src)
			}
			flattenLive(dst, src, i%2 != 0)
			count := 0
			for j, c := range dst {
				if c>>24 != 255 || src[j]>>24 == 255 && src[j] != c {
					t.Fatal(n, j)
				}
				if c != dst[0] {
					count++
				}
			}
			if count < n*n/10 || src[0] != 0 {
				t.Fatal("missing pet or altered transparency")
			}
		}
	}
}
func BenchmarkLive(b *testing.B) {
	src, dst := make([]uint32, 360*360), make([]uint32, 360*360)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		flattenLive(dst, src, false)
	}
}
