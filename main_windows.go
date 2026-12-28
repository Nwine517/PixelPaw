package main

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var state = user.NewProc("GetAsyncKeyState")

// Accessed only on the window thread. The frame clock uses its own proc.
var calls = map[string]*syscall.LazyProc{}

func call(n string, a ...uintptr) uintptr {
	p := calls[n]
	if p == nil {
		p = user.NewProc(n)
		calls[n] = p
	}
	v, _, _ := p.Call(a...)
	return v
}

var refs [256]unsafe.Pointer
var nextRef byte

func ptr(p unsafe.Pointer) uintptr { nextRef++; refs[nextRef] = p; return uintptr(p) }
func str(s string) *uint16         { p, _ := syscall.UTF16PtrFromString(s); return p }

var demo, paused bool
var all = true
var size int32 = 360

func dock(h uintptr) {
	r := [4]int32{0, 0, int32(call("GetSystemMetrics", 0)), int32(call("GetSystemMetrics", 1))}
	call("SystemParametersInfoW", 48, 0, ptr(unsafe.Pointer(&r)), 0)
	call("SetWindowPos", h, ^uintptr(0), uintptr(r[2]-size), uintptr(r[3]-size+size/14), uintptr(size), uintptr(size), 16)
}
func menu(h uintptr) {
	m := call("CreatePopupMenu")
	defer call("DestroyMenu", m)
	call("AppendMenuW", m, 0, 401, ptr(unsafe.Pointer(str("锁定并穿透    在小锁上双击右键解锁"))))
	addChoices := func(title string, labels []string, index, base int) {
		sub := call("CreatePopupMenu")
		for i, label := range labels {
			var flag uintptr
			if index == i {
				flag = 8
			}
			call("AppendMenuW", sub, flag, uintptr(base+i), ptr(unsafe.Pointer(str(label))))
		}
		call("AppendMenuW", m, 16, sub, ptr(unsafe.Pointer(str(title))))
	}
	addChoices("直播输出", []string{"关闭", "后台绿幕窗口", "后台蓝幕窗口", "透明网页源（无窗口）"}, live.mode, 530)
	if live.window != 0 {
		label := "将采集窗口移出屏幕"
		if live.parked {
			label = "将采集窗口移回屏幕"
		}
		call("AppendMenuW", m, 0, 534, ptr(unsafe.Pointer(str(label))))
	}
	addChoices("转头跟随", []string{"自动识别", "游戏转视角（相对移动）", "桌面光标位置"}, cameraMode, 520)
	addChoices("性能模式", []string{"省电   30 帧", "直播流畅   60 帧", "高画质   60 帧"}, quality, 500)
	addChoices("摸鱼模式", []string{"关闭自动摸鱼", "闲置 30 秒", "闲置 1 分钟", "闲置 3 分钟", "闲置 5 分钟", "立即摸鱼"}, restChoice, 510)
	direction := call("CreatePopupMenu")
	for i, label := range []string{"朝左", "朝右"} {
		var f uintptr
		if (i == 1) == facingRight {
			f = 8
		}
		call("AppendMenuW", direction, f, uintptr(402+i), ptr(unsafe.Pointer(str(label))))
	}
	call("AppendMenuW", m, 16, direction, ptr(unsafe.Pointer(str("人物朝向"))))
	call("AppendMenuW", m, 0x800, 0, 0)
	var check uintptr
	if !disableDizzy {
		check = 8
	}
	call("AppendMenuW", m, check, 300, ptr(unsafe.Pointer(str("头晕特效"))))
	motionMenu := call("CreatePopupMenu")
	for i, label := range []string{"轻柔", "明显", "大幅"} {
		var f uintptr
		if strength == i {
			f = 8
		}
		call("AppendMenuW", motionMenu, f, uintptr(200+i), ptr(unsafe.Pointer(str(label))))
	}
	call("AppendMenuW", m, 16, motionMenu, ptr(unsafe.Pointer(str("转头幅度"))))
	sub := call("CreatePopupMenu")
	for i, style := range styles {
		var flag uintptr
		if i == selected {
			flag = 8
		}
		call("AppendMenuW", sub, flag, uintptr(100+i), ptr(unsafe.Pointer(str(style.name))))
	}
	call("AppendMenuW", m, 16, sub, ptr(unsafe.Pointer(str("键鼠配色"))))
	for i, label := range []string{"暂停联动    Ctrl+Alt+F10", "只响应 Java", "演示动作", "细手臂", "桌宠自身绿幕（关闭采集窗口）", "小号", "中号", "大号", "回到右下角", "退出桌宠"} {
		flags := uintptr(0)
		if []bool{paused, !all, demo, slim, bg == 0x00ff00, size == 280, size == 360, size == 480, false, false}[i] {
			flags = 8
		}
		call("AppendMenuW", m, flags, uintptr(i+1), ptr(unsafe.Pointer(str(label))))
	}
	var point [2]int32
	call("GetCursorPos", ptr(unsafe.Pointer(&point)))
	call("SetForegroundWindow", h)
	n := call("TrackPopupMenu", m, 0x102, uintptr(point[0]), uintptr(point[1]), 0, h, 0)
	if n >= 200 && n < 203 {
		strength = int(n) - 200
		os.WriteFile(themePath+".motion", []byte{byte(strength)}, 0644)
		return
	}
	if n >= 100 && n < 100+uintptr(len(styles)) {
		selected = int(n) - 100
		if os.WriteFile(themePath, []byte(styles[selected].name), 0644) != nil {
			call("MessageBoxW", h, ptr(unsafe.Pointer(str("已换色，当前目录无法保存配色。"))), 0, 48)
		}
		return
	}
	switch n {
	case 534:
		moveLive()
	case 530, 531, 532, 533:
		chooseLive(int(n) - 530)
	case 520, 521, 522:
		cameraMode = int(n) - 520
		tracking = camera{}
		buttons = [256]buttonState{}
		os.WriteFile(themePath+".camera", []byte{byte(cameraMode)}, 0644)
	case 500, 501, 502:
		quality = int(n) - 500
		os.WriteFile(themePath+".rate10", []byte{byte(quality)}, 0644)
	case 510, 511, 512, 513, 514, 515:
		t := time.Since(start).Seconds()
		demo = false
		manualRest = n == 515
		act = motion{last: t, prev: t}
		if manualRest {
			paused = false
			act.last = t - restTimes[restChoice] - .01
			ignoreUntil = t + .35
		} else {
			restChoice = int(n) - 510
			os.WriteFile(themePath+".nap", []byte{byte(restChoice)}, 0644)
		}

	case 401:
		setLock(h, true)
	case 402, 403:
		facingRight = n == 403
		os.WriteFile(themePath+".direction", []byte{byte(n - 402)}, 0644)
	case 300:
		disableDizzy = !disableDizzy
		act.dizzy = 0
		act.stir = 0
		act.axes = [2]swipe{}
		setting := byte(0)
		if disableDizzy {
			setting = 1
		}
		os.WriteFile(themePath+".dizzy", []byte{setting}, 0644)
	case 1:
		manualRest = false
		paused = !paused
		forceFrame = true
	case 2:
		all = !all
	case 3:
		manualRest = false
		demo = !demo
		demoStart = time.Since(start).Seconds()
		act = motion{last: demoStart, prev: demoStart}
	case 4:
		slim = !slim
	case 5:
		if live.mode != 0 {
			chooseLive(0)
		}
		if bg == 0x010203 {
			bg = 0x00ff00
		} else {
			bg = 0x010203
		}
	case 6, 7, 8:
		size = []int32{280, 360, 480}[n-6]
		dock(h)
	case 9:
		dock(h)
	case 10:
		call("DestroyWindow", h)
		return
	}
	title(h)
}

