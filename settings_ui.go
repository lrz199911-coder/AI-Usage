package main

// Owner-drawn Subspace-style settings window. Everything except the text
// inputs is drawn with softgfx and hit-tested here (portable, unit tested);
// the five text inputs stay native borderless EDIT controls positioned inside
// the drawn input wells so IME, caret, selection and clipboard keep working.

import (
	"fmt"
	"math"
)

const (
	settingsClientW = 660
	settingsClientH = 792
	listRowH        = 44.0
)

type swID int

const (
	swNone swID = iota
	swListRow
	swAdd
	swDelete
	swRefill
	swApply
	swSave
	swModeQuota
	swModeMoney
	swCycle0 // ..swCycle0+3
	swCycle1
	swCycle2
	swCycle3
	swDock0 // ..+3
	swDock1
	swDock2
	swDock3
	swPanel0 // ..+3
	swPanel1
	swPanel2
	swPanel3
	swScaleSlider
	swFrostSlider
	swCountMinus
	swCountPlus
	swCountAll
	swDisp0 // stable, frosted, live
	swDisp1
	swDisp2
	swTray
	swMoveUp
	swMoveDown
	swMoveTop
	swMoveBottom
	swViewFull
	swViewCompact
	swTheme0
	swTheme1
	swTheme2
	swTheme3
	swTheme4
	swUsageUsed
	swUsageRemain
	swClose
	swMaximize
	swListWell
)

type settingsListItem struct {
	Name string
	Sub  string
}

// settingsView is the complete visual state of the settings window.
type settingsView struct {
	Items      []settingsListItem
	Selected   int
	ListScroll float64

	Money         bool
	Cycle         int
	CycleEnabled  bool
	RefillEnabled bool

	DockSize     int // 0..3
	PanelPreset  int // 0..3, 4 = custom
	PanelScale   int
	Frost        int
	VisibleCount int // 1..12 or allVisibleCount
	DisplayMode  int // 0 stable, 1 frosted, 2 live
	CloseToTray  bool
	ViewMode     int // 0 full, 1 compact
	Theme        int // 0..4
	UsageMetric  int // 0 used, 1 remaining
	Maximized    bool

	Hover      swID
	HoverRow   int
	Pressed    swID
	PressedRow int
	FocusEdit  int // IDC of the focused native edit (0 = none)
}

// ------------------------------------------------------------- layout

var (
	cardModels  = grect{16, 72, 214, 384}
	cardEditor  = grect{242, 72, 402, 384}
	cardLook    = grect{16, 472, 628, 300}
	listWell    = grect{28, 124, 190, 228}
	wellName    = grect{258, 140, 222, 38}
	segMode     = grect{490, 140, 140, 38}
	wellUsed    = grect{258, 204, 110, 38}
	wellRemain  = grect{378, 204, 110, 38}
	wellBalance = grect{258, 204, 230, 38}
	wellReset   = grect{258, 268, 372, 38}
	segCycle    = grect{330, 316, 300, 36}
	segDock     = grect{96, 522, 226, 34}
	segPanel    = grect{404, 522, 226, 34}
	sliderScale = grect{98, 564, 160, 34}
	sliderFrost = grect{406, 564, 168, 34}
	stepper     = grect{96, 606, 112, 34}
	segDisp     = grect{404, 606, 226, 34}
	segView     = grect{404, 648, 226, 34}
)

func settingsButtons() map[swID]grect {
	addY := listWell.Y + listWell.H + 10
	if addY+36 > cardModels.Y+cardModels.H-36 {
		addY = cardModels.Y + cardModels.H - 72
	}
	moveY := addY + 40
	ax := cardModels.X + 12
	refill := settingsRefillRect()
	trayH := lookTrayH
	if trayH < 20 {
		trayH = 36
	}
	trayY := lookTrayY
	if trayY <= 0 {
		trayY = cardLook.Y + cardLook.H - trayH
	}
	in := 4.0
	if stepper.H < 30 {
		in = math.Max(1, (stepper.H-16)/2)
	}
	bh := math.Max(14, stepper.H-2*in)
	return map[swID]grect{
		swAdd:        {ax, addY, 92, 36},
		swDelete:     {ax + 100, addY, 90, 36},
		swRefill:     refill,
		swApply:      btnApply,
		swSave:       btnSave,
		swCountMinus: {stepper.X + 4, stepper.Y + in, bh, bh},
		swCountPlus:  {stepper.X + stepper.W - 4 - bh, stepper.Y + in, bh, bh},
		swCountAll:   {stepper.X + stepper.W + 10, stepper.Y, 100, math.Max(22, stepper.H)},
		swTray:       {cardLook.X + 14, trayY, 292, math.Max(22, trayH-4)},
		swMoveUp:     {ax, moveY, 44, 30},
		swMoveDown:   {ax + 48, moveY, 44, 30},
		swMoveTop:    {ax + 96, moveY, 44, 30},
		swMoveBottom: {ax + 144, moveY, 50, 30},
		swClose:      btnClose,
		swMaximize:   btnMax,
	}
}

