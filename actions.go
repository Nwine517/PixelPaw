package main

import "math"

type motion struct {
	nod, drowsy, dizzy, glint, rest, last, prev, nap, wake, burst, stir, beat, pace, lastTap, cooldown float64
	axes                                                                                               [2]swipe
}

var act motion

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }
func ease(v float64) float64  { v = clamp(v); return v * v * (3 - 2*v) }
func (a *motion) update(t float64, active, pressed bool, x, y float64) {
	dt := math.Max(0, t-a.prev)
	a.prev = t
	a.wake = clamp(a.wake - dt/1.15)
	a.stir = clamp(a.stir - dt/1.8)
	a.pace *= math.Exp(-dt * 3)
	if !disableDizzy && t >= a.cooldown && (a.axes[0].push(t, x) || a.axes[1].push(t, y)) {
		a.stir = 1
		a.cooldown = t + 20
		a.axes = [2]swipe{}
	}
	if pressed {
		a.pace += 1
		a.lastTap = t
		if a.pace > 2.05 {
			a.burst = t + .34
		}
	}
	a.beat = 0
	if t < a.burst {
		a.beat = math.Pow(math.Sin((t-a.lastTap)*math.Pi*math.Min(8, 2+a.pace*1.4)), 2)
	}
	delay := restTimes[restChoice]
	if active || pressed || x != 0 || y != 0 {
		if a.nap > .5 && (delay > 0 || manualRest) && t-a.last > delay {
			a.wake = 1
		}
		manualRest = false
		a.last = t
	}
	a.dizzy += (ease(a.stir*2) - a.dizzy) * (1 - math.Exp(-dt*7))
	a.glint += (ease((a.burst-t)*4) - a.glint) * (1 - math.Exp(-dt*9))
	if (delay > 0 || manualRest) && t-a.last > delay {
		a.drowse(t - a.last - delay)
	} else {
		a.nap = clamp(a.nap - dt/.58)
		a.nod *= math.Exp(-dt * 6)
		a.drowsy *= math.Exp(-dt * 5)
	}
}
func (a *motion) drowse(u float64) {
	a.drowsy = ease(u / 1.1)
	a.nod = .39*(ease(u/.59)-.86*ease((u-.68)/.54)) +
		.5*(ease((u-1.34)/.73)-.79*ease((u-2.19)/.76)) +
		.55*ease((u-3.08)/.94)
	a.nap = clamp((u - 3.94) / 1.76)
	a.rest = math.Max(0, u-5.35)
}
func demoMotion(t float64) {
	u := math.Mod(t, 16)
	act = motion{}
	act.drowse(math.Max(0, u-.35))
	if u >= 9.35 {
		act.nap = clamp(1 - (u-9.35)/.58)
		act.wake = clamp(1 - (u-9.35)/1.15)
		act.nod *= math.Exp(-6 * (u - 9.35))
		act.drowsy *= math.Exp(-5 * (u - 9.35))
	}
	mx, my = 0, 0
	if u >= 10.7 && u < 13.1 {
		f := (u - 10.7) * 6
		down[[]int{65, 83, 68, 74, 75, 76}[int(f)%6]] = true
		act.beat = math.Pow(math.Sin(f*math.Pi), 2)
		act.burst = t + .1
		act.glint = ease((u-10.7)*3) * ease((13.1-u)*3)
	}
	if u >= 13.25 {
		amp := ease((u-13.25)*3) * ease((14.95-u)*2)
		mx = amp * 14 * math.Sin(17*u)
		my = amp * 3 * math.Cos(14*u)
		act.dizzy = ease((u-13.48)*2.3) * ease((15.85-u)*1.25)
	}
}

var disableDizzy bool

type swipe struct {
	distance, start, stamp, dir float64
	count                       int
}

func (s *swipe) push(t, d float64) bool {
	if (s.count > 0 && (t-s.stamp > .22 || t-s.start > 1.1)) || (s.count == 0 && t-s.start > .22) {
		*s = swipe{start: t}
	}
	if s.count == 0 {
		s.distance += d
		if math.Abs(s.distance) >= 320 {
			s.dir = math.Copysign(1, s.distance)
			s.count = 1
			s.stamp = t
			s.start = t
			s.distance = 0
		}
		return false
	}
	s.distance = math.Max(0, s.distance-s.dir*d)
	if s.distance >= 320 {
		s.dir = -s.dir
		s.distance = 0
		s.stamp = t
		s.count++
	}
	return s.count >= 6
}
