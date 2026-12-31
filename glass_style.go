package main

import "math"

// Liquid-glass look (t47u), drawn natively with softgfx. Inspired by Apple's
// Liquid Glass: frosted, tinted faces; a bright specular sheen on top; a thin
// bright rim plus a darker inner rim that fake edge refraction; true lensing
// of our own drawn backdrop at card rims (lensEdges); soft shadows; pill
// shaped chips, tabs, buttons, toggles and slider thumbs; glossy capsules.
//
// Real background blur (the desktop behind the window) can only come from
// the OS compositor; see os_glass_windows.go. Everything here is painted.

// glassOpts describes one glass body.
type glassOpts struct {
	Tint   gcolor  // face tint (alpha ignored)
	Alpha  float64 // face opacity (0..1)
	Shadow float64 // drop-shadow strength (0 = none)
	Sheen  float64 // specular sheen strength (1 = default)
	Rim    float64 // rim light strength (1 = default)
	Accent bool    // coloured glass (stronger sheen, white rim)
}

// glassFaceTint is the neutral face colour of the current theme's glass.
func glassFaceTint() gcolor {
	if themeIsDark {
		return hexc("#24242C")
	}
	return lerpColor(ssHL, ssCard, .55)
}

// glassDeep is a darker shade of the theme used for inner rims/shadows.
func glassDeep() gcolor {
	if themeIsDark {
		return rgbaC(0, 0, 0, 1)
	}
	return lerpColor(ssPurpleInk, ssInk, .35)
}

func defaultGlass() glassOpts {
	a := .52
	if themeIsDark {
		a = .62
	}
	return glassOpts{Tint: glassFaceTint(), Alpha: a, Shadow: 1, Sheen: 1, Rim: 1}
}