var start = time.Now()

var game bool

func active(window uintptr) bool {
	var pid uint32
	call("GetWindowThreadProcessId", window, ptr(unsafe.Pointer(&pid)))
	h, e := syscall.OpenProcess(0x1000, false, pid)
	if e != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var b [1024]uint16
	n := uint32(len(b))
	r, _, _ := query.Call(uintptr(h), 0, ptr(unsafe.Pointer(&b)), ptr(unsafe.Pointer(&n)))
	if r == 0 {
		return false
	}
	s := strings.ToLower(filepath.Base(syscall.UTF16ToString(b[:])))
	return javaName(s)
}

var query = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryFullProcessImageNameW")
var last uintptr
var retry float64
var rawX, rawY float64
var wheel bool

var demoStart float64

var pending int32

func frameClock(h uintptr, stop <-chan struct{}) {
	timer := time.NewTicker(time.Second / 60)
	defer timer.Stop()
	post := user.NewProc("PostMessageW")
	for {
		select {
		case <-stop:
			return
		case <-timer.C:
			if atomic.CompareAndSwapInt32(&pending, 0, 1) {
				if ok, _, _ := post.Call(h, 0x8001, 0, 0); ok == 0 {
					atomic.StoreInt32(&pending, 0)
				}
			}
		}
	}
}

var pointer pointerSample
var polling bool
var pacing scheduler
var ignoreUntil float64
var forceFrame = true

