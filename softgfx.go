package main

// softgfx: a small pure-Go 2D rasterizer used by Bot-AI-10 to draw the
// Subspace-style "soft 3D / clay" surfaces (rounded cards, gradients, layered
// soft shadows, SVG brand glyphs) straight into the 32-bit DIBs that the Win32
// windows present.  It is platform independent so it can be unit tested and
// rendered to PNG previews on Linux.
//
// Pixel format: B,G,R,A bytes, premultiplied alpha (what UpdateLayeredWindow
// and AlphaBlend expect).  Coverage uses exact signed-area accumulation, so
// edges are analytically anti-aliased at any scale/DPI.

import (
	"math"
	"strconv"
	"strings"
)

type gcanvas struct {
	W, H   int
	Pix    []byte // BGRA premultiplied, stride W*4
	OX, OY int    // absolute position of pixel (0,0); lets small layers use absolute coordinates
}

// newLayer creates a transparent layer covering the absolute device rect r.
func newLayer(r grect) *gcanvas {
	x0, y0 := int(math.Floor(r.X)), int(math.Floor(r.Y))
	x1, y1 := int(math.Ceil(r.X+r.W)), int(math.Ceil(r.Y+r.H))
	c := newCanvas(x1-x0, y1-y0)
	c.OX, c.OY = x0, y0
	return c
}

func newCanvas(w, h int) *gcanvas {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return &gcanvas{W: w, H: h, Pix: make([]byte, w*h*4)}
}

func wrapCanvas(pix []byte, w, h int) *gcanvas {
	if w <= 0 || h <= 0 || len(pix) < w*h*4 {
		return nil
	}
	return &gcanvas{W: w, H: h, Pix: pix[:w*h*4]}
}

// gcolor is straight (non-premultiplied) colour, channels 0..255, A 0..1.
type gcolor struct{ R, G, B, A float64 }

func hexc(s string) gcolor { return hexa(s, 1) }

func hexa(s string, a float64) gcolor {
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	v, _ := strconv.ParseUint(s, 16, 32)
	return gcolor{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255), a}
}

func rgbaC(r, g, b int, a float64) gcolor { return gcolor{float64(r), float64(g), float64(b), a} }

func (c gcolor) withA(a float64) gcolor { c.A = a; return c }

func lerpColor(a, b gcolor, t float64) gcolor {
	return gcolor{a.R + (b.R-a.R)*t, a.G + (b.G-a.G)*t, a.B + (b.B-a.B)*t, a.A + (b.A-a.A)*t}
}

// ---------------------------------------------------------------- paints

type gstop struct {
	Off float64
	C   gcolor
}

type paint interface {
	at(x, y float64) gcolor
}

type solidPaint gcolor

func (p solidPaint) at(x, y float64) gcolor { return gcolor(p) }

type linearPaint struct {
	X0, Y0, X1, Y1 float64
	Stops          []gstop
}

func (p linearPaint) at(x, y float64) gcolor {
	dx, dy := p.X1-p.X0, p.Y1-p.Y0
	l := dx*dx + dy*dy
	t := 0.0
	if l > 0 {
		t = ((x-p.X0)*dx + (y-p.Y0)*dy) / l
	}
	return stopAt(p.Stops, t)
}

type radialPaint struct {
	CX, CY, RX, RY float64
	Stops          []gstop
}

func (p radialPaint) at(x, y float64) gcolor {
	rx, ry := p.RX, p.RY
	if rx <= 0 {
		rx = 1e-6
	}
	if ry <= 0 {
		ry = 1e-6
	}
	dx, dy := (x-p.CX)/rx, (y-p.CY)/ry
	return stopAt(p.Stops, math.Sqrt(dx*dx+dy*dy))
}

