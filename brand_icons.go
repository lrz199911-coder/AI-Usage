package main

// Subspace-style floating brand tiles: rounded-square base, inner highlight,
// bottom inner shade, soft warm drop shadow, separate contact shadow, glossy
// top light and a glyph with its own drop shadow.  Rendered once per
// (brand, pixel size) and cached, so they stay crisp at any DPI/panel scale.

import (
	"hash/fnv"
	"math"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

type brandSpec struct {
	Key     string
	Label   string
	Aliases []string
	Bg      []gcolor // 1 = solid, 2+ = 145deg gradient
	Fg      gcolor
	VB      [4]float64
	Path    string
	Glyph   float64 // glyph box as fraction of tile (default .54)
	Light   bool
	Art     string // custom renderer
}

const grokPath = "M197.7 325.7L368 199.9c8.3-6.2 20.3-3.8 24.2 5.8c20.9 50.5 11.6 111.2-30.1 152.9c-41.6 41.7-99.6 50.8-152.5 30l-57.8 26.8c83 56.8 183.7 42.7 246.7-20.3c49.9-50 65.4-118.1 50.9-179.6l.1.1c-21-90.3 5.2-126.4 58.7-200.2c1.3-1.7 2.5-3.5 3.8-5.3l-70.4 70.5v-.2zm-35.1 30.6c-59.5-57-49.3-145.1 1.5-195.9c37.6-37.6 99.1-53 152.9-30.4l57.7-26.7c-10.4-7.5-23.7-15.6-39-21.3c-69.1-28.5-151.9-14.3-208.1 41.9c-54 54.1-71 137.3-41.9 208.3c21.8 53.1-13.9 90.6-49.9 128.5c-12.7 13.4-25.5 26.8-35.8 41.1z"

// Cue (cue.im, "Cue by Manus") official favicon artwork, viewBox 0 0 30 30.
const (
	cueBadgePath = "M10.2837 4.35114C10.8997 3.2765 12.2755 2.90781 13.3569 3.52767L15.9856 5.03437L18.9041 4.25235C20.1043 3.93084 21.3442 4.64144 21.6734 5.83965L22.4736 8.75322L25.1059 10.262C26.1873 10.8819 26.5645 12.2553 25.9486 13.33L24.4493 15.9458L25.249 18.8575C25.5779 20.0556 24.8717 21.2878 23.6717 21.6095L20.755 22.391L19.2564 25.0056C18.6404 26.0803 17.2646 26.4489 16.1831 25.8291L13.5521 24.321L10.6317 25.1035C9.43147 25.4251 8.19165 24.7143 7.86238 23.5162L7.06157 20.6008L4.43412 19.0948C3.35265 18.4749 2.97541 17.1015 3.59142 16.0268L5.08802 13.4157L4.2867 10.4984C3.95757 9.30013 4.66379 8.06803 5.86409 7.74641L8.78639 6.96338L10.2837 4.35114Z"
	cueWinkPath  = "M17.5395 9.90347C17.9513 9.53745 18.5847 9.57506 18.9541 9.98747C19.3235 10.3999 19.2892 11.0311 18.8774 11.3971L17.0346 13.0353L19.463 13.5291C20.0056 13.6394 20.3582 14.1669 20.2505 14.7072C20.1427 15.2475 19.6154 15.5961 19.0729 15.4858L15.6619 14.7922C14.4476 14.5453 14.0297 13.0237 14.9511 12.2045L17.5395 9.90347Z"
	cueEyePath   = "M7.611 15.0425C7.17216 13.4448 8.11379 11.802 9.71418 11.3732V11.3732C11.3146 10.9444 12.9677 11.8919 13.4066 13.4896L13.6714 14.4539C14.1103 16.0516 13.1686 17.6944 11.5682 18.1232V18.1232C9.96784 18.552 8.31471 17.6045 7.87587 16.0068L7.611 15.0425Z"
	cuePupilPath = "M9.05941 14.6542C8.83999 13.8554 9.3108 13.0339 10.111 12.8195V12.8195C10.9112 12.6051 11.7378 13.0789 11.9572 13.8777L12.222 14.842C12.4415 15.6409 11.9707 16.4623 11.1705 16.6767V16.6767C10.3703 16.8911 9.54369 16.4173 9.32427 15.6185L9.05941 14.6542Z"
)

// Muse (Meta): hand-built approximation of the blue handwritten "M" mark,
// centre line in a 512 box, drawn as a thick round-capped stroke.
const museStroke = "M80 232C100 190 135 128 156 126C178 124 158 220 122 352C160 268 228 156 266 152C292 150 272 256 246 362C284 282 330 196 358 194C382 193 364 284 376 336C386 356 420 312 444 268"

var gv24 = [4]float64{0, 0, 24, 24}

var brandSpecs = []brandSpec{
	{Key: "chatgpt", Label: "ChatGPT", Aliases: []string{"chatgpt", "chat gpt", "openai", "gpt", "codex", "sora"}, Bg: []gcolor{hexc("#0E0E0F")}, Fg: hexc("#FFFFFF"), VB: gv24},
	{Key: "gemini", Label: "Gemini", Aliases: []string{"gemini", "google ai", "bard"}, Bg: []gcolor{hexc("#FFFFFF")}, Light: true, Art: "gemini"},
	{Key: "grokbot", Label: "Grok Bot", Aliases: []string{"grok bot"}, Bg: []gcolor{hexc("#0A0A0A")}, Light: false, Art: "grokbot"},
	{Key: "grok", Label: "Grok", Aliases: []string{"grok", "supergrok", "xai"}, Bg: []gcolor{hexc("#0E0E0F")}, Fg: hexc("#FFFFFF"), VB: [4]float64{0, 0, 512, 512}, Path: grokPath},
	{Key: "muse", Label: "Muse", Aliases: []string{"muse", "meta muse", "meta ai"}, Bg: []gcolor{hexc("#FFFFFF")}, Light: true, Art: "muse"},
	{Key: "cue", Label: "Cue", Aliases: []string{"cue", "cue by manus"}, Bg: []gcolor{hexc("#FFFFFF")}, Light: true, Art: "cue"},
	{Key: "antigravity", Label: "Antigravity", Aliases: []string{"antigravity", "google antigravity", "反重力"}, Bg: []gcolor{hexc("#FFFFFF")}, Light: true, Art: "antigravity"},
	{Key: "claude", Label: "Claude", Aliases: []string{"claude", "anthropic"}, Bg: []gcolor{hexc("#D97757")}, Fg: hexc("#FFFFFF"), VB: gv24},
	{Key: "deepseek", Label: "DeepSeek", Aliases: []string{"deepseek", "深度求索"}, Bg: []gcolor{hexc("#FFFFFF")}, Fg: hexc("#5786FE"), VB: gv24, Light: true},
	{Key: "kimi", Label: "Kimi", Aliases: []string{"kimi", "月之暗面", "moonshot"}, Bg: []gcolor{hexc("#16191E")}, Fg: hexc("#FFFFFF"), VB: gv24},
	{Key: "cursor", Label: "Cursor", Aliases: []string{"cursor"}, Bg: []gcolor{hexc("#111111")}, Fg: hexc("#FFFFFF"), VB: gv24},
	{Key: "perplexity", Label: "Perplexity", Aliases: []string{"perplexity"}, Bg: []gcolor{hexc("#1F2122")}, Fg: hexc("#22B8CD"), VB: gv24},
	{Key: "githubcopilot", Label: "Copilot", Aliases: []string{"copilot"}, Bg: []gcolor{hexc("#1B1F24")}, Fg: hexc("#FFFFFF"), VB: gv24},
	{Key: "github", Label: "GitHub", Aliases: []string{"github"}, Bg: []gcolor{hexc("#181717")}, Fg: hexc("#FFFFFF"), VB: gv24},
	{Key: "notion", Label: "Notion", Aliases: []string{"notion"}, Bg: []gcolor{hexc("#FFFFFF")}, Fg: hexc("#111111"), VB: gv24, Light: true},
	{Key: "x", Label: "X", Aliases: []string{"x", "twitter", "x premium"}, Bg: []gcolor{hexc("#0E0E0F")}, Fg: hexc("#FFFFFF"), VB: gv24},
}

// Subspace LETTER_BGS (145deg gradients) for names without a brand mark.
var letterBgs = [][2]gcolor{
	{hexc("#C3A1F0"), hexc("#9B6BDB")},
	{hexc("#FFB3CF"), hexc("#EE7FAE")},
	{hexc("#FFC9A0"), hexc("#F59A6B")},
	{hexc("#A9D8F5"), hexc("#6AA6E3")},
	{hexc("#B5E3C8"), hexc("#62B58C")},
	{hexc("#F5D48C"), hexc("#E2A646")},
}

func brandByKey(k string) *brandSpec {
	for i := range brandSpecs {
		if brandSpecs[i].Key == k {
			return &brandSpecs[i]
		}
	}
	return nil
}

func nameTokens(n string) []string {
	return strings.FieldsFunc(n, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("·-_/|()（）,，.:：", r)
	})
}

