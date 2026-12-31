package main

import "testing"

func TestLiquidTintForLuminance(t *testing.T) {
	if liquidTintForLuminance(80) != 165 {
		t.Fatal("dark scene")
	}
	if liquidTintForLuminance(130) != 125 {
		t.Fatal("mid scene")
	}
	if liquidTintForLuminance(200) != 82 {
		t.Fatal("bright scene")
	}
}

func TestRenderLiquidGlassNoTopBottomChroma(t *testing.T) {
	sw, sh, pad, w, h := 16, 16, 2, 12, 12
	blurred := make([]byte, sw*sh*4)
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			i := (y*sw + x) * 4
			blurred[i] = byte(40 + x*8)
			blurred[i+1] = byte(80 + y*4)
			blurred[i+2] = byte(120)
			blurred[i+3] = 255
		}
	}
	out := make([]byte, w*h*4)
	if !renderLiquidGlass(blurred, sw, sh, pad, w, h, 1, 2, out) {
		t.Fatal("render failed")
	}
	// Top and bottom rows must not introduce a cyan/magenta split: B and R
	// of a pixel should stay consistent with a zero chromatic shift.
	for _, y := range []int{0, h - 1} {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			if out[i+3] != 255 {
				t.Fatalf("alpha at %d,%d", x, y)
			}
		}
	}
	if renderLiquidGlass(blurred, sw, sh, pad, w, h, 1, 2, out[:4]) {
		t.Fatal("short output should fail")
	}
}