func themeChipRect(i int) grect {
	// Trust the layout: lookThemeY / lookThemeH already sit in their own
	// band below 用量显示 / 界面布局 and above the tray. Do not nudge the
	// chips onto a neighbouring row when the card is short.
	y := lookThemeY
	h := lookThemeH
	if h < 18 {
		h = 18
	}
	if y == 0 {
		trayH := lookTrayH
		if trayH < 20 {
			trayH = 36
		}
		y = cardLook.Y + cardLook.H - trayH - h - 6
	}
	start := cardLook.X + 80
	avail := cardLook.X + cardLook.W - 16 - start
	gap := 8.0
	per := lookThemePerRow
	if per < 1 || per > len(themeCatalog) {
		per = len(themeCatalog)
	}
	cw := (avail - gap*float64(per-1)) / float64(per)
	if cw > 100 {
		cw = 100
	}
	if cw < 28 {
		cw = 28
	}
	row, col := i/per, i%per
	return grect{start + float64(col)*(cw+gap), y + float64(row)*narrowLookThemeRow, cw, h}
}

func settingsHeaderRect() grect { return grect{0, 0, settingsLayoutW, headerH} }

func segItems(r grect, n int) []grect {
	pad, gap := 4.0, 4.0
	w := (r.W - 2*pad - gap*float64(n-1)) / float64(n)
	out := make([]grect, n)
	for i := range out {
		out[i] = grect{r.X + pad + float64(i)*(w+gap), r.Y + pad, w, r.H - 2*pad}
	}
	return out
}

// sliderTrack returns the track rect (thumb centre travels along it).
func sliderTrack(r grect) grect { return grect{r.X + 10, r.cy() - 6, r.W - 20, 12} }

func sliderValueAt(r grect, x float64, lo, hi int) int {
	t := sliderTrack(r)
	f := (x - t.X) / t.W
	f = math.Max(0, math.Min(1, f))
	return lo + int(math.Round(f*float64(hi-lo)))
}

// editRects gives logical rects for native EDIT controls inside wells.
func editRect(well grect, suffix float64) grect {
	h := 22.0
	return grect{well.X + 13, well.Y + (well.H-h)/2, well.W - 26 - suffix, h}
}

func listMaxScroll(n int) float64 {
	content := float64(n)*listRowH + 10
	return math.Max(0, content-listWell.H)
}

func listRowRect(i int, scroll float64) grect {
	return grect{listWell.X + 5, listWell.Y + 5 + float64(i)*listRowH - scroll, listWell.W - 15, listRowH - 4}
}

// ensureListVisible adjusts scroll so row i is inside the well.
func (v *settingsView) ensureListVisible(i int) {
	if i < 0 {
		return
	}
	top := 5 + float64(i)*listRowH
	bot := top + listRowH
	if top < v.ListScroll {
		v.ListScroll = top - 5
	}
	if bot > v.ListScroll+listWell.H {
		v.ListScroll = bot - listWell.H + 5
	}
	v.ListScroll = math.Max(0, math.Min(listMaxScroll(len(v.Items)), v.ListScroll))
}

// settingsHit maps a logical point to a widget (and list row).
func settingsHit(v *settingsView, x, y float64) (swID, int) {
	if listWell.contains(x, y) {
		for i := range v.Items {
			r := listRowRect(i, v.ListScroll)
			if r.contains(x, y) && y >= listWell.Y && y < listWell.Y+listWell.H {
				return swListRow, i
			}
		}
		return swListWell, -1
	}
	for id, r := range settingsButtons() {
		if r.contains(x, y) {
			return id, -1
		}
	}
	segs := []struct {
		r    grect
		n    int
		base swID
	}{{segMode, 2, swModeQuota}, {segCycle, 4, swCycle0}, {segDock, 4, swDock0}, {segPanel, 4, swPanel0}, {segDisp, 3, swDisp0}, {segView, 2, swViewFull}, {segUsage, 2, swUsageUsed}}
	for _, s := range segs {
		if s.r.contains(x, y) {
			for i, it := range segItems(s.r, s.n) {
				if x >= it.X-2 && x < it.X+it.W+2 {
					return s.base + swID(i), -1
				}
			}
		}
	}
	if sliderScale.contains(x, y) {
		return swScaleSlider, -1
	}
	if sliderFrost.contains(x, y) {
		return swFrostSlider, -1
	}
	for i := 0; i < 5; i++ {
		if themeChipRect(i).contains(x, y) {
			return swTheme0 + swID(i), -1
		}
	}
	return swNone, -1
}

