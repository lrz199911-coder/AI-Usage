package main

import (
	"math"
	"testing"
)

func TestAmbientBlendDirection(t *testing.T) {
	if got := ambientSideDelta(80, 0, 0, 0, 0, .5); got != 40 {
		t.Fatalf("left edge shift = %v", got)
	}
	if got := ambientSideDelta(80, 0, 0, 0, 1, .5); got != 0 {
		t.Fatalf("right edge shift = %v", got)
	}
	if got := ambientSideDelta(0, 0, 60, 0, .5, 0); got != 30 {
		t.Fatalf("top edge shift = %v", got)
	}
}
func TestAmbientFilterConvergesAndClamps(t *testing.T) {
	x := 0.0
	for i := 0; i < 30; i++ {
		x = smoothAmbientChannel(x, 100, .22)
	}
	if math.Abs(x-100) > 0.1 {
		t.Fatalf("not converged: %.2f", x)
	}
	if ambientDeltaClamp(800) != 55 || ambientDeltaClamp(-80) != -55 {
		t.Fatal("color bound failed")
	}
	if smoothAmbientChannel(5, 100, 0) != 5 || smoothAmbientChannel(5, 100, 1) != 100 {
		t.Fatal("fractions invalid")
	}
}
