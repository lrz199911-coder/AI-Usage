//go:build windows

package main

// Glass drag follow: WM_MOUSEMOVE only moves the HWND. A 16ms timer
// reprojects the last clean glass frame into the new viewport and presents
// it through a cached foreground/mask, without GDI+ text redraws. A single
// worker recaptures, patches occlusions, blurs and (for liquid) refracts
// using privately owned buffers. The panel is never hidden and
// WDA_EXCLUDEFROMCAPTURE is never set.

import (
	"math"
	"time"
	"unsafe"
)

type glassTask struct {
	frosted          bool
	x, y, w, h       int32
	srcX, srcY       int32
	srcW, srcH       int32
	sw, sh, scale    int
	pad              int
	dpi              float64
	outputW, outputH int
	occlusions       []screenRect
	previous         rawCaptureFrame
}

type glassResult struct {
	frosted  bool
	base     *liveImage
	clean    rawCaptureFrame
	atX, atY int32
	okay     bool
}

var (
	glassResults        = make(chan glassResult, 1)
	frostWorkPending    bool
	glassWorkLastQueued time.Time
	glassLastMouseMove  time.Time
	glassNeedsFinal     bool
	glassFollowDirty    bool
	glassFollowFrame    *liveImage
	glassFollowScratch  []byte
	glassTintScratch    []byte
	glassOverlay        dragOverlay
	overlayScratch      layeredSurface
	lastFollowX         int32
	lastFollowY         int32
	lastFollowOK        bool
)

func onGlassDragStart() {
	if !frostedActive && !liquidActive {
		return
	}
	if liquidActive {
		dragGlassActive = true
		dragGlassDirty = false
		lastDragCaptureAt = time.Time{}
	}
	glassLastMouseMove = time.Now()
	glassNeedsFinal = true
	glassFollowDirty = true
	lastFollowOK = false
	recentSelfWindows.reset()
	rememberSelfBeforeMove()
	// Overlay rebuild is deferred to the 16 ms timer / first follow frame.
	// Doing it here blocked WM_LBUTTONDOWN (Bot-AI-10 softgfx is heavier than
	// the old GDI+ path) so a quick drag never saw WM_MOUSEMOVE.
	if dock != 0 {
		call(pSetTimer, dock, TIMER_FROST_DRAG, glassDragTimerIntervalMS(), 0)
	}
}

func onGlassDragMove() {
	if !frostedActive && !liquidActive {
		return
	}
	glassLastMouseMove = time.Now()
	glassNeedsFinal = true
	glassFollowDirty = true
}

func onGlassDragEnd() {
	if !frostedActive && !liquidActive {
		return
	}
	dragGlassActive = false
	dragGlassDirty = false
	glassLastMouseMove = time.Now()
	glassNeedsFinal = true
	glassFollowDirty = true
}

func pumpGlassDrag() {
	if preview == 0 || settings != 0 || (!frostedActive && !liquidActive) {
		return
	}
	pumpGlassResults()
	if glassFollowDirty || (dragging && !lastFollowOK) {
		if followGlassBackdrop() {
			glassFollowDirty = false
		}
	}
	now := time.Now()
	if dragging {
		enqueueGlassDrag()
		return
	}
	settled := now.Sub(glassLastMouseMove) > glassDragSettleTime
	if glassNeedsFinal && settled && !frostWorkPending {
		enqueueGlassDrag()
		if !frostWorkPending {
			// Worker could not be started; still settle the current frame.
			glassNeedsFinal = false
			presentGlassFull()
			stopGlassDragTimer()
		}
		return
	}
	if !glassNeedsFinal && !frostWorkPending && settled {
		presentGlassFull()
		stopGlassDragTimer()
	}
}

func stopGlassDragTimer() {
	glassFollowFrame = nil
	lastFollowOK = false
	if dock != 0 {
		call(pKillTimer, dock, TIMER_FROST_DRAG)
	}
}

