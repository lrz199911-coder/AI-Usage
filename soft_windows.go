//go:build windows

package main

// Win32 glue for the softgfx renderer: GDI text ops, font cache and the
// conversion of the live config into panel rows.

import (
	"math"
	"time"
	"unsafe"
)

var (
	pGdiFlush         = g32.NewProc("GdiFlush")
	pSaveDC           = g32.NewProc("SaveDC")
	pRestoreDC        = g32.NewProc("RestoreDC")
	pIntersectClipRgn = g32.NewProc("IntersectClipRect")
)

func gdiFlush() { call(pGdiFlush) }

// gdiResyncDIB drops GDI's cached copy of a DIB section after we wrote
// pixels through the bits pointer. DrawText with TRANSPARENT background
// otherwise composites onto leftover glyphs from the previous frame,
// which looks like two settings layouts stacked on top of each other
// (especially after 应用此项 triggers a second paint).
func gdiResyncDIB(dc, bmp, oldBmp uintptr) {
	if dc == 0 || bmp == 0 {
		return
	}
	gdiFlush()
	if oldBmp != 0 {
		call(pSelectObject, dc, oldBmp)
		gdiFlush()
	}
	call(pSelectObject, dc, bmp)
}

type softFontKey struct {
	px   int // quarter pixels
	bold bool
	num  bool
	gray bool
}

// softFontGray switches text to grayscale antialiasing (ANTIALIASED_QUALITY)
// while it is drawn onto translucent liquid glass: ClearType sub-pixel
// colours assume an opaque background and fringe over the OS-blurred desktop.
var softFontGray bool

var softFonts = map[softFontKey]uintptr{}

func softFont(px float64, bold, num bool) uintptr {
	k := softFontKey{int(math.Round(px * 4)), bold, num, softFontGray}
	if f := softFonts[k]; f != 0 {
		return f
	}
	if len(softFonts) > 96 {
		clearSoftFonts()
	}
	weight := uintptr(400)
	if bold {
		weight = 700
	}
	face := "Microsoft YaHei UI"
	if num {
		face = "Segoe UI"
	}
	h := int32(math.Round(px))
	if h < 6 {
		h = 6
	}
	quality := uintptr(6) // CLEARTYPE_NATURAL_QUALITY
	if k.gray {
		quality = 4 // ANTIALIASED_QUALITY
	}
	f := call(pCreateFont, uintptr(-h), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, quality, 0, uintptr(unsafe.Pointer(utf(face))))
	softFonts[k] = f
	return f
}

func clearSoftFonts() {
	for k, f := range softFonts {
		if f != 0 {
			call(pDeleteObject, f)
		}
		delete(softFonts, k)
	}
}

// drawTextOps renders text ops with GDI into dc (after all softgfx shapes).
func drawTextOps(dc uintptr, ops textList) {
	gdiFlush()
	for _, o := range ops {
		r := rect{int32(math.Round(o.X)), int32(math.Round(o.Y)), int32(math.Round(o.X + o.W)), int32(math.Round(o.Y + o.H))}
		flags := uintptr(DT_LEFT)
		switch o.Align {
		case alignCenter:
			flags = DT_CENTER
		case alignRight:
			flags = DT_RIGHT
		}
		if o.Ellipsis {
			flags |= DT_END_ELLIPSIS
		}
		col := uint32(o.R)<<16 | uint32(o.G)<<8 | uint32(o.B)
		if o.ClipY1 > o.ClipY0 {
			saved := call(pSaveDC, dc)
			call(pIntersectClipRgn, dc, 0, uintptr(int32(math.Round(o.ClipY0))), 0x7FFF, uintptr(int32(math.Round(o.ClipY1))))
			txt(dc, o.S, r, col, softFont(o.Px, o.Bold, o.Num), flags)
			call(pRestoreDC, dc, saved)
			continue
		}
		txt(dc, o.S, r, col, softFont(o.Px, o.Bold, o.Num), flags)
	}
	gdiFlush()
}

func dibBytes(bits unsafe.Pointer, w, h int) []byte {
	if bits == nil || w <= 0 || h <= 0 {
		return nil
	}
	return unsafe.Slice((*byte)(bits), w*h*4)
}

// currentPanelData converts the config into the rows shown by the panel.
func currentPanelData() panelData {
	models := overviewModels()
	n := countVisible()
	if isCompact() {
		n = len(models)
	}
	return buildPanelData(models, n, time.Now())
}
