package main

type pointerSample struct {
	pos   [2]int32
	valid bool
}

// Prefer device deltas. Only use position changes on the visible desktop.
func (p *pointerSample) delta(pos [2]int32, visible bool, dx, dy float64) (float64, float64) {
	if visible && p.valid && dx == 0 && dy == 0 {
		dx, dy = float64(pos[0]-p.pos[0]), float64(pos[1]-p.pos[1])
	}
	p.pos, p.valid = pos, visible
	return dx, dy
}

func resetFocus(b *[256]buttonState, global bool) {
	var next [256]buttonState
	if global {
		for _, k := range [3]int{1, 2, 4} {
			next[k].pulse = b[k].pulse
			next[k].until = b[k].until
		}
	}
	*b = next
}

// The Windows recent-press flag is best effort. Ignore stale flags on focus changes.
func sampleKey(b *buttonState, t float64, k int, state uintptr, continuous bool) (bool, bool, bool) {
	if continuous && k <= 4 && state&1 != 0 && !b.held {
		b.pulse = true
	}
	return b.sample(t, state&0x8000 != 0)
}