func stopAt(st []gstop, t float64) gcolor {
	if len(st) == 0 {
		return gcolor{}
	}
	if t <= st[0].Off {
		return st[0].C
	}
	for i := 1; i < len(st); i++ {
		if t <= st[i].Off {
			span := st[i].Off - st[i-1].Off
			if span <= 0 {
				return st[i].C
			}
			// interpolate premultiplied so transparent stops do not darken
			a, b := st[i-1].C, st[i].C
			f := (t - st[i-1].Off) / span
			pa := a.A + (b.A-a.A)*f
			if pa <= 0 {
				return gcolor{b.R, b.G, b.B, 0}
			}
			r := (a.R*a.A + (b.R*b.A-a.R*a.A)*f) / pa
			g := (a.G*a.A + (b.G*b.A-a.G*a.A)*f) / pa
			bb := (a.B*a.A + (b.B*b.A-a.B*a.A)*f) / pa
			if a.A == b.A {
				r, g, bb = a.R+(b.R-a.R)*f, a.G+(b.G-a.G)*f, a.B+(b.B-a.B)*f
			}
			return gcolor{r, g, bb, pa}
		}
	}
	return st[len(st)-1].C
}

func lin(x0, y0, x1, y1 float64, cs ...gcolor) linearPaint {
	st := make([]gstop, len(cs))
	for i, c := range cs {
		if len(cs) == 1 {
			st[i] = gstop{0, c}
		} else {
			st[i] = gstop{float64(i) / float64(len(cs)-1), c}
		}
	}
	return linearPaint{x0, y0, x1, y1, st}
}

// --------------------------------------------------------------- coverage

// gmask is a coverage buffer positioned in canvas pixel space.
type gmask struct {
	X, Y, W, H int
	A          []float32
}

func (m *gmask) empty() bool { return m == nil || m.W <= 0 || m.H <= 0 }

func (m *gmask) at(x, y int) float32 {
	x -= m.X
	y -= m.Y
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return 0
	}
	return m.A[y*m.W+x]
}

type gpt struct{ X, Y float64 }

// gpath stores flattened polygons in device pixels.
type gpath struct {
	polys  [][]gpt
	cur    []gpt
	m      [6]float64 // affine a b c d e f : x' = a x + c y + e ; y' = b x + d y + f
	sx, sy float64
	lx, ly float64 // last point (user space)
	tol    float64
}

func newPath() *gpath { return &gpath{m: [6]float64{1, 0, 0, 1, 0, 0}, tol: 0.2} }

// transform sets an affine transform applied to subsequent commands.
func (p *gpath) transform(a, b, c, d, e, f float64) *gpath {
	p.m = [6]float64{a, b, c, d, e, f}
	return p
}

func (p *gpath) xf(x, y float64) gpt {
	m := p.m
	return gpt{m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]}
}

func (p *gpath) MoveTo(x, y float64) {
	p.flushOpen()
	p.cur = []gpt{p.xf(x, y)}
	p.sx, p.sy, p.lx, p.ly = x, y, x, y
}

func (p *gpath) LineTo(x, y float64) {
	if p.cur == nil {
		p.MoveTo(x, y)
		return
	}
	p.cur = append(p.cur, p.xf(x, y))
	p.lx, p.ly = x, y
}

func (p *gpath) CubicTo(x1, y1, x2, y2, x, y float64) {
	if p.cur == nil {
		p.MoveTo(p.lx, p.ly)
	}
	a, b, c, d := p.xf(p.lx, p.ly), p.xf(x1, y1), p.xf(x2, y2), p.xf(x, y)
	l := dist(a, b) + dist(b, c) + dist(c, d)
	n := int(math.Ceil(math.Sqrt(l / p.tol)))
	if n < 2 {
		n = 2
	}
	if n > 256 {
		n = 256
	}
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		w0, w1, w2, w3 := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		p.cur = append(p.cur, gpt{w0*a.X + w1*b.X + w2*c.X + w3*d.X, w0*a.Y + w1*b.Y + w2*c.Y + w3*d.Y})
	}
	p.lx, p.ly = x, y
}