// glassFace paints a glass body over whatever is already on c.
func (c *gcanvas) glassFace(g grect, rad, u float64, o glassOpts, face paint) {
	if g.W <= 0 || g.H <= 0 {
		return
	}
	dark := themeIsDark
	rim := o.Rim
	// Liquid-glass tokens (research: xenitV1 tokens / Atrium):
	// inner glow 7 DIP (.30 light / .10 dark), bottom inner dark edge .14,
	// uneven 135° rim .90 → .16 → .55 (dark .42 → .06 → .20),
	// 0.5 DIP top inner highlight .85 (dark .22).
	glow := .30
	hi, mid, lo, top := .90, .16, .55, .85
	if dark {
		glow = .10
		hi, mid, lo, top = .42, .06, .20, .22
	}
	if o.Accent {
		glow, hi, mid, lo, top = .26, .85, .22, .50, .80
	}
	sp := sdfParams{U: u}
	fr := glassFrosted
	if fr {
		// Reference: border white .55, inset top white .72, inset bottom
		// white .18; dark preset .22 / .18 / black .25. Rim is uniform.
		hi, mid, lo, top = .58, .52, .54, .72
		glow = .08
		if dark {
			hi, mid, lo, top = .24, .20, .22, .18
			glow = .05
		}
		if o.Accent {
			hi, mid, lo, top = .80, .66, .70, .75
			glow = .16
		}
	}
	if fr && o.Shadow > 0 {
		// One soft tinted shadow (0 18px 40px rgba(6,54,127,.14), scaled to
		// card size) + a hairline contact shadow.
		sa := .15
		if dark {
			sa = .50
		}
		sp.ShadowA, sp.ShadowC, sp.ShadowDY, sp.ShadowSigma = sa*o.Shadow, frostedShadowTint(), 7*u, 11*u
		sp.ContactA, sp.ContactDY, sp.ContactSigma = .05*o.Shadow, 1*u, 1.5*u
	} else if o.Shadow > 0 {
		// Two-layer soft shadow: ambient y+8 blur 26, contact y+1 blur 3.
		sa, ca := .10, .06
		if dark {
			sa, ca = .55, .40
		}
		sp.ShadowA, sp.ShadowC, sp.ShadowDY, sp.ShadowSigma = sa*o.Shadow*1.6, ssSh(1), 8*u*.75, 13*u*.75
		sp.ContactA, sp.ContactDY, sp.ContactSigma = ca*o.Shadow*1.6, 1*u, 1.5*u
	}
	if face == nil && fr {
		// Flat milky face: white-leaning tint at a single opacity.
		t := lerpColor(o.Tint, white(1), .38)
		if dark {
			t = lerpColor(o.Tint, hexc("#1C1A1E"), .5)
		}
		if o.Accent {
			t = o.Tint
		}
		face = solidPaint(withA(t, math.Min(1, o.Alpha*.92)))
	}
	if face == nil {
		t := o.Tint
		face = lin(0, g.Y, 0, g.Y+g.H, withA(lerpColor(t, white(1), .25), math.Min(1, o.Alpha*1.08)), withA(t, o.Alpha*.88))
	}
	// Outer shadow first (under the face), then the face, then the rims.
	if sp.ShadowA > 0 {
		c.glassSDF(g, rad, sp, true)
	}
	c.fillPath(rrPath(g, rad), face)
	// Top sheen: white .30 (0%) → .06 (34%) → 0 (62%); dark halves it.
	sh := .30 * o.Sheen / .9
	if dark {
		sh *= .5
	}
	if fr {
		sh *= .38 // the reference has no specular sheen, only a faint lift
	}
	if o.Accent {
		sh = .34 * o.Sheen
	}
	if sh > 0 && g.H > 4*u {
		// The fade ends at 62%; below that the rounded bottom of this
		// shorter path only covers zero-alpha gradient, so it is invisible.
		sg := grect{g.X, g.Y, g.W, math.Min(g.H, g.H*.62+rad)}
		c.fillPath(rrPath(sg, rad), linearPaint{0, g.Y, 0, g.Y + g.H, []gstop{{0, white(sh)}, {.34, white(sh * .2)}, {.62, white(0)}, {1, white(0)}}})
	}
	ip := sdfParams{U: u, GlowA: glow * rim, GlowW: 7 * u, DeepA: .14 * rim, DeepC: glassDeep(), DeepOff: 1.5 * u, DeepW: 4 * u,
		RimHi: hi * rim, RimMid: mid * rim, RimLo: lo * rim, TopLineA: top * rim}
	if fr {
		ip.DeepA = 0
		ip.BottomLineA = .18 * rim
		ip.BottomLineC = white(1)
		if dark {
			ip.BottomLineA, ip.BottomLineC = .25*rim, rgbaC(0, 0, 0, 1)
		}
		if o.Accent {
			ip.BottomLineA = .10 * rim
		}
	}
	c.glassSDF(g, rad, ip, false)
	if fr && g.W*g.H > 12000*u*u {
		c.grainRRect(g, rad, u)
	}
}

// sdfParams drives one analytic pass over a rounded rect's signed distance
// field: soft outer shadow (outside) or rim lighting (inside). Much cheaper
// than blurred masks on large cards, so live resizing stays responsive.
type sdfParams struct {
	U float64
	// outside
	ShadowA, ShadowDY, ShadowSigma    float64
	ContactA, ContactDY, ContactSigma float64
	ShadowC                           gcolor
	// inside: glow band, offset dark bottom edge, uneven 1 DIP rim lit from
	// the upper left (RimHi) fading on the sides (RimMid) with a lower-right
	// echo (RimLo), and a 0.5 DIP inner highlight along the top.
	GlowA, GlowW, DeepA, DeepOff, DeepW float64
	RimHi, RimMid, RimLo, TopLineA      float64
	BottomLineA                         float64 // light (or dark) inner line along the bottom edge
	BottomLineC                         gcolor
	DeepC                               gcolor
}

func rrSDF(px, py, cx, cy, hx, hy, rad float64) (dist, nx, ny float64) {
	dx, dy := px-cx, py-cy
	qx, qy := math.Abs(dx)-hx, math.Abs(dy)-hy
	if qx > 0 && qy > 0 {
		l := math.Hypot(qx, qy)
		dist = l - rad
		nx, ny = qx/l, qy/l
	} else if qx > qy {
		dist = qx - rad
		nx = 1
	} else {
		dist = qy - rad
		ny = 1
	}
	if dx < 0 {
		nx = -nx
	}
	if dy < 0 {
		ny = -ny
	}
	return
}

