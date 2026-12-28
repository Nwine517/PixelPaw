package main

import "math"

// Composite into the same premultiplied surface as the desktop sprite.
func ink(i int, col uint32, opacity float64) {
	a := uint32(255*clamp(opacity) + .5)
	if a == 0 {
		return
	}
	pix[i] = composite((col&0xffffff)|(a<<24), pix[i])
	depth[i] = 999
}

type point struct{ x, y float64 }

func lineArt(x, y, r, rotation, opacity, width float64, path []point, col uint32) {
	if opacity < .005 {
		return
	}
	sc := float64(N) / 560
	sn, cs := math.Sincos(rotation)
	var pts [96]point
	for i, p := range path {
		pts[i] = point{r * (p.x*cs - p.y*sn), r * (p.y*cs + p.x*sn)}
	}
	box := 1.55*r + 8
	for j := int((y - box) * sc); j <= int((y+box)*sc); j++ {
		if j < 0 || j >= N {
			continue
		}
		for k := int((x - box) * sc); k <= int((x+box)*sc); k++ {
			if k < 0 || k >= N {
				continue
			}
			u, v := float64(k)/sc-x, float64(j)/sc-y
			d := 1e6
			for h := 1; h < len(path); h++ {
				p, q := pts[h-1], pts[h]
				a, b := q.x-p.x, q.y-p.y
				l := clamp(((u-p.x)*a + (v-p.y)*b) / (a*a + b*b))
				dx, dy := u-p.x-a*l, v-p.y-b*l
				if z := dx*dx + dy*dy; z < d {
					d = z
				}
			}
			dist := math.Sqrt(d) - width
			if dist > 6 {
				continue
			}
			ink(j*N+k, 0x57456e, .56*opacity*ease((6-dist)/7))
			ink(j*N+k, col, opacity*ease((1.1-dist)/2))
		}
	}
}
func particles(t float64) {
	if act.nap > .78 {
		z := []point{{-.83, -.86}, {.86, -.86}, {-.84, .86}, {.86, .86}}
		for i := 0; i < 3; i++ {
			age := act.rest - float64(i)*.86
			if age < 0 {
				continue
			}
			f := math.Mod(age, 2.58) / 2.58
			alpha := ease(f/.18) * ease((1-f)/.31) * ease((act.nap-.78)/.22)
			zx := 257 + 75*f + 10*math.Sin(6*f)
			if facingRight {
				zx = 520 - zx
			}
			lineArt(zx, 244-152*f, 7+12*f, -.17+.14*math.Sin(5*f), alpha, 2.1+1.55*f, z, 0xffffff)
		}
	}
	if a := act.dizzy; a > .005 {
		var coil [76]point
		for i := range coil {
			f := float64(i) / 75
			theta := f * math.Pi * 4.9
			coil[i] = point{(.055 + .94*f) * math.Cos(theta), (.055 + .94*f) * math.Sin(theta)}
		}
		cx := 436.
		if facingRight {
			cx = 86
		}
		lineArt(cx+6*math.Sin(t*5), 100+7*math.Cos(t*5), 23+9*a, t*3.7, a, 2.85, coil[:], 0xfff5d7)
	}
	// Small light flecks lift off the keys and dissolve.
	if act.glint > .005 {
		for i := 0; i < 4; i++ {
			f := math.Mod(t*1.55+float64(i)*.25, 1)
			a := act.glint * math.Pow(math.Sin(math.Pi*f), 2)
			x, y := 290+float64(i)*35+9*math.Sin(5*f), 373-49*f
			r := 1.3 + 2.2*a
			sc := float64(N) / 560
			for j := int((y - 10) * sc); j < int((y+10)*sc); j++ {
				for k := int((x - 10) * sc); k < int((x+10)*sc); k++ {
					d := math.Hypot(float64(k)/sc-x, float64(j)/sc-y)
					ink(j*N+k, 0xffedbe, a*(.38*ease(1-d/10)+.62*ease((r+1-d)/2)))
				}
			}
		}
	}
}

// composite accepts straight-alpha source colors and a premultiplied destination.
func composite(src, dst uint32) uint32 {
	a := src >> 24
	src |= 0xff000000
	var c uint32
	for k := 0; k <= 24; k += 8 {
		c |= (((src>>k&255)*a + (dst>>k&255)*(255-a) + 127) / 255) << k
	}
	return c
}
