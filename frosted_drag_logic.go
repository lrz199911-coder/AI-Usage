package main

import "time"

// Pure, platform-independent constraints for keeping a moving popup responsive.
func frostCaptureDue(elapsed, minimum time.Duration, pending bool) bool {
	return !pending && elapsed >= minimum
}

func frostResultNearViewport(resultX, resultY, currentX, currentY int32, w, h int) bool {
	if w <= 0 || h <= 0 {
		return false
	}
	dx, dy := int64(currentX)-int64(resultX), int64(currentY)-int64(resultY)
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return dx <= int64(w/3) && dy <= int64(h/3)
}
