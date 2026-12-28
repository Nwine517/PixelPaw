package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

func resetScene(t *testing.T) {
	t.Helper()
	reset := func() {
		N = 560
		slim = false
		selected = 0
		bg = 0x010203
		facingRight = false
		down = [256]bool{}
		act = motion{}
		mx, my, gazeX, gazeY, typing, reach = 0, 0, 0, 0, 0, 0
		hand, tap = [2]float64{}, [2]float64{}
		restChoice = 2
		manualRest = false
		disableDizzy = false
		strength = 1
		quality = 1
		desk.n = 0
	}
	reset()
	t.Cleanup(reset)
}
func TestButtonPulse(t *testing.T) {
	b := buttonState{pulse: true}
	lit, active, edge := b.sample(1, false)
	if !lit || !active || !edge {
		t.Fatal("missed short press")
	}
	lit, active, edge = b.sample(1.05, false)
	if !lit || active || edge {
		t.Fatal("display hold extended activity")
	}
	if lit, _, _ := b.sample(1.1, false); lit {
		t.Fatal("missed release latched")
	}
	for i := 0; i < 15; i++ {
		lit, active, edge = b.sample(2+float64(i), true)
		if !lit || !active || edge != (i == 0) {
			t.Fatal("long press")
		}
	}
}
func TestSkinCache(t *testing.T) {
	resetScene(t)
	sample()
	root := t.TempDir()
	path := filepath.Join(root, "skin.png")
	if saveSkin(path, skin) != nil {
		t.Fatal("initial save")
	}
	orig := skin
	if saveSkin(path, image.NewRGBA(image.Rect(0, 0, 0, 0))) == nil {
		t.Fatal("invalid image")
	}
	if !load(path) || skin.NRGBAAt(12, 12) != orig.NRGBAAt(12, 12) {
		t.Fatal("lost cached skin")
	}
	if saveSkin(path, skin) != nil {
		t.Fatal("replacement")
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 1 {
		t.Fatal("temporary file left")
	}
	bad := filepath.Join(root, "invalid.png")
	os.WriteFile(bad, []byte("invalid"), 0600)
	old := skin
	if load(bad) || skin != old {
		t.Fatal("invalid file changed current skin")
	}
}
func TestSemiTransparent(t *testing.T) {
	if composite(0x80ff0000, 0) != 0x80800000 || composite(0x80ff0000, 0xff0000ff) != 0xff80007f {
		t.Fatal("skin alpha")
	}
}
func TestReusedSurface(t *testing.T) {
	resetScene(t)
	sample()
	dst := make([]uint32, N*N/4)
	bg = 0xff00
	frame(0)
	quickResolve(dst)
	bg = 0x010203
	frame(0)
	resolve(dst)
	for x := 0; x < N/2; x++ {
		if dst[x] != 0 || dst[x*N/2] != 0 {
			t.Fatal("green border")
		}
	}
}
