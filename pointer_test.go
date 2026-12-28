package main

import "testing"

func TestPointerFallback(t *testing.T) {
	var p pointerSample
	for i, c := range []struct {
		x         int32
		show      bool
		raw, want float64
	}{
		{990, true, 0, 0}, {1000, true, 0, 10}, {1010, true, 5, 5}, {200, false, 0, 0}, {990, true, 0, 0},
	} {
		x, y := p.delta([2]int32{c.x, 0}, c.show, c.raw, 0)
		if x != c.want || y != 0 {
			t.Fatal(i, x, y)
		}
	}
}
func TestFocusClick(t *testing.T) {
	var b [256]buttonState
	b[1].pulse = true
	b[65].pulse = true
	resetFocus(&b, true)
	if lit, _, _ := sampleKey(&b[1], 1, 1, 0, false); !lit || b[65].pulse {
		t.Fatal("focus click")
	}
	if lit, _, _ := sampleKey(&b[2], 1, 2, 1, false); lit {
		t.Fatal("stale")
	}
	if lit, _, _ := sampleKey(&b[2], 2, 2, 1, true); !lit {
		t.Fatal("quick tap")
	}
	resetFocus(&b, false)
	if b != [256]buttonState{} {
		t.Fatal("filter")
	}
}
func TestDesktopMotion(t *testing.T) {
	old, disabled, rest := manualRest, disableDizzy, restChoice
	defer func() { manualRest, disableDizzy, restChoice = old, disabled, rest }()
	manualRest, disableDizzy, restChoice = false, false, 1
	var p pointerSample
	var a motion
	for i := 0; i <= 700; i++ {
		now := float64(i) / 10
		x, y := p.delta([2]int32{int32(i), 0}, true, 0, 0)
		a.update(now, false, false, x, y)
	}
	if a.nap != 0 || a.last != 70 || a.stir != 0 {
		t.Fatal(a)
	}
	for i := 1; i <= 6; i++ {
		x, y := p.delta([2]int32{700 + 400*int32(i%2), 0}, true, 0, 0)
		a.update(70+float64(i)/10, false, false, x, y)
	}
	if a.stir == 0 {
		t.Fatal("no dizzy")
	}
}