func (p *gpath) QuadTo(x1, y1, x, y float64) {
	x0, y0 := p.lx, p.ly
	p.CubicTo(x0+2.0/3*(x1-x0), y0+2.0/3*(y1-y0), x+2.0/3*(x1-x), y+2.0/3*(y1-y), x, y)
}

func (p *gpath) Close() {
	if len(p.cur) > 1 {
		p.polys = append(p.polys, p.cur)
	}
	p.cur = nil
	p.lx, p.ly = p.sx, p.sy
}

func (p *gpath) flushOpen() {
	if len(p.cur) > 1 {
		p.polys = append(p.polys, p.cur)
	}
	p.cur = nil
}

func dist(a, b gpt) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// ArcTo implements the SVG elliptical arc command.
func (p *gpath) ArcTo(rx, ry, rot float64, large, sweep bool, x, y float64) {
	x0, y0 := p.lx, p.ly
	if rx == 0 || ry == 0 || (x0 == x && y0 == y) {
		p.LineTo(x, y)
		return
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	phi := rot * math.Pi / 180
	cp, sp := math.Cos(phi), math.Sin(phi)
	dx2, dy2 := (x0-x)/2, (y0-y)/2
	x1p := cp*dx2 + sp*dy2
	y1p := -sp*dx2 + cp*dy2
	lam := x1p*x1p/(rx*rx) + y1p*y1p/(ry*ry)
	if lam > 1 {
		s := math.Sqrt(lam)
		rx *= s
		ry *= s
	}
	num := rx*rx*ry*ry - rx*rx*y1p*y1p - ry*ry*x1p*x1p
	den := rx*rx*y1p*y1p + ry*ry*x1p*x1p
	co := 0.0
	if den > 0 && num > 0 {
		co = math.Sqrt(num / den)
	}
	if large == sweep {
		co = -co
	}
	cxp := co * rx * y1p / ry
	cyp := -co * ry * x1p / rx
	cx := cp*cxp - sp*cyp + (x0+x)/2
	cy := sp*cxp + cp*cyp + (y0+y)/2
	ang := func(ux, uy, vx, vy float64) float64 {
		a := math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
		return a
	}
	t1 := ang(1, 0, (x1p-cxp)/rx, (y1p-cyp)/ry)
	dt := ang((x1p-cxp)/rx, (y1p-cyp)/ry, (-x1p-cxp)/rx, (-y1p-cyp)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	segs := int(math.Ceil(math.Abs(dt) / (math.Pi / 2)))
	if segs < 1 {
		segs = 1
	}
	d := dt / float64(segs)
	k := 4.0 / 3 * math.Tan(d/4)
	for i := 0; i < segs; i++ {
		a1 := t1 + d*float64(i)
		a2 := a1 + d
		c1, s1, c2, s2 := math.Cos(a1), math.Sin(a1), math.Cos(a2), math.Sin(a2)
		ex1, ey1 := c1-k*s1, s1+k*c1
		ex2, ey2 := c2+k*s2, s2-k*c2
		pt := func(ux, uy float64) (float64, float64) {
			ux *= rx
			uy *= ry
			return cp*ux - sp*uy + cx, sp*ux + cp*uy + cy
		}
		ax, ay := pt(ex1, ey1)
		bx, by := pt(ex2, ey2)
		ex, ey := pt(c2, s2)
		if i == segs-1 {
			ex, ey = x, y
		}
		p.CubicTo(ax, ay, bx, by, ex, ey)
	}
}

// RoundRect adds a rounded rectangle (r clamped) in user space.
func (p *gpath) RoundRect(x, y, w, h, r float64) *gpath {
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	if r < 0 {
		r = 0
	}
	k := 0.5522847498 * r
	p.MoveTo(x+r, y)
	p.LineTo(x+w-r, y)
	p.CubicTo(x+w-r+k, y, x+w, y+r-k, x+w, y+r)
	p.LineTo(x+w, y+h-r)
	p.CubicTo(x+w, y+h-r+k, x+w-r+k, y+h, x+w-r, y+h)
	p.LineTo(x+r, y+h)
	p.CubicTo(x+r-k, y+h, x, y+h-r+k, x, y+h-r)
	p.LineTo(x, y+r)
	p.CubicTo(x, y+r-k, x+r-k, y, x+r, y)
	p.Close()
	return p
}

// Ellipse adds an ellipse.
func (p *gpath) Ellipse(cx, cy, rx, ry float64) *gpath {
	k := 0.5522847498
	p.MoveTo(cx+rx, cy)
	p.CubicTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	p.CubicTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	p.CubicTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	p.CubicTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	p.Close()
	return p
}

func (p *gpath) bounds() (x0, y0, x1, y1 float64, ok bool) {
	p.flushOpen()
	x0, y0 = math.Inf(1), math.Inf(1)
	x1, y1 = math.Inf(-1), math.Inf(-1)
	for _, poly := range p.polys {
		for _, q := range poly {
			x0 = math.Min(x0, q.X)
			y0 = math.Min(y0, q.Y)
			x1 = math.Max(x1, q.X)
			y1 = math.Max(y1, q.Y)
		}
	}
	return x0, y0, x1, y1, x1 > x0 && y1 > y0
}

// coverage rasterizes the path (nonzero winding) clipped to [0,cw)x[0,ch).
func (p *gpath) coverage(cw, ch int) *gmask { return p.coverageIn(0, 0, cw, ch) }

// coverageIn rasterizes clipped to the absolute box [cx0,cx1)x[cy0,cy1).
func (p *gpath) coverageIn(cx0, cy0, cx1, cy1 int) *gmask {
	bx0, by0, bx1, by1, ok := p.bounds()
	if !ok {
		return nil
	}
	X := int(math.Floor(bx0))
	Y := int(math.Floor(by0))
	X1 := int(math.Ceil(bx1))
	Y1 := int(math.Ceil(by1))
	if X < cx0 {
		X = cx0
	}
	if Y < cy0 {
		Y = cy0
	}
	if X1 > cx1 {
		X1 = cx1
	}
	if Y1 > cy1 {
		Y1 = cy1
	}
	W, H := X1-X, Y1-Y
	if W <= 0 || H <= 0 {
		return nil
	}
	stride := W + 3
	acc := make([]float32, stride*H)
	for _, poly := range p.polys {
		n := len(poly)
		for i := 0; i < n; i++ {
			a := poly[i]
			b := poly[(i+1)%n]
			accLine(acc, stride, W, H, a.X-float64(X), a.Y-float64(Y), b.X-float64(X), b.Y-float64(Y))
		}
	}
	m := &gmask{X: X, Y: Y, W: W, H: H, A: make([]float32, W*H)}
	for y := 0; y < H; y++ {
		var s float32
		row := acc[y*stride:]
		out := m.A[y*W:]
		for x := 0; x < W; x++ {
			s += row[x]
			v := s
			if v < 0 {
				v = -v
			}
			if v > 1 {
				v = 1
			}
			out[x] = v
		}
	}
	return m
}

func accLine(acc []float32, stride, w, h int, x0, y0, x1, y1 float64) {
	if y0 == y1 {
		return
	}
	dir := 1.0
	if y0 > y1 {
		dir = -1
		x0, x1 = x1, x0
		y0, y1 = y1, y0
	}
	fh := float64(h)
	if y1 <= 0 || y0 >= fh {
		return
	}
	dxdy := (x1 - x0) / (y1 - y0)
	x := x0
	if y0 < 0 {
		x -= y0 * dxdy
		y0 = 0
	}
	if y1 > fh {
		y1 = fh
	}
	fw := float64(w)
	clampx := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > fw {
			return fw
		}
		return v
	}
	for yi := int(y0); float64(yi) < y1; yi++ {
		ls := yi * stride
		top := math.Max(float64(yi), y0)
		bot := math.Min(float64(yi+1), y1)
		dy := bot - top
		xnext := x + dxdy*dy
		d := dy * dir
		xa, xb := clampx(x), clampx(xnext)
		if xa > xb {
			xa, xb = xb, xa
		}
		x0f := math.Floor(xa)
		x0i := int(x0f)
		x1i := int(math.Ceil(xb))
		if x1i <= x0i+1 {
			xmf := 0.5*(xa+xb) - x0f
			acc[ls+x0i] += float32(d - d*xmf)
			acc[ls+x0i+1] += float32(d * xmf)
		} else {
			s := 1 / (xb - xa)
			x0r := xa - x0f
			a0 := 0.5 * s * (1 - x0r) * (1 - x0r)
			x1r := xb - math.Ceil(xb) + 1
			am := 0.5 * s * x1r * x1r
			acc[ls+x0i] += float32(d * a0)
			if x1i == x0i+2 {
				acc[ls+x0i+1] += float32(d * (1 - a0 - am))
			} else {
				a1 := s * (1.5 - x0r)
				acc[ls+x0i+1] += float32(d * (a1 - a0))
				for xi := x0i + 2; xi < x1i-1; xi++ {
					acc[ls+xi] += float32(d * s)
				}
				a2 := a1 + float64(x1i-x0i-3)*s
				acc[ls+x1i-1] += float32(d * (1 - a2 - am))
			}
			acc[ls+x1i] += float32(d * am)
		}
		x = xnext
	}
}

// ------------------------------------------------------------- mask ops

func (m *gmask) clone() *gmask {
	if m == nil {
		return nil
	}
	n := *m
	n.A = append([]float32(nil), m.A...)
	return &n
}

// scale multiplies coverage by k.
func (m *gmask) scale(k float32) *gmask {
	if m == nil {
		return nil
	}
	for i := range m.A {
		m.A[i] *= k
	}
	return m
}

// intersect multiplies m by o (result keeps m's bbox).
func (m *gmask) intersect(o *gmask) *gmask {
	if m == nil {
		return nil
	}
	if o == nil {
		for i := range m.A {
			m.A[i] = 0
		}
		return m
	}
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			m.A[y*m.W+x] *= o.at(x+m.X, y+m.Y)
		}
	}
	return m
}