// matchBrand maps a model name to a brand key ("" = letter tile).
// Short ASCII aliases (<=3 chars) must match a whole word, longer aliases
// match as a substring; the longest alias wins (Subspace matchBrand rules).
func matchBrand(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return ""
	}
	toks := nameTokens(n)
	best, bestLen := "", 0
	for _, b := range brandSpecs {
		for _, a := range b.Aliases {
			ok := false
			if len(a) <= 3 && isASCII(a) {
				for _, t := range toks {
					if t == a || (a == "gpt" && strings.HasPrefix(t, "gpt")) {
						ok = true
						break
					}
				}
			} else {
				ok = strings.Contains(n, a)
			}
			if ok && len(a) > bestLen {
				best, bestLen = b.Key, len(a)
			}
		}
	}
	return best
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func letterIndex(name string) int {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(strings.TrimSpace(name))))
	return int(h.Sum32() % uint32(len(letterBgs)))
}

func firstGlyph(name string) string {
	s := strings.TrimSpace(name)
	if s == "" {
		return "?"
	}
	r, _ := utf8.DecodeRuneInString(s)
	return strings.ToUpper(string(r))
}

// ------------------------------------------------------------ rendering

// iconPad is the transparent margin around a tile for its shadows.
func iconPad(size int) int { return int(math.Ceil(float64(size)*0.42)) + 2 }

