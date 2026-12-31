package main

import "time"

// Rectangles are screen-space pixel bounds of our own windows that may still
// appear in a desktop capture because DWM presents frames asynchronously and
// because the worker's BitBlt happens after the occlusion snapshot was taken.
const (
	ghostHistoryLifetime = 700 * time.Millisecond
	ghostHistoryMax      = 128
	ghostPredictAhead    = 80 * time.Millisecond
)

type ghostPosition struct {
	r  screenRect
	at time.Time
}

type ghostHistory struct{ positions []ghostPosition }

func (g *ghostHistory) reset() { g.positions = nil }

func (g *ghostHistory) add(r screenRect, now time.Time) {
	if r.R <= r.L || r.B <= r.T {
		return
	}
	g.prune(now, ghostHistoryLifetime)
	n := len(g.positions)
	if n > 0 && g.positions[n-1].r == r {
		g.positions[n-1].at = now
		return
	}
	g.positions = append(g.positions, ghostPosition{r: r, at: now})
	if len(g.positions) > ghostHistoryMax {
		copy(g.positions, g.positions[len(g.positions)-ghostHistoryMax:])
		g.positions = g.positions[:ghostHistoryMax]
	}
}

func (g *ghostHistory) prune(now time.Time, lifetime time.Duration) {
	keepFrom := 0
	for keepFrom < len(g.positions) && now.Sub(g.positions[keepFrom].at) > lifetime {
		keepFrom++
	}
	if keepFrom > 0 {
		copy(g.positions, g.positions[keepFrom:])
		g.positions = g.positions[:len(g.positions)-keepFrom]
	}
}

// rects returns the stored window rectangles, without swept-path expansion.
func (g *ghostHistory) rects(now time.Time) []screenRect {
	g.prune(now, ghostHistoryLifetime)
	out := make([]screenRect, 0, len(g.positions))
	for _, p := range g.positions {
		out = append(out, p.r)
	}
	return out
}

// occlusionRects expands stored geometry into a conservative mask: each
// recorded rect, the axis-aligned sweep between consecutive rects, and a
// short predicted rect in the recent motion direction. The prediction covers
// BitBlt that occurs after the snapshot is taken. This must stay cheap enough
// to run on the drag timer, not on WM_MOUSEMOVE.
func (g *ghostHistory) occlusionRects(now time.Time) []screenRect {
	g.prune(now, ghostHistoryLifetime)
	if len(g.positions) == 0 {
		return nil
	}
	out := make([]screenRect, 0, len(g.positions)*2+2)
	for i, p := range g.positions {
		out = append(out, p.r)
		if i > 0 {
			if sweep := sweptRect(g.positions[i-1].r, p.r); sweep != p.r && sweep != g.positions[i-1].r {
				out = append(out, sweep)
			}
		}
	}
	if pred, ok := predictGhostRect(g.positions, now, ghostPredictAhead); ok {
		out = append(out, pred)
		last := g.positions[len(g.positions)-1].r
		if sweep := sweptRect(last, pred); sweep != last && sweep != pred {
			out = append(out, sweep)
		}
	}
	return out
}

func unionRect(a, b screenRect) screenRect {
	if a.R <= a.L || a.B <= a.T {
		return b
	}
	if b.R <= b.L || b.B <= b.T {
		return a
	}
	out := a
	if b.L < out.L {
		out.L = b.L
	}
	if b.T < out.T {
		out.T = b.T
	}
	if b.R > out.R {
		out.R = b.R
	}
	if b.B > out.B {
		out.B = b.B
	}
	return out
}

func sweptRect(a, b screenRect) screenRect { return unionRect(a, b) }

func predictGhostRect(positions []ghostPosition, now time.Time, ahead time.Duration) (screenRect, bool) {
	n := len(positions)
	if n < 2 || ahead <= 0 {
		return screenRect{}, false
	}
	last, prev := positions[n-1], positions[n-2]
	dt := last.at.Sub(prev.at)
	if dt <= 0 {
		return screenRect{}, false
	}
	// If the last sample is already older than the predict window, do not
	// keep extrapolating a stale velocity after the pointer has stopped.
	if now.Sub(last.at) > ahead*2 {
		return screenRect{}, false
	}
	scale := float64(ahead) / float64(dt)
	dx := int32(float64(last.r.L-prev.r.L) * scale)
	dy := int32(float64(last.r.T-prev.r.T) * scale)
	w, h := last.r.R-last.r.L, last.r.B-last.r.T
	maxShift := w
	if h > maxShift {
		maxShift = h
	}
	if maxShift < 64 {
		maxShift = 64
	}
	maxShift *= 2
	dx = clampInt32(dx, -maxShift, maxShift)
	dy = clampInt32(dy, -maxShift, maxShift)
	if dx == 0 && dy == 0 {
		return screenRect{}, false
	}
	return screenRect{L: last.r.L + dx, T: last.r.T + dy, R: last.r.R + dx, B: last.r.B + dy}, true
}

func clampInt32(v, lo, hi int32) int32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func pixelInMasks(px, py int32, masks []screenRect, guard int32) bool {
	for _, r := range masks {
		if px >= r.L-guard && px < r.R+guard && py >= r.T-guard && py < r.B+guard {
			return true
		}
	}
	return false
}