// subtract removes o from m: m *= (1-o).
func (m *gmask) subtract(o *gmask) *gmask {
	if m == nil || o == nil {
		return m
	}
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			m.A[y*m.W+x] *= 1 - o.at(x+m.X, y+m.Y)
		}
	}
	return m
}

// expand returns a copy padded by pad pixels on every side (not clipped).
func (m *gmask) expand(pad int) *gmask {
	n := &gmask{X: m.X - pad, Y: m.Y - pad, W: m.W + 2*pad, H: m.H + 2*pad}
	n.A = make([]float32, n.W*n.H)
	for y := 0; y < m.H; y++ {
		copy(n.A[(y+pad)*n.W+pad:], m.A[y*m.W:(y+1)*m.W])
	}
	return n
}

// blur applies an approximately gaussian blur (three box passes) and
// grows the mask to contain the tail.
func (m *gmask) blur(sigma float64) *gmask {
	if m == nil {
		return nil
	}
	if sigma < 0.3 {
		return m.clone()
	}
	boxes := boxesForGauss(sigma, 3)
	pad := 0
	for _, b := range boxes {
		pad += b / 2
	}
	pad += 1
	n := m.expand(pad)
	tmp := make([]float32, len(n.A))
	for _, b := range boxes {
		r := b / 2
		boxBlurH(n.A, tmp, n.W, n.H, r)
		boxBlurV(tmp, n.A, n.W, n.H, r)
	}
	return n
}

