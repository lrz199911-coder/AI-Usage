//go:build windows

package main

// Frosted glass updates the desktop sample when the popup moves. The popup
// remains visible; its previous screen locations are masked and reconstructed
// from a clean raw cache. While stationary, only unobstructed surrounding
// light can be sampled safely via GDI. Unlike WGC/DXGI background exclusion,
// this does not claim exact live pixels under a stationary opaque window.

import (
	"math"
	"runtime"
	"time"
	"unsafe"
)

var (
	frostedActive          bool
	frostedFrame           *liveImage // tinted, painted at output DPI separately from text
	frostedBase            *liveImage // blurred un-tinted desktop
	frostedLastCapture     time.Time
	frostedAmbientOriginal [4][3]float64
	frostedAmbientCurrent  [4][3]float64
	frostedAmbientReady    bool
	frostedLastAmbient     time.Time
)

func frostCaptureAt(x, y, w, h int32, masks []screenRect) bool {
	if w < 20 || h < 20 || w > 2400 || h > 1800 {
		return false
	}
	scale := liquidScaleForMotion(w, h, dpi, dragging)
	raw, sw, sh, ok := captureDownscaled(x, y, w, h, scale)
	if !ok {
		return false
	}
	// The DIB is reused. Repair our own pixels before retaining any capture.
	if len(masks) > 0 && !removeSelfFromCaptureAllowFill(raw, x, y, sw, sh, scale, masks, rawBackdrop) {
		return false
	}
	// Keep a clean owned copy for subsequent dragged windows. Reuse its capacity.
	if cap(rawBackdrop.pixels) < len(raw) {
		rawBackdrop.pixels = make([]byte, len(raw))
	}
	rawBackdrop.pixels = rawBackdrop.pixels[:len(raw)]
	copy(rawBackdrop.pixels, raw)
	rawBackdrop.x, rawBackdrop.y = x, y
	rawBackdrop.w, rawBackdrop.h, rawBackdrop.scale = sw, sh, scale
	tmp, blurred := acquireBlurScratch(len(raw))
	rad := clampInt(int(math.Round(8.0*dpi/float64(scale))), 5, 13)
	fastBlurInto(raw, tmp, blurred, sw, sh, rad)
	fastBlurInto(blurred, tmp, raw, sw, sh, rad)
	fastBlurInto(raw, tmp, blurred, sw, sh, rad)
	// Keep the blur separate from the opacity mixing slider. Slider changes
	// only re-tint pixels; they never re-capture or re-blur on every tick.
	base := make([]byte, len(blurred))
	copy(base, blurred)
	frostedBase = &liveImage{pixels: base, w: sw, h: sh, outputW: int(w), outputH: int(h),
		originX: x, originY: y, scale: scale}
	frostRetint()
	return true
}

func frostAmbientShift() [3]float64 {
	var shift [3]float64
	if !frostedAmbientReady {
		return shift
	}
	for side := 0; side < 4; side++ {
		for c := 0; c < 3; c++ {
			shift[c] += frostedAmbientCurrent[side][c] - frostedAmbientOriginal[side][c]
		}
	}
	for c := 0; c < 3; c++ {
		shift[c] = math.Max(-22, math.Min(22, shift[c]/4*0.25))
	}
	return shift
}

func frostTintFromBase(base *liveImage, out []byte) (*liveImage, bool) {
	if base == nil || len(base.pixels) < base.w*base.h*4 {
		return nil, false
	}
	n := base.w * base.h * 4
	if cap(out) < n {
		out = make([]byte, n)
	} else {
		out = out[:n]
	}
	if !frostTintPixels(base.pixels, base.w, base.h, cfg.FrostedTransmission, frostAmbientShift(), out) {
		return nil, false
	}
	return &liveImage{pixels: out, w: base.w, h: base.h, outputW: base.outputW, outputH: base.outputH,
		originX: base.originX, originY: base.originY, scale: base.scale}, true
}

