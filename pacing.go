package main

var restTimes = []float64{0, 30, 60, 180, 300}
var restChoice = 2
var manualRest bool
var quality = 1
var rates = [3][2]int{{30, 10}, {60, 20}, {60, 30}}

func interval(level int, active bool) float64 {
	i := 1
	if active {
		i = 0
	}
	return 1 / float64(rates[level][i])
}

type scheduler struct {
	next, busy float64
	changed    bool
}

func (s *scheduler) due(t float64, active, force bool) bool {
	if active {
		s.busy = t + 1.1
	}
	fast := t < s.busy
	if !force && t+.006 < s.next && !(fast && !s.changed) {
		return false
	}
	step := interval(quality, fast)
	if force || s.changed != fast || t-s.next > step*.6 {
		s.next = t + step
	} else {
		s.next += step
	}
	s.changed = fast
	return true
}

// Four subpixel samples per output pixel. Keep premultiplied transparency.
func quickResolve(dst []uint32) {
	n := N / 2
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := 2 * (y*N + x)
			c := pix[i]
			if c == pix[i+1] && c == pix[i+N] && c == pix[i+N+1] {
				dst[y*n+x] = c
				continue
			}
			sum := packed(i) + packed(i+1) + packed(i+N) + packed(i+N+1)
			sum = (sum + 0x2000200020002) >> 2
			dst[y*n+x] = uint32(sum&0xff00ff | (sum>>24)&0xff00ff00)
		}
	}
}

func packed(i int) uint64 {
	c := pix[i]
	return uint64(c&0xff00ff) | uint64(c&0xff00ff00)<<24
}
