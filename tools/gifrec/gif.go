package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"sort"
	"strings"
)

// 依顏色出現次數挑 256 色；介面截圖顏色少，效果比抖色好
func buildPalette(frames []*image.RGBA) color.Palette {
	count := map[uint32]int{}
	for _, f := range frames {
		p := f.Pix
		for i := 0; i < len(p); i += 4 {
			count[uint32(p[i])<<16|uint32(p[i+1])<<8|uint32(p[i+2])]++
		}
	}
	type kv struct {
		c uint32
		n int
	}
	all := make([]kv, 0, len(count))
	for c, n := range count {
		all = append(all, kv{c, n})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].n > all[j].n })
	pal := color.Palette{}
	for _, e := range all {
		if len(pal) == 256 {
			break
		}
		pal = append(pal, color.RGBA{uint8(e.c >> 16), uint8(e.c >> 8), uint8(e.c), 255})
	}
	return pal
}

func diffBounds(a, b *image.RGBA) image.Rectangle {
	r := image.Rectangle{}
	w, h := a.Rect.Dx(), a.Rect.Dy()
	for y := 0; y < h; y++ {
		row := y * a.Stride
		for x := 0; x < w; x++ {
			i := row + x*4
			if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

func writeGIF(path string, frames []frame, win rect) (int, int, error) {
	area := captureArea()
	// 裁切：示範視窗 ∪ 錄影中有變化的範圍
	crop := image.Rect(int(win.L-area.L), int(win.T-area.T), int(win.R-area.L), int(win.B-area.T))
	for i := 1; i < len(frames); i++ {
		crop = crop.Union(diffBounds(frames[i-1].img, frames[i].img))
	}
	pad := int(12 * scale)
	crop = crop.Inset(-pad).Intersect(frames[0].img.Rect)

	imgs := make([]*image.RGBA, len(frames))
	for i, f := range frames {
		imgs[i] = f.img.SubImage(crop).(*image.RGBA)
	}
	pal := buildPalette(imgs)
	cache := map[uint32]uint8{}
	toPaletted := func(src *image.RGBA, r image.Rectangle) *image.Paletted {
		dst := image.NewPaletted(r, pal)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				o := src.PixOffset(x, y)
				k := uint32(src.Pix[o])<<16 | uint32(src.Pix[o+1])<<8 | uint32(src.Pix[o+2])
				idx, ok := cache[k]
				if !ok {
					idx = uint8(pal.Index(color.RGBA{src.Pix[o], src.Pix[o+1], src.Pix[o+2], 255}))
					cache[k] = idx
				}
				dst.Pix[dst.PixOffset(x, y)] = idx
			}
		}
		return dst
	}

	g := &gif.GIF{LoopCount: 0}
	var prev *image.RGBA
	for i, f := range frames {
		cur := imgs[i]
		var r image.Rectangle
		if prev == nil {
			r = crop
		} else {
			r = diffBounds(prev.SubImage(crop).(*image.RGBA), cur).Add(crop.Min)
			if r.Empty() {
				// 沒變化：延長上一格
				g.Delay[len(g.Delay)-1] += int((f.at.Sub(frames[i-1].at)).Milliseconds() / 10)
				continue
			}
		}
		p := toPaletted(cur, r)
		// 以裁切後左上角為原點
		p.Rect = r.Sub(crop.Min)
		delay := 8
		if i+1 < len(frames) {
			delay = int(frames[i+1].at.Sub(f.at).Milliseconds() / 10)
		}
		g.Image = append(g.Image, p)
		g.Delay = append(g.Delay, delay)
		g.Disposal = append(g.Disposal, gif.DisposalNone)
		prev = cur
	}
	g.Config = image.Config{ColorModel: pal, Width: crop.Dx(), Height: crop.Dy()}
	g.Delay[len(g.Delay)-1] += 150 // 最後一格多停 1.5 秒再重播

	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		return 0, 0, err
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return 0, 0, err
	}
	// 檢查用：最後一格存成 PNG（放在暫存資料夾）
	if dir := os.Getenv("GIFREC_PNG"); dir != "" {
		name := strings.TrimSuffix(path[strings.LastIndexAny(path, `\/`)+1:], ".gif")
		for _, q := range []int{1, 2, 3, 4, 5, 6, 7, 8} {
			var pb bytes.Buffer
			png.Encode(&pb, imgs[(len(imgs)-1)*q/8])
			os.WriteFile(dir+"/"+name+"-"+string(rune('0'+q))+".png", pb.Bytes(), 0o644)
		}
	}
	return len(g.Image), buf.Len(), nil
}