func boxesForGauss(sigma float64, n int) []int {
	wIdeal := math.Sqrt(12*sigma*sigma/float64(n) + 1)
	wl := int(math.Floor(wIdeal))
	if wl%2 == 0 {
		wl--
	}
	if wl < 1 {
		wl = 1
	}
	wu := wl + 2
	mIdeal := (12*sigma*sigma - float64(n*wl*wl) - 4*float64(n*wl) - 3*float64(n)) / (-4*float64(wl) - 4)
	mm := int(math.Round(mIdeal))
	out := make([]int, n)
	for i := 0; i < n; i++ {
		if i < mm {
			out[i] = wl
		} else {
			out[i] = wu
		}
	}
	return out
}

func boxBlurH(src, dst []float32, w, h, r int) {
	if r <= 0 {
		copy(dst, src)
		return
	}
	inv := 1 / float32(2*r+1)
	for y := 0; y < h; y++ {
		row := src[y*w : (y+1)*w]
		out := dst[y*w : (y+1)*w]
		var acc float32
		for x := -r; x <= r; x++ {
			if x >= 0 && x < w {
				acc += row[x]
			}
		}
		for x := 0; x < w; x++ {
			out[x] = acc * inv
			if x+r+1 < w {
				acc += row[x+r+1]
			}
			if x-r >= 0 {
				acc -= row[x-r]
			}
		}
	}
}