// widgetEnabled reports interactivity for state-dependent widgets.
func (v *settingsView) widgetEnabled(id swID) bool {
	switch id {
	case swRefill:
		return v.RefillEnabled && v.Selected >= 0
	case swCycle0, swCycle1, swCycle2, swCycle3:
		return v.CycleEnabled && v.Selected >= 0
	case swDelete, swApply, swModeQuota, swModeMoney:
		return v.Selected >= 0
	case swCountMinus:
		return v.VisibleCount != allVisibleCount && v.VisibleCount > 1
	case swCountPlus:
		return v.VisibleCount != allVisibleCount && v.VisibleCount < maxSelectableCount
	case swMoveUp, swMoveTop:
		return v.Selected > 0
	case swMoveDown, swMoveBottom:
		return v.Selected >= 0 && v.Selected < len(v.Items)-1
	}
	return true
}

// ------------------------------------------------------------ rendering

type settingsRenderer struct {
	c  *gcanvas
	tx textList
	u  float64
	v  *settingsView
}

func (r *settingsRenderer) S(g grect) grect {
	return grect{g.X * r.u, g.Y * r.u, g.W * r.u, g.H * r.u}
}

// renderSettingsBase paints the static background + cards (cacheable).
func renderSettingsBase(c *gcanvas, scale float64) {
	u := scale
	full := grect{0, 0, float64(c.W), float64(c.H)}
	// Liquid glass: a drawn aurora "world" behind frosted cards whose rims
	// lens (bend) that backdrop. Cached in svBase; never per mouse move.
	paintGlassBackdrop(c, full, u, 0)
	for _, cr := range []grect{cardModels, cardEditor, cardLook} {
		g := grect{cr.X * u, cr.Y * u, cr.W * u, cr.H * u}
		c.lensEdges(g, 22*u, 16*u, 9*u)
		c.glassFace(g, 22*u, u, defaultGlass(), nil)
	}
	// Title bar: a slim glass strip so the fixed header reads as one pane.
	hb := grect{0, 0, full.W, headerH * u}
	c.fillPath(rrPath(hb, 0), lin(0, 0, 0, hb.H, withA(glassFaceTint(), .38), withA(glassFaceTint(), .18)))
	c.fillPath(rrPath(grect{0, hb.H - math.Max(1, u), full.W, math.Max(1, u)}, 0), solidPaint(white(.45)))
	if themeIsDark {
		c.fillPath(rrPath(grect{0, hb.H - math.Max(1, u), full.W, math.Max(1, u)}, 0), solidPaint(white(.08)))
	}
	if glassFrosted {
		c.grainRRect(hb, 0, u)
	}
	drawLogoTile(c, 20*u, (headerH-40)/2*u, 40*u)
}

func (r *settingsRenderer) label(s string, g grect, px float64, bold bool, col gcolor, align int) {
	r.tx.add(s, r.S(g), px*r.u, bold, col, align)
}

func (r *settingsRenderer) badge(x, y float64, glyph string) {
	g := r.S(grect{x, y, 28, 28})
	u := r.u
	o := defaultGlass()
	o.Tint, o.Alpha, o.Shadow = ssPurpleSft, .80, .6
	if themeIsDark {
		o.Alpha = .9
	}
	r.c.glassFace(g, 10*u, u, o, nil)
	k := 16 * u / 24
	p := newPath().transform(k, 0, 0, k, g.X+6*u, g.Y+6*u)
	svgPathInto(p, glyph)
	r.c.strokePath(p, 1.9*k, solidPaint(ssPurpleInk))
}

// button paints a .btn (variant: 0 normal, 1 primary, 2 ghost-small).
func (r *settingsRenderer) button(id swID, g grect, text string, variant int) {
	v := r.v
	en := v.widgetEnabled(id)
	hov := en && v.Hover == id
	prs := en && v.Pressed == id && hov
	dg := r.S(g)
	u := r.u
	rad := dg.H / 2 // liquid-glass pill
	if hov && !prs {
		dg = dg.off(0, -1.5*u)
	} else if prs {
		dg = dg.off(0, 1*u)
	}
	layer := r.c
	var tmp *gcanvas
	if !en {
		tmp = newLayer(grect{dg.X - 14*u, dg.Y - 14*u, dg.W + 28*u, dg.H + 34*u}) // drawn at 45% opacity
		layer = tmp
	}
	o := defaultGlass()
	o.Alpha = .62
	if themeIsDark {
		o.Alpha = .72
	}
	o.Shadow = .8
	if hov {
		o.Shadow, o.Sheen = 1.2, 1.2
	}
	if prs {
		o.Shadow, o.Sheen = .35, .6
	}
	var face paint
	if variant == 1 {
		o.Accent = true
		face = cssLinearStops(135, dg, []gstop{{0, withA(ssAccent0, .94)}, {1, withA(ssAccent1, .94)}})
	}
	layer.glassFace(dg, rad, u, o, face)
	if tmp != nil {
		r.c.drawImage(tmp, 0, 0, .45)
	}
	col := ssInk
	if variant == 1 {
		col = white(1)
	}
	if !en {
		col = lerpColor(col, ssBg, .55)
		col.A = 1
	}
	r.tx.add(text, dg, 13.5*u, true, col, alignCenter)
}

