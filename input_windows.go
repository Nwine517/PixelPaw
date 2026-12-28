package main

import "unsafe"

type deviceRegistration struct {
	page, usage uint16
	flags       uint32
	window      uintptr
}

var supported [256]bool
var inputOk bool

func registerInput(window uintptr) {
	for _, k := range codes {
		supported[k] = true
	}
	dev := [2]deviceRegistration{{1, 2, 0x100, window}, {1, 6, 0x100, window}}
	inputOk = call("RegisterRawInputDevices", ptr(unsafe.Pointer(&dev)), 2, unsafe.Sizeof(dev[0])) != 0
}

// Supplement polling for short presses in game. Only retain visual key state.
func visualButton(k int, pressed bool) {
	if k < 0 || k >= 256 || !supported[k] {
		return
	}

	if pressed {
		buttons[k].pulse = true
	}
}

// WM_INPUT is dispatched serially on the window thread.
var packet [128]uint64
var packetBytes uint32

func rawPacket(l uintptr) {
	if paused || demo || !(game || all || manualRest) {
		return
	}
	packetBytes = uint32(unsafe.Sizeof(packet))
	r := call("GetRawInputData", l, 0x10000003, uintptr(unsafe.Pointer(&packet)), uintptr(unsafe.Pointer(&packetBytes)), 24)
	if r < 40 || r > uintptr(unsafe.Sizeof(packet)) {
		return
	}
	p := (*[256]int32)(unsafe.Pointer(&packet))
	if p[0] == 1 {
		defer func() { packet[3], packet[4] = 0, 0 }()
		if !game && cameraMode != 1 {
			return
		}
		k := visualKey(p)
		visualButton(k, p[6]&(1<<16) == 0)
		return
	}
	if p[0] != 0 || r < 48 {
		return
	}
	for i, k := range [3]int{1, 2, 4} {
		if p[7]&(1<<(2*i)) != 0 {
			visualButton(k, true)
		}

	}
	wheel = wheel || p[7]&0xc00 != 0
	if p[6]&1 != 0 {
		return
	}
	rawX += float64(p[9])
	rawY += float64(p[10])
}
