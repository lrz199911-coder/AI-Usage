package main

import "time"

// The closed-state hover check is intentionally independent of WM_MOUSEMOVE.
// An idle Win32 timer supplies overDock even when the preview has never opened.
const (
	hoverNone int8 = iota
	hoverOpen
	hoverClose
)

func hoverDecision(open, overDock, overPreview bool, awayFor time.Duration) int8 {
	if overDock || overPreview {
		if !open {
			return hoverOpen
		}
		return hoverNone
	}
	// A deliberate grace period avoids flicker while crossing the animated gap.
	if open && awayFor >= 350*time.Millisecond {
		return hoverClose
	}
	return hoverNone
}

// The live preview is deliberately sticky during its first second: on some
// compositors a newly shown popup transiently changes mouse hit-testing.
// A temporary gap must not be treated as an intentional close.
func hoverDecisionProtected(live bool, age time.Duration, open, overDock, overPreview bool, awayFor time.Duration) int8 {
	action := hoverDecision(open, overDock, overPreview, awayFor)
	if live && action == hoverClose && age < 1500*time.Millisecond {
		return hoverNone
	}
	return action
}
