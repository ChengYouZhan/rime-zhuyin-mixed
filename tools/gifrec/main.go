// gifrec：錄 README 用的示範 GIF。
//
// 開一個有大字體編輯框的視窗，在這個行程裡啟用小狼毫，用 SendInput 照腳本打字，
// 同時每 80ms 截取視窗附近的螢幕（含候選窗、符號鍵盤），最後裁切、壓縮成 GIF。
// 每按一個鍵之前都確認示範視窗在前景，不是的話立刻停止，不會打到別的程式。
//
//	go run . -out ..\..\docs
//
// 符號鍵盤的示範需要 symkbd.exe 以 --accept-injected 執行（它平常會忽略模擬按鍵）。
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type scene struct {
	name   string
	script string
}

// 腳本：一般字元直接按；{space} {enter} {tab} {esc} {down} {up} {grave} {shift}
// {c-x} = Ctrl+x，{s-x} = Shift+x，{wait} = 停 700ms，{wait:n} = 停 n ms
var scenes = []scene{
	{"mixed", "{wait:600}ji3m/4{wait}{enter}pixpin{wait}{space}ru,6wj6{wait}{enter}{c-.}{wait}{enter}" +
		"su3cl3a8{wait}{space}{wait}{enter}{c-/}{wait:1800}"},
	{"english", "{wait:600}hello{wait:400}{space}i{space}want{space}to{space}drink{space}water,{space}ok{s-/}{wait}{enter}" +
		"prog{wait:1000}{tab}{wait:900}{space}{wait:1800}"},
	{"ascii", "{wait:600}{shift}{wait:900}hel{wait:1000}{down}{wait:500}{down}{wait:800}{space}worl{wait:1000}{tab}{wait:900}.{wait:300}" +
		"{wait:1500}{shift}{wait:300}"},
	{"symkbd", "{wait:600}{grave}{wait:1300}q{wait:500}ru,6wj6{wait}{enter}{grave}{wait:900}w{wait}{enter}" +
		"3{grave}{wait:900}{grave}{wait:1300}e{wait:500}4{wait:400}{enter}{wait:1800}"},
}

var (
	hwndMain, hwndEdit uintptr
	scale              float64 = 1
)

func main() {
	out := flag.String("out", ".", "GIF 輸出資料夾")
	only := flag.String("only", "", "只錄這個場景")
	flag.Parse()
	os.MkdirAll(*out, 0o755)
	runtime.LockOSThread()
	pSetProcessDpiAwarenessContext.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2

	ready := make(chan struct{})
	createWindow()
	go func() {
		<-ready
		err := record(*out, *only)
		if err != nil {
			fmt.Println("錯誤：", err)
		}
		pPostMessageW.Call(hwndMain, wmClose, 0, 0)
	}()
	activateWeasel()
	close(ready)
	messageLoop()
}

func record(out, only string) error {
	time.Sleep(800 * time.Millisecond)
	for _, sc := range scenes {
		if only != "" && sc.name != only {
			continue
		}
		setText("")
		if err := focus(); err != nil {
			return err
		}
		time.Sleep(400 * time.Millisecond)
		rec := startCapture()
		err := play(sc.script)
		frames := rec.stop()
		if err != nil {
			return fmt.Errorf("%s：%w", sc.name, err)
		}
		path := filepath.Join(out, sc.name+".gif")
		n, size, err := writeGIF(path, frames, windowRect())
		if err != nil {
			return err
		}
		fmt.Printf("%s：%d 格，%d KB\n", path, n, size/1024)
	}
	return nil
}

func play(script string) error {
	for len(script) > 0 {
		if script[0] == '{' {
			end := strings.IndexByte(script, '}')
			tok := script[1:end]
			script = script[end+1:]
			if strings.HasPrefix(tok, "wait") {
				ms := 700
				if i := strings.IndexByte(tok, ':'); i >= 0 {
					ms, _ = strconv.Atoi(tok[i+1:])
				}
				time.Sleep(time.Duration(ms) * time.Millisecond)
				continue
			}
			if err := guard(); err != nil {
				return err
			}
			pressToken(tok)
		} else {
			if err := guard(); err != nil {
				return err
			}
			ch := script[0]
			script = script[1:]
			vk, shift := vkOf(ch)
			if shift {
				combo(vkShift, vk)
			} else {
				tap(vk)
			}
		}
		time.Sleep(110 * time.Millisecond)
	}
	return nil
}

func pressToken(tok string) {
	switch tok {
	case "space":
		tap(0x20)
	case "enter":
		tap(0x0D)
	case "tab":
		tap(0x09)
	case "esc":
		tap(0x1B)
	case "down":
		tap(0x28)
	case "up":
		tap(0x26)
	case "grave":
		tap(0xC0)
	case "shift":
		tap(vkShift)
	default:
		if len(tok) == 3 && tok[1] == '-' {
			vk, _ := vkOf(tok[2])
			mod := uint16(vkControl)
			if tok[0] == 's' {
				mod = vkShift
			}
			combo(mod, vk)
		}
	}
}

// 示範視窗不在前景就停止，避免打到別的程式
func guard() error {
	if fg, _, _ := pGetForegroundWindow.Call(); fg != hwndMain {
		return fmt.Errorf("示範視窗不在前景，已停止")
	}
	return nil
}

func vkOf(ch byte) (uint16, bool) {
	switch {
	case ch >= 'a' && ch <= 'z':
		return uint16(ch - 'a' + 'A'), false
	case ch >= 'A' && ch <= 'Z':
		return uint16(ch), true
	case ch >= '0' && ch <= '9':
		return uint16(ch), false
	}
	switch ch {
	case ',':
		return 0xBC, false
	case '.':
		return 0xBE, false
	case '/':
		return 0xBF, false
	case ';':
		return 0xBA, false
	case '-':
		return 0xBD, false
	case '\'':
		return 0xDE, false
	case '`':
		return 0xC0, false
	case ' ':
		return 0x20, false
	case '?':
		return 0xBF, true
	}
	panic("unknown key " + string(ch))
}

func setText(s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	pSendMessageW.Call(hwndEdit, wmSetText, 0, uintptr(unsafe.Pointer(p)))
}
