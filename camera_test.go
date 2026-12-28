package main

import "testing"

func TestCamera(t *testing.T) {
	resetScene(t)
	c := camera{}
	pos := [2]int32{960, 540}
	if c.follow(1, 0, false, true, pos, 0, 0) {
		t.Fatal("desktop")
	}
	if !c.follow(1.1, 0, false, true, pos, 50, -40) || c.x <= 0 || c.y >= 0 {
		t.Fatal("locked")
	}
	pos[0] += 15
	if c.follow(1.2, 0, false, true, pos, 15, 0) {
		t.Fatal("inventory")
	}
	if !c.follow(1.3, 0, true, true, pos, -80, 0) || c.x >= 0 {
		t.Fatal("hidden")
	}
	if !c.follow(1.4, 1, false, true, pos, 0, 50) {
		t.Fatal("manual")
	}
	if c.follow(1.5, 2, true, true, pos, 30, 0) {
		t.Fatal("desktop override")
	}
	if !javaName("javaw.exe") || !javaName("java.exe") || javaName("notjava.exe") {
		t.Fatal("process")
	}
}
func TestKeyMapping(t *testing.T) {
	resetScene(t)
	var p [256]int32
	for _, k := range []int32{87, 65, 83, 68, 32} {
		p[7] = k << 16
		if visualKey(&p) != int(k) {
			t.Fatal(k)
		}
	}
	p[7] = 16 << 16
	p[6] = 54
	if visualKey(&p) != 161 {
		t.Fatal("shift")
	}
}
