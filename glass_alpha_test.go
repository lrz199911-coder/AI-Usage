package main

import "testing"

func TestAcrylicForegroundAlpha(t *testing.T) {
	bg := acrylicForegroundAlpha(251, 245, 237)
	if bg >= 190 || bg < 140 {
		t.Fatalf("background should be translucent: %d", bg)
	}
	text := acrylicForegroundAlpha(40, 40, 40)
	if text != 255 {
		t.Fatalf("dark text should be opaque: %d", text)
	}
	if mid := acrylicForegroundAlpha(245, 239, 230); mid <= bg || mid >= 255 {
		t.Fatalf("expected smooth transition: %d", mid)
	}
}
