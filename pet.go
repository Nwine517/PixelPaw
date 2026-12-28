package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

var N = 560

var pix [960 * 960]uint32
var skin *image.NRGBA
var slim bool
var down [256]bool
var mx, my float64
var bg uint32 = 0x010203

// Finish encoding before replacing the last successfully loaded skin.
func saveSkin(path string, im image.Image) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".pixelpaw-*.png")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = png.Encode(f, im)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func load(path string) bool {
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	c, e := png.DecodeConfig(f)
	if e != nil || c.Width != c.Height || c.Width%64 != 0 || c.Width > 1024 {
		return false
	}
	if _, err := f.Seek(0, 0); err != nil {
		return false
	}
	im, e := png.Decode(f)
	if e != nil || im.Bounds().Dx() != c.Width || im.Bounds().Dy() != c.Height {
		return false
	}
	s := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			s.Set(x, y, im.At(x*c.Width/64, y*c.Width/64))
		}
	}
	skin = s
	slim = s.NRGBAAt(54, 20).A == 0
	return true
}
func sample() {
	skin = image.NewNRGBA(image.Rect(0, 0, 64, 64))
	paint := func(x, y, w, h int, c uint32) {
		for j := y; j < y+h; j++ {
			for i := x; i < x+w; i++ {
				skin.SetNRGBA(i, j, color.NRGBA{byte(c >> 16), byte(c >> 8), byte(c), 255})
			}
		}
	}
	paint(0, 0, 32, 16, 0x341e32)
	paint(0, 16, 56, 16, 0x291d34)
	paint(16, 48, 32, 16, 0x291d34)
	paint(0, 0, 32, 10, 0xaf163b)
	paint(8, 8, 8, 1, 0xff4560)
	for j, row := range []string{"rrRRRRrr", "rrbrrbrr", "rbbbbBbr", "rbbsbbsb", "rbwesswe", "rbwasswa", "rbssppss", "rbbssssb"} {
		for i, k := range row {
			paint(8+i, 8+j, 1, 1, map[rune]uint32{'r': 0xcb1639, 'R': 0xff5262, 'b': 0x281b2d, 'B': 0x55324a, 's': 0xffddcb, 'p': 0xff9b9a, 'w': 0xffffff, 'e': 0x572238, 'a': 0xf83b52}[k])
		}
	}
	paint(40, 0, 8, 8, 0xbf183b)
	paint(32, 8, 32, 1, 0xf63b55)
	paint(46, 9, 1, 3, 0xffead6)
	paint(45, 10, 3, 1, 0xffead6)
	paint(46, 10, 1, 1, 0xffb42f)
	paint(20, 36, 2, 7, 0xe82048)
	paint(26, 36, 2, 7, 0xe82048)
	paint(40, 39, 16, 1, 0xffead6)
	paint(48, 55, 16, 1, 0xffead6)
	paint(16, 20, 24, 8, 0xb42142)
	paint(22, 20, 4, 6, 0xffeedc)
	paint(23, 21, 2, 2, 0x402236)
	for _, a := range [][2]int{{40, 20}, {32, 52}} {
		paint(a[0], a[1], 16, 9, 0xd92447)
		paint(a[0], a[1]+7, 16, 1, 0xffefdd)
		paint(a[0]+8, a[1]-4, 4, 4, 0xffddcb)
		paint(a[0], a[1]+10, 16, 2, 0xffddcb)
	}
	for _, a := range [][2]int{{0, 20}, {16, 52}} {
		paint(a[0], a[1]+5, 16, 4, 0xffddcb)
		paint(a[0], a[1]+9, 16, 1, 0xd52444)
	}
}

type V struct{ x, y, z float64 }

