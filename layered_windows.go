//go:build windows

package main

// V2.2: 32-bit premultiplied-alpha rounded windows. The mask is evaluated at
// physical pixel centers and produces smooth corners without Win32 HRGN jaggies.
// The same cached source bitmap is reused during hover animation.

import (
	"math"
	"unsafe"
)

var (
	pCreateDIBSection    = g32.NewProc("CreateDIBSection")
	pUpdateLayeredWindow = u32.NewProc("UpdateLayeredWindow")
)

const (
	ulwAlpha = 0x00000002
)

type blendFunction struct {
	Op, Flags, ConstantAlpha, AlphaFormat uint8
}

type layeredSurface struct {
	dc, bitmap, previous uintptr
	bits                 unsafe.Pointer
	width, height        int
	valid                bool
}

var dockSurface, previewSurface layeredSurface
var legacyDock, legacyPreview bool

func (s *layeredSurface) dispose() {
	if s.dc != 0 {
		if s.previous != 0 {
			call(pSelectObject, s.dc, s.previous)
		}
		if s.bitmap != 0 {
			call(pDeleteObject, s.bitmap)
		}
		call(pDeleteDC, s.dc)
	}
	*s = layeredSurface{}
}

func (s *layeredSurface) ensure(width, height int) bool {
	if width <= 0 || height <= 0 || width > 9000 || height > 9000 {
		return false
	}
	if s.dc != 0 && s.width == width && s.height == height {
		return true
	}
	s.dispose()
	screen := call(pGetDC, 0)
	if screen == 0 {
		return false
	}
	dc := call(pCreateCompatibleDC, screen)
	call(pReleaseDC, 0, screen)
	if dc == 0 {
		return false
	}
	desc := dibInfo{Header: dibHeader{Size: uint32(unsafe.Sizeof(dibHeader{})), Width: int32(width), Height: -int32(height), Planes: 1, BitCount: 32}}
	var pixels unsafe.Pointer
	dib := call(pCreateDIBSection, dc, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if dib == 0 || pixels == nil {
		if dib != 0 {
			call(pDeleteObject, dib)
		}
		call(pDeleteDC, dc)
		return false
	}
	old := call(pSelectObject, dc, dib)
	s.dc, s.bitmap, s.previous, s.bits = dc, dib, old, pixels
	s.width, s.height = width, height
	s.valid = false
	return true
}

func (s *layeredSurface) draw(hwnd uintptr) {
	if s.bits == nil {
		return
	}
	bytes := unsafe.Slice((*byte)(s.bits), s.width*s.height*4)
	// Start with opaque alpha to ensure GDI and GDI+ render legibly into the DIB.
	// The final premultiplied alpha is applied only *after* all foreground text.
	for i := 3; i < len(bytes); i += 4 {
		bytes[i] = 255
	}
	paintGlassToDC(hwnd, s.dc, bytes, s.width, s.height)
	gdiFlush()
	logicalRadius := 15.5
	if hwnd == preview {
		logicalRadius = previewCornerRadius
	}
	factor := dockFactor()
	if hwnd == preview {
		factor = panelFactor()
	}
	radius := logicalRadius * dpi * factor
	if radius > float64(s.width)/2 {
		radius = float64(s.width) / 2
	}
	if radius > float64(s.height)/2 {
		radius = float64(s.height) / 2
	}
	// Translucency is limited to the plain background of the foreground
	// panel, not the whole window; dark text and color bars stay crisp.
	acrylicForeground := hwnd == preview && glassEnabled && nativeAcrylic && !liquidActive
	// Liquid glass over the OS-blurred desktop (稳定清晰 + 透光 > 0).
	var plan []uint8
	if hwnd == preview && osGlassBlurOn && !acrylicForeground {
		gdiFlush()
		plan = glassPlanAlpha(osGlassPreText, bytes, osGlassFG, s.width, s.height, osGlassPaneAlpha(cfg.FrostedTransmission))
	}
	for y := 0; y < s.height; y++ {
		for x := 0; x < s.width; x++ {
			i := (y*s.width + x) * 4
			a := int(roundedMask(x, y, s.width, s.height, radius))
			if plan != nil {
				a = (a*int(plan[y*s.width+x]) + 127) / 255
			}
			if acrylicForeground {
				contentAlpha := int(acrylicForegroundAlpha(bytes[i], bytes[i+1], bytes[i+2]))
				a = (a*contentAlpha + 127) / 255
			}
			if a == 255 {
				bytes[i+3] = 255
				continue
			}
			bytes[i] = byte((uint16(bytes[i])*uint16(a) + 127) / 255)
			bytes[i+1] = byte((uint16(bytes[i+1])*uint16(a) + 127) / 255)
			bytes[i+2] = byte((uint16(bytes[i+2])*uint16(a) + 127) / 255)
			bytes[i+3] = byte(a)
		}
	}
	s.valid = true
}

// The normal hover transition updates only the compositor alpha of the cached
// DIB. Content is redrawn only on a real data/frame/DPI change.
func presentLayered(hwnd uintptr, dirty bool) {
	if hwnd == 0 || (hwnd != dock && hwnd != preview) {
		return
	}
	// A live-mode popup is intentionally NOT a layered window. WM_PAINT
	// drives it instead; we never call UpdateLayeredWindow on this HWND.
	if hwnd == preview && previewPlain {
		if dirty {
			invalidate(preview)
		}
		return
	}
	if hwnd == preview {
		syncOSGlass()
	}
	surface := &dockSurface
	if hwnd == preview {
		surface = &previewSurface
	}
	legacy := legacyDock
	if hwnd == preview {
		legacy = legacyPreview
	}
	if legacy {
		alpha := uintptr(255)
		if hwnd == preview {
			alpha = uintptr(math.Round(255 * math.Max(0, math.Min(1, previewProgress))))
		}
		call(pSetLayeredWindowAttrs, hwnd, 0, alpha, LWA_ALPHA)
		if dirty {
			invalidate(hwnd)
		}
		return
	}
	var r rect
	if call(pGetWindowRect, hwnd, uintptr(unsafe.Pointer(&r))) == 0 {
		return
	}
	w, h := int(r.R-r.L), int(r.B-r.T)
	if !surface.ensure(w, h) {
		return
	}
	if dirty || !surface.valid {
		surface.draw(hwnd)
	}
	alpha := uint8(255)
	if hwnd == preview {
		progress := math.Max(0, math.Min(1, previewProgress))
		alpha = uint8(math.Round(255 * progress))
	}
	destination := point{r.L, r.T}
	size := point{int32(w), int32(h)}
	origin := point{0, 0}
	blend := blendFunction{0, 0, alpha, 1}
	screen := call(pGetDC, 0)
	if screen == 0 {
		return
	}
	ok := call(pUpdateLayeredWindow, hwnd, screen, uintptr(unsafe.Pointer(&destination)), uintptr(unsafe.Pointer(&size)), surface.dc, uintptr(unsafe.Pointer(&origin)), 0, uintptr(unsafe.Pointer(&blend)), ulwAlpha)
	call(pReleaseDC, 0, screen)
	if ok == 0 {
		// Unsupported drivers: fall back to ordinary layered-window painting.
		// This path is intentionally not used by default because integer regions
		// are hard-edged, but a working hover surface is better than a blank UI.
		if hwnd == dock {
			legacyDock = true
		} else {
			legacyPreview = true
		}
		call(pSetLayeredWindowAttrs, hwnd, 0, uintptr(alpha), LWA_ALPHA)
		round := s(scaledSize(32, cfg.DockSize))
		if hwnd == preview {
			round = s(int(math.Round(2 * previewCornerRadius * panelFactor())))
		}
		region := call(pCreateRoundRectRgn, 0, 0, uintptr(w+1), uintptr(h+1), uintptr(round), uintptr(round))
		if region != 0 {
			call(pSetWindowRgn, hwnd, region, 1)
		}
		invalidate(hwnd)
	}
}

func disposeLayers() {
	dockSurface.dispose()
	previewSurface.dispose()
	overlayScratch.dispose()
	invalidateGlassOverlay()
}
