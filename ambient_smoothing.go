package main

import "math"

// smoothAmbientChannel moves an environmental color toward a sampled target.
// The bounded one-pole filter avoids sudden visual jumps when the background
// changes. The caller is responsible for clocking it at a stable cadence.
func smoothAmbientChannel(current, target, fraction float64) float64 {
	if fraction <= 0 {
		return current
	}
	if fraction >= 1 {
		return target
	}
	return current + (target-current)*fraction
}

// ambientSideDelta interpolates the four surroundings onto the glass surface.
// Unlike a single average, left/right and top/bottom transitions retain their
// approximate direction. Fractions are normalized between 0 and 1.
func ambientSideDelta(left, right, top, bottom, u, v float64) float64 {
	u = math.Max(0, math.Min(1, u))
	v = math.Max(0, math.Min(1, v))
	x := left*(1-u) + right*u
	y := top*(1-v) + bottom*v
	return 0.5 * (x + y)
}

func ambientDeltaClamp(value float64) float64 {
	if value < -55 {
		return -55
	}
	if value > 55 {
		return 55
	}
	return value
}
