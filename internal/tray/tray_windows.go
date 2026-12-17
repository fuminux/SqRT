package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassExW         = user32.NewProc("RegisterClassExW")
	procCreateWindowExW          = user32.NewProc("CreateWindowExW")
	procDestroyWindow            = user32.NewProc("DestroyWindow")
	procDefWindowProcW           = user32.NewProc("DefWindowProcW")
	procGetMessageW              = user32.NewProc("GetMessageW")
	procTranslateMessage         = user32.NewProc("TranslateMessage")
	procDispatchMessageW         = user32.NewProc("DispatchMessageW")
	procPostMessageW             = user32.NewProc("PostMessageW")
	procPostQuitMessage          = user32.NewProc("PostQuitMessage")
	procRegisterWindowMessageW   = user32.NewProc("RegisterWindowMessageW")
	procCreateIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")
	procDestroyIcon              = user32.NewProc("DestroyIcon")
	procCreatePopupMenu          = user32.NewProc("CreatePopupMenu")
	procDestroyMenu              = user32.NewProc("DestroyMenu")
	procAppendMenuW              = user32.NewProc("AppendMenuW")
	procSetMenuDefaultItem       = user32.NewProc("SetMenuDefaultItem")
	procTrackPopupMenu           = user32.NewProc("TrackPopupMenu")
	procGetCursorPos             = user32.NewProc("GetCursorPos")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procShellNotifyIconW         = shell32.NewProc("Shell_NotifyIconW")
)

const (
	wmDestroy      = 0x0002
	wmCommand      = 0x0111
	wmNull         = 0x0000
	wmLButtonUp    = 0x0202
	wmLButtonDbl   = 0x0203
	wmRButtonUp    = 0x0205
	wmTrayCallback = 0x8000 + 42

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString    = 0x00000000
	mfSeparator = 0x00000800
	tpmRightBtn = 0x0002
	tpmBottomAl = 0x0020

	cmdShow   = 1001
	cmdToggle = 1002
	cmdExit   = 1003
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct {
	X int32
	Y int32
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type notifyIconDataW struct {
	cbSize            uint32
	hWnd              uintptr
	uID               uint32
	uFlags            uint32
	uCallbackMessage  uint32
	hIcon             uintptr
	szTip             [128]uint16
	dwState           uint32
	dwStateMask       uint32
	szInfo            [256]uint16
	uTimeoutOrVersion uint32
	szInfoTitle       [64]uint16
	dwInfoFlags       uint32
	guidItem          windows.GUID
	hBalloonIcon      uintptr
}

// Callbacks invoked by tray interactions.
type Callbacks struct {
	OnShow   func()
	OnToggle func()
	OnExit   func()
}

// Tray manages the Windows notification-area icon and context menu.
type Tray struct {
	mu            sync.Mutex
	hwnd          uintptr
	iconIdle      uintptr
	iconConnected uintptr
	connected     bool
	lang          string
	tooltip       string
	wmTaskbar     uint32
	cb            Callbacks
	closed        bool
	ready         chan struct{}
}

// Start launches the tray icon and its Win32 message loop in a dedicated OS thread.
func Start(cb Callbacks) *Tray {
	t := &Tray{
		lang:    "ru",
		tooltip: "SqRT — Отключено",
		cb:      cb,
		ready:   make(chan struct{}),
	}
	go t.run()
	<-t.ready
	return t
}

// SetStatus updates the tray icon, language, and tooltip text safely from any goroutine.
func (t *Tray) SetStatus(connected bool, lang string, tooltip string) {
	t.mu.Lock()
	t.connected = connected
	if lang != "" {
		t.lang = lang
	}
	if tooltip != "" {
		t.tooltip = tooltip
	}
	hwnd := t.hwnd
	closed := t.closed
	t.mu.Unlock()

	if closed || hwnd == 0 {
		return
	}
	t.updateIcon(nimModify)
}

// Close removes the tray icon and terminates its message loop.
func (t *Tray) Close() {
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return
	}
	t.closed = true
	hwnd := t.hwnd
	t.mu.Unlock()

	if hwnd != 0 {
		t.removeIcon()
		_, _, _ = procPostMessageW.Call(hwnd, wmDestroy, 0, 0)
	}
}

func (t *Tray) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	t.iconIdle = buildBadgeIcon(color.RGBA{R: 0, G: 101, B: 139, A: 255}, color.RGBA{R: 195, G: 231, B: 255, A: 255})
	t.iconConnected = buildBadgeIcon(color.RGBA{R: 0, G: 108, B: 73, A: 255}, color.RGBA{R: 155, G: 255, B: 206, A: 255})

	taskbarMsgName, _ := windows.UTF16PtrFromString("TaskbarCreated")
	wmTB, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(taskbarMsgName)))
	t.wmTaskbar = uint32(wmTB)

	className, _ := windows.UTF16PtrFromString("SqRTTrayWindowClass")
	wndProc := syscall.NewCallback(func(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
		return t.handleMessage(hwnd, uMsg, wParam, lParam)
	})

	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   wndProc,
		hInstance:     hInst,
		lpszClassName: className,
	}
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	winName, _ := windows.UTF16PtrFromString("SqRTTray")
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(winName)),
		0,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)

	t.mu.Lock()
	t.hwnd = hwnd
	t.mu.Unlock()

	if hwnd != 0 {
		t.updateIcon(nimAdd)
	}
	close(t.ready)

	if hwnd == 0 {
		return
	}

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	if t.iconIdle != 0 {
		_, _, _ = procDestroyIcon.Call(t.iconIdle)
	}
	if t.iconConnected != 0 {
		_, _, _ = procDestroyIcon.Call(t.iconConnected)
	}
}

