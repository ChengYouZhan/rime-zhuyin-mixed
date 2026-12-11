package main

import (
	"image"
	"sync"
	"time"
	"unsafe"
)

type frame struct {
	img *image.RGBA
	at  time.Time
}

type recorder struct {
	area   rect
	frames []frame
	stopCh chan struct{}
	wg     sync.WaitGroup
}

// 截取範圍：示範視窗加上上方（符號鍵盤）與下方（候選窗）的空間
func captureArea() rect {
	w := windowRect()
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	a := rect{w.L - int32(440*scale), w.T - int32(300*scale), w.R + int32(20*scale), w.B + int32(320*scale)}
	if a.L < 0 {
		a.L = 0
	}
	if a.T < 0 {
		a.T = 0
	}
	if a.R > int32(sw) {
		a.R = int32(sw)
	}
	if a.B > int32(sh) {
		a.B = int32(sh)
	}
	return a
}

func startCapture() *recorder {
	r := &recorder{area: captureArea(), stopCh: make(chan struct{})}
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		w, h := r.area.R-r.area.L, r.area.B-r.area.T
		screen, _, _ := pGetDC.Call(0)
		defer pReleaseDC.Call(0, screen)
		mem, _, _ := pCreateCompatibleDC.Call(screen)
		defer pDeleteDC.Call(mem)
		bi := struct {
			Size                     uint32
			Width, Height            int32
			Planes, BitCount         uint16
			Compression, SizeImage   uint32
			XPels, YPels, Used, Imp  uint32
			_                        [4]byte
		}{Width: w, Height: -h, Planes: 1, BitCount: 32}
		bi.Size = 40
		var bits uintptr
		bmp, _, _ := pCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
		defer pDeleteObject.Call(bmp)
		pSelectObject.Call(mem, bmp)
		n := int(w * h * 4)
		tick := time.NewTicker(80 * time.Millisecond)
		defer tick.Stop()
		for {
			pBitBlt.Call(mem, 0, 0, uintptr(w), uintptr(h), screen, uintptr(r.area.L), uintptr(r.area.T), srcCopy|captureBlt)
			src := unsafe.Slice((*byte)(unsafe.Pointer(bits)), n)
			img := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
			for i := 0; i < n; i += 4 { // BGRA → RGBA
				img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = src[i+2], src[i+1], src[i], 255
			}
			r.frames = append(r.frames, frame{img, time.Now()})
			select {
			case <-r.stopCh:
				return
			case <-tick.C:
			}
		}
	}()
	return r
}

func (r *recorder) stop() []frame {
	close(r.stopCh)
	r.wg.Wait()
	return r.frames
}
