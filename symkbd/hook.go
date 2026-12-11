//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// 鍵盤開著時裝一個低階鍵盤 hook，把實體按鍵對應到符號：
//   符號鍵 → 送出目前分類對應的符號並收起鍵盤
//   `      → 切換分類
//   Esc    → 收起鍵盤
// 有按 Ctrl / Alt / Win / Shift 的組合鍵不攔，讓程式快捷鍵照常運作。

var (
	pSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	pUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	pCallNextHookEx      = user32.NewProc("CallNextHookEx")
	pGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
)

const (
	whKeyboardLL  = 13
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmSysKeyDown  = 0x0104
	wmSysKeyUp    = 0x0105
	llkhfInjected = 0x10

	wmTypeKey = wmApp + 2 // wParam = row, lParam = col
	wmNextTab = wmApp + 3
	wmHideKbd = wmApp + 4
	vkEscape  = 0x1B
	vkGrave   = 0xC0
	vkShift   = 0x10
	vkControl = 0x11
	vkMenu    = 0x12
	vkLWin    = 0x5B
	vkRWin    = 0x5C
)

type kbdLLHookStruct struct {
	VkCode    uint32
	ScanCode  uint32
	Flags     uint32
	Time      uint32
	ExtraInfo uintptr
}

// 每一列按鍵的虛擬鍵碼，順序與 rowKeys 相同
var rowVKs = [][]uint32{
	{'1', '2', '3', '4', '5', '6', '7', '8', '9', '0', 0xBD, 0xBB},
	{'Q', 'W', 'E', 'R', 'T', 'Y', 'U', 'I', 'O', 'P', 0xDB, 0xDD, 0xDC},
	{'A', 'S', 'D', 'F', 'G', 'H', 'J', 'K', 'L', 0xBA, 0xDE},
	{'Z', 'X', 'C', 'V', 'B', 'N', 'M', 0xBC, 0xBE, 0xBF},
}

var (
	acceptInjected bool
	hook           uintptr
	hookProc       = syscall.NewCallback(lowLevelKeyboard)
	swallowed      = map[uint32]bool{} // 吃掉 key down 的鍵，對應的 key up 也要吃掉
)

func keyDown(vk uintptr) bool {
	s, _, _ := pGetAsyncKeyState.Call(vk)
	return s&0x8000 != 0
}

func findKey(vk uint32) (int, int, bool) {
	for r, row := range rowVKs {
		for c, v := range row {
			if v == vk {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}

func lowLevelKeyboard(code int, wp uintptr, lp uintptr) uintptr {
	if code == 0 {
		k := (*kbdLLHookStruct)(unsafe.Pointer(lp))
		// 自己用 SendInput 送出的字是 injected，不攔；--accept-injected 只供自動測試用
		if k.Flags&llkhfInjected == 0 || (acceptInjected && k.VkCode != 0xE7 /*VK_PACKET*/) {
			switch uint32(wp) {
			case wmKeyDown, wmSysKeyDown:
				if handleKey(k.VkCode) {
					swallowed[k.VkCode] = true
					return 1
				}
			case wmKeyUp, wmSysKeyUp:
				if swallowed[k.VkCode] {
					delete(swallowed, k.VkCode)
					return 1
				}
			}
		}
	}
	r, _, _ := pCallNextHookEx.Call(0, uintptr(code), wp, lp)
	return r
}

// 在 hook 裡只決定要不要吃掉，實際動作丟回視窗訊息處理
func handleKey(vk uint32) bool {
	if keyDown(vkControl) || keyDown(vkMenu) || keyDown(vkLWin) || keyDown(vkRWin) || keyDown(vkShift) {
		return false
	}
	switch vk {
	case vkEscape:
		pPostMessageW.Call(hwnd, wmHideKbd, 0, 0)
		return true
	case vkGrave:
		pPostMessageW.Call(hwnd, wmNextTab, 0, 0)
		return true
	}
	if r, c, ok := findKey(vk); ok {
		pPostMessageW.Call(hwnd, wmTypeKey, uintptr(r), uintptr(c))
		return true
	}
	return false
}

func installHook() {
	if hook == 0 {
		inst, _, _ := pGetModuleHandleW.Call(0)
		hook, _, _ = pSetWindowsHookExW.Call(whKeyboardLL, hookProc, inst, 0)
	}
}

func removeHook() {
	if hook != 0 {
		pUnhookWindowsHookEx.Call(hook)
		hook = 0
	}
}
