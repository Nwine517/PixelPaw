package main

import (
	"syscall"
	"unsafe"
)

var webFeed *feed
var live struct {
	window, inst uintptr
	mode         int
	parked       bool
	pixels       [480 * 480]uint32
	width        int32
}
var liveClass = str("PixelPawLiveWindow")
var liveTitle = str("PixelPaw Live")
var blit = gdi.NewProc("StretchDIBits")

func registerLive(inst uintptr) {
	live.inst = inst
	wc := [9]uintptr{3, syscall.NewCallback(liveProc), 0, inst, 0, call("LoadCursorW", 0, 32512), 0, 0, ptr(unsafe.Pointer(liveClass))}
	call("RegisterClassW", ptr(unsafe.Pointer(&wc)))
}
func chooseLive(mode int) {
	if webFeed != nil {
		if mode == 3 {
			return
		}
		webFeed.server.Close()
		webFeed = nil
		live.mode = 0
	}
	if mode == 3 {
		f := new(feed)
		if err := f.start(); err != nil {
			call("MessageBoxW", 0, ptr(unsafe.Pointer(str("本机端口 17863 无法使用。请检查是否重复启动桌宠，或使用后台绿幕。"))), 0, 48)
			return
		}
		if live.window != 0 {
			call("DestroyWindow", live.window)
		}
		webFeed = f
		live.mode = 3
		bg = 0x010203
		forceFrame = true
		call("MessageBoxW", 0, ptr(unsafe.Pointer(str("仅适用于支持本地网页源的软件。填入以下地址，建议 480 × 480。\n\nhttp://127.0.0.1:17863/\n\n无需开浏览器，无需抠色。此地址仅供本机使用。"))), ptr(unsafe.Pointer(liveTitle)), 0)
		return
	}
	if mode == 0 {
		if live.window != 0 {
			call("DestroyWindow", live.window)
		}
		return
	}
	if live.window == 0 {
		// Ordinary unowned application window so capture pickers can enumerate it.
		style := uintptr(0xca0000)
		rect := [4]int32{0, 0, 480, 480}
		call("AdjustWindowRect", ptr(unsafe.Pointer(&rect)), style, 0)
		live.window = call("CreateWindowExW", 0x40000, ptr(unsafe.Pointer(liveClass)), ptr(unsafe.Pointer(liveTitle)), style, 0x80000000, 0, uintptr(rect[2]-rect[0]), uintptr(rect[3]-rect[1]), 0, 0, live.inst, 0)
		if live.window == 0 {
			call("MessageBoxW", 0, ptr(unsafe.Pointer(str("无法打开直播采集窗口。"))), 0, 48)
			return
		}
	}
	live.mode = mode
	bg = 0x010203
	forceFrame = true
	call("ShowWindow", live.window, 4)
	call("SetWindowPos", live.window, 1, 0, 0, 0, 0, 0x13)
}
func liveFrame(src []uint32) {
	if webFeed != nil {
		webFeed.push(src)
		return
	}
	if live.window == 0 {
		return
	}
	live.width = dimension
	flattenLive(live.pixels[:], src, live.mode == 2)
	call("InvalidateRect", live.window, 0, 0)
}
func paintLive(h, d uintptr) {
	if d == 0 || live.width == 0 {
		return
	}
	var r [4]int32
	call("GetClientRect", h, ptr(unsafe.Pointer(&r)))
	if r[2] <= 0 || r[3] <= 0 {
		return
	}
	w := live.width
	info := [11]int32{40, w, -w, 32<<16 | 1}
	blit.Call(d, 0, 0, uintptr(r[2]), uintptr(r[3]), 0, 0, uintptr(w), uintptr(w), uintptr(unsafe.Pointer(&live.pixels[0])), uintptr(unsafe.Pointer(&info)), 0, 0xcc0020)
}
func liveProc(h, m, w, l uintptr) uintptr {
	switch m {
	case 2:
		live.window = 0
		live.parked = false
		live.width = 0
		live.mode = 0
		return 0
	case 20:
		return 1
	case 15:
		var ps [16]uintptr
		d := call("BeginPaint", h, ptr(unsafe.Pointer(&ps)))
		paintLive(h, d)
		call("EndPaint", h, ptr(unsafe.Pointer(&ps)))
		return 0
	case 0x318: // WM_PRINTCLIENT
		paintLive(h, w)
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}

// Keep the capture window visible to the compositor even when parked.
func moveLive() {
	if live.window == 0 {
		return
	}
	live.parked = !live.parked
	x, y := int32(40), int32(40)
	if live.parked {
		x = int32(call("GetSystemMetrics", 76)) + int32(call("GetSystemMetrics", 78)) + 48
	}
	if call("IsIconic", live.window) != 0 {
		call("ShowWindow", live.window, 4)
	}
	call("SetWindowPos", live.window, 1, uintptr(x), uintptr(y), 0, 0, 0x11)
}
