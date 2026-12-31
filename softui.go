package main

// softui: Subspace "soft 3D / clay" building blocks on top of softgfx.
// All geometry is in device pixels; callers multiply logical sizes by the
// current scale (DPI x panel factor).

import (
	"math"
	"sync"
)

// Subspace design tokens (ui/style.css).
var (
	ssBg        = hexc("#F2ECE7")
	ssBg2       = hexc("#EDE5DF")
	ssCard      = hexc("#FCFAF8")
	ssHL        = hexc("#FFFFFF")
	ssInk       = hexc("#241E1D")
	ssInk2      = hexc("#766964")
	ssInk3      = hexc("#A3958F")
	ssPurple    = hexc("#A875DD")
	ssPink      = hexc("#F3A5C7")
	ssPeach     = hexc("#FFB48E")
	ssMint      = hexc("#7CC9A4")
	ssAmber     = hexc("#F0A847")
	ssRose      = hexc("#E9788F")
	ssPurpleSft = hexc("#F1E7FB")
	ssPurpleInk = hexc("#7B4BB4")
	ssAccentInk = hexc("#7A3D57")
	ssMintInk   = hexc("#2E8A5F")
	ssAmberInk  = hexc("#B8741A")
	ssRoseInk   = hexc("#C2486A")
)

// ssSh returns the warm shadow colour rgba(142,112,98,a).
func ssSh(a float64) gcolor  { return rgbaC(ssShR, ssShG, ssShB, a) }
func white(a float64) gcolor { return rgbaC(255, 255, 255, a) }
func withA(c gcolor, a float64) gcolor {
	out := c
	out.A = a
	return out
}

type grect struct{ X, Y, W, H float64 }

func (r grect) inset(d float64) grect { return grect{r.X + d, r.Y + d, r.W - 2*d, r.H - 2*d} }
func (r grect) off(dx, dy float64) grect {
	return grect{r.X + dx, r.Y + dy, r.W, r.H}
}
func (r grect) contains(x, y float64) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}
func (r grect) cx() float64 { return r.X + r.W/2 }
func (r grect) cy() float64 { return r.Y + r.H/2 }

func rrPath(r grect, rad float64) *gpath { return newPath().RoundRect(r.X, r.Y, r.W, r.H, rad) }

// cssLinear builds a CSS linear-gradient(angle) over rect r.
func cssLinear(angleDeg float64, r grect, cs ...gcolor) linearPaint {
	a := angleDeg * math.Pi / 180
	dx, dy := math.Sin(a), -math.Cos(a)
	l := math.Abs(r.W*dx) + math.Abs(r.H*dy)
	cx, cy := r.cx(), r.cy()
	return lin(cx-dx*l/2, cy-dy*l/2, cx+dx*l/2, cy+dy*l/2, cs...)
}

func cssLinearStops(angleDeg float64, r grect, st []gstop) linearPaint {
	p := cssLinear(angleDeg, r, ssBg)
	p.Stops = st
	return p
}

// shadowSpec mirrors one CSS box-shadow layer.
type shadowSpec struct {
	DX, DY, Blur, Spread float64
	C                    gcolor
	Inset                bool
}

// Shadow masks depend only on the shape size, radius, sub-pixel phase and
// shadow parameters, so they are memoized and simply shifted into place.
// This keeps hover/press redraws of the settings window fast at 250% DPI.
type shadowKey struct {
	w, h, rad, fx, fy    int32 // quarter pixels
	dx, dy, blur, spread int32
	inset                bool
}

var (
	shadowCacheMu sync.Mutex
	shadowCache   = map[shadowKey]*gmask{}
)

func q4(v float64) int32 { return int32(math.Round(v * 4)) }

func shadowKeyFor(r grect, rad float64, s shadowSpec, inset bool) (shadowKey, int, int, float64, float64) {
	ix, iy := math.Floor(r.X), math.Floor(r.Y)
	fx, fy := r.X-ix, r.Y-iy
	k := shadowKey{q4(r.W), q4(r.H), q4(rad), q4(fx), q4(fy), q4(s.DX), q4(s.DY), q4(s.Blur), q4(s.Spread), inset}
	return k, int(ix), int(iy), fx, fy
}

func cachedShadow(k shadowKey, build func() *gmask) *gmask {
	shadowCacheMu.Lock()
	m, ok := shadowCache[k]
	shadowCacheMu.Unlock()
	if ok {
		return m
	}
	m = build()
	shadowCacheMu.Lock()
	if len(shadowCache) > 600 {
		shadowCache = map[shadowKey]*gmask{}
	}
	shadowCache[k] = m
	shadowCacheMu.Unlock()
	return m
}