func pumpGlassResults() {
	select {
	case result := <-glassResults:
		frostWorkPending = false
		if !result.okay || preview == 0 || settings != 0 {
			return
		}
		x, y, w, h := previewScreenRect()
		if result.base == nil || result.base.outputW != int(w) || result.base.outputH != int(h) {
			return
		}
		if !frostResultNearViewport(result.atX, result.atY, x, y, int(w), int(h)) {
			return
		}
		// Re-apply history recorded while the worker was running. A BitBlt
		// taken after the enqueue snapshot can still contain the moving panel.
		if result.clean.w > 0 && !revalidateCapturedRaw(result.clean.pixels, result.clean.x, result.clean.y,
			result.clean.w, result.clean.h, result.clean.scale, currentOcclusionMasks(time.Now()), rawBackdrop) {
			return
		}
		if result.frosted && frostedActive {
			rawBackdrop = result.clean
			frostedBase = result.base
			frostRetint()
		} else if !result.frosted && liquidActive {
			rawBackdrop = result.clean
			initialLiveFrame = result.base
			liveLatest.Store(result.base)
			lastBackdropKey = backdropCacheKey{x: x, y: y, w: w, h: h, dpi: dpi}
			lastBackdropAt = time.Now()
		} else {
			return
		}
		if dragging {
			glassFollowDirty = true
		} else {
			glassNeedsFinal = false
			presentGlassFull()
		}
	default:
	}
}

func currentCapturedGlass() *liveImage {
	if frostedActive {
		return frostedBase
	}
	if liquidActive {
		if initialLiveFrame != nil {
			return initialLiveFrame
		}
		return liveLatest.Load()
	}
	return nil
}

func followGlassBackdrop() bool {
	if !expanded || preview == 0 || settings != 0 || (!frostedActive && !liquidActive) {
		return false
	}
	src := currentCapturedGlass()
	ox, oy, scale, ok := liveImageOrigin(src)
	if !ok {
		return false
	}
	x, y, w, h := previewScreenRect()
	if src.outputW != int(w) || src.outputH != int(h) {
		return false
	}
	if lastFollowOK && x == lastFollowX && y == lastFollowY && glassFollowFrame != nil {
		return presentGlassFast(int(w), int(h))
	}
	n := src.w * src.h * 4
	if cap(glassFollowScratch) < n {
		glassFollowScratch = make([]byte, n)
	} else {
		glassFollowScratch = glassFollowScratch[:n]
	}
	if !reprojectBackdrop(src.pixels, ox, oy, src.w, src.h, scale, rawBackdrop,
		x, y, src.w, src.h, scale, glassFollowScratch) {
		return false
	}
	shifted := &liveImage{pixels: glassFollowScratch, w: src.w, h: src.h,
		outputW: src.outputW, outputH: src.outputH, originX: x, originY: y, scale: scale}
	if frostedActive {
		if cap(glassTintScratch) < n {
			glassTintScratch = make([]byte, n)
		} else {
			glassTintScratch = glassTintScratch[:n]
		}
		tinted, ok := frostTintFromBase(shifted, glassTintScratch)
		if !ok {
			return false
		}
		// Keep a private copy so later retints of frostedBase cannot alias this buffer.
		glassFollowFrame = cloneLiveImage(tinted)
	} else {
		glassFollowFrame = cloneLiveImage(shifted)
	}
	lastFollowX, lastFollowY, lastFollowOK = x, y, true
	return presentGlassFast(int(w), int(h))
}

func enqueueGlassDrag() {
	if !expanded || preview == 0 || settings != 0 || frostWorkPending {
		return
	}
	if !frostedActive && !liquidActive {
		return
	}
	now := time.Now()
	if !frostCaptureDue(now.Sub(glassWorkLastQueued), glassDragCaptureGap, frostWorkPending) {
		return
	}
	if !dragging && !glassNeedsFinal {
		return
	}
	x, y, w, h := previewScreenRect()
	if w < 20 || h < 20 || w > 2400 || h > 1800 {
		return
	}
	draggingNow := dragging
	scale := liquidScaleForMotion(w, h, dpi, draggingNow)
	pad := 0
	srcX, srcY, srcW, srcH := x, y, w, h
	if liquidActive && !frostedActive {
		pad = clampInt(int(math.Round(16*dpi)), 12, 40)
		srcW, srcH = w+int32(2*pad), h+int32(2*pad)
		srcX, srcY = x-int32(pad), y-int32(pad)
	} else if scale < 4 {
		scale = 4
	}
	sw, sh := liquidDownsize(srcW, srcH, scale)
	if sw < 1 || sh < 1 {
		return
	}
	mask := currentOcclusionMasks(now)
	task := glassTask{
		frosted: frostedActive, x: x, y: y, w: w, h: h,
		srcX: srcX, srcY: srcY, srcW: srcW, srcH: srcH,
		sw: sw, sh: sh, scale: scale, pad: pad, dpi: dpi,
		outputW: int(w), outputH: int(h),
		occlusions: mask, previous: cloneRawCapture(rawBackdrop),
	}
	frostWorkPending = true
	glassWorkLastQueued = now
	goSafe("glassBuildOffThread", func() {
		res := glassResult{frosted: task.frosted, atX: task.x, atY: task.y}
		defer func() { glassResults <- res }()
		res = glassBuildOffThread(task)
	})
}

