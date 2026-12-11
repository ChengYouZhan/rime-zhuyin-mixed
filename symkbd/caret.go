//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// 找出前景程式的文字游標位置（螢幕座標），讓鍵盤開在游標上方。
// 先問系統 caret（傳統 Win32 程式），再問 MSAA 的 OBJID_CARET
// （Chrome、Edge、Electron 等會提供），都沒有就用滑鼠位置。

var (
	oleacc = syscall.NewLazyDLL("oleacc.dll")
	ole32  = syscall.NewLazyDLL("ole32.dll")
	oleaut = syscall.NewLazyDLL("oleaut32.dll")

	pGetGUIThreadInfo           = user32.NewProc("GetGUIThreadInfo")
	pGetWindowThreadProcessId   = user32.NewProc("GetWindowThreadProcessId")
	pClientToScreen             = user32.NewProc("ClientToScreen")
	pGetCursorPos               = user32.NewProc("GetCursorPos")
	pAccessibleObjectFromWindow = oleacc.NewProc("AccessibleObjectFromWindow")
	pCoInitializeEx             = ole32.NewProc("CoInitializeEx")
	pVariantClear               = oleaut.NewProc("VariantClear")
)

type guiThreadInfo struct {
	Size        uint32
	Flags       uint32
	Active      uintptr
	Focus       uintptr
	Capture     uintptr
	MenuOwner   uintptr
	MoveSize    uintptr
	CaretWindow uintptr
	Caret       rect
}

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// {618736E0-3C3D-11CF-810C-00AA00389B71}
var iidIAccessible = guid{0x618736E0, 0x3C3D, 0x11CF, [8]byte{0x81, 0x0C, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}}

type variant struct {
	VT   uint16
	_    [6]byte
	Val  int64
	Val2 int64
}

const objidCaret = 0xFFFFFFF8 // OBJID_CARET (-8)

func initCOM() { pCoInitializeEx.Call(0, 2 /*COINIT_APARTMENTTHREADED*/) }

// 回傳游標的螢幕矩形；找不到時 ok = false
func caretRect() (r rect, ok bool) {
	fg, _, _ := pGetForegroundWindow.Call()
	if fg == 0 {
		return r, false
	}
	tid, _, _ := pGetWindowThreadProcessId.Call(fg, 0)
	gti := guiThreadInfo{Size: uint32(unsafe.Sizeof(guiThreadInfo{}))}
	if ok, _, _ := pGetGUIThreadInfo.Call(tid, uintptr(unsafe.Pointer(&gti))); ok != 0 &&
		gti.CaretWindow != 0 && (gti.Caret.Bottom > gti.Caret.Top) {
		tl := point{gti.Caret.Left, gti.Caret.Top}
		br := point{gti.Caret.Right, gti.Caret.Bottom}
		pClientToScreen.Call(gti.CaretWindow, uintptr(unsafe.Pointer(&tl)))
		pClientToScreen.Call(gti.CaretWindow, uintptr(unsafe.Pointer(&br)))
		return rect{tl.X, tl.Y, br.X, br.Y}, true
	}
	target := gti.Focus
	if target == 0 {
		target = fg
	}
	return msaaCaret(target)
}

func msaaCaret(h uintptr) (r rect, ok bool) {
	var acc uintptr
	hr, _, _ := pAccessibleObjectFromWindow.Call(h, objidCaret,
		uintptr(unsafe.Pointer(&iidIAccessible)), uintptr(unsafe.Pointer(&acc)))
	if int32(hr) < 0 || acc == 0 {
		return r, false
	}
	vtbl := *(*[23]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(acc))))
	defer syscall.SyscallN(vtbl[2], acc) // Release
	var left, top, width, height int32
	self := variant{VT: 3 /*VT_I4*/}           // CHILDID_SELF
	hr, _, _ = syscall.SyscallN(vtbl[22], acc, // accLocation
		uintptr(unsafe.Pointer(&left)), uintptr(unsafe.Pointer(&top)),
		uintptr(unsafe.Pointer(&width)), uintptr(unsafe.Pointer(&height)),
		uintptr(unsafe.Pointer(&self)))
	if int32(hr) < 0 || (left == 0 && top == 0 && width == 0 && height == 0) {
		return r, false
	}
	if height <= 0 {
		height = 16
	}
	return rect{left, top, left + width, top + height}, true
}

func cursorRect() rect {
	var p point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return rect{p.X, p.Y, p.X + 1, p.Y + 1}
}
