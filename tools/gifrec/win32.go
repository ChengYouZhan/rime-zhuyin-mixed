package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pSendMessageW                  = user32.NewProc("SendMessageW")
	pMoveWindow                    = user32.NewProc("MoveWindow")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	pGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	pGetWindowThreadProcessId      = user32.NewProc("GetWindowThreadProcessId")
	pAttachThreadInput             = user32.NewProc("AttachThreadInput")
	pSetFocus                      = user32.NewProc("SetFocus")
	pBringWindowToTop              = user32.NewProc("BringWindowToTop")
	pSendInput                     = user32.NewProc("SendInput")
	pMapVirtualKeyW                = user32.NewProc("MapVirtualKeyW")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pActivateKeyboardLayout        = user32.NewProc("ActivateKeyboardLayout")
	pLoadKeyboardLayoutW           = user32.NewProc("LoadKeyboardLayoutW")
	pCreateFontW                   = gdi32.NewProc("CreateFontW")
	pCreateSolidBrush              = gdi32.NewProc("CreateSolidBrush")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pCreateCompatibleDC            = gdi32.NewProc("CreateCompatibleDC")
	pCreateDIBSection              = gdi32.NewProc("CreateDIBSection")
	pSelectObject                  = gdi32.NewProc("SelectObject")
	pBitBlt                        = gdi32.NewProc("BitBlt")
	pDeleteDC                      = gdi32.NewProc("DeleteDC")
	pDeleteObject                  = gdi32.NewProc("DeleteObject")
	pGetCurrentThreadId            = kernel32.NewProc("GetCurrentThreadId")
	pGetModuleHandleW              = kernel32.NewProc("GetModuleHandleW")
	pCoInitialize                  = ole32.NewProc("CoInitialize")
	pCoCreateInstance              = ole32.NewProc("CoCreateInstance")
)

const (
	wmClose    = 0x0010
	wmDestroy  = 0x0002
	wmSize     = 0x0005
	wmSetFont  = 0x0030
	wmSetText  = 0x000C
	vkShift    = 0x10
	vkControl  = 0x11
	inputKbd   = 1
	keyUp      = 0x0002
	keyExt     = 0x0001
	srcCopy    = 0x00CC0020
	captureBlt = 0x40000000
)

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	_       uint32
}
type wndClassEx struct {
	Size, Style                     uint32
	WndProc                         uintptr
	ClsExtra, WndExtra              int32
	Instance, Icon, Cursor, BgBrush uintptr
	MenuName, ClassName             *uint16
	IconSm                          uintptr
}
type keyInput struct {
	Type    uint32
	_       uint32
	Vk      uint16
	Scan    uint16
	Flags   uint32
	Time    uint32
	_       uint32
	Extra   uintptr
	_       [8]byte
}
type guid struct {
	D1     uint32
	D2, D3 uint16
	D4     [8]byte
}

func mustGUID(s string) guid {
	var g guid
	var b [8]uint64
	fmt.Sscanf(s, "{%08x-%04x-%04x-%02x%02x-%02x%02x%02x%02x%02x%02x}",
		&g.D1, &g.D2, &g.D3, &b[0], &b[1], &b[2], &b[3], &b[4], &b[5], &b[6], &b[7])
	for i := range b {
		g.D4[i] = byte(b[i])
	}
	return g
}

func wndProc(h, m, w, l uintptr) uintptr {
	switch m {
	case wmSize:
		var r rect
		pGetClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
		pad := int32(10 * scale)
		pMoveWindow.Call(hwndEdit, uintptr(pad), uintptr(pad), uintptr(r.R-2*pad), uintptr(r.B-2*pad), 1)
		return 0
	case 0x8000 + 7: // WM_APP+7：把焦點放到編輯框
		pSetFocus.Call(hwndEdit)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, m, w, l)
	return r
}