func tick(window uintptr) bool {
	if paused && !forceFrame {
		return false
	}
	t := time.Since(start).Seconds()
	h := call("GetForegroundWindow")
	changed := h != last
	if changed {
		tracking = camera{}
		pointer = pointerSample{}
		resetFocus(&buttons, all)
		act.axes = [2]swipe{}
		wheel = false
		rawX, rawY, mx, my = 0, 0, 0, 0
		game = active(h)
		retry = t + 1
		last = h
	}
	if !game && t > retry && !all {
		game = active(h)
		retry = t + 1
	}
	var cursor [2]int32
	ci := [6]uint32{24}
	hidden := call("GetCursorInfo", ptr(unsafe.Pointer(&ci))) != 0 && ci[1]&1 == 0
	enabled := !paused && !demo && (all || game || manualRest)
	visible := enabled && call("GetCursorPos", ptr(unsafe.Pointer(&cursor))) != 0
	rawX, rawY = pointer.delta(cursor, visible && !hidden, rawX, rawY)
	continuous := enabled && polling && !changed
	polling = enabled
	mx = math.Max(-16, math.Min(16, mx+rawX*.23))
	my = math.Max(-11, math.Min(11, my+rawY*.23))
	mx *= .84
	my *= .84
	activeInput, pressed := wheel, false
	wheel = false
	for _, k := range codes {
		if enabled {
			v, _, _ := state.Call(uintptr(k))
			lit, activity, edge := sampleKey(&buttons[k], t, k, v, continuous)
			activeInput = activeInput || activity
			down[k] = lit && (all || game)
			pressed = pressed || (edge && k > 4 && (all || game))
		} else {
			buttons[k] = buttonState{}
			down[k] = false
		}
	}
	if manualRest && t < ignoreUntil {
		buttons = [256]buttonState{}
		activeInput = false
		pressed = false
		rawX = 0
		rawY = 0
		down = [256]bool{}
	}
	moving := activeInput || rawX != 0 || rawY != 0 || pressed
	if demo && !paused {
		demoMotion(t - demoStart)
		if act.burst > 0 {
			act.burst += demoStart
		}
	} else if paused || (!all && !game && !manualRest) {
		act = motion{last: t, prev: t}
	} else {
		act.update(t, activeInput, pressed, rawX, rawY)
	}
	info := [10]int32{40}
	if demo && !paused {
		look(mx, my, 24, 18)
	} else if !paused && (game || all) {
		hasMonitor := visible && call("GetMonitorInfoW", call("MonitorFromWindow", window, 2), ptr(unsafe.Pointer(&info))) != 0
		// A visible cursor pinned at the edge of the desktop is not a locked game camera.
		if cameraMode == 0 && !hidden && hasMonitor && (cursor[0] <= info[1] || cursor[0] >= info[3]-1 || cursor[1] <= info[2] || cursor[1] >= info[4]-1) {
			tracking = camera{}
		}
		if !tracking.follow(t, cameraMode, hidden, visible, cursor, rawX, rawY) && hasMonitor {
			w, h := float64(info[3]-info[1]), float64(info[4]-info[2])
			look(float64(cursor[0]-info[1])-w/2, float64(cursor[1]-info[2])-h/2, w, h)
		}
	} else {
		look(0, 0, 0, 0)
	}
	rawX, rawY = 0, 0
	if disableDizzy {
		act.dizzy = 0
	}
	animate := moving || demo || act.wake > 0 || act.dizzy > .01 || (act.drowsy > .001 && act.nap < 1)

	if !pacing.due(t, animate, forceFrame) {
		return false
	}
	forceFrame = false
	N = int(size) * 2
	frame(t)
	if paused {
		for y := 95 * N / 560; y < 122*N/560; y++ {
			for x := 434 * N / 560; x < 455*N/560; x++ {
				if x < 441*N/560 || x >= 448*N/560 {
					pix[y*N+x] = 0xffffad44
				}
			}
		}
	}
	return true
}
func title(h uintptr) {
	mode := "Java"
	if all {
		mode = "全局"
	}
	if demo {
		mode = "演示"
	}
	if paused {
		mode = "暂停"
	}
	call("SetWindowTextW", h, ptr(unsafe.Pointer(str("PixelPaw  ·  "+mode+"   |   右键设置"))))
}
func proc(h, m, w, l uintptr) uintptr {
	if locked && (m == 0x201 || m == 0x205 || m == 0x84) {
		return ^uintptr(0)
	}
	if locked && m == 0x233 {
		shell.NewProc("DragFinish").Call(w)
		return 0
	}
	switch m {
	case 0x312:
		manualRest = false
		paused = !paused
		forceFrame = true
		title(h)
		return 0
	case 0x201:
		call("ReleaseCapture")
		call("SendMessageW", h, 0xa1, 2, call("GetMessagePos"))
		return 0
	case 0x205:
		menu(h)
		forceFrame = true
		return 0
	case 0x7e:
		dock(h)
		if locked {
			positionLock(h)
		}
		return 0
	case 2:
		chooseLive(0)
		call("PostQuitMessage", 0)
		return 0
	case 20:
		return 1
	case 0x8001:
		atomic.StoreInt32(&pending, 0)
		if tick(h) && !present(h) {
			release()
			forceFrame = true
		}
		return 0
	case 0x100:
		if l&(1<<30) == 0 && w == 117 {
			manualRest = false
			paused = !paused
			forceFrame = true
			title(h)
		}
		return 0
	case 0x233:
		forceFrame = true
		var b [4096]uint16
		shell.NewProc("DragQueryFileW").Call(w, 0, ptr(unsafe.Pointer(&b)), 4096)
		shell.NewProc("DragFinish").Call(w)
		path := syscall.UTF16ToString(b[:])
		if !load(path) {
			call("MessageBoxW", h, ptr(unsafe.Pointer(str("请使用 64×64 或等比例高清 PNG 皮肤。"))), 0, 48)
		} else if !strings.EqualFold(path, savePath) {
			if !save() {
				call("MessageBoxW", h, ptr(unsafe.Pointer(str("已换装，但无法保存，请把程序移到可写目录。"))), 0, 48)
			}
		}
		return 0
	case 0xff:
		rawPacket(l)
	}
	return call("DefWindowProcW", h, m, w, l)
}