func (t *Tray) handleMessage(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
	if t.wmTaskbar != 0 && uMsg == t.wmTaskbar {
		t.updateIcon(nimAdd)
		return 0
	}

	switch uMsg {
	case wmTrayCallback:
		switch uint32(lParam) {
		case wmLButtonUp, wmLButtonDbl:
			if t.cb.OnShow != nil {
				go t.cb.OnShow()
			}
		case wmRButtonUp:
			t.showContextMenu(hwnd)
		}
		return 0
	case wmCommand:
		cmdID := uint32(wParam & 0xFFFF)
		switch cmdID {
		case cmdShow:
			if t.cb.OnShow != nil {
				go t.cb.OnShow()
			}
		case cmdToggle:
			if t.cb.OnToggle != nil {
				go t.cb.OnToggle()
			}
		case cmdExit:
			if t.cb.OnExit != nil {
				go t.cb.OnExit()
			}
		}
		return 0
	case wmDestroy:
		t.removeIcon()
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
	return ret
}

func (t *Tray) showContextMenu(hwnd uintptr) {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	t.mu.Lock()
	connected := t.connected
	lang := t.lang
	t.mu.Unlock()

	openText := "Открыть SqRT"
	toggleText := "Подключить VPNⁿ"
	if connected {
		toggleText = "Отключить VPNⁿ"
	}
	exitText := "Выход"
	if lang == "en" {
		openText = "Open SqRT"
		if connected {
			toggleText = "Disconnect VPNⁿ"
		} else {
			toggleText = "Connect VPNⁿ"
		}
		exitText = "Exit"
	}

	appendMenuString(hMenu, cmdShow, openText)
	_, _, _ = procSetMenuDefaultItem.Call(hMenu, cmdShow, 0)
	_, _, _ = procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	appendMenuString(hMenu, cmdToggle, toggleText)
	_, _, _ = procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	appendMenuString(hMenu, cmdExit, exitText)

	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	_, _, _ = procTrackPopupMenu.Call(
		hMenu,
		tpmRightBtn|tpmBottomAl,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		hwnd,
		0,
	)
	_, _, _ = procPostMessageW.Call(hwnd, wmNull, 0, 0)
}

func appendMenuString(hMenu uintptr, id uint32, label string) {
	p, _ := windows.UTF16PtrFromString(label)
	_, _, _ = procAppendMenuW.Call(hMenu, mfString, uintptr(id), uintptr(unsafe.Pointer(p)))
}

func (t *Tray) updateIcon(action uint32) {
	t.mu.Lock()
	hwnd := t.hwnd
	icon := t.iconIdle
	if t.connected && t.iconConnected != 0 {
		icon = t.iconConnected
	}
	tip := t.tooltip
	t.mu.Unlock()

	if hwnd == 0 {
		return
	}

	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwnd
	nid.uID = 1
	nid.uFlags = nifMessage | nifIcon | nifTip
	nid.uCallbackMessage = wmTrayCallback
	nid.hIcon = icon
	copyUTF16(nid.szTip[:], tip)

	_, _, _ = procShellNotifyIconW.Call(uintptr(action), uintptr(unsafe.Pointer(&nid)))
}

func (t *Tray) removeIcon() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd == 0 {
		return
	}
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwnd
	nid.uID = 1
	_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func copyUTF16(dst []uint16, src string) {
	u, _ := windows.UTF16FromString(src)
	if len(u) > len(dst) {
		copy(dst, u[:len(dst)-1])
		dst[len(dst)-1] = 0
		return
	}
	copy(dst, u)
}

// buildBadgeIcon renders a crisp 32x32 rounded square RGBA PNG icon and loads it as an HICON.
func buildBadgeIcon(bg, fg color.RGBA) uintptr {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if inRoundedRect(x, y, size, size, 8) {
				img.SetNRGBA(x, y, color.NRGBA(bg))
			}
		}
	}

	// Draw a crisp square-root symbol √ inside the badge
	// Left tick down-right: (5,16) -> (9,22)
	for i := 0; i <= 6; i++ {
		drawThickDot(img, 5+i*4/6, 16+i, 1, fg)
	}
	// Up-right diagonal: (9,22) -> (15,9)
	for i := 0; i <= 13; i++ {
		drawThickDot(img, 9+i*6/13, 22-i, 1, fg)
	}
	// Top horizontal bar: (15,9) -> (26,9)
	for x := 15; x <= 26; x++ {
		drawThickDot(img, x, 9, 1, fg)
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		return 0
	}
	pngBytes := pngBuf.Bytes()
	if len(pngBytes) == 0 {
		return 0
	}

	hIcon, _, _ := procCreateIconFromResourceEx.Call(
		uintptr(unsafe.Pointer(&pngBytes[0])),
		uintptr(len(pngBytes)),
		1,          // TRUE = icon
		0x00030000, // Windows icon resource version
		0, 0, 0,
	)
	_ = binary.LittleEndian
	return hIcon
}

func inRoundedRect(x, y, w, h, r int) bool {
	if x < 0 || y < 0 || x >= w || y >= h {
		return false
	}
	cx := x
	if x >= w-r {
		cx = w - 1 - x
	} else if x >= r {
		return true
	}
	cy := y
	if y >= h-r {
		cy = h - 1 - y
	} else if y >= r {
		return true
	}
	dx := r - cx
	dy := r - cy
	return dx*dx+dy*dy <= r*r
}

func drawThickDot(img *image.NRGBA, cx, cy, rad int, c color.RGBA) {
	b := img.Bounds()
	for dy := -rad; dy <= rad; dy++ {
		for dx := -rad; dx <= rad; dx++ {
			if dx*dx+dy*dy <= rad*rad+1 {
				px, py := cx+dx, cy+dy
				if px >= b.Min.X && px < b.Max.X && py >= b.Min.Y && py < b.Max.Y {
					img.SetNRGBA(px, py, color.NRGBA(c))
				}
			}
		}
	}
}
