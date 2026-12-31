package main

import "testing"

func TestSizePresetsRoundTrip(t *testing.T) {
	for _, name := range []string{sizeSmall, sizeMedium, sizeLarge, sizeXLarge} {
		if got := indexSize(sizeIndex(name)); got != name {
			t.Fatalf("%s => %s", name, got)
		}
	}
	if normalizeSize("") != sizeMedium || normalizeSize("unknown") != sizeMedium {
		t.Fatal("old settings must default to medium")
	}
}

func TestSizePresetsGrowMonotonically(t *testing.T) {
	previous := 0
	for _, name := range []string{sizeSmall, sizeMedium, sizeLarge, sizeXLarge} {
		width := scaledSize(316, name)
		if width <= previous {
			t.Fatalf("width not increasing: %s=%d", name, width)
		}
		previous = width
	}
	if scaledSize(316, sizeMedium) != 316 || scaledSize(62, sizeMedium) != 62 {
		t.Fatal("medium must preserve V2.7 geometry")
	}
}
