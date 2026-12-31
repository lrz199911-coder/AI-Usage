package main

// The Windows acrylic material lives in a separate compositor-backed window.
// Avoid covering it with an opaque foreground bitmap: the plain background
// is translucent, while text, progress and icon remain nearly opaque.
// Channel order is B, G, R as used by the 32-bit DIB.
func acrylicForegroundAlpha(blue, green, red byte) uint8 {
	const base = 166                                    // ~35% of the true desktop acrylic remains visible.
	diff := maxAbsDiff(blue, 251, green, 245, red, 237) // 0xEDF5FB
	added := diff * (255 - base) / 63
	if added > 255-base {
		added = 255 - base
	}
	return uint8(base + added)
}

func maxAbsDiff(b, baseB, g, baseG, r, baseR byte) int {
	abs := func(a, b byte) int {
		x := int(a) - int(b)
		if x < 0 {
			return -x
		}
		return x
	}
	d1, d2, d3 := abs(b, baseB), abs(g, baseG), abs(r, baseR)
	if d1 > d2 && d1 > d3 {
		return d1
	}
	if d2 > d3 {
		return d2
	}
	return d3
}
