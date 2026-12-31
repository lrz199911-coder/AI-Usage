//go:build windows

package main

// Anti-aliased foreground and rounded glass panels, painted at physical DPI.
// Frosted mode draws a cached blurred desktop image beneath these controls.
// Live environment mode has a separate capture/ambient pipeline.

import (
	"math"
	"syscall"
	"unsafe"
)

var (
	gdip                = syscall.NewLazyDLL("gdiplus.dll")
	pGdipStartup        = gdip.NewProc("GdiplusStartup")
	pGdipShutdown       = gdip.NewProc("GdiplusShutdown")
	pGdipGraphics       = gdip.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics = gdip.NewProc("GdipDeleteGraphics")
	pGdipSetSmooth      = gdip.NewProc("GdipSetSmoothingMode")
	pGdipSetPixelOffset = gdip.NewProc("GdipSetPixelOffsetMode")
	pGdipSolidFill      = gdip.NewProc("GdipCreateSolidFill")
	pGdipDeleteBrush    = gdip.NewProc("GdipDeleteBrush")
	pGdipCreatePath     = gdip.NewProc("GdipCreatePath")
	pGdipClosePath      = gdip.NewProc("GdipClosePathFigure")
	pGdipDeletePath     = gdip.NewProc("GdipDeletePath")
	pGdipAddLine        = gdip.NewProc("GdipAddPathLineI")
	pGdipAddBezier      = gdip.NewProc("GdipAddPathBezierI")
	pGdipFillPath       = gdip.NewProc("GdipFillPath")
	pGdipFillRectangle  = gdip.NewProc("GdipFillRectangleI")
)

