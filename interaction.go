package main

var facingRight bool
var center = 317.0

type doubleRight struct {
	first, pressed bool
	x, y           int32
	stamp          uint32
}

func (g *doubleRight) input(flags int32, hit bool, x, y int32, now, delay uint32) bool {
	if flags&0x31 != 0 {
		*g = doubleRight{}
	}
	if flags&4 != 0 {
		if !hit {
			*g = doubleRight{}
			return false
		}
		g.pressed = true
	}
	if flags&8 == 0 {
		return false
	}
	if !hit || !g.pressed {
		*g = doubleRight{}
		return false
	}
	dx, dy := x-g.x, y-g.y
	if g.first && now-g.stamp <= delay && dx*dx+dy*dy <= 144 {
		*g = doubleRight{}
		return true
	}
	*g = doubleRight{first: true, x: x, y: y, stamp: now}
	return false
}