func glassBuildOffThread(task glassTask) glassResult {
	result := glassResult{frosted: task.frosted, atX: task.x, atY: task.y}
	raw, sw, sh, ok := captureDownscaledOwned(task.srcX, task.srcY, task.srcW, task.srcH, task.scale)
	if !ok || sw != task.sw || sh != task.sh || len(raw) < sw*sh*4 {
		return result
	}
	if len(task.occlusions) > 0 && !removeSelfFromCapture(raw, task.srcX, task.srcY,
		sw, sh, task.scale, task.occlusions, task.previous) {
		return result
	}
	result.clean = rawCaptureFrame{x: task.srcX, y: task.srcY, w: sw, h: sh,
		scale: task.scale, pixels: append([]byte(nil), raw...)}
	n := len(raw)
	tmp, blurred := make([]byte, n), make([]byte, n)
	if task.frosted {
		rad := clampInt(int(math.Round(8.0*task.dpi/float64(task.scale))), 5, 11)
		fastBlurInto(raw, tmp, blurred, sw, sh, rad)
		fastBlurInto(blurred, tmp, raw, sw, sh, rad)
		fastBlurInto(raw, tmp, blurred, sw, sh, rad)
		base := append([]byte(nil), blurred...)
		result.base = &liveImage{pixels: base, w: sw, h: sh,
			outputW: task.outputW, outputH: task.outputH,
			originX: task.x, originY: task.y, scale: task.scale}
		result.okay = true
		return result
	}
	fastBlurInto(raw, tmp, blurred, sw, sh, clampInt(int(math.Round(3.4*task.dpi)), 4, 8))
	pw, ph := liquidDownsize(task.w, task.h, task.scale)
	if pw < 1 || ph < 1 {
		return result
	}
	out := make([]byte, pw*ph*4)
	padScaled := 0
	if task.scale > 0 {
		padScaled = task.pad / task.scale
	}
	if !renderLiquidGlass(blurred, sw, sh, padScaled, pw, ph, task.dpi, task.scale, out) {
		return result
	}
	result.base = &liveImage{pixels: out, w: pw, h: ph,
		outputW: task.outputW, outputH: task.outputH,
		originX: task.x, originY: task.y, scale: task.scale}
	result.okay = true
	return result
}

func currentOcclusionMasks(now time.Time) []screenRect {
	mask := recentSelfWindows.occlusionRects(now)
	var bounds rect
	if preview != 0 && call(pGetWindowRect, preview, uintptr(unsafe.Pointer(&bounds))) != 0 {
		mask = append(mask, screenRect{bounds.L, bounds.T, bounds.R, bounds.B})
	}
	if dock != 0 && call(pGetWindowRect, dock, uintptr(unsafe.Pointer(&bounds))) != 0 {
		mask = append(mask, screenRect{bounds.L, bounds.T, bounds.R, bounds.B})
	}
	return mask
}

func previewRadiusForOverlay(w, h int) float64 {
	return previewMaskRadius(w, h, dpi, panelFactor())
}

func rebuildGlassOverlay(w, h int) bool {
	if w < 8 || h < 8 || w > 9000 || h > 9000 {
		return false
	}
	if !overlayScratch.ensure(w, h) {
		return false
	}
	bytes := unsafe.Slice((*byte)(overlayScratch.bits), w*h*4)
	fill := func(v byte) {
		for i := 0; i < len(bytes); i += 4 {
			bytes[i], bytes[i+1], bytes[i+2], bytes[i+3] = v, v, v, 255
		}
	}
	fill(0)
	paintPreviewForegroundToDC(overlayScratch.dc, bytes, w, h)
	gdiFlush()
	overBlack := append([]byte(nil), bytes...)
	fill(255)
	paintPreviewForegroundToDC(overlayScratch.dc, bytes, w, h)
	gdiFlush()
	overWhite := append([]byte(nil), bytes...)
	fg := make([]byte, w*h*4)
	if !extractForegroundAlpha(overBlack, overWhite, fg) {
		return false
	}
	mask := make([]byte, w*h)
	if !fillRoundedMask(mask, w, h, previewRadiusForOverlay(w, h)) {
		return false
	}
	glassOverlay = dragOverlay{fg: fg, mask: mask, w: w, h: h}
	return glassOverlay.validFor(w, h)
}

