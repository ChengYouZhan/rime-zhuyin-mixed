//go:build windows

// symkbd：注音·中英混打的符號鍵盤。
//
// 一個不會搶焦點的小視窗（WS_EX_NOACTIVATE），點符號就用 SendInput 把字打進
// 目前的輸入框。輸入法在使用者按 ` 時建立 %APPDATA%\Rime\symkbd.signal，
// 本程式看到就刪掉它並切換顯示／隱藏。執行期間獨占開著 symkbd.alive，
// 輸入法用它判斷鍵盤有沒有在跑。符號表讀 %APPDATA%\Rime\symkbd.txt。
//
// 用法：
//
//	symkbd.exe          常駐（重複執行只會有一份）
//	symkbd.exe --show   常駐並立刻顯示（測試用）
package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed symkbd.txt
var defaultLayout string

var rowSizes = []int{12, 13, 11, 10}
var rowOffsets = []float64{0, 0.5, 0.75, 1.25}
var rowKeys = []string{"1234567890-=", "QWERTYUIOP[]\\", "ASDFGHJKL;'", "ZXCVBNM,./"}

type category struct {
	name string
	rows [][]string
}

const wmToggle = wmApp + 1
const wmDpiChanged = 0x02E0

type hitKind int

const (
	hitNone hitKind = iota
	hitKey
	hitTab
	hitClose
)

type hit struct {
	kind     hitKind
	row, col int
}

var (
	hwnd      uintptr
	cats      []category
	cur       int
	hover     = hit{kind: hitNone}
	scale     = 1.0
	fontSym   uintptr
	fontLabel uintptr
	fontTab   uintptr
	tracking  bool
)

// 版面（未縮放的像素）
const (
	keyW    = 46.0
	keyH    = 44.0
	gap     = 4.0
	pad     = 8.0
	tabBarH = 34.0
	tabW    = 72.0
	closeW  = 34.0
)

func s(v float64) int32 { return int32(v*scale + 0.5) }

func clientSize() (int32, int32) {
	w := pad*2 + 13.5*keyW + 12.5*gap
	h := tabBarH + pad + 4*keyH + 3*gap + pad
	return s(w), s(h)
}

func keyRect(row, col int) rect {
	x := pad + (rowOffsets[row]+float64(col))*(keyW+gap)
	y := tabBarH + pad + float64(row)*(keyH+gap)
	return rect{s(x), s(y), s(x + keyW), s(y + keyH)}
}

func tabRect(i int) rect {
	x := pad + float64(i)*(tabW+gap)
	return rect{s(x), s(6), s(x + tabW), s(tabBarH - 4)}
}

func closeRect() rect {
	w, _ := clientSize()
	return rect{w - s(pad+closeW), s(4), w - s(pad), s(tabBarH - 2)}
}

func in(r rect, x, y int32) bool { return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom }

func hitTest(x, y int32) hit {
	if in(closeRect(), x, y) {
		return hit{kind: hitClose}
	}
	for i := range cats {
		if in(tabRect(i), x, y) {
			return hit{kind: hitTab, col: i}
		}
	}
	for r, n := range rowSizes {
		for c := 0; c < n; c++ {
			if in(keyRect(r, c), x, y) {
				return hit{kind: hitKey, row: r, col: c}
			}
		}
	}
	return hit{kind: hitNone}
}

func loadLayout(path string) []category {
	if b, err := os.ReadFile(path); err == nil {
		if c := parseLayout(string(b)); len(c) > 0 {
			return c
		}
	}
	return parseLayout(defaultLayout)
}

func parseLayout(text string) []category {
	var out []category
	sc := bufio.NewScanner(strings.NewReader(strings.TrimPrefix(text, "\ufeff")))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			out = append(out, category{name: line[1 : len(line)-1]})
			continue
		}
		if len(out) == 0 || len(out[len(out)-1].rows) >= len(rowSizes) {
			continue
		}
		c := &out[len(out)-1]
		row := make([]string, rowSizes[len(c.rows)])
		copy(row, strings.Fields(line))
		c.rows = append(c.rows, row)
	}
	for i := range out { // 補齊不完整的分類
		for len(out[i].rows) < len(rowSizes) {
			out[i].rows = append(out[i].rows, make([]string, rowSizes[len(out[i].rows)]))
		}
	}
	return out
}

func makeFonts() {
	for _, f := range []uintptr{fontSym, fontLabel, fontTab} {
		if f != 0 {
			pDeleteObject.Call(f)
		}
	}
	fontSym = newFont(s(20), 400)
	fontLabel = newFont(s(11), 400)
	fontTab = newFont(s(14), 400)
}

var (
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
)

