package main

import "math"

// App mark (t46u): a Soft3D rounded tile with a usage-gauge ring around a
// four-point AI sparkle. One vector design feeds the in-app logo tile
// (theme-tinted) and the static exe / tray / window ICO frames (default
// palette), with hand-tuned detail levels so small sizes stay crisp.

const logoRadius = 0.27

// Default (static) icon palette: violet → pink → apricot, deeper than the
// old mark so it stays readable on white Explorer and dark taskbars.
var (
	appIcon0 = hexc("#7A4BE0")
	appIcon1 = hexc("#E25D9F")
	appIcon2 = hexc("#FF9E5E")
)

// Fat four-point sparkle (24-unit box): thick arms survive 16 px.
const sparkleFat = "M12 1.6C13.25 7.9 16.1 10.75 22.4 12C16.1 13.25 13.25 16.1 12 22.4C10.75 16.1 7.9 13.25 1.6 12C7.9 10.75 10.75 7.9 12 1.6Z"

// Slim sparkle for large sizes (more elegant concave arms).
const sparkleSlim = "M12 1C12.7 8.3 15.7 11.3 23 12C15.7 12.7 12.7 15.7 12 23C11.3 15.7 8.3 12.7 1 12C8.3 11.3 11.3 8.3 12 1Z"

// ringPath builds a closed annular arc (with round caps) from a0 to a1
// (radians, clockwise from 12 o'clock) – filled, not stroked, for crisp AA.
func ringPath(cx, cy, r, w, a0, a1 float64) *gpath {
	p := newPath()
	n := int(math.Max(24, (a1-a0)*r/1.5))
	pt := func(a, rr float64) (float64, float64) {
		return cx + rr*math.Sin(a), cy - rr*math.Cos(a)
	}
	ro, ri := r+w/2, r-w/2
	x, y := pt(a0, ro)
	p.MoveTo(x, y)
	for i := 1; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		x, y = pt(a, ro)
		p.LineTo(x, y)
	}
	for i := n; i >= 0; i-- {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		x, y = pt(a, ri)
		p.LineTo(x, y)
	}
	p.Close()
	ex, ey := pt(a0, r)
	p.Ellipse(ex, ey, w/2, w/2)
	ex, ey = pt(a1, r)
	p.Ellipse(ex, ey, w/2, w/2)
	return p
}

// drawLogoMark paints the tile + gauge + sparkle at (x,y) with side s
// (device pixels). Detail adapts to the pixel size.
func drawLogoMark(c *gcanvas, x, y, s float64, l0, l1, l2 gcolor) {
	t := grect{x, y, s, s}
	rad := s * logoRadius
	deep := lerpColor(l0, rgbaC(0, 0, 0, 1), .45)
	c.fillPath(rrPath(t, rad), lin(x, y, x+s, y+s, l0, l1, l2))
	cx, cy := x+s*.5, y+s*.5
	switch {
	case s < 22:
		// 16–21 px: no gloss blur, fat sparkle, a crisp 1px dark rim so the
		// tile edge reads on white backgrounds.
		gs := s * .80
		p := svgPath(sparkleFat, 0, 0, 24, 24, cx-gs/2, cy-gs/2, gs, gs)
		c.fillPath(p, solidPaint(white(1)))
		c.insetShadow(t, rad, shadowSpec{0, 0, 0, math.Max(1, s*.06), withA(deep, .35), true})
	case s < 40:
		// 22–39 px: gauge ring (track + 72% arc) and fat sparkle.
		c.fillPath(rrPath(grect{x, y, s, s * .5}, rad), solidPaint(white(.12)))
		rw := math.Max(1.6, s*.085)
		r := s*.36 - rw/2
		c.fillPath(ringPath(cx, cy, r, rw, 0, 2*math.Pi-0.0001), solidPaint(white(.30)))
		c.fillPath(ringPath(cx, cy, r, rw, -0.35*math.Pi, 1.1*math.Pi), solidPaint(white(.96)))
		gs := s * .46
		p := svgPath(sparkleFat, 0, 0, 24, 24, cx-gs/2, cy-gs/2, gs, gs)
		c.fillPath(p, solidPaint(white(1)))
		c.insetShadow(t, rad, shadowSpec{0, math.Max(1, s*.03), 0, 0, white(.40), true})
		c.insetShadow(t, rad, shadowSpec{0, 0, 0, math.Max(1, s*.035), withA(deep, .30), true})
	default:
		// 40 px+: full Soft3D – gloss, soft glyph shadow, slim sparkle, spark dot.
		c.fillPath(rrPath(grect{x, y, s, s * .52}, rad), lin(0, y, 0, y+s*.52, white(.26), white(.04)))
		rw := s * .075
		r := s*.355 - rw/2
		c.fillPath(ringPath(cx, cy, r, rw, 0, 2*math.Pi-0.0001), solidPaint(white(.26)))
		arc := ringPath(cx, cy, r, rw, -0.35*math.Pi, 1.1*math.Pi)
		gs := s * .44
		sp := svgPath(sparkleSlim, 0, 0, 24, 24, cx-gs/2, cy-gs/2, gs, gs)
		for _, pth := range []*gpath{arc, sp} {
			if m := c.cov(pth); m != nil {
				c.fillMask(m.blur(s*.022).shift(0, int(math.Round(s*.022))), solidPaint(withA(deep, .38)))
			}
		}
		c.fillPath(ringPath(cx, cy, r, rw, -0.35*math.Pi, 1.1*math.Pi), solidPaint(white(.97)))
		c.fillPath(svgPath(sparkleSlim, 0, 0, 24, 24, cx-gs/2, cy-gs/2, gs, gs), solidPaint(white(1)))
		// small spark at the arc's open end
		a := -0.35*math.Pi - 0.32
		c.fillPath(newPath().Ellipse(cx+(r)*math.Sin(a), cy-(r)*math.Cos(a), s*.032, s*.032), solidPaint(white(.92)))
		c.insetShadow(t, rad, shadowSpec{0, s * .025, 0, 0, white(.50), true})
		c.insetShadow(t, rad, shadowSpec{0, -s * .05, s * .09, 0, withA(deep, .22), true})
		c.insetShadow(t, rad, shadowSpec{0, 0, 0, math.Max(1, s*.008), withA(deep, .30), true})
	}
}

// renderAppIcon renders one square ICO frame (transparent background) in
// the default palette. Small frames use the full cell; large frames leave a
// margin for a soft contact shadow, like Windows 11 app icons.
func renderAppIcon(size int) *gcanvas {
	c := newCanvas(size, size)
	s := float64(size)
	var pad float64
	switch {
	case size <= 24:
		pad = 0
	case size <= 32:
		pad = 1
	case size <= 48:
		pad = 2
	default:
		pad = math.Round(s * .055)
	}
	ts := s - 2*pad
	y := pad
	if size >= 48 {
		y = pad - math.Round(s*.012)
		c.dropShadow(grect{pad, y, ts, ts}, ts*logoRadius, shadowSpec{0, s * .025, s * .05, -s * .01, rgbaC(60, 20, 70, .38), false}, false)
	}
	drawLogoMark(c, pad, y, ts, appIcon0, appIcon1, appIcon2)
	return c
}