// dropShadow paints an outer shadow of a rounded rect. If clipOut is set the
// part under the shape itself is removed (CSS semantics; needed for
// translucent surfaces).
func (c *gcanvas) dropShadow(r grect, rad float64, s shadowSpec, clipOut bool) {
	if r.W+2*s.Spread <= 0 || r.H+2*s.Spread <= 0 {
		return
	}
	k, ix, iy, fx, fy := shadowKeyFor(r, rad, s, false)
	m := cachedShadow(k, func() *gmask {
		pad := int(math.Ceil(s.Blur*1.6+math.Abs(s.DX)+math.Abs(s.DY)+math.Abs(s.Spread))) + 2
		sr := grect{float64(pad) + fx - s.Spread + s.DX, float64(pad) + fy - s.Spread + s.DY, r.W + 2*s.Spread, r.H + 2*s.Spread}
		rr := math.Max(0, rad+s.Spread)
		lw := int(math.Ceil(r.W)) + 2*pad + 2
		lh := int(math.Ceil(r.H)) + 2*pad + 2
		cm := rrPath(sr, rr).coverage(lw, lh)
		if cm == nil {
			return nil
		}
		bm := cm.blur(s.Blur / 2)
		return bm.shift(-pad, -pad)
	})
	if m == nil {
		return
	}
	m = m.shift(ix, iy)
	if clipOut {
		m = m.clone()
		m.subtract(c.cov(rrPath(r, rad)))
	}
	c.fillMask(m, solidPaint(s.C))
}

// insetShadow paints a CSS inset shadow inside a rounded rect.
func (c *gcanvas) insetShadow(r grect, rad float64, s shadowSpec) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	k, ix, iy, fx, fy := shadowKeyFor(r, rad, s, true)
	m := cachedShadow(k, func() *gmask {
		lw := int(math.Ceil(r.W)) + 2
		lh := int(math.Ceil(r.H)) + 2
		lr := grect{fx, fy, r.W, r.H}
		shape := rrPath(lr, rad).coverage(lw, lh)
		if shape == nil {
			return nil
		}
		pad := int(math.Ceil(s.Blur*1.6+math.Abs(s.DX)+math.Abs(s.DY)+math.Abs(s.Spread))) + 2
		hole := grect{lr.X + s.Spread + s.DX, lr.Y + s.Spread + s.DY, lr.W - 2*s.Spread, lr.H - 2*s.Spread}
		big := &gmask{X: -pad, Y: -pad, W: lw + 2*pad, H: lh + 2*pad}
		big.A = make([]float32, big.W*big.H)
		for i := range big.A {
			big.A[i] = 1
		}
		if hole.W > 0 && hole.H > 0 {
			hr := math.Max(0, rad-s.Spread)
			hm := rrPath(hole.off(float64(pad), float64(pad)), hr).coverage(big.W, big.H)
			if hm != nil {
				for y := 0; y < hm.H; y++ {
					for x := 0; x < hm.W; x++ {
						big.A[(y+hm.Y)*big.W+x+hm.X] -= hm.A[y*hm.W+x]
					}
				}
			}
		}
		bl := big.blur(s.Blur / 2)
		out := shape.clone()
		for y := 0; y < out.H; y++ {
			for x := 0; x < out.W; x++ {
				out.A[y*out.W+x] *= bl.at(x+out.X, y+out.Y)
			}
		}
		return out
	})
	if m == nil {
		return
	}
	c.fillMask(m.shift(ix, iy), solidPaint(s.C))
}

// surface paints a rounded rect with fill and a stack of shadows in CSS order
// (outer shadows first, then fill, then inset shadows).
func (c *gcanvas) surface(r grect, rad float64, fill paint, shadows []shadowSpec, clipOut bool) {
	for i := len(shadows) - 1; i >= 0; i-- { // CSS paints the first shadow on top
		if !shadows[i].Inset {
			c.dropShadow(r, rad, shadows[i], clipOut)
		}
	}
	if fill != nil {
		c.fillPath(rrPath(r, rad), fill)
	}
	for i := len(shadows) - 1; i >= 0; i-- {
		if shadows[i].Inset {
			c.insetShadow(r, rad, shadows[i])
		}
	}
}

// ------------------------------------------------------- Subspace stacks

// shRaised: --sh-raised scaled by u (1 logical px = u device px).
func shRaised(u float64) []shadowSpec {
	if themeIsDark {
		return []shadowSpec{
			{0, 1 * u, 0, 0, white(.075), true},
			{0, 0, 0, .4 * u, white(.06), true},
			{0, 1 * u, 2 * u, 0, rgbaC(0, 0, 0, .8), false},
			{0, 8 * u, 18 * u, -8 * u, rgbaC(0, 0, 0, .9), false},
		}
	}
	return []shadowSpec{
		{0, 1 * u, 0, 0, white(.95), true},
		{0, -2 * u, 4 * u, 0, ssSh(.07), true},
		{0, 1 * u, 2 * u, 0, ssSh(.10), false},
		{0, 6 * u, 14 * u, -4 * u, ssSh(.18), false},
		{-4 * u, -4 * u, 12 * u, 0, white(.75), false},
	}
}

