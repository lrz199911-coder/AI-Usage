package main

import "testing"

func TestPanelFineScale(t *testing.T) {
	for _, v := range []int{55, 68, 69, 75, 80, 87, 99, 100, 101, 122, 146, 150} {
		if got := normalizedPanelScale(v, sizeMedium); got != v {
			t.Fatalf("%d became %d", v, got)
		}
		if got := panelZoomFactor(v, sizeMedium); got != float64(v)/100 {
			t.Fatalf("zoom %d=%f", v, got)
		}
	}
	if normalizedPanelScale(0, sizeSmall) != 68 {
		t.Fatal("legacy small should remain 68 percent")
	}
	if normalizedPanelScale(500, sizeSmall) != 150 || normalizedPanelScale(-1, sizeMedium) != 55 {
		t.Fatal("clamp failed")
	}
	if panelPresetIndex(sizeMedium, 87) != customPanelSizeIndex {
		t.Fatal("custom preset missing")
	}
	if panelPresetIndex(sizeSmall, 68) != sizeIndex(sizeSmall) {
		t.Fatal("saved preset mismatch")
	}
	if preset, ok := panelPresetForScale(100); !ok || preset != sizeMedium {
		t.Fatal("preset map mismatch")
	}
}
