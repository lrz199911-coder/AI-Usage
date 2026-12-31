package main

import "math"

// roundedMask returns the coverage 0..255 of a rounded rectangle at a pixel.
// No integer region clipping is used, including on the 62x38 dock.
func roundedMask(x, y, width, height int, radius float64) uint8 {
	fx := float64(x) + 0.5
	fy := float64(y) + 0.5
	halfW, halfH := float64(width)/2, float64(height)/2
	bx := math.Abs(fx-halfW) - (halfW - radius)
	by := math.Abs(fy-halfH) - (halfH - radius)
	d := math.Min(math.Max(bx, by), 0) + math.Hypot(math.Max(bx, 0), math.Max(by, 0)) - radius
	value := math.Max(0, math.Min(1, 0.5-d))
	return uint8(math.Round(value * 255))
}