func shRaisedHover(u float64) []shadowSpec {
	if themeIsDark {
		return []shadowSpec{
			{0, 1 * u, 0, 0, white(.10), true},
			{0, 0, 0, .5 * u, white(.08), true},
			{0, 2 * u, 3 * u, 0, rgbaC(0, 0, 0, .85), false},
			{0, 14 * u, 26 * u, -10 * u, rgbaC(0, 0, 0, .95), false},
		}
	}
	return []shadowSpec{
		{0, 1 * u, 0, 0, white(.95), true},
		{0, -2 * u, 4 * u, 0, ssSh(.07), true},
		{0, 2 * u, 3 * u, 0, ssSh(.10), false},
		{0, 12 * u, 22 * u, -6 * u, ssSh(.26), false},
		{-5 * u, -5 * u, 14 * u, 0, white(.8), false},
	}
}

func shPressed(u float64) []shadowSpec {
	if themeIsDark {
		return []shadowSpec{
			{0, 2 * u, 6 * u, 0, rgbaC(0, 0, 0, .85), true},
			{0, 0, 0, u * .3, white(.05), true},
		}
	}
	return []shadowSpec{
		{3 * u, 3 * u, 7 * u, 0, ssSh(.20), true},
		{-3 * u, -3 * u, 7 * u, 0, white(.85), true},
		{0, 1 * u, 0, 0, white(.7), false},
	}
}

func shInset(u float64) []shadowSpec {
	if themeIsDark {
		return []shadowSpec{
			{0, 2 * u, 5 * u, 0, rgbaC(0, 0, 0, .75), true},
			{0, -1 * u, 0, 0, white(.05), true},
			{0, 0, 0, u * .3, white(.04), true},
		}
	}
	return []shadowSpec{
		{2 * u, 2 * u, 6 * u, 0, ssSh(.13), true},
		{-2 * u, -2 * u, 6 * u, 0, white(.9), true},
	}
}

func shPanel(u float64) []shadowSpec {
	if themeIsDark {
		return []shadowSpec{
			{0, 1 * u, 0, 0, white(.075), true},
			{0, 0, 0, .4 * u, white(.06), true},
			{0, 2 * u, 4 * u, 0, rgbaC(0, 0, 0, .8), false},
			{0, 18 * u, 36 * u, -18 * u, rgbaC(0, 0, 0, .95), false},
		}
	}
	return []shadowSpec{
		{0, 1 * u, 0, 0, white(.9), true},
		{0, 1 * u, 2 * u, 0, ssSh(.06), false},
		{0, 12 * u, 30 * u, -12 * u, ssSh(.22), false},
		{0, 30 * u, 60 * u, -30 * u, ssSh(.25), false},
	}
}

// shCard: the soft card used for setting groups (.panel in Subspace).
func shCard(u float64) []shadowSpec {
	if themeIsDark {
		return []shadowSpec{
			{0, 1 * u, 0, 0, white(.075), true},
			{0, 0, 0, .5 * u, white(.06), true},
			{0, 2 * u, 4 * u, 0, rgbaC(0, 0, 0, .8), false},
			{0, 18 * u, 36 * u, -18 * u, rgbaC(0, 0, 0, .95), false},
		}
	}
	return []shadowSpec{
		{0, 1 * u, 0, 0, white(1), true},
		{0, -3 * u, 0, 0, ssSh(.06), true},
		{0, 2 * u, 3 * u, 0, ssSh(.07), false},
		{0, 18 * u, 36 * u, -18 * u, ssSh(.35), false},
		{-6 * u, -6 * u, 18 * u, 0, white(.6), false},
	}
}

func shOn(u float64) []shadowSpec { // .seg button.on
	return []shadowSpec{
		{0, 1 * u, 0, 0, white(1), true},
		{0, 2 * u, 3 * u, 0, ssSh(.12), false},
		{0, 6 * u, 12 * u, -6 * u, ssSh(.35), false},
	}
}

func accentGrad(r grect) linearPaint {
	return cssLinear(135, r, ssAccent0, ssAccent1)
}

func purpleGrad(r grect) linearPaint {
	return cssLinear(135, r, ssPink, ssPurple)
}

func btnGrad(r grect) linearPaint { return lin(0, r.Y, 0, r.Y+r.H, ssHL, ssCard) }

// -------------------------------------------------------------- text ops

const (
	alignLeft = iota
	alignCenter
	alignRight
)