func samplePreviousRaw(previous rawCaptureFrame, px, py int32) (b, g, r, a byte, ok bool) {
	if previous.w < 1 || previous.h < 1 || previous.scale < 1 || len(previous.pixels) < previous.w*previous.h*4 {
		return 0, 0, 0, 0, false
	}
	if px < previous.x || py < previous.y {
		return 0, 0, 0, 0, false
	}
	oldX := int((px - previous.x) / int32(previous.scale))
	oldY := int((py - previous.y) / int32(previous.scale))
	if oldX < 0 || oldY < 0 || oldX >= previous.w || oldY >= previous.h {
		return 0, 0, 0, 0, false
	}
	i := (oldY*previous.w + oldX) * 4
	return previous.pixels[i], previous.pixels[i+1], previous.pixels[i+2], previous.pixels[i+3], true
}

// removeSelfFromCapture is the strict drag/worker path: masked pixels may only
// be replaced from a prior CLEAN raw cache. If a masked hole cannot be filled
// that way, the frame is rejected so a large dirty region is never interpolated
// into a smear and published.
func removeSelfFromCapture(raw []byte, srcX, srcY int32, sw, sh, scale int, masks []screenRect, previous rawCaptureFrame) bool {
	return repairCapturedBackdrop(raw, srcX, srcY, sw, sh, scale, masks, previous, false)
}

// removeSelfFromCaptureAllowFill is used only when the panel is not yet
// visible (first open). The dock may overlap the capture and no previous
// cache exists; remaining holes may be interpolated from trusted pixels.
func removeSelfFromCaptureAllowFill(raw []byte, srcX, srcY int32, sw, sh, scale int, masks []screenRect, previous rawCaptureFrame) bool {
	return repairCapturedBackdrop(raw, srcX, srcY, sw, sh, scale, masks, previous, true)
}

func repairCapturedBackdrop(raw []byte, srcX, srcY int32, sw, sh, scale int, masks []screenRect, previous rawCaptureFrame, allowFill bool) bool {
	if sw < 1 || sh < 1 || scale < 1 || len(raw) < sw*sh*4 {
		return false
	}
	valid := make([]bool, sw*sh)
	validCount := 0
	unfilled := 0
	guard := int32(scale*5 + 4)
	for y := 0; y < sh; y++ {
		py := srcY + int32(y*scale+scale/2)
		for x := 0; x < sw; x++ {
			px := srcX + int32(x*scale+scale/2)
			i := y*sw + x
			if !pixelInMasks(px, py, masks, guard) {
				valid[i] = true
				validCount++
				continue
			}
			if b, g, r, a, ok := samplePreviousRaw(previous, px, py); ok {
				raw[i*4], raw[i*4+1], raw[i*4+2], raw[i*4+3] = b, g, r, a
				valid[i] = true
				validCount++
				continue
			}
			unfilled++
		}
	}
	if !allowFill {
		// Any masked hole the cache cannot cover is untrustworthy. Publishing
		// an interpolated strip is what produced the mid-drag vertical smear.
		return unfilled == 0 && validCount == sw*sh
	}
	if validCount < sw*sh/12 || validCount < 32 {
		return false
	}
	if unfilled == 0 {
		return true
	}
	return fillRemainingHoles(raw, valid, sw, sh)
}

func fillRemainingHoles(raw []byte, valid []bool, sw, sh int) bool {
	rowOK := make([]bool, sh)
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; {
			if valid[y*sw+x] {
				rowOK[y] = true
				x++
				continue
			}
			start := x
			for x < sw && !valid[y*sw+x] {
				x++
			}
			end := x
			left, right := start-1, end
			if left < 0 && right >= sw {
				continue
			}
			for xx := start; xx < end; xx++ {
				dst := (y*sw + xx) * 4
				switch {
				case left < 0:
					src := (y*sw + right) * 4
					copy(raw[dst:dst+4], raw[src:src+4])
				case right >= sw:
					src := (y*sw + left) * 4
					copy(raw[dst:dst+4], raw[src:src+4])
				default:
					l := (y*sw + left) * 4
					r := (y*sw + right) * 4
					span := right - left
					for c := 0; c < 3; c++ {
						raw[dst+c] = byte((int(raw[l+c])*(right-xx) + int(raw[r+c])*(xx-left)) / span)
					}
					raw[dst+3] = 255
				}
			}
		}
	}
	for y := 0; y < sh; y++ {
		if rowOK[y] {
			continue
		}
		best, dist := -1, sh+1
		for yy := 0; yy < sh; yy++ {
			if !rowOK[yy] {
				continue
			}
			d := yy - y
			if d < 0 {
				d = -d
			}
			if d < dist {
				best, dist = yy, d
			}
		}
		if best < 0 {
			return false
		}
		copy(raw[y*sw*4:(y+1)*sw*4], raw[best*sw*4:(best+1)*sw*4])
	}
	return true
}

// revalidateCapturedRaw reapplies occlusion masks recorded after BitBlt.
// The worker may have sampled with a stale snapshot; if the latest history
// marks additional pixels and the previous clean cache cannot replace them,
// or if the raw would have to change (the already-blurred frame is tainted),
// the caller must drop the frame and keep the last clean glass.
func revalidateCapturedRaw(raw []byte, srcX, srcY int32, sw, sh, scale int, latest []screenRect, previous rawCaptureFrame) bool {
	if sw < 1 || sh < 1 || scale < 1 || len(raw) < sw*sh*4 {
		return false
	}
	if len(latest) == 0 {
		return true
	}
	patched := append([]byte(nil), raw...)
	if !removeSelfFromCapture(patched, srcX, srcY, sw, sh, scale, latest, previous) {
		return false
	}
	for i := range raw {
		if raw[i] != patched[i] {
			return false
		}
	}
	return true
}