type iconKey struct {
	key  string
	size int
	tint uint32 // theme rim/shadow fingerprint (tiles tint with the theme)
}

// iconTint fingerprints the theme tokens a tile uses (shadow + rim colour).
func iconTint() uint32 {
	q := func(v float64) uint32 { return uint32(v+0.5) & 0xFF }
	h := uint32(ssShR&0xFF)<<24 | uint32(ssShG&0xFF)<<16 | uint32(ssShB&0xFF)<<8
	h ^= q(ssPurple.R)*31 + q(ssPurple.G)*131 + q(ssPurple.B)*7
	if themeIsDark {
		h ^= 1
	}
	return h
}

var (
	iconCacheMu sync.Mutex
	iconCache   = map[iconKey]*gcanvas{}
)

// brandTile returns a cached canvas (size+2*pad square) for the brand key,
// or for a letter tile when key starts with "letter:N".
func brandTile(key string, size int) *gcanvas {
	if size < 8 {
		size = 8
	}
	k := iconKey{key, size, iconTint()}
	iconCacheMu.Lock()
	c := iconCache[k]
	iconCacheMu.Unlock()
	if c != nil {
		return c
	}
	c = renderTile(key, size)
	iconCacheMu.Lock()
	if len(iconCache) > 256 {
		iconCache = map[iconKey]*gcanvas{}
	}
	iconCache[k] = c
	iconCacheMu.Unlock()
	return c
}

// iconFor resolves a model name into a tile key.
func iconFor(name string) string {
	if k := matchBrand(name); k != "" {
		return k
	}
	return "letter:" + string(rune('0'+letterIndex(name)))
}