var savePath, themePath string
var msg [8]uintptr

func save() bool { return saveSkin(savePath, skin) == nil }
func main() {
	runtime.LockOSThread()
	syscall.NewLazyDLL("kernel32.dll").NewProc("SetPriorityClass").Call(^uintptr(0), 0x4000)
	call("SetProcessDPIAware")
	exe, _ := os.Executable()
	savePath = filepath.Join(filepath.Dir(exe), "PixelDesk.current.png")
	sample()
	load(savePath)
	themePath = filepath.Join(filepath.Dir(exe), "PixelPaw.theme")
	if b, e := os.ReadFile(themePath + ".camera"); e == nil && len(b) == 1 && b[0] < 3 {
		cameraMode = int(b[0])
	}
	if b, e := os.ReadFile(themePath + ".rate10"); e == nil && len(b) == 1 && b[0] < 3 {
		quality = int(b[0])
	}
	if b, e := os.ReadFile(themePath + ".nap"); e == nil && len(b) == 1 && int(b[0]) < len(restTimes) {
		restChoice = int(b[0])
	}
	if b, e := os.ReadFile(themePath + ".direction"); e == nil && len(b) == 1 {
		facingRight = b[0] == 1
	}
	if b, e := os.ReadFile(themePath + ".dizzy"); e == nil && len(b) == 1 {
		disableDizzy = b[0] == 1
	}
	if b, e := os.ReadFile(themePath + ".motion"); e == nil && len(b) == 1 && b[0] < 3 {
		strength = int(b[0])
	}
	if data, e := os.ReadFile(themePath); e == nil {
		for i, v := range styles {
			if string(data) == v.name {
				selected = i
			}
		}
	}
	frame(0)
	inst, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	name := str("PixelDesk")
	wc := [9]uintptr{3, syscall.NewCallback(proc), 0, inst, 0, call("LoadCursorW", 0, 32512), 0, 0, ptr(unsafe.Pointer(name))}
	call("RegisterClassW", ptr(unsafe.Pointer(&wc)))
	registerLock(inst)
	registerLive(inst)
	h := call("CreateWindowExW", 0x80088, wc[8], wc[8], 0x80000000, 0, 0, 360, 360, 0, 0, inst, 0)
	if h == 0 {
		return
	}
	title(h)
	shell.NewProc("DragAcceptFiles").Call(h, 1)
	registerInput(h)
	if !inputOk {
		call("MessageBoxW", h, ptr(unsafe.Pointer(str("无法注册原始输入，游戏转视角可能不可用。"))), 0, 48)
	}
	defer release()
	dock(h)
	tick(h)
	if !present(h) {
		call("MessageBoxW", 0, ptr(unsafe.Pointer(str("透明桌宠画面初始化失败。"))), 0, 48)
		return
	}
	call("ShowWindow", h, 4)
	if call("RegisterHotKey", h, 1, 0x4003, 121) == 0 {
		call("MessageBoxW", h, ptr(unsafe.Pointer(str("全局快捷键注册失败。请点桌宠再按 F6 暂停。"))), 0, 48)
	}
	stop := make(chan struct{})
	defer close(stop)
	go frameClock(h, stop)
	p := ptr(unsafe.Pointer(&msg))
	for int32(call("GetMessageW", p, 0, 0, 0)) > 0 {
		call("TranslateMessage", p)
		call("DispatchMessageW", p)
	}
}
