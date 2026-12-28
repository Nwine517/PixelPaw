package main

import (
	"syscall"
	"unsafe"
)

var gdi = syscall.NewLazyDLL("gdi32.dll")

func drawCall(name string, args ...uintptr) uintptr {
	v, _, _ := gdi.NewProc(name).Call(args...)
	return v
}

var dc, bitmap, original uintptr
var bits unsafe.Pointer
var dimension int32

func release() {
	if dc != 0 {
		if original != 0 && original != ^uintptr(0) {
			drawCall("SelectObject", dc, original)
		}
		drawCall("DeleteObject", bitmap)
		drawCall("DeleteDC", dc)
		dc, original, bitmap, dimension = 0, 0, 0, 0
		bits = nil
	}
}
func present(h uintptr) bool {
	if dimension != size || dc == 0 {
		release()
		dc = drawCall("CreateCompatibleDC", 0)
		if dc == 0 {
			return false
		}
		info := [11]int32{40, size, -size, 32<<16 | 1}
		bitmap = drawCall("CreateDIBSection", dc, ptr(unsafe.Pointer(&info)), 0, ptr(unsafe.Pointer(&bits)), 0, 0)
		if bitmap == 0 || bits == nil {
			release()
			return false
		}
		original = drawCall("SelectObject", dc, bitmap)
		if original == 0 || original == ^uintptr(0) {
			release()
			return false
		}
		dimension = size
	}
	dst := unsafe.Slice((*uint32)(bits), int(size*size))
	if quality < 2 {
		quickResolve(dst)
	} else {
		resolve(dst)
	}
	liveFrame(dst)
	extent := [2]int32{size, size}
	origin := [2]int32{}
	blend := [4]byte{0, 0, 255, 1}
	return call("UpdateLayeredWindow", h, 0, 0, ptr(unsafe.Pointer(&extent)), dc, ptr(unsafe.Pointer(&origin)), 0, ptr(unsafe.Pointer(&blend)), 2) != 0
}
