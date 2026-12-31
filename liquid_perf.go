package main

import "time"

// Shared liquid-glass timing and cache rules. These stay platform-independent
// so the throttle and invalidation logic can be tested on Linux.
const (
	stretchColorOnColor   = 3 // COLORONCOLOR / STRETCH_DELETESCANS: cheap and sharp enough after blur
	ambientSamplePeriodMs = 140
	ambientAnimPeriodMs   = 33
	ambientRedrawMinDelta = 0.38
	ambientSmoothFraction = 0.23
	backdropMinRecapture  = 200 * time.Millisecond
	dragBackdropPeriodMs  = 33
	idleBackdropRefresh   = 450 * time.Millisecond
)

type backdropCacheKey struct {
	x, y, w, h int32
	dpi        float64
}

func backdropGeometryChanged(prev, next backdropCacheKey) bool {
	if prev.x != next.x || prev.y != next.y || prev.w != next.w || prev.h != next.h {
		return true
	}
	d := prev.dpi - next.dpi
	if d < 0 {
		d = -d
	}
	return d > 0.001
}

// shouldRefreshLiveBackdrop decides whether to recapture the desktop behind the
// panel. A full capture is never taken while the panel is visible unless the
// window can be excluded from screen capture (so BitBlt sees what is behind
// it). Identical geometry is throttled by minGap; a move/resize always refreshes.
func shouldRefreshLiveBackdrop(hasFrame, geomChanged, panelVisible, canCaptureThrough bool, sinceLast, minGap time.Duration) bool {
	if panelVisible && !canCaptureThrough {
		return false
	}
	if !hasFrame || geomChanged {
		return true
	}
	return sinceLast >= minGap
}

func liquidScaleForMotion(w, h int32, dpi float64, dragging bool) int {
	scale := liquidScale(w, h, dpi)
	if dragging && scale < 3 {
		return scale + 1
	}
	return scale
}

// pixelRing is a two-slot pixel buffer. Writes go to the back slot; commit
// publishes it as the front. The previously displayed front stays intact.
type pixelRing struct {
	buf [2][]byte
	idx int
}

func (r *pixelRing) back(n int) []byte {
	if n < 0 {
		n = 0
	}
	i := r.idx ^ 1
	if cap(r.buf[i]) < n {
		r.buf[i] = make([]byte, n)
	}
	return r.buf[i][:n]
}

func (r *pixelRing) commit() {
	r.idx ^= 1
}

func (r *pixelRing) front() []byte {
	return r.buf[r.idx]
}

func ambientNeedsRedraw(largestDelta, threshold float64) bool {
	return largestDelta >= threshold
}

// liquidScale is the backdrop downscale factor used before blur and refraction.
// Higher-DPI or large panels use a stronger downscale so blur stays cheap
// while the glass still looks frosted when stretched back to full size.
func liquidScale(w, h int32, dpi float64) int {
	if w < 1 || h < 1 {
		return 1
	}
	if dpi >= 1.5 || w >= 520 || h >= 520 {
		return 3
	}
	return 2
}

func liquidDownsize(srcW, srcH int32, scale int) (int, int) {
	if scale < 1 {
		scale = 1
	}
	if srcW < 1 || srcH < 1 {
		return 0, 0
	}
	return int((srcW + int32(scale) - 1) / int32(scale)), int((srcH + int32(scale) - 1) / int32(scale))
}

// averageBGRAAsRGB averages valid pixels from a top-down BGRA buffer.
// originX/Y is the screen coordinate of the buffer's top-left pixel.
func averageBGRAAsRGB(pixels []byte, strideW, w, h int, originX, originY int32, valid func(sx, sy int32) bool) ([3]float64, int) {
	var sum [3]float64
	n := 0
	if strideW < 1 || w < 1 || h < 1 || len(pixels) == 0 {
		return sum, 0
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if valid != nil && !valid(originX+int32(x), originY+int32(y)) {
				continue
			}
			i := (y*strideW + x) * 4
			if i+2 >= len(pixels) {
				continue
			}
			sum[0] += float64(pixels[i+2]) // R
			sum[1] += float64(pixels[i+1]) // G
			sum[2] += float64(pixels[i])   // B
			n++
		}
	}
	if n == 0 {
		return sum, 0
	}
	inv := 1.0 / float64(n)
	sum[0] *= inv
	sum[1] *= inv
	sum[2] *= inv
	return sum, n
}

func colorShift(input byte, delta float64) byte {
	v := float64(input) + delta
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v + 0.5)
}

// applyAmbientShift tints a frosted backdrop with a directional ambient delta.
// Channel layout is BGRA; delta sides are RGB in left, right, top, bottom order.
func applyAmbientShift(base []byte, w, h int, delta [4][3]float64, out []byte) {
	if w < 1 || h < 1 || len(out) < w*h*4 || len(base) < w*h*4 {
		return
	}
	invW, invH := 0.0, 0.0
	if w > 1 {
		invW = 1.0 / float64(w-1)
	}
	if h > 1 {
		invH = 1.0 / float64(h-1)
	}
	for y := 0; y < h; y++ {
		v := float64(y) * invH
		for x := 0; x < w; x++ {
			u := float64(x) * invW
			idx := (y*w + x) * 4
			out[idx] = colorShift(base[idx], ambientSideDelta(delta[0][2], delta[1][2], delta[2][2], delta[3][2], u, v))
			out[idx+1] = colorShift(base[idx+1], ambientSideDelta(delta[0][1], delta[1][1], delta[2][1], delta[3][1], u, v))
			out[idx+2] = colorShift(base[idx+2], ambientSideDelta(delta[0][0], delta[1][0], delta[2][0], delta[3][0], u, v))
			out[idx+3] = 255
		}
	}
}

func fillMissingAmbientSides(colors [4][3]float64, counts [4]int) ([4][3]float64, bool) {
	var global [3]float64
	var n int
	for i := range colors {
		if counts[i] <= 0 {
			continue
		}
		for c := 0; c < 3; c++ {
			global[c] += colors[i][c]
		}
		n++
	}
	if n < 1 {
		return colors, false
	}
	inv := 1.0 / float64(n)
	for c := 0; c < 3; c++ {
		global[c] *= inv
	}
	for i := range colors {
		if counts[i] == 0 {
			colors[i] = global
		}
	}
	return colors, true
}