// textOp is drawn by the platform text renderer (GDI on Windows, PIL for
// the Linux previews) after all shapes have been painted.
type textOp struct {
	S        string  `json:"s"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	W        float64 `json:"w"`
	H        float64 `json:"h"`
	Px       float64 `json:"px"`
	Bold     bool    `json:"bold"`
	R        int     `json:"r"`
	G        int     `json:"g"`
	B        int     `json:"b"`
	A        float64 `json:"a"`
	Align    int     `json:"align"`
	Ellipsis bool    `json:"ellipsis"`
	Num      bool    `json:"num"` // numeric face (Segoe UI) preferred
	ClipY0   float64 `json:"clip0,omitempty"`
	ClipY1   float64 `json:"clip1,omitempty"` // vertical clip when > ClipY0
}

type textList []textOp

func (t *textList) add(s string, r grect, px float64, bold bool, c gcolor, align int) {
	*t = append(*t, textOp{S: s, X: r.X, Y: r.Y, W: r.W, H: r.H, Px: px, Bold: bold,
		R: int(c.R + .5), G: int(c.G + .5), B: int(c.B + .5), A: c.A, Align: align, Ellipsis: true})
}

func (t *textList) addNum(s string, r grect, px float64, bold bool, c gcolor, align int) {
	t.add(s, r, px, bold, c, align)
	(*t)[len(*t)-1].Num = true
}

// --------------------------------------------------------------- strokes

// strokePolyline returns coverage for a round-capped, round-joined stroke.
func strokePolyline(pts []gpt, width float64, cw, ch int) *gmask {
	return strokePolylineIn(pts, width, 0, 0, cw, ch)
}

func strokePolylineIn(pts []gpt, width float64, cx0, cy0, cw, ch int) *gmask {
	if len(pts) < 2 {
		return nil
	}
	hw := width / 2
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range pts {
		x0, y0 = math.Min(x0, p.X), math.Min(y0, p.Y)
		x1, y1 = math.Max(x1, p.X), math.Max(y1, p.Y)
	}
	X := int(math.Floor(x0 - hw - 1))
	Y := int(math.Floor(y0 - hw - 1))
	X1 := int(math.Ceil(x1 + hw + 1))
	Y1 := int(math.Ceil(y1 + hw + 1))
	if X < cx0 {
		X = cx0
	}
	if Y < cy0 {
		Y = cy0
	}
	if X1 > cw {
		X1 = cw
	}
	if Y1 > ch {
		Y1 = ch
	}
	if X1 <= X || Y1 <= Y {
		return nil
	}
	m := &gmask{X: X, Y: Y, W: X1 - X, H: Y1 - Y}
	m.A = make([]float32, m.W*m.H)
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		sx0 := int(math.Floor(math.Min(a.X, b.X)-hw-1)) - X
		sy0 := int(math.Floor(math.Min(a.Y, b.Y)-hw-1)) - Y
		sx1 := int(math.Ceil(math.Max(a.X, b.X)+hw+1)) - X
		sy1 := int(math.Ceil(math.Max(a.Y, b.Y)+hw+1)) - Y
		if sx0 < 0 {
			sx0 = 0
		}
		if sy0 < 0 {
			sy0 = 0
		}
		if sx1 > m.W {
			sx1 = m.W
		}
		if sy1 > m.H {
			sy1 = m.H
		}
		dx, dy := b.X-a.X, b.Y-a.Y
		l2 := dx*dx + dy*dy
		for y := sy0; y < sy1; y++ {
			py := float64(y+Y) + .5
			for x := sx0; x < sx1; x++ {
				px := float64(x+X) + .5
				t := 0.0
				if l2 > 0 {
					t = ((px-a.X)*dx + (py-a.Y)*dy) / l2
					if t < 0 {
						t = 0
					} else if t > 1 {
						t = 1
					}
				}
				ex, ey := a.X+dx*t-px, a.Y+dy*t-py
				d := math.Sqrt(ex*ex + ey*ey)
				cov := hw - d + .5
				if cov <= 0 {
					continue
				}
				if cov > 1 {
					cov = 1
				}
				if float32(cov) > m.A[y*m.W+x] {
					m.A[y*m.W+x] = float32(cov)
				}
			}
		}
	}
	return m
}

// flatten returns the device-space polyline of the (first open or closed)
// subpaths in p, concatenated.
func (p *gpath) flatten() [][]gpt {
	p.flushOpen()
	return p.polys
}

// strokePath strokes every subpath of p (not closed).
func (c *gcanvas) strokePath(p *gpath, width float64, pt paint) {
	for _, poly := range p.flatten() {
		c.fillMask(strokePolylineIn(poly, width, c.OX, c.OY, c.OX+c.W, c.OY+c.H), pt)
	}
}