func (c *gcanvas) glassSDF(g grect, rad float64, p sdfParams, outside bool) {
	if g.W <= 0 || g.H <= 0 {
		return
	}
	rad = math.Min(rad, math.Min(g.W, g.H)/2)
	ext := 0.0
	if outside {
		ext = p.ShadowSigma*3 + math.Abs(p.ShadowDY) + 2
	}
	x0 := int(math.Max(0, math.Floor(g.X-ext-float64(c.OX))))
	y0 := int(math.Max(0, math.Floor(g.Y-ext-float64(c.OY))))
	x1 := int(math.Min(float64(c.W), math.Ceil(g.X+g.W+ext-float64(c.OX))))
	y1 := int(math.Min(float64(c.H), math.Ceil(g.Y+g.H+ext+math.Abs(p.ShadowDY)-float64(c.OY))))
	cx, cy := g.X+g.W/2-float64(c.OX), g.Y+g.H/2-float64(c.OY)
	hx, hy := g.W/2-rad, g.H/2-rad
	band := math.Max(p.GlowW, p.DeepOff+p.DeepW*1.5) + 2*p.U + 2
	for y := y0; y < y1; y++ {
		fy := float64(y) + .5
		// Skip the deep interior of straight rows quickly (inside pass).
		innerX0, innerX1 := -1, -1
		if !outside && math.Abs(fy-cy) < hy+rad-band {
			innerX0 = int(cx - (hx + rad - band))
			innerX1 = int(cx + (hx + rad - band))
		}
		for x := x0; x < x1; x++ {
			if x > innerX0 && x < innerX1 {
				x = innerX1
				continue
			}
			fx := float64(x) + .5
			i := (y*c.W + x) * 4
			if outside {
				d, _, _ := rrSDF(fx, fy-p.ShadowDY, cx, cy, hx, hy, rad)
				own, _, _ := rrSDF(fx, fy, cx, cy, hx, hy, rad)
				if own < -.5 {
					continue // under the face (CSS clip-out)
				}
				cover := math.Max(0, math.Min(1, own+.5))
				a := 0.0
				if d > 0 {
					a = p.ShadowA * math.Exp(-d*d/(2*p.ShadowSigma*p.ShadowSigma))
				} else {
					a = p.ShadowA
				}
				if p.ContactA > 0 {
					d2, _, _ := rrSDF(fx, fy-p.ContactDY, cx, cy, hx, hy, rad)
					s := math.Max(.6, p.ContactSigma)
					if d2 > 0 {
						a += p.ContactA * math.Exp(-d2*d2/(2*s*s))
					} else {
						a += p.ContactA
					}
				}
				a *= cover
				if a > 0.002 {
					blendOver(c.Pix[i:i+4], p.ShadowC, math.Min(1, a))
				}
				continue
			}
			d, nx, ny := rrSDF(fx, fy, cx, cy, hx, hy, rad)
			if d > .5 {
				continue
			}
			in := -d // distance inside
			if in > band {
				continue
			}
			cover := math.Max(0, math.Min(1, .5-d))
			wa := 0.0
			if p.GlowA > 0 && in < p.GlowW {
				t := 1 - math.Max(0, in)/p.GlowW
				wa += p.GlowA * t * t
			}
			rw := math.Max(1, p.U) // 1 DIP rim, ≥1 px
			if p.RimHi > 0 {
				lit := -(nx + ny) * .7071 // 135°: +1 upper-left, -1 lower-right
				ra := p.RimMid
				if lit > 0 {
					ra += (p.RimHi - p.RimMid) * lit
				} else {
					ra += (p.RimLo - p.RimMid) * -lit
				}
				wa += ra * math.Max(0, math.Min(1, rw+.5-math.Max(0, in)))
			}
			if p.TopLineA > 0 && ny < -.2 {
				// 0.5 DIP highlight just inside the rim on the top edge.
				lw := math.Max(.7, .5*p.U)
				dl := math.Abs(in - (rw + lw/2))
				wa += p.TopLineA * (-ny) * math.Max(0, 1-dl/lw)
			}
			if wa > 0 {
				blendOver(c.Pix[i:i+4], white(1), math.Min(1, wa)*cover)
			}
			if p.BottomLineA > 0 && ny > .2 {
				// 1 DIP inset line just inside the rim on the bottom edge.
				lw := math.Max(1, p.U)
				dl := math.Abs(in - (rw + lw/2))
				if la := p.BottomLineA * ny * math.Max(0, 1-dl/lw); la > .002 {
					blendOver(c.Pix[i:i+4], p.BottomLineC, la*cover)
				}
			}
			if p.DeepA > 0 && ny > 0 {
				e := math.Max(0, in-p.DeepOff)
				da := p.DeepA * ny * math.Exp(-e*e/(2*p.DeepW*p.DeepW/4))
				if in < p.DeepOff {
					da = p.DeepA * ny * math.Max(0, in/p.DeepOff)
				}
				if da > .002 {
					blendOver(c.Pix[i:i+4], p.DeepC, da*cover)
				}
			}
		}
	}
}