func createWindow() {
	inst, _, _ := pGetModuleHandleW.Call(0)
	cls, _ := syscall.UTF16PtrFromString("ZhuyinMixedDemo")
	wc := wndClassEx{WndProc: syscall.NewCallback(wndProc), Instance: inst, ClassName: cls, BgBrush: 6} // COLOR_WINDOW+1
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	title, _ := syscall.UTF16PtrFromString("注音·中英混打")
	hwndMain, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)),
		0x00CF0000, 0, 0, 100, 100, 0, 0, inst, 0) // WS_OVERLAPPEDWINDOW
	dpi, _, _ := pGetDpiForWindow.Call(hwndMain)
	if dpi != 0 {
		scale = float64(dpi) / 96
	}
	edit, _ := syscall.UTF16PtrFromString("EDIT")
	hwndEdit, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(edit)), 0,
		0x50000000|0x0004|0x0040|0x1000, 0, 0, 10, 10, hwndMain, 1, inst, 0) // CHILD|VISIBLE|MULTILINE|AUTOVSCROLL|WANTRETURN
	face, _ := syscall.UTF16PtrFromString("Microsoft JhengHei UI")
	font, _, _ := pCreateFontW.Call(uintptr(int32(-28*scale)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	pSendMessageW.Call(hwndEdit, wmSetFont, font, 1)
	w, h := int32(760*scale), int32(250*scale)
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x, y := (int32(sw)-w)/2, (int32(sh)-h)/2
	pMoveWindow.Call(hwndMain, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 1)
	createBackdrop()
	pShowWindow.Call(hwndMain, 5)
}

// 示範視窗後面放一塊素色底，錄影時不會錄到螢幕上的其他內容
func createBackdrop() {
	inst, _, _ := pGetModuleHandleW.Call(0)
	cls, _ := syscall.UTF16PtrFromString("ZhuyinMixedBackdrop")
	brush, _, _ := pCreateSolidBrush.Call(0x00EFEBE9) // #E9EBEF
	wc := wndClassEx{WndProc: syscall.NewCallback(wndProcPlain), Instance: inst, ClassName: cls, BgBrush: brush}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	a := captureArea()
	b, _, _ := pCreateWindowExW.Call(0x80|0x08000000, uintptr(unsafe.Pointer(cls)), 0, 0x80000000,
		uintptr(a.L), uintptr(a.T), uintptr(a.R-a.L), uintptr(a.B-a.T), 0, 0, inst, 0)
	pShowWindow.Call(b, 4) // SW_SHOWNOACTIVATE
	pSetWindowPos.Call(hwndMain, 0, 0, 0, 0, 0, 0x0001|0x0002) // HWND_TOP, NOSIZE|NOMOVE
}

func wndProcPlain(h, m, w, l uintptr) uintptr {
	r, _, _ := pDefWindowProcW.Call(h, m, w, l)
	return r
}

func messageLoop() {
	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// 只在這個行程啟用小狼毫（TF_IPPMF_FORPROCESS），不改系統預設輸入法
func activateWeasel() {
	klid, _ := syscall.UTF16PtrFromString("00000404")
	hkl, _, _ := pLoadKeyboardLayoutW.Call(uintptr(unsafe.Pointer(klid)), 1)
	pActivateKeyboardLayout.Call(hkl, 0)
	pCoInitialize.Call(0)
	clsMgr := mustGUID("{33C53A50-F456-4884-B049-85FD643ECFED}")
	iidMgr := mustGUID("{71C6E74C-0F28-11D8-A82A-00065B84435C}")
	var mgr uintptr
	hr, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsMgr)), 0, 1,
		uintptr(unsafe.Pointer(&iidMgr)), uintptr(unsafe.Pointer(&mgr)))
	if hr != 0 {
		fmt.Printf("CoCreateInstance 0x%x\n", hr)
		return
	}
	vtbl := *(*[8]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(mgr))))
	clsid := mustGUID("{A3F4CDED-B1E9-41EE-9CA6-7B4D0DE6CB0A}")
	profile := mustGUID("{3D02CAB6-2B8E-4781-BA20-1C9267529467}")
	hr, _, _ = syscall.SyscallN(vtbl[3], mgr, 1, 0x0404, uintptr(unsafe.Pointer(&clsid)),
		uintptr(unsafe.Pointer(&profile)), 0, 0x10000000|0x4)
	fmt.Printf("ActivateProfile(小狼毫) hr=0x%x\n", hr)
}

func focus() error {
	fg, _, _ := pGetForegroundWindow.Call()
	if fg != hwndMain {
		cur, _, _ := pGetCurrentThreadId.Call()
		other, _, _ := pGetWindowThreadProcessId.Call(fg, 0)
		pAttachThreadInput.Call(other, cur, 1)
		pBringWindowToTop.Call(hwndMain)
		pSetForegroundWindow.Call(hwndMain)
		pAttachThreadInput.Call(other, cur, 0)
	}
	setFocusOnGUI()
	time.Sleep(300 * time.Millisecond)
	return guard()
}

func setFocusOnGUI() {
	// SetFocus 必須在擁有視窗的執行緒呼叫；請 GUI 執行緒代勞
	pSendMessageW.Call(hwndMain, 0x8000+7, 0, 0)
}

func sendKey(vk uint16, up bool) {
	scan, _, _ := pMapVirtualKeyW.Call(uintptr(vk), 0)
	in := keyInput{Type: inputKbd, Vk: vk, Scan: uint16(scan)}
	if up {
		in.Flags |= keyUp
	}
	if vk >= 0x21 && vk <= 0x28 {
		in.Flags |= keyExt
	}
	pSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
}

func tap(vk uint16) {
	sendKey(vk, false)
	time.Sleep(30 * time.Millisecond)
	sendKey(vk, true)
}

func combo(mod, vk uint16) {
	sendKey(mod, false)
	time.Sleep(40 * time.Millisecond)
	tap(vk)
	time.Sleep(40 * time.Millisecond)
	sendKey(mod, true)
}

func windowRect() rect {
	var r rect
	pGetWindowRect.Call(hwndMain, uintptr(unsafe.Pointer(&r)))
	return r
}
