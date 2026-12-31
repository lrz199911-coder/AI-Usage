package main

import "math"

// Frosted-glass refinement (t51u), learned from the Juice AI "iOS 14 磨砂玻璃"
// reference (see research/JuiceAI磨砂玻璃学习.md):
//
//	background rgba(255,255,255,.42) over backdrop-filter blur(20px) saturate(185%)
//	border 1px rgba(255,255,255,.55), inset 0 1px 0 white .72, inset 0 -1px 0 white .18
//	shadow 0 18px 40px rgba(6,54,127,.14) (tinted, not black)
//	fractal-noise grain, overlay blend, opacity .045 (tile 160px)
//	inner wells rgba(128,128,148,.16..20), radius 24-26 cards, 50 pills
//
// Natively we reproduce: the flat milky face, the uniform 1px rim with the
// light top/bottom inset lines, the tinted shadow, the grain, the vivid
// (saturated) drawn backdrop and the flat grey wells. The real desktop blur
// still comes only from the OS compositor (os_glass_windows.go); its
// saturate(185%) cannot be applied to the desktop and is approximated only on
// the drawn aurora.

const (
	glassStyleFrosted = "frosted"
	glassStyleLiquid  = "liquid"
)

// glassFrosted is true for the frosted (default) glass, false for the
// previous liquid-glass look. Set from cfg.GlassStyle.
var glassFrosted = true

func normalizeGlassStyle(s string) string {
	if s == glassStyleLiquid {
		return glassStyleLiquid
	}
	return glassStyleFrosted
}

func setGlassStyle(s string) {
	glassFrosted = normalizeGlassStyle(s) == glassStyleFrosted
}

// Juice "regular" grain opacity (0.045). 0 disables the grain.
var glassGrainAmount = 0.045

const grainTile = 160

var grainField []float32

// grainAt returns zero-mean, roughly unit-variance noise for pixel (x, y);
// the 160px tile wraps seamlessly (like the reference's stitched
// feTurbulence at background-size 160px).
func grainAt(x, y int) float32 {
	if grainField == nil {
		buildGrain()
	}
	x %= grainTile
	y %= grainTile
	if x < 0 {
		x += grainTile
	}
	if y < 0 {
		y += grainTile
	}
	return grainField[y*grainTile+x]
}

func buildGrain() {
	n := grainTile
	hash := func(x, y int, seed uint32) float32 {
		h := uint32(x)*374761393 + uint32(y)*668265263 + seed*2246822519
		h = (h ^ (h >> 13)) * 1274126177
		h ^= h >> 16
		return float32(h&0xFFFF)/65535 - .5
	}
	raw := make([]float32, n*n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			// 3 octaves like numOctaves=3: fine speckle + softer clumps.
			v := hash(x, y, 1) * 1.0
			v += (hash(x/2, y/2, 2)) * .55
			v += (hash(x/4, y/4, 3)) * .35
			raw[y*n+x] = v
		}
	}
	var sum, sq float64
	for _, v := range raw {
		sum += float64(v)
	}
	mean := sum / float64(len(raw))
	for _, v := range raw {
		d := float64(v) - mean
		sq += d * d
	}
	sd := math.Sqrt(sq / float64(len(raw)))
	grainField = make([]float32, n*n)
	for i, v := range raw {
		grainField[i] = float32((float64(v) - mean) / sd)
	}
}

