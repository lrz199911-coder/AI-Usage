package main

import (
	"testing"
	"time"
)

func TestShouldRefreshLiveBackdrop(t *testing.T) {
	gap := 200 * time.Millisecond
	if shouldRefreshLiveBackdrop(true, false, true, false, time.Second, gap) {
		t.Fatal("must not capture the desktop while the panel is visible without exclusion")
	}
	if !shouldRefreshLiveBackdrop(false, false, false, false, 0, gap) {
		t.Fatal("missing frame should be captured once the panel is hidden")
	}
	if !shouldRefreshLiveBackdrop(true, true, false, false, 0, gap) {
		t.Fatal("a move/resize/DPI change should invalidate the cached backdrop")
	}
	if shouldRefreshLiveBackdrop(true, false, false, false, 50*time.Millisecond, gap) {
		t.Fatal("identical geometry should be throttled on a quick re-hover")
	}
	if !shouldRefreshLiveBackdrop(true, false, false, false, 250*time.Millisecond, gap) {
		t.Fatal("a stale cached backdrop should be recaptured after the throttle window")
	}
	if !shouldRefreshLiveBackdrop(true, false, true, true, 250*time.Millisecond, gap) {
		t.Fatal("excluded-from-capture windows may refresh a stale visible backdrop")
	}
	if shouldRefreshLiveBackdrop(true, false, true, true, 50*time.Millisecond, gap) {
		t.Fatal("visible through-capture must still respect the throttle")
	}
	if !shouldRefreshLiveBackdrop(true, true, true, true, 0, gap) {
		t.Fatal("a move during through-capture should recapture immediately")
	}
}

func TestLiquidScaleForMotion(t *testing.T) {
	if liquidScaleForMotion(300, 200, 1.0, false) != 2 {
		t.Fatal("idle standard scale")
	}
	if liquidScaleForMotion(300, 200, 1.0, true) != 3 {
		t.Fatal("drag should use a stronger downscale")
	}
	if liquidScaleForMotion(600, 200, 1.0, true) != 3 {
		t.Fatal("already-strong scale should not grow further")
	}
}

func TestPixelRingKeepsFrontStable(t *testing.T) {
	var r pixelRing
	back := r.back(8)
	for i := range back {
		back[i] = 1
	}
	r.commit()
	front := append([]byte(nil), r.front()...)
	back = r.back(8)
	for i := range back {
		back[i] = 9
	}
	for i, v := range front {
		if v != 1 {
			t.Fatalf("front was overwritten before commit at %d: %d", i, v)
		}
	}
	r.commit()
	if r.front()[0] != 9 {
		t.Fatal("commit did not publish the back buffer")
	}
}

func TestBackdropGeometryChanged(t *testing.T) {
	base := backdropCacheKey{x: 10, y: 20, w: 300, h: 400, dpi: 1.25}
	if backdropGeometryChanged(base, base) {
		t.Fatal("identical geometry reported as changed")
	}
	moved := base
	moved.x = 11
	if !backdropGeometryChanged(base, moved) {
		t.Fatal("move was ignored")
	}
	dpi := base
	dpi.dpi = 1.5
	if !backdropGeometryChanged(base, dpi) {
		t.Fatal("DPI change was ignored")
	}
}

func TestAmbientNeedsRedraw(t *testing.T) {
	if ambientNeedsRedraw(0.37, 0.38) {
		t.Fatal("sub-threshold change should be skipped")
	}
	if !ambientNeedsRedraw(0.38, 0.38) {
		t.Fatal("threshold change should redraw")
	}
}

func TestLiquidScaleAndDownsize(t *testing.T) {
	if liquidScale(0, 10, 1) != 1 {
		t.Fatal("invalid size should not downscale")
	}
	if liquidScale(300, 200, 1.0) != 2 {
		t.Fatal("standard panel should use half-resolution")
	}
	if liquidScale(300, 200, 1.5) != 3 {
		t.Fatal("high DPI should use a stronger downscale")
	}
	if liquidScale(600, 200, 1.0) != 3 {
		t.Fatal("large panel should use a stronger downscale")
	}
	w, h := liquidDownsize(301, 200, 2)
	if w != 151 || h != 100 {
		t.Fatalf("unexpected downsize: %d x %d", w, h)
	}
	w, h = liquidDownsize(10, 10, 0)
	if w != 10 || h != 10 {
		t.Fatalf("scale < 1 should behave like 1: %d x %d", w, h)
	}
}

func TestAverageBGRAAsRGB(t *testing.T) {
	// 2x2 BGRA: red, green, blue, white
	pix := []byte{
		0, 0, 255, 255,
		0, 255, 0, 255,
		255, 0, 0, 255,
		255, 255, 255, 255,
	}
	avg, n := averageBGRAAsRGB(pix, 2, 2, 2, 0, 0, nil)
	if n != 4 {
		t.Fatalf("count = %d", n)
	}
	if avg[0] != 127.5 || avg[1] != 127.5 || avg[2] != 127.5 {
		t.Fatalf("average = %v", avg)
	}
	// Skip the white pixel at (1,1)
	avg, n = averageBGRAAsRGB(pix, 2, 2, 2, 10, 20, func(sx, sy int32) bool {
		return !(sx == 11 && sy == 21)
	})
	if n != 3 {
		t.Fatalf("filtered count = %d", n)
	}
	if avg[0] != 255.0/3 || avg[1] != 255.0/3 || avg[2] != 255.0/3 {
		t.Fatalf("filtered average = %v", avg)
	}
}

func TestFillMissingAmbientSides(t *testing.T) {
	var colors [4][3]float64
	var counts [4]int
	if _, ok := fillMissingAmbientSides(colors, counts); ok {
		t.Fatal("empty samples should fail")
	}
	colors[0] = [3]float64{10, 20, 30}
	counts[0] = 4
	out, ok := fillMissingAmbientSides(colors, counts)
	if !ok {
		t.Fatal("expected success")
	}
	for i := 1; i < 4; i++ {
		if out[i] != colors[0] {
			t.Fatalf("side %d not filled: %v", i, out[i])
		}
	}
}

func TestApplyAmbientShiftDirectional(t *testing.T) {
	w, h := 5, 5
	base := make([]byte, w*h*4)
	for i := 0; i < len(base); i += 4 {
		base[i], base[i+1], base[i+2], base[i+3] = 80, 90, 100, 255
	}
	var delta [4][3]float64
	delta[0][0] = 20 // left, red
	out := make([]byte, len(base))
	applyAmbientShift(base, w, h, delta, out)
	left := out[2] // x=0,y=0 red
	right := out[(0*w+4)*4+2]
	if left <= right {
		t.Fatalf("left tint should be stronger: %d vs %d", left, right)
	}
	if out[3] != 255 {
		t.Fatal("alpha should stay opaque")
	}
	if colorShift(250, 20) != 255 || colorShift(5, -20) != 0 {
		t.Fatal("colorShift clamp failed")
	}
}
