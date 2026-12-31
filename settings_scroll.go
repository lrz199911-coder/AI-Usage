package main

import "math"

// Vertical scrolling of the settings body (portable, unit tested).
//
// The layout never compresses below the comfortable minimums in
// settings_layout.go. When the client is shorter than that content, the
// whole body (cards, controls, text) is laid out at its comfortable height
// in "content" coordinates and rendered once into a tall canvas; the frame
// then shows the fixed custom title bar (content rows 0..headerH) plus the
// body rows shifted up by settingsScroll. Native EDITs are placed with the
// same offset and clipped / hidden at the title-bar edge.

var (
	settingsScroll   float64                   // DIP, 0..settingsMaxScroll()
	settingsContentH float64 = settingsClientH // DIP height of the laid-out content
	settingsViewH    float64 = settingsClientH // DIP height of the client
)

const settingsScrollbarW = 6.0

func settingsMaxScroll() float64 {
	return math.Max(0, settingsContentH-settingsViewH)
}

func settingsScrollable() bool { return settingsMaxScroll() > 0.5 }

func clampSettingsScroll() {
	settingsScroll = math.Max(0, math.Min(settingsMaxScroll(), settingsScroll))
}

// scrollSettingsBy moves the body by d DIP; returns true when it moved.
func scrollSettingsBy(d float64) bool {
	old := settingsScroll
	settingsScroll += d
	clampSettingsScroll()
	return math.Abs(settingsScroll-old) > 0.01
}

// settingsClientToContent maps a client DIP point to content DIP. The title
// bar is fixed: points above headerH are never shifted.
func settingsClientToContent(x, y float64) (float64, float64) {
	if y < headerH {
		return x, y
	}
	return x, y + settingsScroll
}

// settingsContentToClientY maps a body content Y to client DIP.
func settingsContentToClientY(y float64) float64 { return y - settingsScroll }

// settingsEditClientRect returns the client-DIP rect of a native EDIT inside
// well, plus its visible vertical span [vis0, vis1) in the EDIT's own DIP
// coordinates (0..H). ok=false means fully scrolled out (hide it).
func settingsEditClientRect(well grect, suffix float64) (r grect, vis0, vis1 float64, ok bool) {
	er := editRect(well, suffix)
	r = grect{er.X, settingsContentToClientY(er.Y), er.W, er.H}
	top := math.Max(r.Y, headerH)
	bot := math.Min(r.Y+r.H, settingsViewH)
	if bot-top < 1 {
		return r, 0, 0, false
	}
	return r, top - r.Y, bot - r.Y, true
}

// settingsScrollbarRect returns the track and thumb in client DIP.
func settingsScrollbarRect() (track, thumb grect, ok bool) {
	ms := settingsMaxScroll()
	if ms <= 0.5 {
		return grect{}, grect{}, false
	}
	x := settingsLayoutW - settingsScrollbarW - 3
	track = grect{x, headerH + 6, settingsScrollbarW, settingsViewH - headerH - 12}
	vis := settingsViewH - headerH
	body := settingsContentH - headerH
	th := math.Max(36, track.H*vis/body)
	if th > track.H {
		th = track.H
	}
	ty := track.Y + (track.H-th)*settingsScroll/ms
	thumb = grect{x, ty, settingsScrollbarW, th}
	return track, thumb, true
}

// settingsScrollbarHit is a slightly wider grab zone for the thumb/track.
func settingsScrollbarHit(x, y float64) bool {
	track, _, ok := settingsScrollbarRect()
	if !ok {
		return false
	}
	g := grect{track.X - 5, track.Y, track.W + 8, track.H}
	return g.contains(x, y)
}

// settingsScrollFromThumb converts a thumb-centre Y (client DIP) to a scroll.
func settingsScrollFromThumb(y float64) float64 {
	track, thumb, ok := settingsScrollbarRect()
	if !ok || track.H <= thumb.H {
		return 0
	}
	f := (y - thumb.H/2 - track.Y) / (track.H - thumb.H)
	f = math.Max(0, math.Min(1, f))
	return f * settingsMaxScroll()
}

// settingsContentPx is the tall content canvas size for scale sc.
func settingsContentPx(sc float64) (int, int) {
	w := int(math.Round(settingsLayoutW * sc))
	h := int(math.Round(settingsContentH * sc))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return w, h
}

