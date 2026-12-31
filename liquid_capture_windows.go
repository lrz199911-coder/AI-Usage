//go:build windows

package main

// High-DPI environment-responsive refraction with safe drag reprojection.
// Initial background is captured before the popup becomes visible. Drag updates
// reproject its saved underlying pixels into the moving viewport and sample
// only newly exposed desktop areas, avoiding self-capture and visible-window
// exclusion. The panel is NEVER hidden during dragging. Capture uses reused
// DIBs, reduced-resolution blur and bounded refresh rate; foreground text is
// always painted at full physical monitor DPI.
// All pixels remain in RAM and are never transmitted or saved to disk.

import (
	"math"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"
)

var (
	pGetDC                = u32.NewProc("GetDC")
	pReleaseDC            = u32.NewProc("ReleaseDC")
	pGetDIBits            = g32.NewProc("GetDIBits")
	pStretchDIBits        = g32.NewProc("StretchDIBits")
	pStretchBlt           = g32.NewProc("StretchBlt")
	pSetStretchBltMode    = g32.NewProc("SetStretchBltMode")
	liquidSupported       bool
	liquidActive          bool
	captureThrough        bool // deliberately false: excluded windows have vanished on some desktops
	dragGlassActive       bool
	dragGlassDirty        bool
	liveUpdateBusy        atomic.Bool
	liveLatest            atomic.Pointer[liveImage]
	initialLiveFrame      *liveImage    // UI-thread only: latest frosted snapshot
	ambientAtOpen         [4][3]float64 // left, right, top, bottom
	ambientFiltered       [4][3]float64
	ambientTarget         [4][3]float64
	ambientDrawn          [4][3]float64
	ambientAvailable      bool
	lastBackdropKey       backdropCacheKey
	lastBackdropAt        time.Time
	capturePool           captureScratch
	ambientPoolVertical   captureScratch
	ambientPoolHorizontal captureScratch
	ambientPix            [2][]byte
	ambientPixIdx         int
	liveOut               pixelRing
	rawBackdrop           rawCaptureFrame
	lastDragCaptureAt     time.Time
	// DWM presents frames asynchronously; mask the positions shown over the
	// last 280ms rather than trusting one logical GetWindowRect result.
	recentSelfWindows ghostHistory
)

type captureRequest struct {
	x, y, w, h int32 // physical output position and dimensions
	dpi        float64
}
type dibHeader struct {
	Size                         uint32
	Width, Height                int32
	Planes, BitCount             uint16
	Compression, SizeImage       uint32
	XPelsPerMeter, YPelsPerMeter int32
	ClrUsed, ClrImportant        uint32
}
type dibInfo struct {
	Header dibHeader
	Colors [1]uint32
}

// Reusable 32-bit DIB so capture and ambient sampling do not allocate
// GDI bitmaps on every tick.
type captureScratch struct {
	dc, bitmap, previous uintptr
	bits                 unsafe.Pointer
	width, height        int
}

func (s *captureScratch) dispose() {
	if s.dc != 0 {
		if s.previous != 0 {
			call(pSelectObject, s.dc, s.previous)
		}
		if s.bitmap != 0 {
			call(pDeleteObject, s.bitmap)
		}
		call(pDeleteDC, s.dc)
	}
	*s = captureScratch{}
}

