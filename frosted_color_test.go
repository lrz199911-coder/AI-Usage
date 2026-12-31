package main

import "testing"

func TestFrostedTintEndpoints(t *testing.T) {
	for _, v := range []byte{0, 35, 127, 220, 255} {
		if got := frostedTint(v, 255, 0); got != v {
			t.Fatalf("zero fog changed pixel %d: %d", v, got)
		}
		if got := frostedTint(v, 245, 255); got != 245 {
			t.Fatalf("full fog mismatch: %d", got)
		}
	}
}
func TestFrostedTintSoftensDarkBackground(t *testing.T) {
	if got := frostedTint(20, 245, 160); got < 150 || got > 180 {
		t.Fatalf("unexpected frosted lightening: %d", got)
	}
	if frostedTint(60, 244, 146) >= frostedTint(200, 244, 146) {
		t.Fatal("frosted veil should preserve background color contrast")
	}
}

func TestFrostedTransmissionClamp(t *testing.T) {
	if normalizeFrostedTransmission(-5) != 0 || normalizeFrostedTransmission(121) != 100 || normalizeFrostedTransmission(42) != 42 {
		t.Fatal("transmission range invalid")
	}
}
func TestFrostedTransmissionMonotonic(t *testing.T) {
	prev := 255
	for v := 0; v <= 100; v++ {
		fog := int(frostedVeilForTransmission(v, 0, 300))
		if fog > prev {
			t.Fatalf("opacity increased at %d%%", v)
		}
		prev = fog
	}
	if frostedVeilForTransmission(0, 0, 100) != 255 || frostedVeilForTransmission(100, 0, 100) != 0 {
		t.Fatal("transmission endpoints invalid")
	}
}
func TestFrostedVisibilityMix(t *testing.T) {
	src, milky := byte(30), byte(240)
	strong := frostedTint(src, milky, frostedVeilForTransmission(80, 0, 100))
	weak := frostedTint(src, milky, frostedVeilForTransmission(20, 0, 100))
	if strong >= weak {
		t.Fatalf("high transmission should show darker desktop: %d >= %d", strong, weak)
	}
}

func TestFrostTintPixels(t *testing.T) {
	base := []byte{10, 20, 30, 255, 200, 210, 220, 255}
	out := make([]byte, 8)
	if !frostTintPixels(base, 2, 1, 0, [3]float64{}, out) {
		t.Fatal("tint failed")
	}
	// transmission 0 = fully veiled toward 244/248/252
	if out[0] != 244 || out[1] != 248 || out[2] != 252 || out[3] != 255 {
		t.Fatalf("opaque veil: %v", out[:4])
	}
	if !frostTintPixels(base, 2, 1, 100, [3]float64{0, 0, 0}, out) {
		t.Fatal("clear tint failed")
	}
	// transmission 100 still adds a tiny vertical term (y=0 so +0)
	if out[0] != 10 || out[4] != 200 {
		t.Fatalf("full transmission should keep the base, got %v", out)
	}
	if frostTintPixels(base[:3], 2, 1, 50, [3]float64{}, out) {
		t.Fatal("short buffer should fail")
	}
}
