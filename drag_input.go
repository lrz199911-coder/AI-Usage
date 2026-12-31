package main

// Shared dock / panel / compact-bar drag. The WM_MOUSEMOVE path only updates
// geometry; glass follow stays on the 16 ms timer (Bot-AI-3 smoothness +
// Bot-AI-4 anti-smear). onGlassDragStart must stay cheap: never rebuild the
// overlay or capture on the button-down path.

func startDockDragAt(cursor point, right, top int32) {
	dragging = true
	moved = false
	dragAt = cursor
	initialRight, initialTop = right, top
}

func applyDockDragTo(cursor point) (dx, dy int32, changed bool) {
	if !dragging {
		return 0, 0, false
	}
	dx, dy = cursor.X-dragAt.X, cursor.Y-dragAt.Y
	if dx == 0 && dy == 0 {
		return 0, 0, false
	}
	moved = true
	cfg.Right = initialRight + dx
	cfg.Top = initialTop + dy
	return dx, dy, true
}

func endDockDrag() (didMove bool) {
	didMove = moved
	dragging = false
	moved = false
	return didMove
}