// seg paints a Subspace .seg with n options.
func (r *settingsRenderer) seg(g grect, base swID, labels []string, on int, accent bool) {
	u := r.u
	dg := r.S(g)
	en := r.v.widgetEnabled(base)
	r.c.glassGroove(dg, dg.H/2, u)
	items := segItems(g, len(labels))
	for i, it := range items {
		id := base + swID(i)
		ig := r.S(it)
		col := ssInk2
		if i == on {
			// The selection is a lens of glass travelling along the track.
			o := defaultGlass()
			o.Alpha, o.Shadow = .82, .7
			if themeIsDark {
				o.Tint, o.Alpha = hexc("#3A3A44"), .9
			}
			var face paint
			if accent {
				o.Accent = true
				face = cssLinearStops(135, ig, []gstop{{0, withA(ssAccent0, .95)}, {1, withA(ssAccent1, .95)}})
			}
			if en && r.v.Pressed == id && r.v.Hover == id {
				o.Shadow = .3
			}
			r.c.glassFace(ig, ig.H/2, u, o, face)
			col = ssInk
			if accent {
				col = white(1)
			}
		} else if en && r.v.Hover == id {
			r.c.fillPath(rrPath(ig, ig.H/2), solidPaint(white(.30)))
			if themeIsDark {
				r.c.fillPath(rrPath(ig, ig.H/2), solidPaint(white(.06)))
			}
			col = ssInk
		}
		if !en {
			col = lerpColor(col, ssBg, .5)
			col.A = 1
		}
		r.tx.add(labels[i], ig, 12.5*u, i == on, col, alignCenter)
	}
}

// well paints an input well (.input) with optional focus ring.
func (r *settingsRenderer) well(g grect, focused bool, suffix string) {
	u := r.u
	dg := r.S(g)
	if focused {
		r.c.dropShadow(dg, 14*u, shadowSpec{0, 0, 0, 3 * u, withA(ssPurple, .42), false}, false)
	}
	// Recessed glass well. The face stays the solid editWellFill so the
	// native EDIT (same colour via WM_CTLCOLOREDIT) blends in seamlessly.
	r.c.surface(dg, 14*u, solidPaint(editWellFill()), shInset(u), false)
	r.c.insetShadow(dg, 14*u, shadowSpec{0, 0, 0, math.Max(1, .9*u), white(.5), true})
	if themeIsDark {
		r.c.insetShadow(dg, 14*u, shadowSpec{0, 0, 0, math.Max(1, .9*u), white(.10), true})
	}
	if suffix != "" {
		r.tx.add(suffix, r.S(grect{g.X + g.W - 30, g.Y, 20, g.H}), 13*u, true, ssInk3, alignRight)
	}
}

func (r *settingsRenderer) slider(g grect, id swID, val, lo, hi int) {
	u := r.u
	t := r.S(sliderTrack(g))
	f := float64(val-lo) / float64(hi-lo)
	f = math.Max(0, math.Min(1, f))
	r.c.glassGroove(t, t.H/2, u)
	fw := math.Max(t.H, t.W*f)
	r.c.glossCapsule(grect{t.X, t.Y, fw, t.H}, u, lin(t.X, 0, t.X+t.W, 0, ssPink, ssPurple))
	cx := t.X + t.W*f
	kw, kh := 30*u, 22*u
	if r.v.Hover == id || r.v.Pressed == id {
		kw, kh = 36*u, 24*u // the thumb swells into a wider lens while held
	}
	r.c.glassLensKnob(grect{cx - kw/2, t.cy() - kh/2, kw, kh}, u, r.v.Hover == id)
}

func (r *settingsRenderer) toggle(g grect, on bool, hov bool) {
	u := r.u
	dg := r.S(g)
	if on {
		r.c.glossCapsule(dg, u, cssLinear(135, dg, ssAccent0, ssAccent1))
	} else {
		r.c.glassGroove(dg, dg.H/2, u)
	}
	k := dg.H - 6*u
	kw := k * 1.25
	kx := dg.X + 3*u
	if on {
		kx = dg.X + dg.W - 3*u - kw
	}
	r.c.glassLensKnob(grect{kx, dg.Y + 3*u, kw, k}, u, hov)
}

// renderSettings draws the dynamic layer over a base produced by
// renderSettingsBase and returns the text ops.