func paint(h uintptr) {
	var ps paintStruct
	wdc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	w, ht := clientSize()
	dc, _, _ := pCreateCompatibleDC.Call(wdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(wdc, uintptr(w), uintptr(ht))
	oldBmp, _, _ := pSelectObject.Call(dc, bmp)
	pSetBkMode.Call(dc, transparent)

	all := rect{0, 0, w, ht}
	fill(dc, &all, rgb(0xF3, 0xF3, 0xF3))
	frame(dc, &all, rgb(0xC8, 0xC8, 0xC8))

	pSelectObject.Call(dc, fontTab)
	for i, c := range cats {
		r := tabRect(i)
		switch {
		case i == cur:
			fill(dc, &r, rgb(0x00, 0x67, 0xC0))
			pSetTextColor.Call(dc, rgb(0xFF, 0xFF, 0xFF))
		case hover.kind == hitTab && hover.col == i:
			fill(dc, &r, rgb(0xE0, 0xE0, 0xE0))
			pSetTextColor.Call(dc, rgb(0x20, 0x20, 0x20))
		default:
			pSetTextColor.Call(dc, rgb(0x20, 0x20, 0x20))
		}
		drawText(dc, c.name, &r, dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
	}
	cr := closeRect()
	if hover.kind == hitClose {
		fill(dc, &cr, rgb(0xE8, 0x11, 0x23))
		pSetTextColor.Call(dc, rgb(0xFF, 0xFF, 0xFF))
	} else {
		pSetTextColor.Call(dc, rgb(0x40, 0x40, 0x40))
	}
	drawText(dc, "✕", &cr, dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)

	if cur < len(cats) {
		for r, n := range rowSizes {
			for c := 0; c < n; c++ {
				kr := keyRect(r, c)
				hot := hover.kind == hitKey && hover.row == r && hover.col == c
				if hot {
					fill(dc, &kr, rgb(0xE5, 0xF1, 0xFB))
					frame(dc, &kr, rgb(0x00, 0x78, 0xD4))
				} else {
					fill(dc, &kr, rgb(0xFF, 0xFF, 0xFF))
					frame(dc, &kr, rgb(0xD0, 0xD0, 0xD0))
				}
				lr := rect{kr.Left + s(4), kr.Top + s(2), kr.Right, kr.Bottom}
				pSelectObject.Call(dc, fontLabel)
				pSetTextColor.Call(dc, rgb(0x90, 0x90, 0x90))
				drawText(dc, rowKeys[r][c:c+1], &lr, dtLeft|dtTop|dtSingleLine|dtNoPrefix)
				pSelectObject.Call(dc, fontSym)
				pSetTextColor.Call(dc, rgb(0x10, 0x10, 0x10))
				sr := rect{kr.Left, kr.Top + s(6), kr.Right, kr.Bottom}
				drawText(dc, cats[cur].rows[r][c], &sr, dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
			}
		}
	}

	pBitBlt.Call(wdc, 0, 0, uintptr(w), uintptr(ht), dc, 0, 0, 0x00CC0020 /*SRCCOPY*/)
	pSelectObject.Call(dc, oldBmp)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(dc)
	pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
}

func redraw() { pInvalidateRect.Call(hwnd, 0, 0) }

// 開在文字游標上方（上方放不下就放下方），水平置中對齊游標，不超出螢幕工作區
func place() {
	w, h := clientSize()
	c, ok := caretRect()
	if !ok {
		c = cursorRect()
	}
	fg, _, _ := pGetForegroundWindow.Call()
	mon, _, _ := pMonitorFromWindow.Call(fg, monitorNearest)
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	x := c.Left - w/2
	y := c.Top - h - s(8)
	if y < mi.Work.Top {
		y = c.Bottom + s(8)
	}
	if x+w > mi.Work.Right {
		x = mi.Work.Right - w
	}
	if x < mi.Work.Left {
		x = mi.Work.Left
	}
	if y+h > mi.Work.Bottom {
		y = mi.Work.Bottom - h
	}
	pSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate)
}

func visible() bool {
	v, _, _ := pIsWindowVisible.Call(hwnd)
	return v != 0
}

func show() {
	cats = loadLayout(layoutPath())
	cur = 0 // 每次都從第一個分類開始，同一個鍵永遠對應同一個符號
	place()
	pShowWindow.Call(hwnd, swShowNoActive)
	installHook()
	redraw()
}

func hide() {
	removeHook()
	pShowWindow.Call(hwnd, swHide)
}

func toggle() {
	if visible() {
		hide()
	} else {
		show()
	}
}

// 送出符號後收起鍵盤
func typeSymbol(row, col int) {
	if cur >= len(cats) {
		return
	}
	sym := cats[cur].rows[row][col]
	if sym == "" {
		return
	}
	hide()
	typeText(sym)
}

func wndProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case wmMouseActivate:
		return maNoActivate
	case wmNcHitTest:
		pt := point{loWord(lp), hiWord(lp)}
		pScreenToClient.Call(h, uintptr(unsafe.Pointer(&pt)))
		if hitTest(pt.X, pt.Y).kind == hitNone && pt.Y < s(tabBarH) {
			return htCaption // 拖曳上方空白處可移動
		}
		return htClient
	case wmMouseMove:
		ht := hitTest(loWord(lp), hiWord(lp))
		if ht != hover {
			hover = ht
			redraw()
		}
		if !tracking {
			t := trackMouseEvent{Size: uint32(unsafe.Sizeof(trackMouseEvent{})), Flags: tmeLeave, Track: h}
			pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&t)))
			tracking = true
		}
		return 0
	case wmMouseLeave:
		tracking = false
		hover = hit{kind: hitNone}
		redraw()
		return 0
	case wmLButtonDown:
		ht := hitTest(loWord(lp), hiWord(lp))
		switch ht.kind {
		case hitKey:
			typeSymbol(ht.row, ht.col)
		case hitTab:
			cur = ht.col
			redraw()
		case hitClose:
			hide()
		}
		return 0
	case wmDpiChanged:
		scale = float64(loWord(wp)) / 96
		makeFonts()
		r := (*rect)(unsafe.Pointer(lp))
		w, ht := clientSize()
		pSetWindowPos.Call(h, 0, uintptr(r.Left), uintptr(r.Top), uintptr(w), uintptr(ht), swpNoZOrder|swpNoActivate)
		redraw()
		return 0
	case wmToggle:
		toggle()
		return 0
	case wmTypeKey:
		typeSymbol(int(wp), int(lp))
		return 0
	case wmNextTab:
		if len(cats) > 0 {
			cur = (cur + 1) % len(cats)
			redraw()
		}
		return 0
	case wmHideKbd:
		hide()
		return 0
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		paint(h)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, uintptr(m), wp, lp)
	return r
}

