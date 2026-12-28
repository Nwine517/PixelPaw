package main

// Raw events bridge a tap between polls. Only the current OS state can
// prolong a hold, so a lost release cannot latch a key indefinitely.
type buttonState struct {
	pulse, held bool
	until       float64
}

func (b *buttonState) sample(t float64, physical bool) (lit, active, edge bool) {
	active = physical || b.pulse
	edge = active && !b.held
	b.pulse = false
	b.held = physical
	if active {
		b.until = t + .07
	}
	return active || t < b.until, active, edge
}

var buttons [256]buttonState