func (r *settingsRenderer) drawWindowButtons() {
	u := r.u
	c := r.c
	v := r.v
	draw := func(id swID, g grect, kind int) {
		dg := r.S(g)
		hov := v.Hover == id
		prs := v.Pressed == id && hov
		o := defaultGlass()
		o.Alpha, o.Shadow = .6, .6
		var face paint
		if id == swClose && hov {
			o.Accent = true
			face = solidPaint(withA(hexc("#E5484D"), .92))
		} else if hov {
			o.Tint, o.Alpha = ssPurpleSft, .85
		}
		if prs {
			o.Shadow = .2
		}
		c.glassFace(dg, dg.H/2, u, o, face)
		ink := ssInk2
		if id == swClose && hov {
			ink = white(1)
		}
		cx, cy, s := dg.cx(), dg.cy(), math.Min(dg.W, dg.H)*0.28
		p := newPath()
		if kind == 0 { // close
			p.MoveTo(cx-s, cy-s)
			p.LineTo(cx+s, cy+s)
			p.MoveTo(cx+s, cy-s)
			p.LineTo(cx-s, cy+s)
			c.strokePath(p, 1.8*u, solidPaint(ink))
			return
		}
		// maximize / restore
		if v.Maximized {
			q := s * 0.85
			p.MoveTo(cx-q+q*0.35, cy-q)
			p.LineTo(cx+q, cy-q)
			p.LineTo(cx+q, cy+q-q*0.35)
			c.strokePath(p, 1.6*u, solidPaint(ink))
			rct := grect{cx - q, cy - q + q*0.35, 2 * q * 0.85, 2 * q * 0.85}
			c.strokePath(rrPath(rct, 1.5*u), 1.6*u, solidPaint(ink))
			return
		}
		c.strokePath(rrPath(grect{cx - s, cy - s, 2 * s, 2 * s}, 1.5*u), 1.7*u, solidPaint(ink))
	}
	draw(swMaximize, btnMax, 1)
	draw(swClose, btnClose, 0)
}

