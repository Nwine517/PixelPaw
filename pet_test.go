package main

import (
	"image/png"
	"os"
	"testing"
)

func TestSkin(t *testing.T) {
	resetScene(t)
	sample()
	f, e := os.CreateTemp("", "skin*.png")
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(f.Name())
	if png.Encode(f, skin) != nil {
		t.Fatal()
	}
	f.Close()
	orig := skin
	skin = nil
	if !load(f.Name()) || skin.NRGBAAt(12, 12) != orig.NRGBAAt(12, 12) {
		t.Fatal("skin")
	}

	if len(keys) != 87 {
		t.Fatal(len(keys))
	}
	seen := map[int]bool{}
	for _, k := range keys {
		if seen[k.k] {
			t.Fatal(k)
		}
		seen[k.k] = true
		down[k.k] = true
		for i := 0; i < 5; i++ {
			frame(1)
		}
		down[k.k] = false
		point := project(V{k.x, 10.26 + .3 - .405 - .7, k.z - 2.1})
		i := int(point.y+.5)*N + int(point.x+.5)
		if pix[i] != shade(0x36caff, .96)|0xff000000 {
			t.Fatal("covered", k.k)
		}
	}
}
func TestOrientationAndLayers(t *testing.T) {
	resetScene(t)
	pos := map[int]key{}
	for _, k := range keys {
		pos[k.k] = k
	}
	if pos[32].z >= pos[112].z || pos[65].x <= pos[68].x {
		t.Fatal("orientation")
	}
	sample()
	for _, r := range [][4]int{{32, 0, 64, 16}, {16, 32, 40, 48}, {40, 32, 56, 48}, {48, 48, 64, 64}} {
		original := skin
		copySkin := *skin
		copySkin.Pix = append([]byte(nil), skin.Pix...)
		hand = [2]float64{}
		tap = [2]float64{}
		frame(2)
		before := pix
		skin = &copySkin
		for y := r[1]; y < r[3]; y++ {
			for x := r[0]; x < r[2]; x++ {
				skin.Pix[skin.PixOffset(x, y)+3] = 0
			}
		}
		hand = [2]float64{}
		tap = [2]float64{}
		frame(2)
		if before == pix {
			t.Fatal("invisible overlay", r)
		}
		skin = original
	}
}
func TestLook(t *testing.T) {
	resetScene(t)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 100; i++ {
			look(s*960, s*540, 1920, 1080)
		}
		if gazeX*s < .489 || gazeX*s > .491 || gazeY*s < .309 || gazeY*s > .311 {
			t.Fatal(gazeX, gazeY)
		}
	}
}

func TestSurface(t *testing.T) {
	resetScene(t)
	old := N
	defer func() { N = old }()
	sample()
	for _, n := range []int{280, 360, 480} {
		N = n * 2
		frame(1)
		dst := make([]uint32, n*n)
		resolve(dst)
		soft := 0
		for _, c := range dst {
			a := c >> 24
			if a > 0 && a < 255 {
				soft++
			}
			if c&255 > a || c>>8&255 > a || c>>16&255 > a {
				t.Fatal("invalid alpha")
			}
		}
		if soft < 100 {
			t.Fatal("no edge coverage")
		}
		t.Log(n, soft)
	}
}
func TestReactions(t *testing.T) {
	resetScene(t)
	a := motion{}
	a.update(59, false, false, 0, 0)
	if a.nap != 0 {
		t.Fatal("early nap")
	}
	a.update(60.6, false, false, 0, 0)
	if a.nod < .37 || a.nap != 0 {
		t.Fatal("nod")
	}
	a.update(66, false, false, 0, 0)
	if a.nap != 1 {
		t.Fatal("nap")
	}
	a.update(66.02, false, false, 1, 0)
	if a.wake != 1 {
		t.Fatal("wake")
	}
	for i := 0; i < 5; i++ {
		a.update(67+.11*float64(i), true, true, 0, 0)
	}
	if a.burst < 67.5 {
		t.Fatal("typing")
	}
	for i, x := range []float64{400, -400, 400, -400, 400, -400} {
		a.update(68+.06*float64(i), false, false, x, 0)
	}
	if a.stir == 0 {
		t.Fatal("shake")
	}
}
func TestMouseButtons(t *testing.T) { resetScene(t); verifyMouseButtons(t) }
func verifyMouseButtons(t *testing.T) {
	sample()
	for k := 1; k <= 2; k++ {
		down[k] = true
		frame(1)
		down[k] = false
		x := -10.9 + .77
		if k == 2 {
			x -= 1.54
		}
		p := project(V{x, 10.04 + .38*tap[0] - .3 - .7, 13.2 + 1.63 - 2.1})
		if pix[int(p.y+.5)*N+int(p.x+.5)] != shade(styles[selected].hit, .96)|0xff000000 {
			t.Fatal(k)
		}
	}
}
func TestSoftEffects(t *testing.T) {
	resetScene(t)
	old := act
	defer func() { act = old }()
	for _, u := range []float64{7.9, 12, 14.3} {
		demoMotion(u)
		for i := 0; i < N*N; i++ {
			pix[i] = 0
			depth[i] = -1000
		}
		particles(u)
		soft := 0
		for i := 0; i < N*N; i++ {
			if depth[i] == 999 {
				c := pix[i]
				a := c >> 24
				if a > 0 && a < 255 {
					soft++
				}
				if c&255 > a || c>>8&255 > a || c>>16&255 > a {
					t.Fatal("invalid blending")
				}
			}
		}
		if soft < 10 {
			t.Fatal("missing fade", u)
		}
	}
}

func TestDizzyLimit(t *testing.T) {
	resetScene(t)
	var a motion
	shake := func(start, step, d float64, n int) {
		for i := 0; i < n; i++ {
			a.update(start+float64(i)*step, false, false, d, 0)
			d = -d
		}
	}
	shake(1, .06, 80, 25)
	shake(3, .35, 500, 8)
	shake(7, .1, 500, 4)
	if a.cooldown != 0 {
		t.Fatal("ordinary movements")
	}
	shake(9, .12, 400, 6)
	if a.cooldown == 0 {
		t.Fatal("deliberate shake")
	}
	shake(12, .12, 500, 6)
	if a.stir != 0 {
		t.Fatal("cooldown")
	}
	shake(31, .12, 500, 6)
	if a.stir == 0 {
		t.Fatal("recovery")
	}
}
func TestMultiFrameShake(t *testing.T) {
	resetScene(t)
	var a motion
	for i := 0; i < 36; i++ {
		d := 60.
		if i/6%2 == 1 {
			d = -60
		}
		a.update(100+.02*float64(i), false, false, d, 0)
	}
	if a.stir == 0 {
		t.Fatal("multi-frame shake")
	}
}
