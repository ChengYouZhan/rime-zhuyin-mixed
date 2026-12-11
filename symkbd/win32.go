//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pIsWindowVisible               = user32.NewProc("IsWindowVisible")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pFillRect                      = user32.NewProc("FillRect")
	pFrameRect                     = user32.NewProc("FrameRect")
	pDrawTextW                     = user32.NewProc("DrawTextW")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	pMonitorFromWindow             = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	pSendInput                     = user32.NewProc("SendInput")
	pScreenToClient                = user32.NewProc("ScreenToClient")
	pTrackMouseEvent               = user32.NewProc("TrackMouseEvent")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")

	pCreateFontW      = gdi32.NewProc("CreateFontW")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pDeleteObject     = gdi32.NewProc("DeleteObject")
	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pSetBkMode        = gdi32.NewProc("SetBkMode")
	pSetTextColor     = gdi32.NewProc("SetTextColor")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pCreateMutexW     = kernel32.NewProc("CreateMutexW")
)

const (
	wsPopup            = 0x80000000
	wsExTopmost        = 0x00000008
	wsExToolWindow     = 0x00000080
	wsExNoActivate     = 0x08000000
	wsExDlgModal       = 0x00000001
	swHide             = 0
	swShowNoActive     = 4
	swpNoSize          = 0x0001
	swpNoZOrder        = 0x0004
	swpNoActivate      = 0x0010
	hwndTopmost        = ^uintptr(0) // (HWND)-1
	wmDestroy          = 0x0002
	wmPaint            = 0x000F
	wmEraseBkgnd       = 0x0014
	wmMouseActivate    = 0x0021
	wmNcHitTest        = 0x0084
	wmMouseMove        = 0x0200
	wmLButtonDown      = 0x0201
	wmMouseLeave       = 0x02A3
	wmApp              = 0x8000
	maNoActivate       = 3
	htCaption          = 2
	htClient           = 1
	idcArrow           = 32512
	dtCenter           = 0x1
	dtVCenter          = 0x4
	dtSingleLine       = 0x20
	dtLeft             = 0x0
	dtTop              = 0x0
	dtNoPrefix         = 0x800
	transparent        = 1
	inputKeyboard      = 1
	keyeventfKeyUp     = 0x0002
	keyeventfUnicode   = 0x0004
	tmeLeave           = 0x00000002
	monitorNearest     = 2
	errorAlreadyExists = 183
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type point struct{ X, Y int32 }

type rect struct{ Left, Top, Right, Bottom int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	_       uint32
}

type paintStruct struct {
	Hdc       uintptr
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

// INPUT with KEYBDINPUT, laid out for 64-bit Windows (40 bytes).
type keyInput struct {
	Type  uint32
	_     uint32
	Vk    uint16
	Scan  uint16
	Flags uint32
	Time  uint32
	_     uint32
	Extra uintptr
	_     [8]byte
}

type trackMouseEvent struct {
	Size      uint32
	Flags     uint32
	Track     uintptr
	HoverTime uint32
	_         uint32
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func rgb(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

func loWord(v uintptr) int32 { return int32(int16(v & 0xffff)) }
func hiWord(v uintptr) int32 { return int32(int16((v >> 16) & 0xffff)) }

// typeText sends text to the focused window as Unicode key events.
func typeText(s string) {
	units := syscall.StringToUTF16(s)
	units = units[:len(units)-1]
	in := make([]keyInput, 0, len(units)*2)
	for _, u := range units {
		in = append(in,
			keyInput{Type: inputKeyboard, Scan: u, Flags: keyeventfUnicode},
			keyInput{Type: inputKeyboard, Scan: u, Flags: keyeventfUnicode | keyeventfKeyUp})
	}
	if len(in) > 0 {
		pSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
	}
}

func drawText(hdc uintptr, s string, r *rect, flags uintptr) {
	p := u16(s)
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(r)), flags)
}

func fill(hdc uintptr, r *rect, color uintptr) {
	br, _, _ := pCreateSolidBrush.Call(color)
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(r)), br)
	pDeleteObject.Call(br)
}

func frame(hdc uintptr, r *rect, color uintptr) {
	br, _, _ := pCreateSolidBrush.Call(color)
	pFrameRect.Call(hdc, uintptr(unsafe.Pointer(r)), br)
	pDeleteObject.Call(br)
}

func newFont(height int32, weight int32) uintptr {
	f, _, _ := pCreateFontW.Call(uintptr(uint32(-height)), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE_QUALITY*/, 0,
		uintptr(unsafe.Pointer(u16("Microsoft JhengHei UI"))))
	return f
}