func renderSettings(c *gcanvas, v *settingsView, scale float64) textList {
	r := &settingsRenderer{c: c, u: scale, v: v}
	u := scale
	// header (custom chrome; no system title bar)
	r.label("AI 用量速览 / 设置", grect{72, 10, 400, 26}, 19, true, ssInk, alignLeft)
	r.label("编辑模型额度、金额余额与面板外观 · 本地保存", grect{72, headerH - 22, 420, 16}, 12, false, ssInk2, alignLeft)
	r.drawWindowButtons()

	// ---- models card
	r.badge(cardModels.X+14, cardModels.Y+14, "M3.5 3.5h7v7h-7zM13.5 3.5h7v7h-7zM3.5 13.5h7v7h-7zM13.5 13.5h7v7h-7z")
	r.label("我的模型", grect{cardModels.X + 50, cardModels.Y + 14, 100, 28}, 14.5, true, ssInk, alignLeft)
	cnt := r.S(grect{cardModels.X + cardModels.W - 58, cardModels.Y + 18, 46, 20})
	c.fillPath(rrPath(cnt, cnt.H/2), solidPaint(ssSh(.07)))
	r.tx.add(fmt.Sprintf("%d 项", len(v.Items)), cnt, 11.5*u, true, ssInk2, alignCenter)
	r.listArea()
	r.button(swAdd, settingsButtons()[swAdd], "+ 新增", 0)
	r.button(swDelete, settingsButtons()[swDelete], "删除", 0)
	r.button(swMoveUp, settingsButtons()[swMoveUp], "上移", 0)
	r.button(swMoveDown, settingsButtons()[swMoveDown], "下移", 0)
	r.button(swMoveTop, settingsButtons()[swMoveTop], "置顶", 0)
	r.button(swMoveBottom, settingsButtons()[swMoveBottom], "置底", 0)

	// ---- editor card
	ex, ey, eright := cardEditor.X, cardEditor.Y, cardEditor.X+cardEditor.W
	if v.Selected >= 0 && v.Selected < len(v.Items) {
		drawIcon(c, &r.tx, v.Items[v.Selected].Name, (ex+16)*u, (ey+14)*u, int(math.Round(28*u)))
	} else {
		r.badge(ex+16, ey+14, "M4.5 19.5h4l10-10a2.8 2.8 0 0 0-4-4l-10 10zM13 7l4 4")
	}
	r.label("编辑模型", grect{ex + 54, ey + 14, 120, 28}, 14.5, true, ssInk, alignLeft)
	if v.Selected >= 0 {
		r.label(fmt.Sprintf("第 %d / %d 项", v.Selected+1, len(v.Items)), grect{eright - 176, ey + 14, 160, 28}, 11.5, false, ssInk3, alignRight)
	} else {
		r.label("请先新增或选择一个模型", grect{eright - 216, ey + 14, 200, 28}, 11.5, false, ssInk3, alignRight)
	}
	r.label("模型名称", grect{wellName.X + 2, wellName.Y - editorFieldLabelGap, 120, 18}, 12, true, ssInk2, alignLeft)
	r.label("用量类型", grect{segMode.X + 2, segMode.Y - editorFieldLabelGap, 120, 18}, 12, true, ssInk2, alignLeft)
	r.well(wellName, v.FocusEdit == 201, "")
	mode := 0
	if v.Money {
		mode = 1
	}
	r.seg(segMode, swModeQuota, []string{"百分比", "金额"}, mode, true)
	if v.Money {
		r.label("金额余额（¥）", grect{wellBalance.X + 2, wellBalance.Y - editorFieldLabelGap, 200, 18}, 12, true, ssInk2, alignLeft)
		r.well(wellBalance, v.FocusEdit == 207, "¥")
	} else {
		r.label("已用额度", grect{wellUsed.X + 2, wellUsed.Y - editorFieldLabelGap, 100, 18}, 12, true, ssInk2, alignLeft)
		r.label("剩余额度", grect{wellRemain.X + 2, wellRemain.Y - editorFieldLabelGap, 100, 18}, 12, true, ssInk2, alignLeft)
		r.well(wellUsed, v.FocusEdit == 203, "%")
		r.well(wellRemain, v.FocusEdit == 202, "%")
	}
	r.label("一键满额", grect{settingsButtons()[swRefill].X + 2, wellUsed.Y - editorFieldLabelGap, 120, 18}, 12, true, ssInk2, alignLeft)
	r.button(swRefill, settingsButtons()[swRefill], "恢复满额", 0)
	r.label("下次重置时间", grect{wellReset.X + 2, wellReset.Y - editorFieldLabelGap, 150, 18}, 12, true, ssInk2, alignLeft)
	hintW := 228.0
	hintX := wellReset.X + wellReset.W - hintW
	if hintX < wellReset.X+150 {
		hintW = math.Max(0, wellReset.W-154)
		hintX = wellReset.X + wellReset.W - hintW
	}
	if hintW >= 80 {
		r.label("格式：2026-11-20 18:00，可留空", grect{hintX, wellReset.Y - editorFieldLabelGap, hintW, 18}, 11, false, ssInk3, alignRight)
	}
	r.well(wellReset, v.FocusEdit == 204, "")
	cl := "恢复周期"
	if v.Money {
		cl = "金额不恢复"
	}
	r.label(cl, grect{cardEditor.X + 16, segCycle.Y, 70, segCycle.H}, 12, true, ssInk2, alignLeft)
	r.seg(segCycle, swCycle0, []string{"不自动", "每天", "每周", "每月"}, v.Cycle, false)
	r.button(swApply, settingsButtons()[swApply], "应用此项", 0)
	r.button(swSave, settingsButtons()[swSave], "保存全部并关闭", 1)

	// ---- appearance card
	r.badge(cardLook.X+14, cardLook.Y+14, "M4 7h9M17 7h3M4 17h3M11 17h9M17.2 7a2.2 2.2 0 1 1-4.4 0a2.2 2.2 0 1 1 4.4 0M11.2 17a2.2 2.2 0 1 1-4.4 0a2.2 2.2 0 1 1 4.4 0")
	r.label("面板外观", grect{cardLook.X + 50, cardLook.Y + 14, 120, 28}, 14.5, true, ssInk, alignLeft)
	if lookHeaderHint.W > 0 {
		r.label("所有外观设置调节后实时生效", lookHeaderHint, 11.5, false, ssInk3, alignRight)
	}
	rowLabel := func(s string, x, y, h float64) {
		r.label(s, grect{x, y, 64, h}, 12.5, true, ssInk2, alignLeft)
	}
	sizes := []string{"小", "中", "大", "超大"}
	rowLabel("悬浮小框", segDock.X-66, segDock.Y, segDock.H)
	r.seg(segDock, swDock0, sizes, v.DockSize, false)
	rowLabel("展开面板", segPanel.X-66, segPanel.Y, segPanel.H)
	pp := v.PanelPreset
	if pp > 3 {
		pp = -1
	}
	r.seg(segPanel, swPanel0, sizes, pp, false)
	rowLabel("面板缩放", sliderScale.X-66, sliderScale.Y, sliderScale.H)
	r.slider(sliderScale, swScaleSlider, v.PanelScale, minPanelScale, maxPanelScale)
	sl := fmt.Sprintf("%d%%", v.PanelScale)
	if v.PanelPreset > 3 {
		sl = fmt.Sprintf("自定 %d%%", v.PanelScale)
	}
	r.tx.addNum(sl, r.S(scaleLabel), 12.5*u, true, ssInk, alignRight)
	rowLabel("透光强度", sliderFrost.X-66, sliderFrost.Y, sliderFrost.H)
	r.slider(sliderFrost, swFrostSlider, v.Frost, 0, 100)
	r.tx.addNum(fmt.Sprintf("%d%%", v.Frost), r.S(frostLabel), 12.5*u, true, ssInk, alignRight)

	rowLabel("展开数量", stepper.X-66, stepper.Y, stepper.H)
	st := r.S(stepper)
	c.glassGroove(st, st.H/2, u)
	all := v.VisibleCount == allVisibleCount
	for _, id := range []swID{swCountMinus, swCountPlus} {
		g := settingsButtons()[id]
		dg := r.S(g)
		en := v.widgetEnabled(id)
		sh := shRaised(u)
		if en && v.Pressed == id && v.Hover == id {
			sh = shPressed(u)
		} else if en && v.Hover == id {
			sh = shRaisedHover(u)
		}
		if !en {
			sh = nil
		}
		_ = sh
		o := defaultGlass()
		o.Alpha, o.Shadow = .7, .6
		if !en {
			o.Alpha, o.Shadow, o.Sheen = .3, 0, .3
		} else if v.Pressed == id && v.Hover == id {
			o.Shadow = .2
		} else if v.Hover == id {
			o.Shadow = 1.1
		}
		c.glassFace(dg, dg.H/2, u, o, nil)
		k := 14 * u / 24
		p := newPath().transform(k, 0, 0, k, dg.cx()-7*u, dg.cy()-7*u)
		if id == swCountMinus {
			svgPathInto(p, "M5.5 12h13")
		} else {
			svgPathInto(p, "M12 5.5v13M5.5 12h13")
		}
		gc := ssInk
		if !en {
			gc = ssInk3
		}
		c.strokePath(p, 2.2*k, solidPaint(gc))
	}
	cntText := fmt.Sprintf("%d 个", v.VisibleCount)
	if all {
		cntText = "全部"
	}
	r.tx.add(cntText, r.S(grect{stepper.X + 30, stepper.Y, stepper.W - 60, stepper.H}), 12.5*u, true, ssInk, alignCenter)
	ag := settingsButtons()[swCountAll]
	ah := math.Min(26, math.Max(16, ag.H-2))
	r.toggle(grect{ag.X, ag.Y + (ag.H-ah)/2, 46, ah}, all, v.Hover == swCountAll)
	r.label("显示全部", grect{ag.X + 52, ag.Y, 60, ag.H}, 12, false, ssInk2, alignLeft)

	rowLabel("显示模式", segDisp.X-66, segDisp.Y, segDisp.H)
	r.seg(segDisp, swDisp0, []string{"稳定清晰", "毛玻璃", "环境响应"}, v.DisplayMode, true)

	rowLabel("界面布局", segView.X-66, segView.Y, segView.H)
	r.seg(segView, swViewFull, []string{"悬浮小框", "简洁竖栏"}, v.ViewMode, true)

	rowLabel("用量显示", segUsage.X-66, segUsage.Y, segUsage.H)
	r.seg(segUsage, swUsageUsed, []string{"已用", "剩余"}, v.UsageMetric, true)

	r.label("主题色", grect{cardLook.X + 14, themeChipRect(0).Y, 64, math.Max(18, themeChipRect(0).H)}, 12.5, true, ssInk2, alignLeft)
	r.drawThemeChips()

	tg := settingsButtons()[swTray]
	th := math.Min(26, math.Max(16, tg.H-2))
	r.toggle(grect{tg.X, tg.Y + (tg.H-th)/2, 46, th}, v.CloseToTray, v.Hover == swTray)
	r.label("关闭时最小化到托盘，不退出", grect{tg.X + 54, tg.Y, 240, tg.H}, 12.5, true, ssInk, alignLeft)
	hint := lookHint
	if hint.W <= 0 {
		hint = grect{cardLook.X + cardLook.W - 308, tg.Y, 292, tg.H}
	}
	if settingsNarrow {
		r.label("透光 0% 不透明 · 越高越透出桌面 · 实时生效", hint, 11, false, ssInk3, alignLeft)
	} else {
		r.label("透光 0% 不透明 · 越高越透出桌面（系统模糊）", hint, 11, false, ssInk3, alignLeft)
	}
	return r.tx
}