// blendOver composites a straight colour at alpha a over one premultiplied
// BGRA pixel.
func blendOver(px []byte, col gcolor, a float64) {
	if a <= 0 {
		return
	}
	k := 1 - a
	px[0] = byte(math.Min(255, col.B*a+float64(px[0])*k+.5))
	px[1] = byte(math.Min(255, col.G*a+float64(px[1])*k+.5))
	px[2] = byte(math.Min(255, col.R*a+float64(px[2])*k+.5))
	px[3] = byte(math.Min(255, 255*a+float64(px[3])*k+.5))
}

// glassGroove is a recessed glass track (seg background, slider/bar track).
func (c *gcanvas) glassGroove(g grect, rad, u float64) {
	if glassFrosted {
		// Reference wells: flat rgba(128,128,148,.16..2) with no hard inset.
		a := .20
		if themeIsDark {
			a = .30
		}
		c.fillPath(rrPath(g, rad), solidPaint(rgbaC(128, 128, 148, a)))
		c.insetShadow(g, rad, shadowSpec{0, 1 * u, 2.5 * u, 0, withA(ssSh(1), .10), true})
		c.insetShadow(g, rad, shadowSpec{0, -1 * u, 0, 0, white(.40), true})
		return
	}
	fill := lin(0, g.Y, 0, g.Y+g.H, withA(ssBg2, .55), withA(ssCard, .45))
	if themeIsDark {
		fill = lin(0, g.Y, 0, g.Y+g.H, rgbaC(0, 0, 0, .45), white(.06))
	}
	c.fillPath(rrPath(g, rad), fill)
	c.insetShadow(g, rad, shadowSpec{0, 1.5 * u, 3.5 * u, 0, withA(ssSh(1), .22), true})
	if themeIsDark {
		c.insetShadow(g, rad, shadowSpec{0, 1.5 * u, 3.5 * u, 0, rgbaC(0, 0, 0, .7), true})
	}
	c.insetShadow(g, rad, shadowSpec{0, -1 * u, 0, 0, white(.55), true})
	if themeIsDark {
		c.insetShadow(g, rad, shadowSpec{0, -1 * u, 0, 0, white(.10), true})
	}
}

