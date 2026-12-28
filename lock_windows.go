package main

import (
	"syscall"
	"unsafe"
)

var locked bool
var gesture doubleRight
var badge, owner, instance uintptr
var lockName = str("PixelPawLock")

func registerLock(inst uintptr) {
	instance = inst
	wc := [9]uintptr{3, syscall.NewCallback(lockProc), 0, inst, 0, call("LoadCursorW", 0, 32649), 0, 0, ptr(unsafe.Pointer(lockName))}
	call("RegisterClassW", ptr(unsafe.Pointer(&wc)))
}
func lockProc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x21:
		return 3
	case 0x201:
		gesture = doubleRight{}
		return 0
	case 0x204, 0x205:
		f := int32(4)
		if m == 0x205 {
			f = 8
		}
		if gesture.input(f, true, int32(int16(l)), int32(int16(l>>16)), uint32(call("GetMessageTime")), uint32(call("GetDoubleClickTime"))) {
			setLock(owner, false)
		}
		return 0
	case 0x7b, 0x10:
		return 0
	case 15:
		var ps [16]uintptr
		d := call("BeginPaint", h, ptr(unsafe.Pointer(&ps)))
		fill := func(x, y, r, b int32, c uintptr) {
			rect := [4]int32{x, y, r, b}
			brush := drawCall("CreateSolidBrush", c)
			call("FillRect", d, ptr(unsafe.Pointer(&rect)), brush)
			drawCall("DeleteObject", brush)
		}
		fill(0, 0, 28, 28, 0x463943)
		fill(9, 5, 19, 15, 0xd4ebff)
		fill(11, 7, 17, 14, 0x463943)
		fill(6, 12, 22, 23, 0x8dccff)
		fill(13, 15, 15, 20, 0x463943)
		call("EndPaint", h, ptr(unsafe.Pointer(&ps)))
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}
func positionLock(h uintptr) {
	var r [4]int32
	call("GetWindowRect", h, ptr(unsafe.Pointer(&r)))
	x, y := r[2]-36, r[1]+12
	var area [10]int32
	area[0] = 40
	if call("GetMonitorInfoW", call("MonitorFromWindow", h, 2), ptr(unsafe.Pointer(&area))) != 0 {
		if x < area[5] {
			x = area[5]
		}
		if x > area[7]-28 {
			x = area[7] - 28
		}
		if y < area[6] {
			y = area[6]
		}
		if y > area[8]-28 {
			y = area[8] - 28
		}
	}
	call("SetWindowPos", badge, ^uintptr(0), uintptr(x), uintptr(y), 28, 28, 0x50)
}
func setLock(h uintptr, on bool) {
	if on {
		owner = h
		badge = call("CreateWindowExW", 0x8000088, ptr(unsafe.Pointer(lockName)), 0, 0x80000000, 0, 0, 28, 28, h, 0, instance, 0)
		if badge == 0 {
			call("MessageBoxW", h, ptr(unsafe.Pointer(str("无法创建解锁按钮，未锁定。"))), 0, 48)
			return
		}
	}
	const ex = ^uintptr(19)
	flags := call("GetWindowLongW", h, ex)
	if on {
		flags |= 0x20
	} else {
		flags &^= 0x20
	}
	call("SetWindowLongW", h, ex, flags)
	locked = call("GetWindowLongW", h, ex)&0x20 != 0
	gesture = doubleRight{}
	call("SetWindowPos", h, ^uintptr(0), 0, 0, 0, 0, 0x33)
	if locked {
		positionLock(h)
	} else {
		call("DestroyWindow", badge)
		badge = 0
	}
	if locked != on {
		call("MessageBoxW", h, ptr(unsafe.Pointer(str("切换锁定状态失败。"))), 0, 48)
	}
}