func (r *settingsRenderer) drawThemeChips() {
	u := r.u
	c := r.c
	v := r.v
	for i, th := range themeCatalog {
		g := r.S(themeChipRect(i))
		rad := 12 * u
		swatch := grect{g.X + 6*u, g.Y + 5*u, 26 * u, g.H - 10*u}
		rad = g.H / 2
		o := defaultGlass()
		o.Shadow = .7
		if v.Theme == i {
			c.dropShadow(g, rad, shadowSpec{0, 0, 0, 2 * u, withA(ssPurple, .55), false}, false)
			o.Shadow = .4
		} else if v.Hover == swTheme0+swID(i) {
			o.Shadow = 1.1
		}
		// Each chip is a pane of that theme's own glass.
		c.glassFace(g, rad, u, o, lin(0, g.Y, 0, g.Y+g.H, withA(th.HL, .92), withA(th.Card, .86)))
		swatch.W = swatch.H
		c.glossCapsule(grect{swatch.X, swatch.Y, swatch.H, swatch.H}, u, lin(swatch.X, swatch.Y, swatch.X+swatch.W, swatch.Y+swatch.H, th.Accent0, th.Accent1))
		// Use the chip's own ink so「纯黑」stays light on a black tile and
		// light themes stay dark on cream tiles, regardless of the active theme.
		r.tx.add(th.Name, grect{g.X + 40*u, g.Y, g.W - 46*u, g.H}, 11.5*u, true, th.Ink, alignLeft)
	}
}

