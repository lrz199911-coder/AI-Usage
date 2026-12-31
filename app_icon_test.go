package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

var appIconSizes = []int{16, 20, 24, 32, 48, 64, 128, 256}

func TestAppIconFramesReadable(t *testing.T) {
	for _, sz := range appIconSizes {
		c := renderAppIcon(sz)
		at := func(x, y int) (r, g, b, a byte) {
			i := (y*c.W + x) * 4
			return c.Pix[i+2], c.Pix[i+1], c.Pix[i], c.Pix[i+3]
		}
		// Sparkle core is white and opaque at every size.
		r, g, b, a := at(sz/2, sz/2)
		if a < 250 || r < 235 || g < 235 || b < 235 {
			t.Fatalf("%dpx: sparkle centre not crisp white: %d %d %d %d", sz, r, g, b, a)
		}
		// Tile body (off the glyph) is the saturated gradient, not washed out.
		_, _, _, a = at(sz/2, int(float64(sz)*0.06)+1)
		if a < 200 {
			t.Fatalf("%dpx: tile top edge too transparent (%d)", sz, a)
		}
		r, g, b, _ = at(int(float64(sz)*0.14)+1, sz/2)
		mx, mn := max3(r, g, b), min3(r, g, b)
		if int(mx)-int(mn) < 60 {
			t.Fatalf("%dpx: tile colour too grey at the edge: %d %d %d", sz, r, g, b)
		}
		// Corners stay transparent (rounded tile).
		if _, _, _, a = at(0, 0); a > 40 {
			t.Fatalf("%dpx: corner not transparent (%d)", sz, a)
		}
	}
}

func max3(a, b, c byte) byte {
	if b > a {
		a = b
	}
	if c > a {
		a = c
	}
	return a
}
func min3(a, b, c byte) byte {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

// TestExportAppIconFrames writes the ICO frames as PNG (BOTAI_ICON_DIR) for
// tools/build_icon.py, which packs AIQuotaFloat.ico and the .syso.
func TestExportAppIconFrames(t *testing.T) {
	dir := os.Getenv("BOTAI_ICON_DIR")
	if dir == "" {
		t.Skip("BOTAI_ICON_DIR not set")
	}
	os.MkdirAll(dir, 0o755)
	for _, sz := range append(appIconSizes, 1024) {
		f, err := os.Create(filepath.Join(dir, "icon-"+strconv.Itoa(sz)+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, canvasImage(renderAppIcon(sz)))
		f.Close()
	}
}