// glossCapsule paints a glossy liquid capsule with the given fill (bars,
// slider fill, toggle-on). Highlights only; the colour stays the fill's.
func (c *gcanvas) glossCapsule(g grect, u float64, fill paint) {
	if g.W <= 0 || g.H <= 0 {
		return
	}
	rad := g.H / 2
	c.fillPath(rrPath(g, rad), fill)
	// lower body shade (gives volume)
	c.insetShadow(g, rad, shadowSpec{0, -math.Max(1, g.H*.18), math.Max(1, g.H*.35), 0, rgbaC(0, 0, 0, .18), true})
	// top gloss band
	if g.H >= 3 {
		hl := grect{g.X + math.Max(.6, g.H*.18), g.Y + math.Max(.5, g.H*.12), math.Max(0, g.W-2*math.Max(.6, g.H*.18)), g.H * .38}
		c.fillPath(rrPath(hl, hl.H/2), lin(0, hl.Y, 0, hl.Y+hl.H, white(.70), white(.12)))
	}
	// rim
	c.insetShadow(g, rad, shadowSpec{0, 0, 0, math.Max(.6, .6*u), white(.35), true})
	// end glint
	if g.W > g.H*1.6 {
		cx := g.X + g.W - g.H*.55
		c.fillPath(newPath().Ellipse(cx, g.Y+g.H*.32, g.H*.16, g.H*.12), solidPaint(white(.75)))
	}
}

// glassLensKnob is a clear lens (toggle knob, slider thumb).
func (c *gcanvas) glassLensKnob(g grect, u float64, hover bool) {
	rad := math.Min(g.W, g.H) / 2
	c.dropShadow(g, rad, shadowSpec{0, 2.5 * u, 6 * u, -u, withA(ssSh(1), .38), false}, false)
	face := radialPaint{g.X + g.W*.38, g.Y + g.H*.30, g.W * .85, g.H * .85,
		[]gstop{{0, white(.98)}, {.55, withA(lerpColor(white(1), ssCard, .5), .92)}, {1, withA(ssCardLo, .90)}}}
	if themeIsDark {
		face = radialPaint{g.X + g.W*.38, g.Y + g.H*.30, g.W * .85, g.H * .85,
			[]gstop{{0, hexc("#F4F2F7")}, {.6, hexc("#D9D5DE")}, {1, hexc("#B9B4C0")}}}
	}
	c.fillPath(rrPath(g, rad), face)
	c.insetShadow(g, rad, shadowSpec{0, -1 * u, 2 * u, 0, withA(glassDeep(), .18), true})
	c.insetShadow(g, rad, shadowSpec{0, 0, 0, math.Max(.8, .8*u), white(.9), true})
	hl := grect{g.X + g.W*.2, g.Y + g.H*.1, g.W * .6, g.H * .34}
	c.fillPath(rrPath(hl, hl.H/2), lin(0, hl.Y, 0, hl.Y+hl.H, white(.9), white(0)))
	if hover {
		c.dropShadow(g, rad, shadowSpec{0, 0, 0, 2 * u, withA(ssPurple, .35), false}, true)
	}
}

// ---------------------------------------------------------------- backdrop

// paintGlassBackdrop paints the drawn "world" the glass sits on: a theme
// tinted aurora with soft bokeh discs, so rim lensing has something to bend.
// Used by the settings window and by the panels when no OS blur shows
// through.
func paintGlassBackdrop(c *gcanvas, full grect, u float64, seed float64) {
	// The aurora is very smooth: render it at reduced resolution and
	// upsample (keeps cache rebuilds on live resize cheap at 250% DPI).
	if k := 4; c.OX == 0 && c.OY == 0 && full.X == 0 && full.Y == 0 && c.W >= 64*k && c.H >= 64*k {
		sw, sh := (c.W+k-1)/k, (c.H+k-1)/k
		small := newCanvas(sw, sh)
		paintGlassBackdropDirect(small, grect{0, 0, float64(sw), float64(sh)}, u/float64(k), seed)
		if glassFrosted {
			saturateCanvas(small, frostedBackdropSaturation())
		}
		upsampleInto(c, small, k)
		return
	}
	paintGlassBackdropDirect(c, full, u, seed)
	if glassFrosted && c.OX == 0 && c.OY == 0 && full.X == 0 && full.Y == 0 {
		saturateCanvas(c, frostedBackdropSaturation())
	}
}