func (r *settingsRenderer) listArea() {
	v := r.v
	u := r.u
	c := r.c
	wg := r.S(listWell)
	c.glassGroove(wg, 16*u, u)
	// rows are rendered into a clip layer
	layer := newLayer(wg)
	clip := layer.cov(rrPath(wg.inset(2*u), 14*u))
	var tx textList
	for i, it := range v.Items {
		rr := listRowRect(i, v.ListScroll)
		if rr.Y+rr.H < listWell.Y || rr.Y > listWell.Y+listWell.H {
			continue
		}
		dg := r.S(rr)
		sel := i == v.Selected
		hov := v.Hover == swListRow && v.HoverRow == i
		nameCol, subCol := ssInk, ssInk2
		if sel {
			// Subspace .ip.on: white raised chip with a soft purple ring + accent tab
			// Selected row: a lens of tinted glass with an accent ring.
			layer.dropShadow(dg, 14*u, shadowSpec{0, 0, 0, 1.6 * u, withA(ssPurple, .55), false}, false)
			o := defaultGlass()
			o.Tint, o.Alpha, o.Shadow = ssSel, .88, .8
			layer.glassFace(dg, 14*u, u, o, lin(0, dg.Y, 0, dg.Y+dg.H, withA(ssSelHi, .92), withA(ssSel, .9)))
			nameCol, subCol = ssInk, ssPurpleInk
		} else if hov {
			layer.fillPath(rrPath(dg, 14*u), solidPaint(white(.32)))
			if themeIsDark {
				layer.fillPath(rrPath(dg, 14*u), solidPaint(white(.06)))
			}
		}
		isz := int(math.Round(26 * u))
		drawIcon(layer, &tx, it.Name, dg.X+7*u, dg.cy()-float64(isz)/2+u, isz)
		tx.add(it.Name, grect{dg.X + 41*u, dg.Y + 3*u, dg.W - 48*u, 19 * u}, 13*u, true, nameCol, alignLeft)
		tx.add(it.Sub, grect{dg.X + 41*u, dg.Y + 21*u, dg.W - 48*u, 15 * u}, 10.5*u, false, subCol, alignLeft)
	}
	if len(v.Items) == 0 {
		tx.add("还没有模型，点击「+ 新增」", wg, 11.5*u, false, ssInk3, alignCenter)
	}
	layer.multiplyMask(clip)
	c.drawImage(layer, 0, 0, 1)
	// scrollbar
	if ms := listMaxScroll(len(v.Items)); ms > 0 {
		track := listWell.H - 16
		content := float64(len(v.Items))*listRowH + 10
		th := math.Max(24, track*listWell.H/content)
		ty := listWell.Y + 8 + (track-th)*v.ListScroll/ms
		c.fillPath(rrPath(r.S(grect{listWell.X + listWell.W - 7, ty, 4, th}), 2*u), solidPaint(ssSh(.28)))
	}
	cy0, cy1 := wg.Y+2*u, wg.Y+wg.H-2*u
	for i := range tx {
		tx[i].ClipY0, tx[i].ClipY1 = cy0, cy1
	}
	r.tx = append(r.tx, tx...)
}

// collectSettingsTextOps renders one settings frame at the current layout
// and returns the exact text ops that would be drawn (a fresh list each call).
func collectSettingsTextOps(v *settingsView, scale float64) textList {
	if scale <= 0 {
		scale = 1
	}
	w := int(math.Round(settingsLayoutW * scale))
	h := int(math.Round(settingsLayoutH * scale))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	c := newCanvas(w, h)
	renderSettingsBase(c, scale)
	return renderSettings(c, v, scale)
}

func firstLabelRect(tx textList, label string) (grect, bool) {
	for _, o := range tx {
		if o.S == label {
			return grect{o.X, o.Y, o.W, o.H}, true
		}
	}
	return grect{}, false
}

func labelRects(tx textList, label string) []grect {
	var out []grect
	for _, o := range tx {
		if o.S == label {
			out = append(out, grect{o.X, o.Y, o.W, o.H})
		}
	}
	return out
}