// drawIcon draws the tile for name with its top-left at (x,y) (tile box,
// shadows overflow), returning text ops for letter tiles.
func drawIcon(dst *gcanvas, txt *textList, name string, x, y float64, size int) {
	key := iconFor(name)
	t := brandTile(key, size)
	pad := iconPad(size)
	ix, iy := int(math.Round(x)), int(math.Round(y))
	dst.drawImage(t, ix-pad, iy-pad, 1)
	if strings.HasPrefix(key, "letter:") && txt != nil {
		s := float64(size)
		lift := s * 0.04
		txt.addNum(firstGlyph(name), grect{float64(ix), float64(iy) - lift, s, s}, s*0.44, true, white(1), alignCenter)
	}
}

func renderTile(key string, size int) *gcanvas {
	s := float64(size)
	pad := iconPad(size)
	c := newCanvas(size+2*pad, size+2*pad)
	P := float64(pad)
	lift := s * 0.04
	tile := grect{P, P - lift, s, s}
	rad := s * 0.3

	var spec *brandSpec
	var bg paint
	light := false
	if strings.HasPrefix(key, "letter:") {
		i := int(key[len(key)-1] - '0')
		if i < 0 || i >= len(letterBgs) {
			i = 0
		}
		bg = cssLinear(145, tile, letterBgs[i][0], letterBgs[i][1])
	} else {
		spec = brandByKey(key)
		if spec == nil {
			bg = solidPaint(ssPurple)
		} else {
			light = spec.Light
			if len(spec.Bg) == 1 {
				bg = solidPaint(spec.Bg[0])
			} else {
				bg = cssLinear(145, tile, spec.Bg...)
			}
		}
	}

	// contact shadow (::before): ellipse under the tile, blurred
	cr := grect{P + s*.12, P + s - s*.34 + s*.16, s * .76, s * .34}
	contact := newCanvas(c.W, c.H)
	contact.fillPath(newPath().Ellipse(cr.cx(), cr.cy(), cr.W/2, cr.H/2),
		radialPaint{cr.cx(), cr.cy(), cr.W / 2, cr.H / 2, []gstop{{0, ssSh(.38)}, {1, ssSh(0)}}})
	blurCanvasInto(c, contact, s*.06)

	u := 1.0
	if s > 40 {
		u = s / 40
	}
	var sh []shadowSpec
	if light {
		sh = []shadowSpec{
			{0, s * .03, 0, 0, white(1), true},
			{0, -s * .06, s * .1, 0, ssSh(.12), true},
			{0, s * .1, s * .2, -s * .08, ssSh(.42), false},
			{0, 0, 0, 1 * u, ssSh(.06), false},
		}
	} else {
		sh = []shadowSpec{
			{0, s * .03, 0, 0, white(.45), true},
			{0, -s * .06, s * .1, 0, rgbaC(0, 0, 0, .12), true},
			{0, s * .1, s * .2, -s * .08, ssSh(.45), false},
			{0, 1 * u, 2 * u, 0, ssSh(.18), false},
		}
	}
	// outer shadows, base
	for i := len(sh) - 1; i >= 0; i-- {
		if !sh[i].Inset {
			c.dropShadow(tile, rad, sh[i], false)
		}
	}
	tileMask := c.cov(rrPath(tile, rad))
	c.fillMask(tileMask, bg)

	// glyph layer (clipped to the tile)
	g := newCanvas(c.W, c.H)
	drawGlyph(g, spec, tile, light)
	g.multiplyMask(tileMask)
	c.drawImage(g, 0, 0, 1)

	// gloss
	gl := newCanvas(c.W, c.H)
	if light {
		gl.fillMask(tileMask.clone(), radialPaint{tile.X + s*.3, tile.Y, s * 1.2, s * .7,
			[]gstop{{0, white(.9)}, {.7, white(0)}}})
		gl.fillMask(tileMask.clone(), lin(0, tile.Y, 0, tile.Y+s, white(0), white(0), ssSh(0), ssSh(.07)).withStops(
			[]gstop{{0, ssSh(0)}, {.55, ssSh(0)}, {1, ssSh(.07)}}))
		c.drawImage(gl, 0, 0, 0.55) // keep the mark readable
	} else {
		// soft-light approximated by a gentle normal blend
		gl.fillMask(tileMask.clone(), radialPaint{tile.X + s*.3, tile.Y, s * 1.2, s * .7,
			[]gstop{{0, white(.30)}, {.55, white(.05)}, {.7, white(0)}}})
		gl.fillMask(tileMask.clone(), lin(0, tile.Y, 0, tile.Y+s).withStops(
			[]gstop{{0, rgbaC(0, 0, 0, 0)}, {.6, rgbaC(0, 0, 0, 0)}, {1, rgbaC(0, 0, 0, .06)}}))
		c.drawImage(gl, 0, 0, 1)
	}
	// inset shadows on top
	for i := len(sh) - 1; i >= 0; i-- {
		if sh[i].Inset {
			c.insetShadow(tile, rad, sh[i])
		}
	}
	if light && !themeIsDark {
		// Theme-tinted rim so white brand tiles sit on the theme's cards
		// (the official artwork itself is never recoloured).
		c.insetShadow(tile, rad, shadowSpec{0, 0, 0, math.Max(1, s*.03), withA(ssPurple, .28), true})
	}
	return c
}