func boxBlurV(src, dst []float32, w, h, r int) {
	if r <= 0 {
		copy(dst, src)
		return
	}
	inv := 1 / float32(2*r+1)
	for x := 0; x < w; x++ {
		var acc float32
		for y := -r; y <= r; y++ {
			if y >= 0 && y < h {
				acc += src[y*w+x]
			}
		}
		for y := 0; y < h; y++ {
			dst[y*w+x] = acc * inv
			if y+r+1 < h {
				acc += src[(y+r+1)*w+x]
			}
			if y-r >= 0 {
				acc -= src[(y-r)*w+x]
			}
		}
	}
}

// shift moves a mask by an integer offset.
func (m *gmask) shift(dx, dy int) *gmask {
	if m == nil {
		return nil
	}
	n := *m
	n.X += dx
	n.Y += dy
	return &n
}

// --------------------------------------------------------------- fill ops

// fillMask composites paint through coverage m (source-over, premultiplied).
func (c *gcanvas) fillMask(m *gmask, p paint) {
	if c == nil || m.empty() {
		return
	}
	solid, isSolid := p.(solidPaint)
	for my := 0; my < m.H; my++ {
		y := my + m.Y - c.OY
		if y < 0 || y >= c.H {
			continue
		}
		for mx := 0; mx < m.W; mx++ {
			x := mx + m.X - c.OX
			if x < 0 || x >= c.W {
				continue
			}
			cov := float64(m.A[my*m.W+mx])
			if cov <= 0.0005 {
				continue
			}
			var col gcolor
			if isSolid {
				col = gcolor(solid)
			} else {
				col = p.at(float64(x+c.OX)+0.5, float64(y+c.OY)+0.5)
			}
			c.blendPx(x, y, col, cov)
		}
	}
}

func (c *gcanvas) blendPx(x, y int, col gcolor, cov float64) {
	a := col.A * cov
	if a <= 0 {
		return
	}
	if a > 1 {
		a = 1
	}
	i := (y*c.W + x) * 4
	px := c.Pix[i : i+4 : i+4]
	ia := 1 - a
	px[0] = clampByte(col.B*a + float64(px[0])*ia)
	px[1] = clampByte(col.G*a + float64(px[1])*ia)
	px[2] = clampByte(col.R*a + float64(px[2])*ia)
	px[3] = clampByte(255*a + float64(px[3])*ia)
}