// composeScrolledSettings copies the fixed header rows and the scrolled body
// rows of tall into dst (client-sized), draws the header edge shade and the
// scrollbar, and remaps the text ops into client pixels (clipped to the body
// below the title bar). tall must be at least as wide as dst.
func composeScrolledSettings(dst, tall *gcanvas, tx textList, sc float64, scrollHover bool) textList {
	hp := int(math.Round(headerH * sc))
	sp := int(math.Round(settingsScroll * sc))
	rb := dst.W * 4
	tb := tall.W * 4
	n := rb
	if tb < n {
		n = tb
	}
	for y := 0; y < dst.H; y++ {
		sy := y
		if y >= hp {
			sy = y + sp
		}
		if sy >= tall.H {
			sy = tall.H - 1
		}
		copy(dst.Pix[y*rb:y*rb+n], tall.Pix[sy*tb:sy*tb+n])
	}
	if sp > 0 {
		// Soft shade under the fixed title bar so the body visibly slides beneath it.
		g := grect{0, float64(hp), float64(dst.W), 10 * sc}
		dst.fillPath(rrPath(g, 0), lin(0, g.Y, 0, g.Y+g.H, ssSh(.16), ssSh(0)))
		dst.fillPath(rrPath(grect{0, float64(hp), float64(dst.W), math.Max(1, sc)}, 0), solidPaint(ssSh(.14)))
	}
	drawSettingsScrollbar(dst, sc, scrollHover)
	out := make(textList, 0, len(tx))
	H := float64(dst.H)
	for _, o := range tx {
		if o.Y+o.H <= float64(hp)+0.5 && !(o.ClipY1 > o.ClipY0 && o.ClipY0 >= float64(hp)) {
			out = append(out, o) // title bar text, fixed
			continue
		}
		o.Y -= float64(sp)
		c0, c1 := float64(hp), H
		if o.ClipY1 > o.ClipY0 {
			c0 = math.Max(c0, o.ClipY0-float64(sp))
			c1 = math.Min(c1, o.ClipY1-float64(sp))
		}
		if c1-c0 < 1 || o.Y >= c1 || o.Y+o.H <= c0 {
			continue
		}
		o.ClipY0, o.ClipY1 = c0, c1
		out = append(out, o)
	}
	return out
}

func drawSettingsScrollbar(c *gcanvas, sc float64, hover bool) {
	track, thumb, ok := settingsScrollbarRect()
	if !ok {
		return
	}
	S := func(g grect) grect { return grect{g.X * sc, g.Y * sc, g.W * sc, g.H * sc} }
	tg := S(track)
	c.surface(tg, tg.W/2, solidPaint(ssSh(.10)), []shadowSpec{{0, sc, 2 * sc, 0, ssSh(.18), true}}, false)
	hg := S(thumb)
	a := .78
	if hover {
		a = 1
	}
	c.surface(hg, hg.W/2, lin(0, hg.Y, 0, hg.Y+hg.H, withA(ssAccent0, a), withA(ssPurple, a)),
		[]shadowSpec{{0, sc, 0, 0, white(.55), true}, {0, 2 * sc, 4 * sc, -sc, ssSh(.35), false}}, false)
}

// settingsFrameCache is the cached tall backdrop (cards, page) plus a work
// canvas for the dynamic layer. Shared by WM_PAINT and the preview harness
// so previews go through exactly the same scroll/compose path.
type settingsFrameCache struct {
	Base  *gcanvas
	Work  *gcanvas
	Scale float64
	Sig   uint64
}

func (fc *settingsFrameCache) Reset() { fc.Base, fc.Work, fc.Sig = nil, nil, 0 }

// Render paints one complete client frame into c (client-sized) and returns
// client-space text ops.
func (fc *settingsFrameCache) Render(c *gcanvas, v *settingsView, sc float64, scrollHover bool) textList {
	cw, ch := settingsContentPx(sc)
	cw = c.W
	if ch < c.H {
		ch = c.H
	}
	sig := settingsLayoutSig()
	if fc.Base == nil || fc.Scale != sc || fc.Base.W != cw || fc.Base.H != ch || fc.Sig != sig {
		fc.Base = newCanvas(cw, ch)
		renderSettingsBase(fc.Base, sc)
		fc.Scale, fc.Sig = sc, sig
	}
	if ch == c.H && !settingsScrollable() {
		copy(c.Pix, fc.Base.Pix)
		return renderSettings(c, v, sc)
	}
	if fc.Work == nil || fc.Work.W != cw || fc.Work.H != ch {
		fc.Work = newCanvas(cw, ch)
	}
	copy(fc.Work.Pix, fc.Base.Pix)
	tx := renderSettings(fc.Work, v, sc)
	return composeScrolledSettings(c, fc.Work, tx, sc, scrollHover)
}