func paintGlassBackdropDirect(c *gcanvas, full grect, u float64, seed float64) {
	c.fillPath(rrPath(full, 0), lin(0, full.Y, 0, full.Y+full.H, ssBgHi, ssBg))
	W, H := full.W, full.H
	aura := .34
	if themeIsDark {
		aura = .30
	}
	blob := func(cx, cy, r float64, col gcolor, a float64) {
		c.fillPath(rrPath(full, 0), radialPaint{full.X + cx, full.Y + cy, r, r, []gstop{{0, withA(col, a)}, {.55, withA(col, a*.45)}, {1, withA(col, 0)}}})
	}
	m := math.Max(W, H)
	blob(W*(.92-.05*seed), H*.04, m*.55, ssAccent0, aura)
	blob(W*.04, H*(.30+.1*seed), m*.50, ssPurple, aura*.75)
	blob(W*.70, H*.95, m*.55, ssAccent1, aura*.85)
	blob(W*.30, H*.70, m*.32, ssPink, aura*.5)
	// soft bokeh discs (give the rim lens something to bend)
	disc := func(cx, cy, r float64, col gcolor, a float64) {
		g := grect{full.X + cx - r, full.Y + cy - r, 2 * r, 2 * r}
		c.fillPath(newPath().Ellipse(g.cx(), g.cy(), r, r), radialPaint{g.cx() - r*.3, g.cy() - r*.35, r * 1.3, r * 1.3,
			[]gstop{{0, withA(col, a)}, {.75, withA(col, a*.6)}, {1, withA(col, a*.15)}}})
	}
	da := .16
	if themeIsDark {
		da = .14
	}
	disc(W*.18, H*.12, 46*u, white(1), da)
	disc(W*.83, H*.38, 70*u, ssAccent1, da*1.2)
	disc(W*.55, H*.62, 34*u, white(1), da*.9)
	disc(W*.10, H*.82, 58*u, ssAccent0, da)
	disc(W*.92, H*.86, 40*u, white(1), da*.8)
	// diagonal light streaks
	for i, k := range []float64{.22, .58} {
		x0 := W * k
		p := newPath()
		w := (26 + 18*float64(i)) * u
		p.MoveTo(full.X+x0, full.Y)
		p.LineTo(full.X+x0+w, full.Y)
		p.LineTo(full.X+x0+w-H*.55, full.Y+H)
		p.LineTo(full.X+x0-H*.55, full.Y+H)
		p.Close()
		c.fillPath(p, lin(full.X+x0, full.Y, full.X+x0-H*.3, full.Y+H*.6, white(.10), white(0)))
	}
}

// ---------------------------------------------------------------- lensing

// lensEdges bends the pixels already on c inside the rounded rect g: within
// a rim band, each pixel samples the backdrop pulled in from just outside the
// edge (magnified toward the centre), like the rim of a liquid lens. Purely a
// cache-time effect (settings backdrop); never run per mouse move.
// lensScratch is reused by lensEdges (UI thread only).
var lensScratch []byte