// fillPath rasterizes and fills a path.
func (c *gcanvas) fillPath(p *gpath, pt paint) {
	if c == nil {
		return
	}
	c.fillMask(c.cov(p), pt)
}

func (c *gcanvas) cov(p *gpath) *gmask { return p.coverageIn(c.OX, c.OY, c.OX+c.W, c.OY+c.H) }

// drawImage composites a premultiplied canvas at integer offset with opacity.
func (c *gcanvas) drawImage(src *gcanvas, ox, oy int, opacity float64) {
	if c == nil || src == nil {
		return
	}
	k := opacity
	ox += src.OX - c.OX
	oy += src.OY - c.OY
	for sy := 0; sy < src.H; sy++ {
		y := sy + oy
		if y < 0 || y >= c.H {
			continue
		}
		for sx := 0; sx < src.W; sx++ {
			x := sx + ox
			if x < 0 || x >= c.W {
				continue
			}
			si := (sy*src.W + sx) * 4
			sa := float64(src.Pix[si+3]) * k
			if sa <= 0 {
				continue
			}
			di := (y*c.W + x) * 4
			ia := 1 - sa/255
			c.Pix[di] = clampByte(float64(src.Pix[si])*k + float64(c.Pix[di])*ia)
			c.Pix[di+1] = clampByte(float64(src.Pix[si+1])*k + float64(c.Pix[di+1])*ia)
			c.Pix[di+2] = clampByte(float64(src.Pix[si+2])*k + float64(c.Pix[di+2])*ia)
			c.Pix[di+3] = clampByte(sa + float64(c.Pix[di+3])*ia)
		}
	}
}

// maskFromAlpha builds a coverage mask from a canvas' alpha channel.
func (c *gcanvas) alphaMask() *gmask {
	m := &gmask{X: c.OX, Y: c.OY, W: c.W, H: c.H, A: make([]float32, c.W*c.H)}
	for i := range m.A {
		m.A[i] = float32(c.Pix[i*4+3]) / 255
	}
	return m
}

// multiplyAlpha scales a canvas (premultiplied) by mask coverage.
func (c *gcanvas) multiplyMask(m *gmask) {
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			k := float64(m.at(x+c.OX, y+c.OY))
			i := (y*c.W + x) * 4
			for j := 0; j < 4; j++ {
				c.Pix[i+j] = clampByte(float64(c.Pix[i+j]) * k)
			}
		}
	}
}

// ------------------------------------------------------------ SVG parsing

