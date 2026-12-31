package main

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestGrainTileZeroMeanAndWraps(t *testing.T) {
	var sum, sq float64
	for y := 0; y < grainTile; y++ {
		for x := 0; x < grainTile; x++ {
			v := float64(grainAt(x, y))
			sum += v
			sq += v * v
			if grainAt(x, y) != grainAt(x+grainTile, y-grainTile) {
				t.Fatal("tile must wrap")
			}
		}
	}
	n := float64(grainTile * grainTile)
	if math.Abs(sum/n) > .01 || math.Abs(math.Sqrt(sq/n)-1) > .05 {
		t.Fatalf("mean %.3f std %.3f", sum/n, math.Sqrt(sq/n))
	}
	if grainAt(-1, -1) != grainAt(grainTile-1, grainTile-1) {
		t.Fatal("negative coords")
	}
}

func TestGrainRRectStaysSubtleAndInside(t *testing.T) {
	c := newCanvas(200, 120)
	c.fillPath(rrPath(grect{0, 0, 200, 120}, 0), solidPaint(rgbaC(150, 170, 210, 1)))
	before := append([]byte(nil), c.Pix...)
	c.grainRRect(grect{20, 20, 160, 80}, 20, 1)
	var maxD, changed int
	for y := 0; y < 120; y++ {
		for x := 0; x < 200; x++ {
			i := (y*200 + x) * 4
			d := int(c.Pix[i]) - int(before[i])
			if d < 0 {
				d = -d
			}
			if d > maxD {
				maxD = d
			}
			if d != 0 {
				changed++
				if x < 20 || x >= 180 || y < 20 || y >= 100 {
					t.Fatalf("grain outside rect at %d,%d", x, y)
				}
			}
			if c.Pix[i+3] != 255 {
				t.Fatal("alpha must not change")
			}
		}
	}
	if maxD == 0 || maxD > 16 {
		t.Fatalf("grain amplitude max %d", maxD)
	}
	if changed < 160*80/3 {
		t.Fatalf("grain too sparse: %d", changed)
	}
	// corners are clipped by the radius
	if c.Pix[(20*200+20)*4] != before[(20*200+20)*4] {
		t.Fatal("rounded corner pixel must stay untouched")
	}
}

func TestGrainOnTransparentLayerKeepsPremultiplied(t *testing.T) {
	c := newCanvas(80, 60)
	c.fillPath(rrPath(grect{0, 0, 80, 60}, 0), solidPaint(withA(white(1), .4)))
	c.grainRRect(grect{0, 0, 80, 60}, 0, 1)
	for i := 0; i < len(c.Pix); i += 4 {
		a := c.Pix[i+3]
		if c.Pix[i] > a || c.Pix[i+1] > a || c.Pix[i+2] > a {
			t.Fatal("premultiplied colour exceeds alpha")
		}
	}
}

func TestSaturateCanvas(t *testing.T) {
	c := newCanvas(2, 1)
	c.fillPath(rrPath(grect{0, 0, 2, 1}, 0), solidPaint(rgbaC(200, 120, 120, 1)))
	saturateCanvas(c, 1.5)
	if !(c.Pix[2] > 200 && c.Pix[0] < 120) {
		t.Fatalf("not more saturated: %v", c.Pix[:4])
	}
	g := newCanvas(1, 1)
	g.fillPath(rrPath(grect{0, 0, 1, 1}, 0), solidPaint(rgbaC(90, 90, 90, 1)))
	saturateCanvas(g, 1.8)
	if g.Pix[0] != 90 || g.Pix[1] != 90 || g.Pix[2] != 90 {
		t.Fatal("grey must stay grey")
	}
}

func TestGlassStyleConfig(t *testing.T) {
	if normalizeGlassStyle("") != glassStyleFrosted || normalizeGlassStyle("bogus") != glassStyleFrosted || normalizeGlassStyle("liquid") != glassStyleLiquid {
		t.Fatal("normalize")
	}
	var c Config
	if err := json.Unmarshal([]byte(`{"glass_style":"liquid"}`), &c); err != nil || c.GlassStyle != "liquid" {
		t.Fatal("json field")
	}
	b, _ := json.Marshal(Config{})
	if string(b) == "" || contains(string(b), "glass_style") {
		t.Fatal("empty glass_style must be omitted")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// Both glass styles must render every surface across DPIs without panic and
// the frosted base must stay cheap enough for live resize.
func TestBothGlassStylesRenderAndStayFast(t *testing.T) {
	defer crashSetup(t)()
	prev := glassFrosted
	defer func() { glassFrosted = prev }()
	for _, fr := range []bool{true, false} {
		glassFrosted = fr
		for _, sc := range []float64{1, 1.75, 2.5} {
			for _, th := range themeCatalog {
				for _, frost := range []int{0, 42, 100} {
					renderAllSurfaces(t, th.Key, frost, sc, int(660*sc), int(637*sc), 0)
				}
			}
		}
	}
	glassFrosted = true
	applyTheme(themeCeramic)
	start := time.Now()
	c := newCanvas(1650, 1980)
	renderSettingsBase(c, 2.5)
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Fatalf("frosted settings base took %v", d)
	}
}

func TestFrostedFaceRimIsUniformAndLightBottom(t *testing.T) {
	prev := glassFrosted
	defer func() { glassFrosted = prev }()
	glassFrosted = true
	applyTheme(themeCeramic)
	c := newCanvas(200, 120)
	c.fillPath(rrPath(grect{0, 0, 200, 120}, 0), solidPaint(rgbaC(90, 100, 130, 1)))
	g := grect{30, 20, 140, 80}
	c.glassFace(g, 18, 1, defaultGlass(), nil)
	lum := func(x, y int) float64 {
		i := (y*200 + x) * 4
		return float64(c.Pix[i]) + float64(c.Pix[i+1]) + float64(c.Pix[i+2])
	}
	// Left and right rim brightness are close (uniform, not lit from one side).
	l, r := lum(30, 60), lum(169, 60)
	if math.Abs(l-r) > 30 {
		t.Fatalf("rim not uniform: %v vs %v", l, r)
	}
	// Bottom inner line is lighter than the face just above it (reference: white .18 inset).
	if lum(100, 98) < lum(100, 92) {
		t.Fatalf("bottom inset line should be light: %v %v", lum(100, 98), lum(100, 92))
	}
}
