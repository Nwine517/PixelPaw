package main

import "math"

var cameraMode int
var tracking camera

type camera struct {
	x, y               float64
	px, py             int32
	valid              bool
	fixed, until, move float64
}

func (c *camera) follow(t float64, mode int, hidden, visible bool, pos [2]int32, dx, dy float64) bool {
	moving := dx != 0 || dy != 0
	if !visible || !c.valid || pos[0] != c.px || pos[1] != c.py {
		c.fixed = t
		if visible {
			c.until = 0
		}
	} else if moving && t-c.fixed > .045 {
		c.until = t + .55
	}
	c.px, c.py, c.valid = pos[0], pos[1], visible
	relative := mode == 1 || (mode == 0 && (hidden || !visible || t < c.until))
	if relative {
		if moving {
			c.move = t
		}
		if t-c.move > .13 {
			c.x *= .89
			c.y *= .89
		}
		c.x = math.Max(-1, math.Min(1, c.x+dx/195))
		c.y = math.Max(-1, math.Min(1, c.y+dy/155))
		look(c.x, c.y, 2, 2)
	} else {
		c.x, c.y = 0, 0
	}
	return relative
}
func javaName(name string) bool { return name == "java.exe" || name == "javaw.exe" }

func visualKey(p *[256]int32) int {
	k := int(uint32(p[7]) >> 16)
	switch k {
	case 16:
		k = 160
		if p[6]&65535 == 54 {
			k++
		}
	case 17:
		k = 162
		if p[6]&(2<<16) != 0 {
			k++
		}
	case 18:
		k = 164
		if p[6]&(2<<16) != 0 {
			k++
		}
	}
	return k
}
