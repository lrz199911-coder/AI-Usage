package main

import "testing"

func TestPatchOldPopupPixels(t *testing.T) {
	// Previous hidden backdrop: a 4x3 BGRA grid with unique blue channel.
	old := rawCaptureFrame{pixels: make([]byte, 4*3*4), x: 100, y: 100, w: 4, h: 3, scale: 2}
	for i := 0; i < 12; i++ {
		old.pixels[i*4] = byte(20 + i)
		old.pixels[i*4+3] = 255
	}
	// A new capture moves right 2 physical pixels. Its upper-left 3 columns
	// overlap the old visible preview; the fourth column is newly exposed.
	raw := make([]byte, 4*3*4)
	for i := 0; i < 12; i++ {
		raw[i*4] = 250
		raw[i*4+3] = 255
	}
	patchOldPopupPixels(raw, 102, 100, 4, 3, 2, screenRect{L: 100, T: 100, R: 108, B: 106}, old)
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			got := raw[(y*4+x)*4]
			want := old.pixels[(y*4+(x+1))*4]
			if got != want {
				t.Fatalf("overlap pixel (%d,%d): got %d want %d", x, y, got, want)
			}
		}
		if raw[(y*4+3)*4] != 250 {
			t.Fatalf("newly exposed pixel changed in row %d", y)
		}
	}
}

func TestPatchDoesNotTouchMissingOrOutsideData(t *testing.T) {
	raw := []byte{1, 2, 3, 255, 4, 5, 6, 255}
	patchOldPopupPixels(raw, 0, 0, 2, 1, 1, screenRect{0, 0, 1, 1}, rawCaptureFrame{})
	if raw[0] != 1 || raw[4] != 4 {
		t.Fatal("an empty cache modified captured data")
	}
}

func TestReferenceChromaticShiftNoTopBottomLine(t *testing.T) {
	// RGB dispersion must be zero in the thin top and bottom edge strips.
	for x := 0; x < 30; x++ {
		if chromaticShift(x, 29-x, 0, 49, 8) != 0 {
			t.Fatalf("top fringe at x=%d", x)
		}
		if chromaticShift(x, 29-x, 49, 0, 8) != 0 {
			t.Fatalf("bottom fringe at x=%d", x)
		}
	}
	if chromaticShift(0, 29, 25, 24, 8) != 1 {
		t.Fatal("left side dispersion should remain")
	}
}