type gdipStartupInput struct {
	Version                  uint32
	Callback                 uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

var gdipToken uintptr

func initGlassGraphics() {
	inp := gdipStartupInput{Version: 1}
	if call(pGdipStartup, uintptr(unsafe.Pointer(&gdipToken)), uintptr(unsafe.Pointer(&inp)), 0) != 0 {
		gdipToken = 0
	}
}
func closeGlassGraphics() {
	if gdipToken != 0 {
		call(pGdipShutdown, gdipToken)
		gdipToken = 0
	}
}

// Render the requested background material before sharp controls.
// Frosted mode uses a single clean, blurred sample captured prior to opening;
// live mode uses the separate realtime ambient renderer. Stable mode paints
// the Subspace milk-white ceramic backdrop with softgfx.
func bitmapBackdrop(dc uintptr, bits []byte, w, h int) {
	if paintFrostedBackground(dc, w, h) {
		return
	}
	if paintLiveBackground(dc, w, h) {
		return
	}
	if c := wrapCanvas(bits, w, h); c != nil {
		gdiFlush()
		for i := 3; i < len(c.Pix); i += 4 {
			c.Pix[i] = 255
		}
		paintPanelBaseScaled(c, math.Max(.5, dpi*panelFactor()))
		return
	}
	bg := call(pCreateSolidBrush, rgb(0xF6F1EC))
	rr := rect{0, 0, int32(w), int32(h)}
	call(pFillRect, dc, uintptr(unsafe.Pointer(&rr)), bg)
	call(pDeleteObject, bg)
}

// Vector rounded geometry via GDI+ cubic Béziers, AA at the physical output
// resolution. Integer-point APIs avoid floating point Windows syscall ABI traps.
func glassBrush(color uint32, alpha uint8) uintptr {
	if gdipToken == 0 {
		return 0
	}
	var b uintptr
	argb := uintptr(uint32(alpha)<<24 | color&0xffffff)
	if call(pGdipSolidFill, argb, uintptr(unsafe.Pointer(&b))) != 0 {
		return 0
	}
	return b
}
func vecRound(g uintptr, x, y, w, h, r int, color uint32, alpha uint8) {
	if g == 0 || w <= 0 || h <= 0 || alpha == 0 {
		return
	}
	b := glassBrush(color, alpha)
	if b == 0 {
		return
	}
	defer call(pGdipDeleteBrush, b)
	var path uintptr
	if call(pGdipCreatePath, 0, uintptr(unsafe.Pointer(&path))) != 0 {
		return
	}
	defer call(pGdipDeletePath, path)
	left, top, right, bottom := x, y, x+w, y+h
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	if r < 1 {
		call(pGdipFillRectangle, g, b, uintptr(left), uintptr(top), uintptr(w), uintptr(h))
		return
	}
	k := int(math.Round(float64(r) * 0.552285))
	line := func(x1, y1, x2, y2 int) { call(pGdipAddLine, path, uintptr(x1), uintptr(y1), uintptr(x2), uintptr(y2)) }
	bez := func(x1, y1, x2, y2, x3, y3, x4, y4 int) {
		call(pGdipAddBezier, path, uintptr(x1), uintptr(y1), uintptr(x2), uintptr(y2), uintptr(x3), uintptr(y3), uintptr(x4), uintptr(y4))
	}
	line(left+r, top, right-r, top)
	bez(right-r, top, right-r+k, top, right, top+r-k, right, top+r)
	line(right, top+r, right, bottom-r)
	bez(right, bottom-r, right, bottom-r+k, right-r+k, bottom, right-r, bottom)
	line(right-r, bottom, left+r, bottom)
	bez(left+r, bottom, left+r-k, bottom, left, bottom-r+k, left, bottom-r)
	line(left, bottom-r, left, top+r)
	bez(left, top+r, left, top+r-k, left+r-k, top, left+r, top)
	call(pGdipClosePath, path)
	call(pGdipFillPath, g, b, path)
}
func vecRect(g uintptr, x, y, w, h int, col uint32, a uint8) {
	if g == 0 || w <= 0 || h <= 0 {
		return
	}
	b := glassBrush(col, a)
	if b != 0 {
		call(pGdipFillRectangle, g, b, uintptr(x), uintptr(y), uintptr(w), uintptr(h))
		call(pGdipDeleteBrush, b)
	}
}
func beginVector(dc uintptr) uintptr {
	if gdipToken == 0 {
		return 0
	}
	var g uintptr
	if call(pGdipGraphics, dc, uintptr(unsafe.Pointer(&g))) != 0 {
		return 0
	}
	call(pGdipSetSmooth, g, 4) // anti-aliased path edges
	call(pGdipSetPixelOffset, g, 4)
	return g
}
func endVector(g uintptr) {
	if g != 0 {
		call(pGdipDeleteGraphics, g)
	}
}

// All foreground elements are rasterized at their final physical size,
// independently of desktop DPI and of the blur/backdrop resolution.
// Painting takes place on the locked Win32 UI thread.
var paintFactor = 1.0

func scaled(v int) int { return int(math.Round(float64(v) * dpi * paintFactor)) }
func glassTxt(dc uintptr, message string, x, y, w, h int, col uint32, font uintptr, align uintptr) {
	txt(dc, message, rect{int32(scaled(x)), int32(scaled(y)), int32(scaled(x + w)), int32(scaled(y + h))}, col, font, align|DT_END_ELLIPSIS)
}

// Paint both dock and preview into a provided 32-bit DIB at physical DPI.
func paintGlassToDC(hwnd uintptr, mem uintptr, bits []byte, w, h int) {
	isPreview := hwnd == preview
	paintFactor = dockFactor()
	if isPreview {
		paintFactor = panelFactor()
	}
	if isPreview {
		bitmapBackdrop(mem, bits, w, h)
		paintPreviewForegroundToDC(mem, bits, w, h)
		return
	}
	c := wrapCanvas(bits, w, h)
	if c == nil {
		bg := call(pCreateSolidBrush, rgb(0xF6F1EC))
		rr := rect{0, 0, int32(w), int32(h)}
		call(pFillRect, mem, uintptr(unsafe.Pointer(&rr)), bg)
		call(pDeleteObject, bg)
		glassTxt(mem, "AI", 34, 3, 24, 30, 0x241E1D, fontDock, DT_CENTER)
		return
	}
	gdiFlush()
	tx := renderDock(c, dpi*paintFactor)
	drawTextOps(mem, tx)
}

// paintPreviewForegroundToDC draws only the screen-space text, icons and bars
// on top of whatever is already in mem (source-over only). Mid-drag presents
// cache this layer instead of re-rendering on every glass follow.
func paintPreviewForegroundToDC(mem uintptr, bits []byte, w, h int) {
	paintFactor = panelFactor()
	c := wrapCanvas(bits, w, h)
	if c == nil {
		return
	}
	gdiFlush()
	layer, tx := panelFG.get(currentPanelData(), w, h, dpi*paintFactor)
	c.drawImage(layer, 0, 0, 1)
	if osGlassBlurOn {
		// Remember the pre-text pixels and the foreground coverage so the
		// layered alpha plan can keep text and glass bodies opaque.
		gdiFlush()
		if len(osGlassPreText) != len(bits) {
			osGlassPreText = make([]byte, len(bits))
		}
		copy(osGlassPreText, bits)
		osGlassFG = layer
	} else {
		osGlassFG = nil
	}
	softFontGray = osGlassBlurOn
	drawTextOps(mem, tx)
	softFontGray = false
}

var panelFG panelLayerCache

func paintGlass(hwnd uintptr) {
	var ps paintStruct
	dc := call(pBeginPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	legacy := (hwnd == dock && legacyDock) || (hwnd == preview && (legacyPreview || previewPlain))
	if legacy {
		var rr rect
		call(pGetClientRect, hwnd, uintptr(unsafe.Pointer(&rr)))
		w, h := int(rr.R-rr.L), int(rr.B-rr.T)
		if w > 0 && h > 0 {
			mem := call(pCreateCompatibleDC, dc)
			desc := dibInfo{Header: dibHeader{Size: uint32(unsafe.Sizeof(dibHeader{})), Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}}
			var pixels unsafe.Pointer
			bitmap := uintptr(0)
			if mem != 0 {
				bitmap = call(pCreateDIBSection, mem, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
			}
			if mem != 0 && bitmap != 0 && pixels != nil {
				old := call(pSelectObject, mem, bitmap)
				bits := dibBytes(pixels, w, h)
				for i := 3; i < len(bits); i += 4 {
					bits[i] = 255
				}
				paintGlassToDC(hwnd, mem, bits, w, h)
				gdiFlush()
				call(pBitBlt, dc, 0, 0, uintptr(w), uintptr(h), mem, 0, 0, SRCCOPY)
				call(pSelectObject, mem, old)
			}
			if bitmap != 0 {
				call(pDeleteObject, bitmap)
			}
			if mem != 0 {
				call(pDeleteDC, mem)
			}
		}
	}
	call(pEndPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
	if !legacy {
		presentLayered(hwnd, true)
	}
}
