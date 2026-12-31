package main

import (
	"math"
	"testing"
)

func TestCoverageAreaMatchesGeometry(t *testing.T) {
	// a 10.5 x 7.25 rect at fractional offset: total coverage == area
	p := newPath()
	p.MoveTo(3.25, 2.5)
	p.LineTo(13.75, 2.5)
	p.LineTo(13.75, 9.75)
	p.LineTo(3.25, 9.75)
	p.Close()
	m := p.coverage(32, 32)
	sum := 0.0
	for _, a := range m.A {
		sum += float64(a)
	}
	if math.Abs(sum-10.5*7.25) > 0.01 {
		t.Fatalf("area %v", sum)
	}
	// circle area within 0.5%
	c := newPath().Ellipse(20, 20, 12, 12).coverage(64, 64)
	sum = 0
	for _, a := range c.A {
		sum += float64(a)
	}
	if math.Abs(sum-math.Pi*144)/(math.Pi*144) > 0.005 {
		t.Fatalf("circle area %v", sum)
	}
}

func TestNonzeroHolesFromOppositeWinding(t *testing.T) {
	p := newPath()
	svgPathInto(p, "M0 0H20V20H0Z M5 5V15H15V5Z") // inner square reversed
	m := p.coverage(20, 20)
	if m.at(10, 10) > 0.01 || m.at(2, 2) < 0.99 {
		t.Fatal("hole not cut")
	}
}

func TestSVGArcAndRelative(t *testing.T) {
	p := newPath()
	svgPathInto(p, "m10 10a5 5 0 1 0 10 0a5 5 0 1 0-10 0z")
	x0, y0, x1, y1, ok := p.bounds()
	if !ok || math.Abs(x0-10) > .05 || math.Abs(x1-20) > .05 || math.Abs(y0-5) > .05 || math.Abs(y1-15) > .05 {
		t.Fatalf("arc bounds %v %v %v %v", x0, y0, x1, y1)
	}
	toks := svgTokens("M1.5-2.25.5.5e1l1e-1,2")
	want := []string{"M", "1.5", "-2.25", ".5", ".5e1", "l", "1e-1", "2"}
	if len(toks) != len(want) {
		t.Fatalf("%v", toks)
	}
	for i := range want {
		if toks[i] != want[i] {
			t.Fatalf("%v", toks)
		}
	}
}

func TestBlurPreservesMassAndShadowCache(t *testing.T) {
	m := newPath().RoundRect(10, 10, 20, 12, 4).coverage(64, 64)
	sum := func(g *gmask) float64 {
		s := 0.0
		for _, a := range g.A {
			s += float64(a)
		}
		return s
	}
	b := m.blur(3)
	if math.Abs(sum(b)-sum(m))/sum(m) > 0.01 {
		t.Fatal("blur mass")
	}
	c1 := newCanvas(80, 80)
	c2 := newCanvas(80, 80)
	sp := shadowSpec{0, 4, 10, -2, ssSh(.4), false}
	c1.dropShadow(grect{10.25, 10.5, 30, 20}, 8, sp, false)
	c2.dropShadow(grect{10.25, 10.5, 30, 20}, 8, sp, false) // cached path
	for i := range c1.Pix {
		if c1.Pix[i] != c2.Pix[i] {
			t.Fatal("cached shadow differs")
		}
	}
}

func TestLayerOriginMatchesFullCanvas(t *testing.T) {
	full := newCanvas(60, 60)
	full.surface(grect{12, 14, 30, 20}, 8, solidPaint(ssCard), shRaised(1), false)
	lay := newLayer(grect{0, 0, 60, 60})
	lay.surface(grect{12, 14, 30, 20}, 8, solidPaint(ssCard), shRaised(1), false)
	sub := newLayer(grect{5, 5, 50, 50})
	sub.surface(grect{12, 14, 30, 20}, 8, solidPaint(ssCard), shRaised(1), false)
	back := newCanvas(60, 60)
	back.drawImage(sub, 0, 0, 1)
	for y := 8; y < 50; y++ {
		for x := 8; x < 50; x++ {
			i := (y*60 + x) * 4
			for k := 0; k < 4; k++ {
				if d := int(full.Pix[i+k]) - int(back.Pix[i+k]); d > 1 || d < -1 {
					t.Fatalf("layer mismatch at %d,%d", x, y)
				}
			}
		}
	}
}

func TestPanelForegroundIsPureSourceOver(t *testing.T) {
	// drag overlay extraction relies on: out = F + bg*(1-a)
	d := samplePanelData()
	w, h := 316, previewLogicalHeight(5, false)
	black, whiteC := newCanvas(w, h), newCanvas(w, h)
	for i := 0; i < len(whiteC.Pix); i++ {
		whiteC.Pix[i] = 255
	}
	for i := 3; i < len(black.Pix); i += 4 {
		black.Pix[i] = 255
	}
	renderPanelForeground(black, d, 1)
	renderPanelForeground(whiteC, d, 1)
	fg := make([]byte, w*h*4)
	if !extractForegroundAlpha(black.Pix, whiteC.Pix, fg) {
		t.Fatal("extract failed")
	}
	var pc panelLayerCache
	l1, _ := pc.get(d, w, h, 1)
	l2, _ := pc.get(d, w, h, 1)
	if l1 != l2 {
		t.Fatal("panel layer not cached")
	}
}