func (p linearPaint) withStops(st []gstop) linearPaint { p.Stops = st; return p }

// blurCanvasInto blurs src (premultiplied) and composites it into dst.
func blurCanvasInto(dst, src *gcanvas, sigma float64) {
	n := src.W * src.H
	ch := make([][]float32, 4)
	for k := 0; k < 4; k++ {
		m := &gmask{W: src.W, H: src.H, A: make([]float32, n)}
		for i := 0; i < n; i++ {
			m.A[i] = float32(src.Pix[i*4+k])
		}
		b := m.blur(sigma)
		out := make([]float32, n)
		for y := 0; y < src.H; y++ {
			for x := 0; x < src.W; x++ {
				out[y*src.W+x] = b.at(x, y)
			}
		}
		ch[k] = out
	}
	tmp := newCanvas(src.W, src.H)
	for i := 0; i < n; i++ {
		for k := 0; k < 4; k++ {
			tmp.Pix[i*4+k] = clampByte(float64(ch[k][i]))
		}
	}
	dst.drawImage(tmp, 0, 0, 1)
}

// glyphShadowed draws a glyph coverage with a small drop shadow.
func glyphShadowed(g *gcanvas, m *gmask, fill paint, s float64, light bool) {
	if m == nil {
		return
	}
	var sc gcolor
	var dy, bl float64
	if light {
		sc, dy, bl = ssSh(.22), s*.02, s*.025
	} else {
		sc, dy, bl = rgbaC(0, 0, 0, .18), s*.02, s*.03
	}
	sm := m.blur(bl).shift(0, int(math.Round(dy)))
	g.fillMask(sm, solidPaint(sc))
	g.fillMask(m, fill)
}

func drawGlyph(g *gcanvas, spec *brandSpec, tile grect, light bool) {
	s := tile.W
	if spec == nil {
		return
	}
	switch spec.Art {
	case "gemini":
		drawGeminiArt(g, tile)
		return
	case "muse":
		drawMuseArt(g, tile)
		return
	case "cue":
		drawCueArt(g, tile)
		return
	case "grokbot":
		drawGrokBotArt(g, tile)
		return
	case "antigravity":
		drawAntigravityArt(g, tile)
		return
	}
	path := spec.Path
	if path == "" {
		path = subspaceBrandPaths[spec.Key]
	}
	if path == "" {
		return
	}
	f := spec.Glyph
	if f == 0 {
		f = .54
	}
	gs := s * f
	box := grect{tile.cx() - gs/2, tile.cy() - gs/2, gs, gs}
	p := svgPath(path, spec.VB[0], spec.VB[1], spec.VB[2], spec.VB[3], box.X, box.Y, box.W, box.H)
	glyphShadowed(g, g.cov(p), solidPaint(spec.Fg), s, light)
}