func frostRetint() bool {
	base := frostedBase
	if base == nil {
		return false
	}
	var out []byte
	if frostedFrame != nil && frostedFrame.w == base.w && frostedFrame.h == base.h {
		out = frostedFrame.pixels
	}
	frame, ok := frostTintFromBase(base, out)
	if !ok {
		return false
	}
	frostedFrame = frame
	return true
}

// Before popup opens, no visible preview must enter the source image.
func prepareFrostedBackdrop() bool {
	x, y, w, h, _ := previewGeometry()
	var masks []screenRect
	if dock != 0 {
		var r rect
		if call(pGetWindowRect, dock, uintptr(unsafe.Pointer(&r))) != 0 {
			masks = append(masks, screenRect{r.L, r.T, r.R, r.B})
		}
	}
	// Reuse old clean raw regions if they are still available.
	ok := frostCaptureAt(x, y, w, h, masks)
	if ok {
		frostedLastCapture = time.Now()
		frostedAmbientReady = false
		if sample, found := sampleAmbientSides(x, y, w, h); found {
			frostedAmbientOriginal = sample
			frostedAmbientCurrent = sample
			frostedAmbientReady = true
		}
	}
	return ok
}

// Leftover synchronous capture+blur. Do not call this from WM_MOUSEMOVE
// or any other UI-critical path; the async glass-drag timer owns refresh.
func refreshFrostedBeforeMove() bool {
	if !frostedActive || !expanded || preview == 0 || settings != 0 || !dragging {
		return false
	}
	now := time.Now()
	if now.Sub(frostedLastCapture) < 45*time.Millisecond {
		return false
	}
	x, y, w, h, _ := previewGeometry()
	var r rect
	if call(pGetWindowRect, preview, uintptr(unsafe.Pointer(&r))) == 0 {
		return false
	}
	if x == r.L && y == r.T {
		return false
	}
	rememberSelfBeforeMove()
	masks := recentSelfWindows.occlusionRects(now)
	masks = append(masks, screenRect{r.L, r.T, r.R, r.B})
	if !frostCaptureAt(x, y, w, h, masks) {
		return false
	}
	frostedLastCapture = now
	return true
}

// The popup is never hidden. When the desk changes without moving the popup,
// sample exposed side strips only; fully occluded pixels cannot be obtained
// safely from GDI without compositor capture-exclusion support.
func updateFrostedAmbient() bool {
	if !frostedActive || !expanded || dragging || animating || preview == 0 || settings != 0 || frostedBase == nil {
		return false
	}
	x, y, w, h := previewScreenRect()
	sample, ok := sampleAmbientSides(x, y, w, h)
	if !ok {
		return false
	}
	if !frostedAmbientReady {
		frostedAmbientOriginal = sample
		frostedAmbientCurrent = sample
		frostedAmbientReady = true
		return false
	}
	change := false
	for i := 0; i < 4; i++ {
		for c := 0; c < 3; c++ {
			next := 0.72*frostedAmbientCurrent[i][c] + 0.28*sample[i][c]
			if math.Abs(next-frostedAmbientCurrent[i][c]) > 0.12 {
				change = true
			}
			frostedAmbientCurrent[i][c] = next
		}
	}
	if !change {
		return false
	}
	return frostRetint()
}

func paintFrostedBackground(dc uintptr, w, h int) bool {
	frame := frostedFrame
	if dragging && glassFollowFrame != nil {
		frame = glassFollowFrame
	}
	if !frostedActive || frame == nil || frame.outputW != w || frame.outputH != h || len(frame.pixels) < frame.w*frame.h*4 {
		return false
	}
	info := dibInfo{Header: dibHeader{Size: uint32(unsafe.Sizeof(dibHeader{})), Width: int32(frame.w), Height: -int32(frame.h), Planes: 1, BitCount: 32}}
	call(pSetStretchBltMode, dc, 4)
	res := call(pStretchDIBits, dc, 0, 0, uintptr(w), uintptr(h), 0, 0, uintptr(frame.w), uintptr(frame.h), uintptr(unsafe.Pointer(&frame.pixels[0])), uintptr(unsafe.Pointer(&info)), 0, SRCCOPY)
	runtime.KeepAlive(frame)
	return res != 0
}