// grainRRect overlays frosted micro-grain on the rounded rect g (canvas
// pixel space). The noise is applied like an overlay blend: strongest on
// mid-tones, weaker on near-white/near-black, and scaled by each pixel's
// alpha so it also works on transparent foreground layers.
func (c *gcanvas) grainRRect(g grect, rad, u float64) {
	amt := glassGrainAmount
	if amt <= 0 || g.W < 2 || g.H < 2 || c.W < 1 || c.H < 1 || len(c.Pix) < c.W*c.H*4 {
		return
	}
	// ~ std 2.5/255 at .045 (the reference grain is very faint); a touch stronger on big (high-DPI) surfaces
	// because the tile is per physical pixel.
	k := amt * 255 * .22 * (1 + .12*math.Min(2, math.Max(0, u-1)))
	rad = math.Min(rad, math.Min(g.W, g.H)/2)
	x0 := int(math.Max(0, math.Floor(g.X-float64(c.OX))))
	y0 := int(math.Max(0, math.Floor(g.Y-float64(c.OY))))
	x1 := int(math.Min(float64(c.W), math.Ceil(g.X+g.W-float64(c.OX))))
	y1 := int(math.Min(float64(c.H), math.Ceil(g.Y+g.H-float64(c.OY))))
	if x1 <= x0 || y1 <= y0 {
		return
	}
	cx, cy := g.X+g.W/2-float64(c.OX), g.Y+g.H/2-float64(c.OY)
	hy := g.H/2 - rad
	for y := y0; y < y1; y++ {
		fy := float64(y) + .5
		// Horizontal chord of the rounded rect on this row.
		dy := math.Abs(fy-cy) - hy
		half := g.W / 2
		if dy > 0 {
			if dy >= rad {
				continue
			}
			half = g.W/2 - rad + math.Sqrt(rad*rad-dy*dy)
		}
		xa := int(math.Max(float64(x0), math.Ceil(cx-half+.5)))
		xb := int(math.Min(float64(x1), math.Floor(cx+half-.5)))
		row := y * c.W * 4
		for x := xa; x < xb; x++ {
			i := row + x*4
			a := float64(c.Pix[i+3])
			if a == 0 {
				continue
			}
			n := float64(grainAt(x+c.OX, y+c.OY))
			// luminance of the straight colour, 0..1
			l := (0.114*float64(c.Pix[i]) + 0.587*float64(c.Pix[i+1]) + 0.299*float64(c.Pix[i+2])) / a
			if l > 1 {
				l = 1
			}
			gain := 1 - .45*math.Abs(2*l-1)
			d := n * k * gain * a / 255
			for ch := 0; ch < 3; ch++ {
				v := float64(c.Pix[i+ch]) + d
				if v < 0 {
					v = 0
				} else if v > a {
					v = a
				}
				c.Pix[i+ch] = byte(v + .5)
			}
		}
	}
}

// saturateCanvas scales colour saturation (premultiplied-safe). Used on the
// drawn aurora so the frosted face over it reads like saturate(185%) of the
// reference does over its backdrop.
func saturateCanvas(c *gcanvas, f float64) {
	if c == nil || f == 1 || len(c.Pix) < c.W*c.H*4 {
		return
	}
	for i := 0; i+3 < len(c.Pix); i += 4 {
		a := float64(c.Pix[i+3])
		if a == 0 {
			continue
		}
		b, g, r := float64(c.Pix[i]), float64(c.Pix[i+1]), float64(c.Pix[i+2])
		l := .114*b + .587*g + .299*r
		b = clampF(l+(b-l)*f, 0, a)
		g = clampF(l+(g-l)*f, 0, a)
		r = clampF(l+(r-l)*f, 0, a)
		c.Pix[i], c.Pix[i+1], c.Pix[i+2] = byte(b+.5), byte(g+.5), byte(r+.5)
	}
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// frostedBackdropSaturation: Juice uses saturate(185%) on the real backdrop;
// the drawn aurora is already soft, so a smaller boost matches the look.
func frostedBackdropSaturation() float64 {
	if themeIsDark {
		return 1.30
	}
	return 1.45
}

// frostedShadowTint is the cool, tinted shadow colour (reference: rgb(6,54,127)).
func frostedShadowTint() gcolor {
	if themeIsDark {
		return rgbaC(0, 0, 0, 1)
	}
	return lerpColor(ssPurpleInk, hexc("#06367F"), .35)
}