func (a V) add(b V) V     { return V{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a V) m(k float64) V { return V{a.x * k, a.y * k, a.z * k} }
func (a V) cross(b V) V   { return V{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x} }
func (a V) unit() V       { return a.m(1 / math.Sqrt(a.x*a.x+a.y*a.y+a.z*a.z)) }

var X = V{1, 0, 0}
var Y = V{0, 1, 0}
var Z = V{0, 0, 1}
var depth [960 * 960]float64
var angle = -.41
var sn, cs float64

func project(p V) V {
	x := cs*p.x + sn*p.z
	z := cs*p.z - sn*p.x
	return V{(center+x*14)*float64(N)/560 - .5, (190+14*(.866*p.y+.5*z))*float64(N)/560 - .5, .866*z - .5*p.y}
}
func shade(c uint32, l float64) uint32 {
	return uint32(float64(c>>16)*l)<<16 | uint32(float64(c>>8&255)*l)<<8 | uint32(float64(c&255)*l)
}
func plane(p, a, b V, u, v, w, h int, col uint32) {
	n := a.cross(b).unit()
	o := project(p)
	a = project(p.add(a)).add(o.m(-1))
	b = project(p.add(b)).add(o.m(-1))
	det := a.x*b.y - a.y*b.x
	if det < .001 {
		return
	}
	light := .72 - .24*n.y + .1*n.z + .06*n.x
	if light > 1 {
		light = 1
	}
	col = shade(col, light)
	var tex [144]uint32
	if w > 0 {
		visible := false
		for j := 0; j < h; j++ {
			for k := 0; k < w; k++ {
				r := skin.NRGBAAt(u+k, v+j)
				if r.A == 0 {
					continue
				}
				visible = true
				tex[j*w+k] = uint32(r.A)<<24 | shade(uint32(r.R)<<16|uint32(r.G)<<8|uint32(r.B), light)
			}
		}
		if !visible {
			return
		}
	}
	x0 := int(math.Max(0, o.x+math.Min(0, a.x)+math.Min(0, b.x)))
	x1 := int(math.Min(float64(N-1), o.x+math.Max(0, a.x)+math.Max(0, b.x)))
	y0 := int(math.Max(0, o.y+math.Min(0, a.y)+math.Min(0, b.y)))
	y1 := int(math.Min(float64(N-1), o.y+math.Max(0, a.y)+math.Max(0, b.y)))
	inv := 1 / det
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx, dy := float64(x)-o.x, float64(y)-o.y
			s, t := (dx*b.y-dy*b.x)*inv, (dy*a.x-dx*a.y)*inv
			if s < 0 || t < 0 || s >= 1 || t >= 1 {
				continue
			}
			i := y*N + x
			z := o.z + a.z*s + b.z*t
			if z <= depth[i] {
				continue
			}
			c := col | 0xff000000
			if w > 0 {
				c = tex[int(t*float64(h))*w+int(s*float64(w))]
				if c>>24 == 0 {
					continue
				}
				if c>>24 != 255 {
					c = composite(c, pix[i])
				}
			}
			depth[i] = z
			pix[i] = c
		}
	}
}
func box(p, x, y, z V, u, v, w, h, d int, c uint32) {
	p = p.add(x.add(y).add(z).m(-.5))
	plane(p.add(z), x, y, u+d, v+d, w, h, c)
	plane(p, z, y, u, v+d, d, h, c)
	plane(p.add(x).add(z), z.m(-1), y, u+d+w, v+d, d, h, c)
	plane(p.add(x), x.m(-1), y, u+2*d+w, v+d, w, h, c)
	plane(p, x, z, u+d, v, w, d, c)
	plane(p.add(y).add(z), x, z.m(-1), u+d+w, v, w, d, c)
}
func part(p, x, y, z V, u, v, U, T, w, h, d int) {
	a, b, e := float64(w), float64(h), float64(d)
	box(p, x.m(a), y.m(b), z.m(e), u, v, w, h, d, 0)
	g := .5
	if w == 8 && h == 8 {
		g = 1
	}
	box(p, x.m(a+g), y.m(b+g), z.m(e+g), U, T, w, h, d, 0)
}
func block(x, y, z, w, h, d float64, c uint32) {
	box(V{x, y - .7, z - 2.1}, X.m(w), Y.m(h), Z.m(d), 0, 0, 0, 0, 0, c)
}

type key struct {
	k       int
	x, z, w float64
}

