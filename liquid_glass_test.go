package main

import (
	"math"
	"testing"
	"time"
)

func TestGlassPlanAlpha(t *testing.T) {
	w, h := 4, 1
	pre := make([]byte, w*h*4)
	post := make([]byte, w*h*4)
	post[3*4] = 9 // pixel 3 touched by GDI text
	fg := newCanvas(w, h)
	fg.Pix[1*4+3] = 255 // pixel 1 fully covered by a glass body
	fg.Pix[2*4+3] = 128
	p := glassPlanAlpha(pre, post, fg, w, h, .6)
	if p[0] != 153 {
		t.Fatalf("bare pane %d", p[0])
	}
	if p[1] != 255 || p[3] != 255 {
		t.Fatalf("covered/text must stay opaque: %v", p)
	}
	if p[2] <= p[0] || p[2] >= 255 {
		t.Fatalf("partial coverage %v", p)
	}
	all := glassPlanAlpha(pre, post, fg, w, h, 1)
	for _, v := range all {
		if v != 255 {
			t.Fatal("pane alpha 1 must be opaque everywhere")
		}
	}
	if osGlassPaneAlpha(100) > .451 || osGlassPaneAlpha(1) > .601 || osGlassPaneAlpha(42) >= osGlassPaneAlpha(10) {
		t.Fatal("pane alpha mapping")
	}
}

func TestLensEdgesStaysInsideCard(t *testing.T) {
	c := newCanvas(200, 120)
	paintGlassBackdrop(c, grect{0, 0, 200, 120}, 1, 0)
	before := append([]byte(nil), c.Pix...)
	g := grect{40, 20, 120, 80}
	c.lensEdges(g, 16, 12, 8)
	changed := 0
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			i := (y*c.W + x) * 4
			if c.Pix[i] != before[i] || c.Pix[i+1] != before[i+1] || c.Pix[i+2] != before[i+2] {
				if !g.contains(float64(x)+.5, float64(y)+.5) {
					t.Fatalf("lens touched pixel outside the card at %d,%d", x, y)
				}
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("lens had no effect on the backdrop")
	}
}

// The glossy capsule keeps the four remaining-percent bands recognisable.
func TestGlassBarKeepsFourBands(t *testing.T) {
	defer applyTheme(themeCeramic)
	for _, th := range themeCatalog {
		applyTheme(th.Key)
		for _, tc := range []struct {
			used float64
			want string
		}{{10, "blue"}, {35, "green"}, {65, "yellow"}, {90, "red"}} {
			c := newCanvas(120, 20)
			c.fillPath(rrPath(grect{0, 0, 120, 20}, 0), solidPaint(th.Panel1))
			bar := grect{10, 6, 100, 9}
			drawGlassBar(c, bar, 100, tc.used, 1)
			// sample the lower-middle of the capsule (below the gloss band)
			i := ((12)*c.W + 50) * 4
			b, g, r := float64(c.Pix[i]), float64(c.Pix[i+1]), float64(c.Pix[i+2])
			got := ""
			switch {
			case b > r && b > g:
				got = "blue"
			case g > r && g > b:
				got = "green"
			case r > b && g > b && g > r*.6:
				got = "yellow"
			case r > g && r > b:
				got = "red"
			}
			if got != tc.want {
				t.Errorf("%s used %.0f: capsule colour %v,%v,%v reads %q, want %q", th.Name, tc.used, r, g, b, got, tc.want)
			}
		}
	}
}

func TestSettingsGlassBaseRenderTime(t *testing.T) {
	defer func() {
		svClientW, svClientH = 0, 0
		settingsScroll = 0
		applySettingsLayout(settingsClientW, settingsClientH)
	}()
	// 250% DPI, a large client: the cached backdrop (aurora + lensed glass
	// cards) is rebuilt only on resize/theme change, never on mouse move.
	svClientW, svClientH = 1650, 1980
	applySettingsLayout(660, 792)
	start := time.Now()
	c := newCanvas(1650, 1980)
	renderSettingsBase(c, 2.5)
	d := time.Since(start)
	t.Logf("settings glass base at 250%%: %v", d)
	if d > 1500*time.Millisecond {
		t.Fatalf("base render too slow: %v", d)
	}
	_ = math.Pi
}

func TestOSGlassMethodByBuild(t *testing.T) {
	for _, c := range []struct {
		b uint32
		m int
	}{{26100, osGlassMethodDWM}, {22631, osGlassMethodDWM}, {22621, osGlassMethodDWM}, {22000, osGlassMethodAcrylic}, {19045, osGlassMethodAcrylic}, {17134, osGlassMethodAcrylic}, {16299, osGlassMethodBlur}} {
		if got := osGlassMethodFor(c.b); got != c.m {
			t.Fatalf("build %d: method %d want %d", c.b, got, c.m)
		}
	}
}

func TestGlassPaneAlphaRanges(t *testing.T) {
	for f := 1; f <= 100; f++ {
		if a := osGlassPaneAlpha(f); a < .45-1e-9 || a > .60+1e-9 {
			t.Fatalf("os pane alpha %v at %d", a, f)
		}
		if a := drawnGlassPaneAlpha(f); a < .62-1e-9 || a > .78+1e-9 {
			t.Fatalf("drawn pane alpha %v at %d", a, f)
		}
	}
}