func (s *captureScratch) ensure(width, height int) bool {
	if width <= 0 || height <= 0 || width*height > 1200000 {
		return false
	}
	if s.dc != 0 && s.width == width && s.height == height && s.bits != nil {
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
	return true
}

func (s *captureScratch) pixels() []byte {
	if s.bits == nil || s.width < 1 || s.height < 1 {
		return nil
	}
	return unsafe.Slice((*byte)(s.bits), s.width*s.height*4)
}

// Do not call SetWindowDisplayAffinity: earlier versions disappeared or
// behaved differently in screen-recording / remote-desktop paths.
func ensureCaptureThrough() bool { return false }

func previewScreenRect() (x, y, w, h int32) {
	if preview != 0 {
		var r rect
		if call(pGetWindowRect, preview, uintptr(unsafe.Pointer(&r))) != 0 && r.R > r.L && r.B > r.T {
			return r.L, r.T, r.R - r.L, r.B - r.T
		}
	}
	x, y, w, h, _ = previewGeometry()
	return
}

func resetAmbientFromSides(x, y, w, h int32) {
	if sides, ok := sampleAmbientSides(x, y, w, h); ok {
		ambientAtOpen, ambientAvailable = sides, true
		ambientFiltered = sides
		ambientTarget = sides
		ambientDrawn = sides
		return
	}
	if !ambientAvailable {
		ambientAtOpen, ambientFiltered, ambientTarget, ambientDrawn = [4][3]float64{}, [4][3]float64{}, [4][3]float64{}, [4][3]float64{}
	}
}

// Intentionally a no-op on the mouse-move path. Capture, blur and refraction
// used to run here (throttled to 90ms) and stalled pointer follow. The 16ms
// glass-drag timer reprojects the last frame and the worker recaptures
// asynchronously instead. Keep this stub so older call sites stay safe.
func refreshProjectedBackdropBeforeMove() bool { return false }

// Record currently displayed popup and dock geometry before every drag
// reposition, even when the expensive backdrop refresh is throttled.
func rememberSelfBeforeMove() {
	if preview == 0 || !expanded {
		return
	}
	now := time.Now()
	for _, hwnd := range []uintptr{preview, dock} {
		if hwnd == 0 {
			continue
		}
		var r rect
		if call(pGetWindowRect, hwnd, uintptr(unsafe.Pointer(&r))) != 0 {
			recentSelfWindows.add(screenRect{r.L, r.T, r.R, r.B}, now)
		}
	}
	// Also record the destination implied by the just-updated config. This is
	// only arithmetic — no extra capture or present — and closes the one-event
	// lag where SetWindowPos had not yet been reflected in GetWindowRect.
	rememberSelfDestination()
}

// rememberSelfDestination records the target dock and preview rectangles from
// current layout. It is cheap enough for WM_MOUSEMOVE (no GDI, no BitBlt).
func rememberSelfDestination() {
	if preview == 0 || !expanded {
		return
	}
	now := time.Now()
	x, y, w, h, _ := previewGeometry()
	if w > 0 && h > 0 {
		recentSelfWindows.add(screenRect{x, y, x + w, y + h}, now)
	}
	dx, dy, dw, dh := dockGeometry()
	if dw > 0 && dh > 0 {
		recentSelfWindows.add(screenRect{dx, dy, dx + dw, dy + dh}, now)
	}
}

func startDragLiveBackdrop() { onGlassDragStart() }
func stopDragLiveBackdrop()  { onGlassDragEnd() }

// Idle refresh is a cheap ambient-sampling and smooth-tint path. The
// occluded desktop is not available for genuine per-pixel recapture without
// compositor support, so never try screenshotting a visible preview.
func pumpIdleLiveBackdrop() bool { return false }

// Capture the desktop while the popup is hidden; no exclusion is required.
func prepareVisibleLiveBackdrop() bool {
	x, y, w, h, _ := previewGeometry()
	key := backdropCacheKey{x: x, y: y, w: w, h: h, dpi: dpi}
	now := time.Now()
	reuse := initialLiveFrame != nil && !shouldRefreshLiveBackdrop(
		initialLiveFrame != nil,
		backdropGeometryChanged(lastBackdropKey, key),
		false,
		captureThrough,
		now.Sub(lastBackdropAt),
		backdropMinRecapture,
	)
	if reuse {
		liveLatest.Store(initialLiveFrame)
		resetAmbientFromSides(x, y, w, h)
		return true
	}
	// The dock is already on screen at first hover. Exclude its colored
	// pixels from the padded capture so the glass never grows a blue rim.
	var dockOcclusions []screenRect
	if dock != 0 {
		var dr rect
		if call(pGetWindowRect, dock, uintptr(unsafe.Pointer(&dr))) != 0 {
			dockOcclusions = append(dockOcclusions, screenRect{dr.L, dr.T, dr.R, dr.B})
		}
	}
	frame, ok := buildLiveImageAt(captureRequest{x: x, y: y, w: w, h: h, dpi: dpi}, dockOcclusions)
	if !ok {
		if initialLiveFrame != nil {
			liveLatest.Store(initialLiveFrame)
			return true
		}
		liveLatest.Store(nil)
		ambientAvailable = false
		return false
	}
	initialLiveFrame = frame
	liveLatest.Store(frame)
	lastBackdropKey = key
	lastBackdropAt = now
	resetAmbientFromSides(x, y, w, h)
	return true
}

// Four side strips around the popup enable a directional illumination shift
// without ever capturing the visible window. Each side is a single BitBlt
// into a reused DIB — GetPixel is avoided because it stalls the UI thread.
func sampleAmbientSides(x, y, w, h int32) ([4][3]float64, bool) {
	var colors [4][3]float64
	var counts [4]int
	screen := call(pGetDC, 0)
	if screen == 0 {
		return colors, false
	}
	defer call(pReleaseDC, 0, screen)
	bounds := activeMonitorRect()
	dx, dy, dw, dh := dockGeometry()
	isDock := func(px, py int32) bool { return px >= dx && px < dx+dw && py >= dy && py < dy+dh }
	isPopup := func(px, py int32) bool { return px >= x && px < x+w && py >= y && py < y+h }
	valid := func(px, py int32) bool {
		if px < bounds.L || px >= bounds.R || py < bounds.T || py >= bounds.B {
			return false
		}
		if isDock(px, py) || isPopup(px, py) {
			return false
		}
		return true
	}

	const thick, gap int32 = 8, 8
	type strip struct{ sx, sy, sw, sh int32 }
	strips := [4]strip{
		{x - gap - thick, y, thick, h},
		{x + w + gap, y, thick, h},
		{x, y - gap - thick, w, thick},
		{x, y + h + gap, w, thick},
	}
	clip := func(s strip) strip {
		if s.sx < bounds.L {
			s.sw -= bounds.L - s.sx
			s.sx = bounds.L
		}
		if s.sy < bounds.T {
			s.sh -= bounds.T - s.sy
			s.sy = bounds.T
		}
		if s.sx+s.sw > bounds.R {
			s.sw = bounds.R - s.sx
		}
		if s.sy+s.sh > bounds.B {
			s.sh = bounds.B - s.sy
		}
		if s.sw < 1 {
			s.sw = 0
		}
		if s.sh < 1 {
			s.sh = 0
		}
		return s
	}

	for side := 0; side < 4; side++ {
		s := clip(strips[side])
		if s.sw < 1 || s.sh < 1 {
			continue
		}
		pool := &ambientPoolVertical
		if side >= 2 {
			pool = &ambientPoolHorizontal
		}
		// Reusable DIB dimensions must fit both long vertical strips and
		// wide horizontal strips; a one-row DIB silently truncated tall samples.
		if !pool.ensure(int(s.sw), int(s.sh)) {
			continue
		}
		if call(pBitBlt, pool.dc, 0, 0, uintptr(s.sw), uintptr(s.sh), screen, uintptr(s.sx), uintptr(s.sy), SRCCOPY) == 0 {
			continue
		}
		avg, n := averageBGRAAsRGB(pool.pixels(), pool.width, int(s.sw), int(s.sh), s.sx, s.sy, valid)
		if n == 0 {
			continue
		}
		colors[side] = avg
		counts[side] = n
	}
	return fillMissingAmbientSides(colors, counts)
}

// One inexpensive strip sample, independent of mouse motion.
func sampleLiveAmbientTarget() bool {
	if preview == 0 || initialLiveFrame == nil {
		return false
	}
	var r rect
	if call(pGetWindowRect, preview, uintptr(unsafe.Pointer(&r))) == 0 {
		return false
	}
	current, ok := sampleAmbientSides(r.L, r.T, r.R-r.L, r.B-r.T)
	if !ok {
		return false
	}
	if !ambientAvailable {
		ambientAtOpen = current
		ambientFiltered = current
		ambientDrawn = current
		ambientAvailable = true
	}
	ambientTarget = current
	return true
}

func nextAmbientBuffer(n int) []byte {
	ambientPixIdx ^= 1
	if cap(ambientPix[ambientPixIdx]) < n {
		ambientPix[ambientPixIdx] = make([]byte, n)
	}
	return ambientPix[ambientPixIdx][:n]
}

// Smoothly blend each corner's illumination at ~30fps, then redraw only when
// visible values have materially changed. The foreground remains full DPI.
func animateLiveAmbientFrame() bool {
	if preview == 0 || initialLiveFrame == nil || !ambientAvailable {
		return false
	}
	var largest float64
	for side := 0; side < 4; side++ {
		for c := 0; c < 3; c++ {
			ambientFiltered[side][c] = smoothAmbientChannel(ambientFiltered[side][c], ambientTarget[side][c], ambientSmoothFraction)
			d := math.Abs(ambientFiltered[side][c] - ambientDrawn[side][c])
			if d > largest {
				largest = d
			}
		}
	}
	if !ambientNeedsRedraw(largest, ambientRedrawMinDelta) {
		return false
	}
	base := initialLiveFrame
	out := nextAmbientBuffer(len(base.pixels))
	var delta [4][3]float64
	for side := 0; side < 4; side++ {
		for c := 0; c < 3; c++ {
			delta[side][c] = ambientDeltaClamp((ambientFiltered[side][c] - ambientAtOpen[side][c]) * .80)
		}
	}
	applyAmbientShift(base.pixels, base.w, base.h, delta, out)
	ambientDrawn = ambientFiltered
	liveLatest.Store(&liveImage{pixels: out, w: base.w, h: base.h, outputW: base.outputW, outputH: base.outputH,
		originX: base.originX, originY: base.originY, scale: base.scale})
	return true
}

func stopLiveLiquid() {
	capturePool.dispose()
	ambientPoolVertical.dispose()
	ambientPoolHorizontal.dispose()
	rawBackdrop = rawCaptureFrame{}
	recentSelfWindows.reset()
}

// Captures directly into a downscaled DIB via StretchBlt (COLORONCOLOR).
// This reduces the blur/refraction work by 4–9x at the same DPI and reuses
// the destination bitmap so opening the panel does not allocate GDI objects.
func captureDownscaled(x, y, srcW, srcH int32, scale int) ([]byte, int, int, bool) {
	w, h := liquidDownsize(srcW, srcH, scale)
	if srcW < 1 || srcH < 1 || w*h > 1200000 {
		return nil, 0, 0, false
	}
	if !capturePool.ensure(w, h) {
		return nil, 0, 0, false
	}
	screen := call(pGetDC, 0)
	if screen == 0 {
		return nil, 0, 0, false
	}
	defer call(pReleaseDC, 0, screen)
	call(pSetStretchBltMode, capturePool.dc, stretchColorOnColor)
	ok := call(pStretchBlt, capturePool.dc, 0, 0, uintptr(w), uintptr(h), screen,
		uintptr(x), uintptr(y), uintptr(srcW), uintptr(srcH), SRCCOPY)
	if ok == 0 {
		return nil, 0, 0, false
	}
	pixels := capturePool.pixels()
	if len(pixels) < w*h*4 {
		return nil, 0, 0, false
	}
	var maxChannel byte
	step := 256
	if step > len(pixels) {
		step = 4
	}
	for i := 0; i < len(pixels); i += step {
		if pixels[i] > maxChannel {
			maxChannel = pixels[i]
		}
	}
	if maxChannel < 3 {
		return nil, 0, 0, false
	}
	return pixels, w, h, true
}

// Fast, separable 2-pass blur at downsampled resolution.

// captureDownscaledOwned is safe to call from a worker goroutine: it creates
// and releases its own DCs/DIB on the same OS thread and never touches the
// UI-thread capturePool, HWNDs, or shared scratch buffers.
func captureDownscaledOwned(x, y, srcW, srcH int32, scale int) ([]byte, int, int, bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w, h := liquidDownsize(srcW, srcH, scale)
	if srcW < 1 || srcH < 1 || w < 1 || h < 1 || w*h > 1200000 {
		return nil, 0, 0, false
	}
	var pool captureScratch
	if !pool.ensure(w, h) {
		return nil, 0, 0, false
	}
	defer pool.dispose()
	screen := call(pGetDC, 0)
	if screen == 0 {
		return nil, 0, 0, false
	}
	defer call(pReleaseDC, 0, screen)
	call(pSetStretchBltMode, pool.dc, stretchColorOnColor)
	ok := call(pStretchBlt, pool.dc, 0, 0, uintptr(w), uintptr(h), screen,
		uintptr(x), uintptr(y), uintptr(srcW), uintptr(srcH), SRCCOPY)
	if ok == 0 {
		return nil, 0, 0, false
	}
	src := pool.pixels()
	if len(src) < w*h*4 {
		return nil, 0, 0, false
	}
	var maxChannel byte
	step := 256
	if step > len(src) {
		step = 4
	}
	for i := 0; i < len(src); i += step {
		if src[i] > maxChannel {
			maxChannel = src[i]
		}
	}
	if maxChannel < 3 {
		return nil, 0, 0, false
	}
	return append([]byte(nil), src...), w, h, true
}

func buildLiveImage(req captureRequest) (*liveImage, bool) { return buildLiveImageAt(req, nil) }

func buildLiveImageAt(req captureRequest, occlusions []screenRect) (*liveImage, bool) {
	if req.w < 1 || req.h < 1 || req.w > 2400 || req.h > 1800 {
		return nil, false
	}
	scale := liquidScaleForMotion(req.w, req.h, req.dpi, dragGlassActive)
	pad := clampInt(int(math.Round(16*req.dpi)), 12, 40)
	srcW, srcH := req.w+int32(2*pad), req.h+int32(2*pad)
	srcX, srcY := req.x-int32(pad), req.y-int32(pad)
	raw, sw, sh, ok := captureDownscaled(srcX, srcY, srcW, srcH, scale)
	if !ok {
		return nil, false
	}
	// Never feed screen pixels from any recently presented instance of our
	// own window into the blur. DWM can lag several cursor/move events.
	// If the old clean background cannot cover an occluded spot, reconstruct
	// it from neighboring clean screen pixels. Otherwise keep the previous
	// frame instead of publishing a self-capture feedback loop.
	if len(occlusions) > 0 && !removeSelfFromCaptureAllowFill(raw, srcX, srcY, sw, sh, scale, occlusions, rawBackdrop) {
		return nil, false
	}
	// DIB memory is reused; keep an owned raw copy for the next drag position.
	if cap(rawBackdrop.pixels) < len(raw) {
		rawBackdrop.pixels = make([]byte, len(raw))
	}
	rawBackdrop.pixels = rawBackdrop.pixels[:len(raw)]
	copy(rawBackdrop.pixels, raw)
	rawBackdrop.x, rawBackdrop.y, rawBackdrop.w, rawBackdrop.h, rawBackdrop.scale = srcX, srcY, sw, sh, scale
	tmp, blurred := acquireBlurScratch(len(raw))
	fastBlurInto(raw, tmp, blurred, sw, sh, clampInt(int(math.Round(3.4*req.dpi)), 4, 8))
	w, h := liquidDownsize(req.w, req.h, scale)
	padScaled := pad / scale
	if w < 1 || h < 1 {
		return nil, false
	}
	out := liveOut.back(w * h * 4)
	if !renderLiquidGlass(blurred, sw, sh, padScaled, w, h, req.dpi, scale, out) {
		return nil, false
	}
	runtime.KeepAlive(raw)
	liveOut.commit()
	return &liveImage{pixels: out, w: w, h: h, outputW: int(req.w), outputH: int(req.h),
		originX: req.x, originY: req.y, scale: scale}, true
}

func paintLiveBackground(dc uintptr, w, h int) bool {
	if !liquidActive {
		return false
	}
	frame := liveLatest.Load()
	if dragging && glassFollowFrame != nil {
		frame = glassFollowFrame
	}
	if frame == nil || frame.outputW != w || frame.outputH != h || len(frame.pixels) == 0 {
		return false
	}
	info := dibInfo{Header: dibHeader{Size: uint32(unsafe.Sizeof(dibHeader{})), Width: int32(frame.w), Height: -int32(frame.h), Planes: 1, BitCount: 32}}
	call(pSetStretchBltMode, dc, stretchColorOnColor)
	ret := call(pStretchDIBits, dc, 0, 0, uintptr(w), uintptr(h), 0, 0, uintptr(frame.w), uintptr(frame.h), uintptr(unsafe.Pointer(&frame.pixels[0])), uintptr(unsafe.Pointer(&info)), 0, SRCCOPY)
	runtime.KeepAlive(frame)
	return ret != 0
}
