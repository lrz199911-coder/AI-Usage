package main

import "testing"

func TestFastBlurConstantFrame(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {2, 3}, {43, 17}, {320, 180}} {
		w, h := size[0], size[1]
		pix := make([]byte, w*h*4)
		for i := 0; i < len(pix); i += 4 {
			pix[i], pix[i+1], pix[i+2], pix[i+3] = 19, 127, 233, 255
		}
		for _, radius := range []int{0, 1, 3, 8} {
			out := fastBlur(pix, w, h, radius)
			if len(out) != len(pix) {
				t.Fatalf("bad dimensions: %d x %d", w, h)
			}
			for i := 0; i < len(out); i += 4 {
				if out[i] != 19 || out[i+1] != 127 || out[i+2] != 233 || out[i+3] != 255 {
					t.Fatalf("constant image changed at %d: %v, radius %d", i, out[i:i+4], radius)
				}
			}
		}
	}
}

func TestFastBlurGradient(t *testing.T) {
	w, h := 171, 59
	img := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			img[i] = byte(x)
			img[i+1] = byte(y)
			img[i+2] = 127
			img[i+3] = 255
		}
	}
	out := fastBlur(img, w, h, 3)
	if len(out) != len(img) {
		t.Fatal("size changed")
	}
	for i := 3; i < len(out); i += 4 {
		if out[i] != 255 {
			t.Fatal("alpha channel changed")
		}
	}
}

func TestFastBlurIntoMatchesFastBlur(t *testing.T) {
	w, h := 41, 23
	src := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			src[i] = byte(x * 3)
			src[i+1] = byte(y * 5)
			src[i+2] = 90
			src[i+3] = 255
		}
	}
	owned := fastBlur(src, w, h, 4)
	tmp, dst := acquireBlurScratch(len(src))
	fastBlurInto(src, tmp, dst, w, h, 4)
	if len(owned) != len(dst) {
		t.Fatal("length mismatch")
	}
	for i := range owned {
		if owned[i] != dst[i] {
			t.Fatalf("scratch blur differs at %d: %d vs %d", i, owned[i], dst[i])
		}
	}
	// Reusing scratch must not change a previously copied result.
	copyCheck := append([]byte(nil), dst...)
	fastBlurInto(src, tmp, dst, w, h, 2)
	for i := range copyCheck {
		if copyCheck[i] != owned[i] {
			t.Fatal("caller copy was expected to stay independent of reused scratch")
		}
	}
}

func TestChromaticShiftSkipsTopAndBottom(t *testing.T) {
	rim := 8
	// Top-center: nearest edge is top, must not introduce a horizontal fringe.
	if chromaticShift(40, 40, 1, 80, rim) != 0 {
		t.Fatal("top edge should not use RGB dispersion")
	}
	if chromaticShift(40, 40, 80, 1, rim) != 0 {
		t.Fatal("bottom edge should not use RGB dispersion")
	}
	// Left-center, close to the rim: keep a subtle side dispersion.
	if chromaticShift(1, 80, 40, 40, rim) != 1 {
		t.Fatal("left rim should still disperse")
	}
	if chromaticShift(80, 1, 40, 40, rim) != 1 {
		t.Fatal("right rim should still disperse")
	}
	// Corner: top is at least as close as the side, so no hairline.
	if chromaticShift(1, 80, 1, 80, rim) != 0 {
		t.Fatal("top-left corner should not disperse")
	}
}
