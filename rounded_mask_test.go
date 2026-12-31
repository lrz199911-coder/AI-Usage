package main

import "testing"

func TestRoundedMaskSymmetryAndCorners(t *testing.T) {
	for _, whr := range [][3]int{{62, 38, 16}, {316, 300, 22}, {93, 57, 23}, {475, 450, 33}} {
		w, h, r := whr[0], whr[1], whr[2]
		for x := 0; x < w; x++ {
			for y := 0; y < h; y++ {
				a := roundedMask(x, y, w, h, float64(r))
				if b := roundedMask(w-1-x, y, w, h, float64(r)); a != b {
					t.Fatalf("x asymmetric at %d,%d: %d/%d", x, y, a, b)
				}
				if b := roundedMask(x, h-1-y, w, h, float64(r)); a != b {
					t.Fatalf("y asymmetric at %d,%d: %d/%d", x, y, a, b)
				}
			}
		}
		if roundedMask(0, 0, w, h, float64(r)) != 0 {
			t.Fatalf("corner not transparent %dx%d", w, h)
		}
		if roundedMask(w/2, h/2, w, h, float64(r)) != 255 {
			t.Fatalf("center not opaque %dx%d", w, h)
		}
		if roundedMask(w/2, 0, w, h, float64(r)) < 200 {
			t.Fatalf("top center not opaque %dx%d", w, h)
		}
	}
}

func TestRoundedMaskAntialias(t *testing.T) {
	w, h, r := 93, 57, 23.25
	found := false
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := roundedMask(x, y, w, h, r)
			if a > 0 && a < 255 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("anti-aliased pixels not generated")
	}
}
