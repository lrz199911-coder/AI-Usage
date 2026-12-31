package main

import "time"

// Shared drag-follow timing. The WM_MOUSEMOVE path must stay as cheap as
// 稳定清晰 (position + SetWindowPos only). Reprojection, recapture, blur,
// refraction and presents run on a ~16ms timer and a single worker.
const (
	glassDragTimerInterval = 16 * time.Millisecond
	glassDragCaptureGap    = 40 * time.Millisecond
	glassDragSettleTime    = 300 * time.Millisecond
)

// dragMouseMoveAllows reports whether a drag WM_MOUSEMOVE handler stays within
// the cheap budget. Any capture, blur, refraction, layered present or GDI+
// redraw on that path is forbidden.
func dragMouseMoveAllows(capture, blur, refract, present, gdiRedraw bool) bool {
	return !capture && !blur && !refract && !present && !gdiRedraw
}

// projectedBackdropBeforeMoveIsHeavy is kept as an explicit policy hook so
// tests can lock the requirement that refreshProjectedBackdropBeforeMove no
// longer does capture/blur/refraction on the UI thread (it is a no-op / dirty
// flag only).
func projectedBackdropBeforeMoveIsHeavy() bool { return false }

func glassDragTimerIntervalMS() uintptr {
	return uintptr(glassDragTimerInterval / time.Millisecond)
}