var keys []key
var codes = []int{1, 2, 4}

func init() {
	row := func(j int, x float64, ids []int, width map[int]float64) {
		for _, k := range ids {
			w := width[k]
			if w == 0 {
				w = 1
			}
			if k != 0 {
				keys = append(keys, key{k, 5.34 - (x+w/2-9)*1.32, 17.75 - float64(j)*1.55, w * 1.32})
				codes = append(codes, k)
			}
			x += w
		}
	}
	row(0, 0, []int{27, 0, 112, 113, 114, 115, 0, 116, 117, 118, 119, 0, 120, 121, 122, 123}, map[int]float64{0: 2.0 / 3})
	row(1, 0, []int{192, 49, 50, 51, 52, 53, 54, 55, 56, 57, 48, 189, 187, 8}, map[int]float64{8: 2})
	row(2, 0, []int{9, 81, 87, 69, 82, 84, 89, 85, 73, 79, 80, 219, 221, 220}, map[int]float64{9: 1.5, 220: 1.5})
	row(3, 0, []int{20, 65, 83, 68, 70, 71, 72, 74, 75, 76, 186, 222, 13}, map[int]float64{20: 1.75, 13: 2.25})
	row(4, 0, []int{160, 90, 88, 67, 86, 66, 78, 77, 188, 190, 191, 161}, map[int]float64{160: 2.25, 161: 2.75})
	row(5, 0, []int{162, 91, 164, 32, 165, 92, 93, 163}, map[int]float64{162: 1.25, 91: 1.25, 164: 1.25, 32: 6.25, 165: 1.25, 92: 1.25, 93: 1.25, 163: 1.25})
	for j, r := range [][]int{{44, 145, 19}, {45, 36, 33}, {46, 35, 34}, {}, {0, 38}, {37, 40, 39}} {
		row(j, 15.35, r, nil)
	}
}

var hand [2]float64
var tap [2]float64
var typing float64
var reach float64

// Cache the lower two thirds of the scene before drawing moving parts.
var desk struct {
	n, color int
	right    bool
	bg       uint32
	keys     [256]bool
	rgb      []uint32
	z        []float64
}

