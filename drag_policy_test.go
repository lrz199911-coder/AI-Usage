package main

import (
	"testing"
	"time"
)

func TestDragMouseMoveStaysCheap(t *testing.T) {
	if !dragMouseMoveAllows(false, false, false, false, false) {
		t.Fatal("the allowed cheap move path was rejected")
	}
	for _, heavy := range []struct {
		name                                    string
		capture, blur, refract, present, redraw bool
	}{
		{"capture", true, false, false, false, false},
		{"blur", false, true, false, false, false},
		{"refract", false, false, true, false, false},
		{"present", false, false, false, true, false},
		{"gdi", false, false, false, false, true},
	} {
		if dragMouseMoveAllows(heavy.capture, heavy.blur, heavy.refract, heavy.present, heavy.redraw) {
			t.Fatalf("heavy %s work must not be allowed on WM_MOUSEMOVE", heavy.name)
		}
	}
}

func TestProjectedBackdropOnMouseMoveIsNotHeavy(t *testing.T) {
	if projectedBackdropBeforeMoveIsHeavy() {
		t.Fatal("refreshProjectedBackdropBeforeMove must not do capture/blur on the move path")
	}
}

func TestGlassDragTiming(t *testing.T) {
	if glassDragTimerInterval != 16*time.Millisecond {
		t.Fatalf("timer interval: got %v", glassDragTimerInterval)
	}
	if glassDragTimerIntervalMS() != 16 {
		t.Fatalf("timer ms: got %d", glassDragTimerIntervalMS())
	}
	if glassDragCaptureGap < 30*time.Millisecond || glassDragCaptureGap > 50*time.Millisecond {
		t.Fatalf("recapture gap should be 30-50ms, got %v", glassDragCaptureGap)
	}
	if !frostCaptureDue(glassDragCaptureGap, glassDragCaptureGap, false) {
		t.Fatal("capture should be due at the configured gap")
	}
	if frostCaptureDue(glassDragCaptureGap-time.Millisecond, glassDragCaptureGap, false) {
		t.Fatal("capture ran too early")
	}
	if frostCaptureDue(time.Second, glassDragCaptureGap, true) {
		t.Fatal("one-in-flight was ignored")
	}
	if glassDragSettleTime != 300*time.Millisecond {
		t.Fatalf("settle time changed: %v", glassDragSettleTime)
	}
}
