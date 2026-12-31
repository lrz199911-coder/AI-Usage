package main

import (
	"testing"
	"time"
)

func TestGhostHistoryTracksCompositorLag(t *testing.T) {
	var h ghostHistory
	now := time.Unix(1234, 0)
	for i := 0; i < 5; i++ {
		h.add(screenRect{int32(i * 10), 0, int32(i*10 + 20), 40}, now.Add(time.Duration(i)*30*time.Millisecond))
	}
	positions := h.rects(now.Add(180 * time.Millisecond))
	if len(positions) != 5 {
		t.Fatalf("expected all recent frames; got %d", len(positions))
	}
	// History is longer than the previous 280ms window so a slightly lagged
	// BitBlt can still see the path the panel just swept.
	if len(h.rects(now.Add(400*time.Millisecond))) == 0 {
		t.Fatal("400ms-old geometries should still be retained")
	}
	if len(h.rects(now.Add(120*time.Millisecond+ghostHistoryLifetime+50*time.Millisecond))) != 0 {
		t.Fatal("expired presented geometries retained")
	}
}

func TestGhostHistorySweptPathCoversInBetween(t *testing.T) {
	var h ghostHistory
	now := time.Unix(2000, 0)
	a := screenRect{0, 10, 40, 90}
	b := screenRect{80, 10, 120, 90}
	h.add(a, now)
	h.add(b, now.Add(16*time.Millisecond))
	stored := h.rects(now.Add(16 * time.Millisecond))
	masks := h.occlusionRects(now.Add(16 * time.Millisecond))
	covered := func(masks []screenRect, x, y int32) bool {
		return pixelInMasks(x, y, masks, 0)
	}
	if !covered(stored, 20, 40) || !covered(stored, 100, 40) {
		t.Fatal("recorded rects missing from history")
	}
	if covered(stored, 60, 40) {
		t.Fatal("setup error: gap was already inside a stored rect")
	}
	if !covered(masks, 60, 40) {
		t.Fatal("swept path did not cover the in-between region")
	}
}

func TestPredictGhostRectExtendsForward(t *testing.T) {
	now := time.Unix(3000, 0)
	positions := []ghostPosition{
		{r: screenRect{0, 0, 100, 50}, at: now},
		{r: screenRect{10, 0, 110, 50}, at: now.Add(16 * time.Millisecond)},
	}
	pred, ok := predictGhostRect(positions, now.Add(16*time.Millisecond), 80*time.Millisecond)
	if !ok {
		t.Fatal("expected a predicted rect")
	}
	// 10px in 16ms → 50px in 80ms, so L should be near 60.
	if pred.L < 50 || pred.L > 70 {
		t.Fatalf("predicted L=%d, want ~60", pred.L)
	}
	if pred.R-pred.L != 100 || pred.B-pred.T != 50 {
		t.Fatalf("predicted size changed: %+v", pred)
	}
	if pred, ok := predictGhostRect(positions, now.Add(400*time.Millisecond), 80*time.Millisecond); ok {
		t.Fatalf("stale velocity should not keep predicting: %+v", pred)
	}
	if _, ok := predictGhostRect(positions[:1], now, 80*time.Millisecond); ok {
		t.Fatal("one sample should not predict")
	}
}

func TestRemoveSelfCaptureNeverPublishesPanelPixels(t *testing.T) {
	const w, h = 120, 40
	clean := make([]byte, w*h*4)
	for i := 0; i < len(clean); i += 4 {
		clean[i], clean[i+1], clean[i+2], clean[i+3] = 90, 130, 180, 255
	}
	prev := rawCaptureFrame{pixels: append([]byte{}, clean...), x: 0, y: 0, w: w, h: h, scale: 1}
	next := append([]byte{}, clean...)
	// Simulate a current popup and a *lagging* previously drawn popup (bright cyan).
	for y := 0; y < h; y++ {
		for x := 20; x < 90; x++ {
			i := (y*w + x) * 4
			next[i], next[i+1], next[i+2] = 255, 255, 0
		}
	}
	masks := []screenRect{{20, 0, 60, 40}, {60, 0, 90, 40}}
	if !removeSelfFromCapture(next, 0, 0, w, h, 1, masks, prev) {
		t.Fatal("unexpected sampling failure")
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			if next[i] == 255 && next[i+1] == 255 && next[i+2] == 0 {
				t.Fatalf("own window leaked at %d,%d", x, y)
			}
		}
	}
}