func frame(t float64) {
	center = 317
	angle = -.41
	if facingRight {
		center = 205
		angle = .41
	}
	sn, cs = math.Sincos(angle)
	style := styles[selected]
	clearColor := uint32(0)
	if bg != 0x010203 {
		clearColor = bg | 0xff000000
	}
	target := [2]float64{-10, 4}
	press := [2]float64{}
	keyState := down
	keyState[1], keyState[2], keyState[4] = false, false, false
	offset := N * N / 3
	if desk.n == N && desk.color == selected && desk.right == facingRight && desk.bg == bg && desk.keys == keyState {
		for i := 0; i < offset; i++ {
			pix[i] = clearColor
			depth[i] = -1000
		}
		copy(pix[offset:N*N], desk.rgb)
		copy(depth[offset:N*N], desk.z)
	} else {
		for i := range pix[:N*N] {
			pix[i] = clearColor
			depth[i] = -1000
		}

		block(1.35, 11.8, 12.15, 33, 1, 15.1, style.edge)
		block(1.35, 11.25, 12.15, 33, .32, 15.1, style.desk)
		block(5.12, 10.87, 13.9, 25.15, .52, 9.95, style.base)

		for _, k := range keys {
			y := 10.26
			c := style.cap
			if k.w > 1.5 || k.k == 27 || k.k == 38 || k.k == 37 || k.k == 39 || k.k == 40 {
				c = style.accent
			}
			if down[k.k] {
				y += .3
				c = style.hit
			}
			block(k.x, y, k.z, k.w-.13, .64, 1.39, style.side)
			block(k.x, y-.34, k.z, k.w-.22, .13, 1.28, c)
		}

		desk.n, desk.color, desk.right, desk.bg, desk.keys = N, selected, facingRight, bg, keyState
		desk.rgb = append(desk.rgb[:0], pix[offset:N*N]...)
		desk.z = append(desk.z[:0], depth[offset:N*N]...)
	}
	for _, k := range keys {
		if down[k.k] {
			target[1] = math.Max(-.5, math.Min(10, k.x))
			reach = math.Min(2.2, (k.z-10)*.5)
			press[1] = 1
			typing = t + .65
		}
	}
	mouse := -10.9 + mx*.064
	mz := 13.2 + my*.125
	if down[1] || down[2] || down[4] {
		press[0] = 1
	}
	tap[0] += (press[0] - tap[0]) * .65
	drop := .38 * tap[0]
	block(mouse, 10.66, mz, 3.05, .82, 5.3, style.base)
	block(mouse, 10.15+drop, mz-.96, 3, .53, 3.15, style.accent)
	for i := 0; i < 2; i++ {
		c := uint32(style.accent)
		if down[2-i] {
			c = style.hit
		}
		block(mouse-.77+1.54*float64(i), 10.04+drop, mz+1.63, 1.46, .6, 1.94, c)
	}
	c := uint32(style.base)
	if down[4] {
		c = style.hit
	}
	block(mouse, 9.65+drop, mz+1, .41, .45, 1, c)
	bob := .13 * math.Sin(t*3)
	tap[1] += (press[1] - tap[1]) * .64
	sleep := ease(act.nap)
	jump := math.Pow(math.Sin(math.Pi*clamp((.63-act.wake)/.56)), 2)
	bob -= jump * .66
	if t < act.burst {
		tap[1] = tap[1]*(1-act.glint) + (1-act.beat)*act.glint
		bob -= act.beat * act.glint * .24
	}
	bob += tap[1]*.38 + drop*.35
	bend := .982*sleep + .215*act.nod*(1-sleep)
	by := V{0, math.Cos(bend), -math.Sin(bend)}
	neck := V{0, 12 + bob, 0}.add(by.m(-12))
	spine := by.m(1 + math.Max(0, -bob)/12)
	part(neck.add(spine.m(6)), X, spine, X.cross(by), 16, 16, 16, 32, 8, 12, 4)
	yaw := -.08 + gazeX
	if facingRight {
		yaw = .08 + gazeX
	}
	pitch := .045 + gazeY
	if t < typing {
		pitch += .065
	}
	yaw = (yaw*(1-.84*act.drowsy) + .17*act.dizzy*math.Sin(10*t)) * (1 - sleep)
	pitch = (pitch*(1-act.drowsy)+act.nod-.15*jump+.055*act.dizzy*math.Cos(10*t))*(1-sleep) + 1.35*sleep
	sy, cy := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	hx := V{cy, 0, -sy}
	hz := V{sy * cp, sp, cy * cp}
	roll := .14*sleep + .115*act.dizzy*math.Cos(10*t)
	hy := hz.cross(hx)
	hx = hx.m(math.Cos(roll)).add(hy.m(math.Sin(roll)))
	hy = hz.cross(hx)
	part(neck.add(by.m(-.35)).add(hy.m(-4)), hx, hy, hz, 0, 0, 32, 0, 8, 8, 8)
	w := 4
	if slim {
		w = 3
	}
	for i := 0; i < 2; i++ {
		sign := float64(i*2 - 1)
		u, v, U, T := 40, 16, 40, 32
		if i == 1 {
			u, v, U, T = 32, 48, 48, 48
		}
		shoulder := neck.add(by.m(2)).add(X.m(sign * (4 + float64(w)*.5)))
		hand[i] += (target[i] - hand[i]) * .43
		end := V{hand[i], 4.2 + tap[1]*3.65, 8.2 + tap[1]*reach}
		if i == 0 {
			end = V{mouse, 7.75 + drop, mz - 2.55}
		}
		end = end.m(1 - sleep).add(V{sign * 6.6, 7.1, 15}.m(sleep))
		delta := end.add(shoulder.m(-1))
		dir := delta.unit()
		right := dir.cross(V{0, -1, .4}).unit()
		part(shoulder.add(delta.m(.42)), right, delta.m(1.16/12), right.cross(dir), u, v, U, T, w, 12, 4)
	}
	particles(t)
}