func rebuildGlassOverlayFromPreview() {
	if preview == 0 {
		return
	}
	_, _, w, h := previewScreenRect()
	if int(w) == glassOverlay.w && int(h) == glassOverlay.h && glassOverlay.validFor(int(w), int(h)) {
		return
	}
	rebuildGlassOverlay(int(w), int(h))
}

func presentGlassFast(w, h int) bool {
	if preview == 0 || w < 1 || h < 1 {
		return false
	}
	frame := glassFollowFrame
	if frame == nil {
		if frostedActive {
			frame = frostedFrame
		} else {
			frame = liveLatest.Load()
		}
	}
	if frame == nil || frame.outputW != w || frame.outputH != h || len(frame.pixels) < frame.w*frame.h*4 {
		return false
	}
	if !glassOverlay.validFor(w, h) && !rebuildGlassOverlay(w, h) {
		return false
	}
	if previewPlain {
		return presentGlassFastPlain(frame, w, h)
	}
	if !previewSurface.ensure(w, h) {
		return false
	}
	info := dibInfo{Header: dibHeader{Size: uint32(unsafe.Sizeof(dibHeader{})), Width: int32(frame.w), Height: -int32(frame.h), Planes: 1, BitCount: 32}}
	call(pSetStretchBltMode, previewSurface.dc, stretchColorOnColor)
	if call(pStretchDIBits, previewSurface.dc, 0, 0, uintptr(w), uintptr(h), 0, 0, uintptr(frame.w), uintptr(frame.h),
		uintptr(unsafe.Pointer(&frame.pixels[0])), uintptr(unsafe.Pointer(&info)), 0, SRCCOPY) == 0 {
		return false
	}
	bits := unsafe.Slice((*byte)(previewSurface.bits), w*h*4)
	if !compositeDragFrame(bits, glassOverlay.fg, glassOverlay.mask, bits, w, h, true) {
		return false
	}
	previewSurface.valid = true
	return updatePreviewLayered(w, h)
}

func presentGlassFastPlain(frame *liveImage, w, h int) bool {
	if !previewSurface.ensure(w, h) {
		return false
	}
	info := dibInfo{Header: dibHeader{Size: uint32(unsafe.Sizeof(dibHeader{})), Width: int32(frame.w), Height: -int32(frame.h), Planes: 1, BitCount: 32}}
	call(pSetStretchBltMode, previewSurface.dc, stretchColorOnColor)
	if call(pStretchDIBits, previewSurface.dc, 0, 0, uintptr(w), uintptr(h), 0, 0, uintptr(frame.w), uintptr(frame.h),
		uintptr(unsafe.Pointer(&frame.pixels[0])), uintptr(unsafe.Pointer(&info)), 0, SRCCOPY) == 0 {
		return false
	}
	bits := unsafe.Slice((*byte)(previewSurface.bits), w*h*4)
	// Plain HWND is clipped by SetWindowRgn; skip the per-pixel mask to keep RGB unpremultiplied.
	if !compositeDragFrame(bits, glassOverlay.fg, nil, bits, w, h, false) {
		return false
	}
	dc := call(pGetDC, preview)
	if dc == 0 {
		return false
	}
	ok := call(pBitBlt, dc, 0, 0, uintptr(w), uintptr(h), previewSurface.dc, 0, 0, SRCCOPY)
	call(pReleaseDC, preview, dc)
	return ok != 0
}

func updatePreviewLayered(w, h int) bool {
	var r rect
	if call(pGetWindowRect, preview, uintptr(unsafe.Pointer(&r))) == 0 {
		return false
	}
	progress := math.Max(0, math.Min(1, previewProgress))
	alpha := uint8(math.Round(255 * progress))
	destination := point{r.L, r.T}
	size := point{int32(w), int32(h)}
	origin := point{0, 0}
	blend := blendFunction{0, 0, alpha, 1}
	screen := call(pGetDC, 0)
	if screen == 0 {
		return false
	}
	ok := call(pUpdateLayeredWindow, preview, screen, uintptr(unsafe.Pointer(&destination)), uintptr(unsafe.Pointer(&size)),
		previewSurface.dc, uintptr(unsafe.Pointer(&origin)), 0, uintptr(unsafe.Pointer(&blend)), ulwAlpha)
	call(pReleaseDC, 0, screen)
	return ok != 0
}

func presentGlassFull() {
	if preview == 0 {
		return
	}
	glassFollowFrame = nil
	if previewPlain {
		invalidate(preview)
		call(pUpdateWindow, preview)
		return
	}
	presentLayered(preview, true)
}

func invalidateGlassOverlay() { glassOverlay.reset() }