// 錯誤記錄在 %TEMP%\symkbd.log
func logf(format string, a ...any) {
	f, err := os.OpenFile(filepath.Join(os.TempDir(), "symkbd.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, time.Now().Format("2006-01-02 15:04:05 ")+format+"\n", a...)
}

func rimeDir() string    { return filepath.Join(os.Getenv("APPDATA"), "Rime") }
func layoutPath() string { return filepath.Join(rimeDir(), "symkbd.txt") }
func signalPath() string { return filepath.Join(rimeDir(), "symkbd.signal") }
func alivePath() string  { return filepath.Join(rimeDir(), "symkbd.alive") }

// 獨占開著 symkbd.alive：輸入法打不開這個檔，就知道鍵盤正在執行
func holdAliveLock() {
	p, _ := syscall.UTF16PtrFromString(alivePath())
	_, err := syscall.CreateFile(p, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS,
		syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil { // handle 一直開著到程式結束
		logf("lock %s: %v", alivePath(), err)
	}
}

// 輸入法按 ` 時會建立 symkbd.signal；看到就刪掉它並切換鍵盤
func watchSignal() {
	_ = os.Remove(signalPath())
	for {
		time.Sleep(60 * time.Millisecond)
		if _, err := os.Stat(signalPath()); err != nil {
			continue
		}
		if os.Remove(signalPath()) == nil {
			pPostMessageW.Call(hwnd, wmToggle, 0, 0)
		}
	}
}

func main() {
	runtime.LockOSThread()
	initCOM()
	_, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(u16("Local\\BopomofoMixedSymkbd"))))
	if err == syscall.Errno(errorAlreadyExists) {
		return // 已經有一份在跑
	}
	pSetProcessDpiAwarenessContext.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 (-4)

	inst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	className := u16("BopomofoMixedSymkbd")
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  inst,
		Cursor:    cursor,
		ClassName: className,
	}
	atom, _, regErr := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	var createErr error
	hwnd, _, createErr = pCreateWindowExW.Call(wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(u16("符號鍵盤"))),
		wsPopup, 0, 0, 100, 100, 0, 0, inst, 0)
	if hwnd == 0 {
		logf("RegisterClassExW=%d (%v), CreateWindowExW failed: %v", atom, regErr, createErr)
		return
	}
	if dpi, _, _ := pGetDpiForWindow.Call(hwnd); dpi != 0 {
		scale = float64(dpi) / 96
	}
	makeFonts()
	cats = loadLayout(layoutPath())

	holdAliveLock()
	go watchSignal()
	for _, a := range os.Args[1:] {
		if a == "--accept-injected" {
			acceptInjected = true
		}
		if a == "--show" {
			pPostMessageW.Call(hwnd, wmToggle, 0, 0)
		}
	}

	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