// Gemini: four-colour star reproduced from Subspace brand-art.js (blurred
// colour blobs masked by the star).
func drawGeminiArt(g *gcanvas, tile grect) {
	vx, vy, vw, vh := -82.9, -83.4, 461.8, 464.9
	sc := math.Min(tile.W/vw, tile.H/vh)
	ox := tile.X + (tile.W-vw*sc)/2 - vx*sc
	oy := tile.Y + (tile.H-vh*sc)/2 - vy*sc
	mk := func(d string) *gpath {
		p := newPath().transform(sc, 0, 0, sc, ox, oy)
		svgPathInto(p, d)
		return p
	}
	star := g.cov(mk("M141.201 4.886c2.282-6.17 11.042-6.071 13.184.148l5.985 17.37a184 184 0 0 0 111.257 113.049l19.304 6.997c6.143 2.227 6.156 10.91.02 13.155l-19.35 7.082a184 184 0 0 0-109.495 109.385l-7.573 20.629c-2.241 6.105-10.869 6.121-13.133.025l-7.908-21.296a184 184 0 0 0-109.02-108.658l-19.698-7.239c-6.102-2.243-6.118-10.867-.025-13.132l20.083-7.467A184 184 0 0 0 133.291 26.28z"))
	if star == nil {
		return
	}
	layer := newCanvas(g.W, g.H)
	blob := func(p *gpath, col string, sigma float64) {
		m := p.coverage(layer.W, layer.H)
		if m == nil {
			return
		}
		layer.fillMask(m.blur(sigma*sc), solidPaint(hexc(col)))
	}
	ell := func(cx, cy, rx, ry float64) *gpath {
		return newPath().transform(sc, 0, 0, sc, ox, oy).Ellipse(cx, cy, rx, ry)
	}
	blob(ell(163, 149, 196, 159), "#3689ff", 18)
	blob(ell(33.5, 142.5, 68.5, 72.5), "#f6c013", 32)
	blob(ell(19.5, 148.5, 68.5, 72.5), "#f6c013", 32)
	blob(mk("M194 10.5C172 82.5 65.5 134.333 22.5 135L144-66z"), "#fa4340", 32)
	blob(mk("M190.5-12.5C168.5 59.5 62 111.333 19 112L140.5-89z"), "#fa4340", 32)
	blob(mk("M194.5 279.5C172.5 207.5 66 155.667 23 155l121.5 201z"), "#14bb69", 32)
	blob(mk("M196.5 320.5C174.5 248.5 68 196.667 25 196l121.5 201z"), "#14bb69", 32)
	// the blue base blob must be opaque inside the star
	for i := 0; i < len(layer.Pix); i += 4 {
		a := float64(layer.Pix[i+3])
		if a > 0 && a < 255 {
			k := 255 / a
			layer.Pix[i] = clampByte(float64(layer.Pix[i]) * k)
			layer.Pix[i+1] = clampByte(float64(layer.Pix[i+1]) * k)
			layer.Pix[i+2] = clampByte(float64(layer.Pix[i+2]) * k)
			layer.Pix[i+3] = 255
		}
	}
	// soft shadow under the star like other light glyphs
	sm := star.blur(tile.W*.025).shift(0, int(math.Round(tile.W*.02)))
	g.fillMask(sm, solidPaint(ssSh(.20)))
	layer.multiplyMask(star)
	g.drawImage(layer, 0, 0, 1)
}

// Muse: blue gradient handwritten "M" (approximation of Meta's Muse icon).
func drawMuseArt(g *gcanvas, tile grect) {
	sc := tile.W / 512
	p := newPath().transform(sc, 0, 0, sc, tile.X, tile.Y)
	p.tol = 0.1
	svgPathInto(p, museStroke)
	var m *gmask
	for _, poly := range p.flatten() {
		pm := strokePolyline(poly, 46*sc, g.W, g.H)
		if m == nil {
			m = pm
		} else if pm != nil {
			m = maxMask(m, pm)
		}
	}
	grad := lin(tile.X+tile.W*.2, tile.Y+tile.H*.25, tile.X+tile.W*.85, tile.Y+tile.H*.7,
		hexc("#0A5CE6"), hexc("#1877F2"), hexc("#2AA3FF"))
	glyphShadowed(g, m, grad, tile.W, true)
}

func maxMask(a, b *gmask) *gmask {
	x0, y0 := imin(a.X, b.X), imin(a.Y, b.Y)
	x1, y1 := imax(a.X+a.W, b.X+b.W), imax(a.Y+a.H, b.Y+b.H)
	m := &gmask{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	m.A = make([]float32, m.W*m.H)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			v := a.at(x+x0, y+y0)
			if w := b.at(x+x0, y+y0); w > v {
				v = w
			}
			m.A[y*m.W+x] = v
		}
	}
	return m
}