// svgPathInto parses SVG path data into p (which may carry a transform).
func svgPathInto(p *gpath, d string) {
	toks := svgTokens(d)
	var cmd byte
	i := 0
	cx, cy := 0.0, 0.0
	sx, sy := 0.0, 0.0
	lcx, lcy := 0.0, 0.0 // last control point
	var lastCmd byte
	num := func() float64 {
		if i >= len(toks) {
			return 0
		}
		v, _ := strconv.ParseFloat(toks[i], 64)
		i++
		return v
	}
	flag := func() bool {
		if i >= len(toks) {
			return false
		}
		t := toks[i]
		if len(t) > 1 && (t[0] == '0' || t[0] == '1') && t[1] != '.' {
			// flags may be packed: "01" -> 0 then rest
			toks[i] = t[1:]
			return t[0] == '1'
		}
		i++
		return t == "1"
	}
	isCmd := func(s string) bool {
		return len(s) == 1 && strings.ContainsRune("MmLlHhVvCcSsQqTtAaZz", rune(s[0]))
	}
	for i < len(toks) {
		if isCmd(toks[i]) {
			cmd = toks[i][0]
			i++
			if cmd == 'Z' || cmd == 'z' {
				p.Close()
				cx, cy = sx, sy
				lastCmd = cmd
				continue
			}
		} else if cmd == 0 {
			i++
			continue
		}
		rel := cmd >= 'a'
		ox, oy := 0.0, 0.0
		if rel {
			ox, oy = cx, cy
		}
		switch cmd {
		case 'M', 'm':
			x, y := num()+ox, num()+oy
			p.MoveTo(x, y)
			cx, cy, sx, sy = x, y, x, y
			if cmd == 'M' {
				cmd = 'L'
			} else {
				cmd = 'l'
			}
		case 'L', 'l':
			x, y := num()+ox, num()+oy
			p.LineTo(x, y)
			cx, cy = x, y
		case 'H', 'h':
			x := num() + ox
			p.LineTo(x, cy)
			cx = x
		case 'V', 'v':
			y := num() + oy
			p.LineTo(cx, y)
			cy = y
		case 'C', 'c':
			x1, y1 := num()+ox, num()+oy
			x2, y2 := num()+ox, num()+oy
			x, y := num()+ox, num()+oy
			p.CubicTo(x1, y1, x2, y2, x, y)
			lcx, lcy, cx, cy = x2, y2, x, y
		case 'S', 's':
			x1, y1 := cx, cy
			if lastCmd == 'C' || lastCmd == 'c' || lastCmd == 'S' || lastCmd == 's' {
				x1, y1 = 2*cx-lcx, 2*cy-lcy
			}
			x2, y2 := num()+ox, num()+oy
			x, y := num()+ox, num()+oy
			p.CubicTo(x1, y1, x2, y2, x, y)
			lcx, lcy, cx, cy = x2, y2, x, y
		case 'Q', 'q':
			x1, y1 := num()+ox, num()+oy
			x, y := num()+ox, num()+oy
			p.QuadTo(x1, y1, x, y)
			lcx, lcy, cx, cy = x1, y1, x, y
		case 'T', 't':
			x1, y1 := cx, cy
			if lastCmd == 'Q' || lastCmd == 'q' || lastCmd == 'T' || lastCmd == 't' {
				x1, y1 = 2*cx-lcx, 2*cy-lcy
			}
			x, y := num()+ox, num()+oy
			p.QuadTo(x1, y1, x, y)
			lcx, lcy, cx, cy = x1, y1, x, y
		case 'A', 'a':
			rx, ry, rot := num(), num(), num()
			large, sweep := flag(), flag()
			x, y := num()+ox, num()+oy
			p.ArcTo(rx, ry, rot, large, sweep, x, y)
			cx, cy = x, y
		default:
			i++
		}
		lastCmd = cmd
	}
	p.flushOpen()
}

func svgTokens(d string) []string {
	var out []string
	b := []byte(d)
	n := len(b)
	for i := 0; i < n; {
		ch := b[i]
		switch {
		case ch == ' ' || ch == ',' || ch == '\n' || ch == '\t' || ch == '\r':
			i++
		case (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z' && ch != 'e'):
			out = append(out, string(ch))
			i++
		default:
			j := i
			if b[j] == '-' || b[j] == '+' {
				j++
			}
			dot := false
			for j < n {
				c := b[j]
				if c >= '0' && c <= '9' {
					j++
				} else if c == '.' && !dot {
					dot = true
					j++
				} else if (c == 'e' || c == 'E') && j+1 < n {
					j++
					if b[j] == '-' || b[j] == '+' {
						j++
					}
				} else {
					break
				}
			}
			if j == i {
				i++
				continue
			}
			out = append(out, string(b[i:j]))
			i = j
		}
	}
	return out
}

// svgPath builds a path from SVG data mapped from viewBox (vx,vy,vw,vh)
// into the device rect (x,y,w,h) preserving aspect (xMidYMid meet).
func svgPath(d string, vx, vy, vw, vh, x, y, w, h float64) *gpath {
	s := math.Min(w/vw, h/vh)
	ox := x + (w-vw*s)/2 - vx*s
	oy := y + (h-vh*s)/2 - vy*s
	p := newPath().transform(s, 0, 0, s, ox, oy)
	svgPathInto(p, d)
	return p
}