func (c *gcanvas) lensEdges(g grect, rad, band, amount float64) {
	x0 := int(math.Max(0, math.Floor(g.X-float64(c.OX))))
	y0 := int(math.Max(0, math.Floor(g.Y-float64(c.OY))))
	x1 := int(math.Min(float64(c.W), math.Ceil(g.X+g.W-float64(c.OX))))
	y1 := int(math.Min(float64(c.H), math.Ceil(g.Y+g.H-float64(c.OY))))
	if x1 <= x0 || y1 <= y0 || band < 1 || c.W < 2 || c.H < 2 || len(c.Pix) < c.W*c.H*4 ||
		math.IsNaN(amount) || math.IsInf(amount, 0) {
		return
	}
	// Sample from a private copy of only the rows the lens can reach
	// (reused scratch: keeps allocation and GC pressure low on 250% DPI).
	ry0 := int(math.Max(0, float64(y0)-amount-2))
	ry1 := int(math.Min(float64(c.H), float64(y1)+amount+2))
	if ry1-ry0 < 2 {
		return
	}
	need := (ry1 - ry0) * c.W * 4
	if cap(lensScratch) < need {
		lensScratch = make([]byte, need)
	}
	src := lensScratch[:need]
	copy(src, c.Pix[ry0*c.W*4:ry1*c.W*4])
	cx, cy := g.X+g.W/2-float64(c.OX), g.Y+g.H/2-float64(c.OY)
	hx, hy := g.W/2-rad, g.H/2-rad
	rowMax := float64(ry1-ry0) - 1.001
	sample := func(fx, fy float64, out *[4]float64) {
		fx = math.Max(0, math.Min(float64(c.W)-1.001, fx))
		fy = math.Max(0, math.Min(rowMax, fy-float64(ry0)))
		if fx != fx || fy != fy { // NaN guard
			fx, fy = 0, 0
		}
		ix, iy := int(fx), int(fy)
		tx, ty := fx-float64(ix), fy-float64(iy)
		for k := 0; k < 4; k++ {
			a := float64(src[(iy*c.W+ix)*4+k])
			b := float64(src[(iy*c.W+ix+1)*4+k])
			cc := float64(src[((iy+1)*c.W+ix)*4+k])
			d := float64(src[((iy+1)*c.W+ix+1)*4+k])
			out[k] = (a*(1-tx)+b*tx)*(1-ty) + (cc*(1-tx)+d*tx)*ty
		}
	}
	var px [4]float64
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px0, py0 := float64(x)+.5-cx, float64(y)+.5-cy
			qx, qy := math.Abs(px0)-hx, math.Abs(py0)-hy
			var dist, nx, ny float64
			if qx > 0 && qy > 0 {
				l := math.Hypot(qx, qy)
				dist = l - rad
				nx, ny = qx/l, qy/l
			} else if qx > qy {
				dist = qx - rad
				nx = 1
			} else {
				dist = qy - rad
				ny = 1
			}
			if dist > 0 || dist < -band {
				continue
			}
			if px0 < 0 {
				nx = -nx
			}
			if py0 < 0 {
				ny = -ny
			}
			t := 1 + dist/band // 1 at the edge, 0 at the inner band end
			off := amount * t * t
			sample(float64(x)+nx*off, float64(y)+ny*off, &px)
			i := (y*c.W + x) * 4
			for k := 0; k < 4; k++ {
				c.Pix[i+k] = byte(math.Max(0, math.Min(255, px[k]+.5)))
			}
		}
	}
}

// upsampleInto bilinearly scales src (k× smaller) to fill dst (fixed point).
func upsampleInto(dst, src *gcanvas, k int) {
	if dst == nil || src == nil || src.W < 1 || src.H < 1 || k < 1 || len(dst.Pix) < dst.W*dst.H*4 || len(src.Pix) < src.W*src.H*4 {
		return
	}
	fk := float64(k)
	idx := func(i, n int) (int, int, int) {
		s := (float64(i)+.5)/fk - .5
		if s < 0 {
			s = 0
		}
		i0 := int(s)
		if i0 > n-1 {
			i0 = n - 1
		}
		i1 := i0 + 1
		if i1 > n-1 {
			i1 = n - 1
		}
		w := int((s - float64(i0)) * 256)
		if w > 256 {
			w = 256
		}
		return i0, i1, w
	}
	xs0 := make([]int, dst.W)
	xs1 := make([]int, dst.W)
	xw := make([]int, dst.W)
	for x := range xs0 {
		xs0[x], xs1[x], xw[x] = idx(x, src.W)
	}
	for y := 0; y < dst.H; y++ {
		y0, y1, wy := idx(y, src.H)
		r0, r1 := y0*src.W*4, y1*src.W*4
		o := y * dst.W * 4
		for x := 0; x < dst.W; x++ {
			a, b := r0+xs0[x]*4, r0+xs1[x]*4
			c, d := r1+xs0[x]*4, r1+xs1[x]*4
			wx := xw[x]
			for ch := 0; ch < 4; ch++ {
				top := int(src.Pix[a+ch])*(256-wx) + int(src.Pix[b+ch])*wx
				bot := int(src.Pix[c+ch])*(256-wx) + int(src.Pix[d+ch])*wx
				dst.Pix[o+ch] = byte((top*(256-wy) + bot*wy + 32768) >> 16)
			}
			o += 4
		}
	}
}