func TestGhostFallbackCannotCopyUnknownWindow(t *testing.T) {
	const w, h = 100, 20
	buf := make([]byte, w*h*4)
	for i := 0; i < len(buf); i += 4 {
		buf[i], buf[i+3] = 250, 255
	}
	for y := 0; y < h; y++ {
		for x := 0; x < 20; x++ {
			i := (y*w + x) * 4
			buf[i], buf[i+1], buf[i+2] = 15, 18, 21
		}
	}
	// First-open path may interpolate the dock-sized hole when no cache exists.
	filled := append([]byte{}, buf...)
	if !removeSelfFromCaptureAllowFill(filled, 0, 0, w, h, 1, []screenRect{{20, 0, 100, 20}}, rawCaptureFrame{}) {
		t.Fatal("expected safe fallback on the first-open path")
	}
	for y := 0; y < h; y++ {
		for x := 20; x < w; x++ {
			if filled[(y*w+x)*4] == 250 {
				t.Fatalf("masked window pattern remains at (%d,%d)", x, y)
			}
		}
	}
	// Mid-drag path must reject: interpolating this large hole is what
	// turned leftover panel pixels into a vertical smear.
	if removeSelfFromCapture(append([]byte{}, buf...), 0, 0, w, h, 1, []screenRect{{20, 0, 100, 20}}, rawCaptureFrame{}) {
		t.Fatal("large unfilled dirty hole must be rejected during drag")
	}
}

func TestUnknownRunBlendsCleanEdges(t *testing.T) {
	w, h := 80, 8
	buf := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			if x < 11 {
				buf[i] = 20
			} else if x >= 69 {
				buf[i] = 220
			} else {
				buf[i] = 250
			}
			buf[i+3] = 255
		}
	}
	if !removeSelfFromCaptureAllowFill(buf, 0, 0, w, h, 1, []screenRect{{20, 0, 60, 8}}, rawCaptureFrame{}) {
		t.Fatal("could not repair on the first-open path")
	}
	left := buf[(3*w+24)*4]
	right := buf[(3*w+55)*4]
	if left == right {
		t.Fatalf("wanted smooth gradient, got equal values %d", left)
	}
}

func TestRejectsLargeDirtyHoleWithoutCache(t *testing.T) {
	w, h := 80, 8
	buf := make([]byte, w*h*4)
	for i := 0; i < len(buf); i += 4 {
		buf[i], buf[i+1], buf[i+2], buf[i+3] = 250, 240, 230, 255
	}
	if removeSelfFromCapture(buf, 0, 0, w, h, 1, []screenRect{{20, 0, 60, 8}}, rawCaptureFrame{}) {
		t.Fatal("strict path accepted a large hole it could not fill from the cache")
	}
}

func TestRevalidateCapturedRawDropsStaleBitBlt(t *testing.T) {
	const w, h = 80, 20
	clean := make([]byte, w*h*4)
	for i := 0; i < len(clean); i += 4 {
		clean[i], clean[i+1], clean[i+2], clean[i+3] = 40, 80, 40, 255
	}
	prev := rawCaptureFrame{pixels: append([]byte{}, clean...), x: 0, y: 0, w: w, h: h, scale: 1}
	// Worker snapshot only masked the left half, but BitBlt already contained
	// a bright panel that had moved into the right half.
	raw := append([]byte{}, clean...)
	for y := 0; y < h; y++ {
		for x := 40; x < 70; x++ {
			i := (y*w + x) * 4
			raw[i], raw[i+1], raw[i+2] = 220, 240, 255
		}
	}
	enqueueMasks := []screenRect{{0, 0, 40, 20}}
	if !removeSelfFromCapture(raw, 0, 0, w, h, 1, enqueueMasks, prev) {
		t.Fatal("worker snapshot should succeed with the stale mask")
	}
	// The bright smear is still in the raw because it was treated as desktop.
	latest := []screenRect{{0, 0, 40, 20}, {30, 0, 70, 20}}
	if revalidateCapturedRaw(raw, 0, 0, w, h, 1, latest, prev) {
		t.Fatal("later history revealed a tainted region; frame must be dropped")
	}
	// When the latest masks match the already-clean raw, accept.
	already := append([]byte{}, clean...)
	if !revalidateCapturedRaw(already, 0, 0, w, h, 1, latest, prev) {
		t.Fatal("clean raw matching latest masks was rejected")
	}
}

func TestRevalidateRejectsUnfillableLaterHole(t *testing.T) {
	const w, h = 40, 10
	raw := make([]byte, w*h*4)
	for i := 0; i < len(raw); i += 4 {
		raw[i], raw[i+3] = 10, 255
	}
	latest := []screenRect{{0, 0, 40, 10}}
	if revalidateCapturedRaw(raw, 0, 0, w, h, 1, latest, rawCaptureFrame{}) {
		t.Fatal("unfillable later hole must be rejected")
	}
}

func TestUnionAndSweptRect(t *testing.T) {
	a := screenRect{10, 20, 30, 40}
	b := screenRect{25, 10, 50, 35}
	u := sweptRect(a, b)
	if u.L != 10 || u.T != 10 || u.R != 50 || u.B != 40 {
		t.Fatalf("union %+v", u)
	}
	if unionRect(screenRect{}, b) != b {
		t.Fatal("empty union should return the other rect")
	}
}
