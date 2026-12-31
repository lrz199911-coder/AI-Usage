//go:build windows

package main

// Thin aliases around the shared glass-drag pipeline. Capture, blur and
// presents no longer run on WM_MOUSEMOVE; see glass_drag_windows.go.

func pumpFrostDrag() { pumpGlassDrag() }

func onFrostDragStart() { onGlassDragStart() }

func onFrostDragMove() { onGlassDragMove() }

func onFrostDragEnd() { onGlassDragEnd() }