func imin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func imax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Cue: official badge + winking face artwork from cue.im favicon.svg.
func drawCueArt(g *gcanvas, tile grect) {
	f := 0.80
	gs := tile.W * f
	box := grect{tile.cx() - gs/2, tile.cy() - gs/2, gs, gs}
	mk := func(d string) *gpath { return svgPath(d, 0, 0, 30, 30, box.X, box.Y, box.W, box.H) }
	badge := g.cov(mk(cueBadgePath))
	glyphShadowed(g, badge, cssLinear(160, box, hexc("#5AAEFF"), hexc("#3A93F5")), tile.W, true)
	g.fillPath(mk(cueWinkPath), solidPaint(hexc("#1F1F1F")))
	g.fillPath(mk(cueEyePath), solidPaint(hexc("#FFFFFF")))
	g.fillPath(mk(cuePupilPath), solidPaint(hexc("#1F1F1F")))
}

// drawGrokBotArt is a Soft3D / clay redraw of the official Grok Bot
// (X Corp.) mascot: a glossy white rounded blob on a dark tile, with two
// tilted black capsule eye slots, looking up and to the right. It is not
// the xAI Grok slash-orbit mark, and not a pasted screenshot.
func drawGrokBotArt(g *gcanvas, tile grect) {
	s := tile.W
	// Head sits toward the bottom-left and fills most of the tile.
	cx := tile.X + s*0.34
	cy := tile.Y + s*0.74
	rx, ry := s*0.84, s*0.54
	body := newPath().Ellipse(cx, cy, rx, ry)
	m := g.cov(body)
	if m == nil {
		return
	}
	g.fillMask(m.blur(s*0.04).shift(int(math.Round(s*0.015)), int(math.Round(s*0.03))), solidPaint(rgbaC(0, 0, 0, .45)))
	fill := radialPaint{cx - rx*0.22, cy - ry*0.38, rx * 1.15, ry * 1.15, []gstop{
		{0, hexc("#FFFFFF")},
		{.45, hexc("#F5F5F7")},
		{.8, hexc("#E2E2E6")},
		{1, hexc("#C8C8CE")},
	}}
	g.fillMask(m, fill)
	// Soft 3D highlight on the upper face.
	hi := newPath().Ellipse(cx-s*0.06, cy-s*0.32, rx*0.62, ry*0.42)
	hm := g.cov(hi)
	if hm != nil {
		hm = hm.intersect(m)
		g.fillMask(hm, radialPaint{cx - s*0.1, cy - s*0.4, rx * 0.7, ry * 0.5, []gstop{{0, white(.55)}, {1, white(0)}}})
	}

	drawEye := func(ex, ey, length, width, ang float64) {
		cos, sin := math.Cos(ang), math.Sin(ang)
		p := newPath().transform(cos, sin, -sin, cos, ex, ey)
		hw, hh := length/2, width/2
		p.RoundRect(-hw, -hh, length, width, hh)
		rim := g.cov(p)
		if rim == nil {
			return
		}
		g.fillMask(rim.blur(s*0.01), solidPaint(hexc("#D8D8DC")))
		g.fillMask(rim, solidPaint(hexc("#F4F4F4")))
		// inner black slot, slightly smaller
		inset := width * 0.16
		q := newPath().transform(cos, sin, -sin, cos, ex, ey)
		q.RoundRect(-hw+inset, -hh+inset, length-2*inset, width-2*inset, hh-inset)
		hole := g.cov(q)
		if hole != nil {
			g.fillMask(hole, solidPaint(hexc("#0A0A0A")))
			// tiny inner sheen at the top of the slot
			g.fillMask(hole, radialPaint{ex - length*0.1, ey - width*0.35, length * 0.5, width * 0.5, []gstop{{0, white(.10)}, {1, white(0)}}})
		}
	}
	// Tilts like a backslash, looking up-right; left eye is larger.
	ang := -0.92
	drawEye(tile.X+s*0.50, tile.Y+s*0.50, s*0.32, s*0.145, ang)
	drawEye(tile.X+s*0.78, tile.Y+s*0.355, s*0.27, s*0.125, ang)
}
