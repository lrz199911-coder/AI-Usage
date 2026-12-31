package main

// Portable renderer for the hover panel foreground (Subspace soft-3D style).
// It only ever blends over the existing pixels (source-over), so the drag
// overlay's black/white foreground extraction keeps working unchanged.

import (
	"fmt"
	"math"
	"time"
)

const (
	dayToneNormal = iota
	dayToneSoon
	dayToneExpired
	dayToneUnset
)

type panelRow struct {
	Name      string
	Money     bool
	UsedPct   float64
	WarnLevel float64 // always the used percentage, for bar colour
	Balance   float64
	Days      string // "剩余 12 天" / "已到期" / "未设置重置"
	DayTone   int
	CycleTag  string // "每月恢复" etc, optional
}

type panelData struct {
	Rows    []panelRow // rows to show (already sorted, len == visible)
	Visible int
	Total   int
}

// Logical layout shared with panel_layout.go.
const (
	panelCardX      = 8.0
	panelCardInset  = 4.0 // card extends this much above the first / below the last row
	panelCardRadius = 11.0
	panelIconSize   = 34.0
)

// dayInfo formats the remaining-days line shown in every row.
func buildPanelData(models []Model, visible int, now time.Time) panelData {
	if visible < 0 || visible > len(models) {
		visible = len(models)
	}
	d := panelData{Visible: visible, Total: len(models)}
	for i := 0; i < visible && i < len(models); i++ {
		m := models[i]
		days, ok, expired := 0, false, false
		if t, good := dateParse(m.ResetAt); good {
			ok = true
			rem := t.Sub(now)
			if rem <= 0 {
				expired = true
			} else {
				days = int(math.Ceil(rem.Hours() / 24))
			}
		}
		label, tone := dayInfo(days, ok, expired)
		row := panelRow{Name: m.Name, Days: label, DayTone: tone}
		if normalizeDisplayMode(m.DisplayMode) == displayMoney {
			row.Money = true
			row.Balance = m.Balance
		} else {
			row.UsedPct = usagePct(m)
			row.WarnLevel = usedPct(m)
			row.CycleTag = cycleTag(m.Cycle)
		}
		d.Rows = append(d.Rows, row)
	}
	return d
}

func dayInfo(days int, ok, expired bool) (string, int) {
	switch {
	case !ok:
		return "未设置重置", dayToneUnset
	case expired:
		return "已到期", dayToneExpired
	case days <= 3:
		return fmt.Sprintf("剩余 %d 天", days), dayToneSoon
	default:
		return fmt.Sprintf("剩余 %d 天", days), dayToneNormal
	}
}

func usageBarTrack() gcolor {
	if themeIsDark {
		return white(.22)
	}
	return ssSh(.12)
}

// Remaining-percent colour bands for usage bars (余量 = 100 − 已用).
// Boundaries belong to the higher band: 80 blue, 50 green, 20 yellow.
const (
	remainBandBlue = iota
	remainBandGreen
	remainBandYellow
	remainBandRed
)

func remainingBand(remaining float64) int {
	switch {
	case remaining >= 80:
		return remainBandBlue
	case remaining >= 50:
		return remainBandGreen
	case remaining >= 20:
		return remainBandYellow
	}
	return remainBandRed
}

// remainingFromUsed converts the stored used percentage into remaining.
func remainingFromUsed(used float64) float64 {
	return 100 - math.Max(0, math.Min(100, used))
}

// usageBarFill colours a usage bar by remaining percent, independent of the
// 已用 / 剩余 display toggle. Shades are tuned to read on light themes and
// 纯黑 alike (replaces the old all-white bars in 纯黑).
func usageBarFill(bar grect, used float64) paint {
	var a, b string
	switch remainingBand(remainingFromUsed(used)) {
	case remainBandBlue:
		a, b = "#5AA2FF", "#2F74EA"
	case remainBandGreen:
		a, b = "#5FD08C", "#2AA864"
	case remainBandYellow:
		a, b = "#FFD35C", "#F0A81E"
	default:
		a, b = "#FF7A70", "#E23B3B"
	}
	if themeIsDark {
		// Slightly brighter on 纯黑 so thin bars stay vivid.
		switch remainingBand(remainingFromUsed(used)) {
		case remainBandBlue:
			a, b = "#6FB0FF", "#3D84F5"
		case remainBandGreen:
			a, b = "#6FDC9A", "#34B872"
		case remainBandYellow:
			a, b = "#FFDC70", "#F5B52E"
		default:
			a, b = "#FF8A80", "#EE4A48"
		}
	}
	return lin(bar.X, 0, bar.X+bar.W, 0, hexc(a), hexc(b))
}

func cycleTag(c string) string {
	switch c {
	case "daily":
		return "每天恢复"
	case "weekly":
		return "每周恢复"
	case "monthly":
		return "每月恢复"
	}
	return ""
}

// paintPanelBase paints the stable-mode (opaque) milk-white ceramic backdrop.
func paintPanelBase(c *gcanvas) {
	paintPanelBaseScaled(c, math.Max(1, float64(c.W)/316))
}

// paintPanelBaseScaled paints the liquid-glass window body of the hover
// panel / compact bar at the given DIP scale (dpi × panel factor).
func paintPanelBaseScaled(c *gcanvas, u float64) {
	r := grect{0, 0, float64(c.W), float64(c.H)}
	// Drawn aurora "world" under a tinted glass pane (drawn glass: pane
	// 0.78 … 0.62 by 透光强度). With the OS backdrop on, the layered alpha
	// plan (glass_plan.go) makes the pane 0.60 … 0.45 so the real
	// compositor-blurred desktop shows through.
	paintGlassBackdrop(c, r, u, .6)
	pa := drawnGlassPaneAlpha(cfg.FrostedTransmission)
	c.fillPath(rrPath(r, 0), cssLinearStops(165, r, []gstop{{0, withA(ssPanel0, math.Min(1, pa+.04))}, {.45, withA(ssPanel1, pa-.04)}, {1, withA(ssPanel2, pa)}}))
	// Top sheen: .30 → .06 (34%) → 0 (62%); dark theme halves it.
	sh := glassSheenA()
	if glassFrosted {
		sh *= .45
	}
	c.fillPath(rrPath(grect{0, 0, r.W, r.H * .62}, 0), linearPaint{0, 0, 0, r.H, []gstop{{0, white(sh)}, {.34, white(sh * .2)}, {.62, white(0)}, {1, white(0)}}})
	// Window rim: uneven 1 DIP rim lit from the upper left with a
	// lower-right echo, 0.5 DIP top inner line, 7 DIP inner glow and a
	// darker inner bottom edge (lens hint; no desktop pixels are read).
	hi, mid, lo, top, glow := .90, .16, .55, .85, .30
	if themeIsDark {
		hi, mid, lo, top, glow = .42, .06, .20, .22, .10
	}
	rad := math.Min(previewCornerRadius*u, math.Min(r.W, r.H)/2)
	sp := sdfParams{U: u, GlowA: glow, GlowW: 7 * u, DeepA: .14, DeepC: glassDeep(), DeepOff: 1.5 * u, DeepW: 4 * u,
		RimHi: hi, RimMid: mid, RimLo: lo, TopLineA: top}
	if glassFrosted {
		// Frosted: uniform 1 DIP white rim (.55; dark .22), light inset lines
		// top (.72; dark .18) and bottom (.18; dark black .25), grain on top.
		sp = sdfParams{U: u, GlowA: .08, GlowW: 7 * u, RimHi: .58, RimMid: .52, RimLo: .54, TopLineA: .72, BottomLineA: .18, BottomLineC: white(1)}
		if themeIsDark {
			sp = sdfParams{U: u, GlowA: .05, GlowW: 7 * u, RimHi: .24, RimMid: .20, RimLo: .22, TopLineA: .18, BottomLineA: .25, BottomLineC: rgbaC(0, 0, 0, 1)}
		}
	}
	c.glassSDF(r, rad, sp, false)
	if glassFrosted {
		c.grainRRect(r, rad, u)
	}
}

func glassSheenA() float64 {
	if themeIsDark {
		return .15
	}
	return .30
}

// drawGlassBar draws a usage bar as a glossy liquid capsule in a glass
// groove. The colour keeps the four-band remaining-percent rule.
func drawGlassBar(c *gcanvas, bar grect, pct, warn, u float64) {
	c.glassGroove(bar, bar.H/2, u*.6)
	if pct <= 0 {
		return
	}
	fw := math.Max(bar.H, bar.W*math.Min(100, pct)/100)
	c.glossCapsule(grect{bar.X, bar.Y, fw, bar.H}, u, usageBarFill(bar, warn))
}

// drawLogoTile draws the app mark (theme-tinted gradient tile with the
// usage-gauge ring and sparkle). The same artwork, in the default palette,
// is the exe / tray icon (app_icon.go).
func drawLogoTile(c *gcanvas, x, y, s float64) {
	t := grect{x, y, s, s}
	c.dropShadow(t, s*logoRadius, shadowSpec{0, s * .12, s * .3, -s * .06, ssSh(.42), false}, false)
	drawLogoMark(c, x, y, s, ssLogo0, ssLogo1, ssLogo2)
}

// gearGlyph is Subspace UI.settings (stroked sliders).
func drawSettingsGlyph(c *gcanvas, x, y, s float64, col gcolor) {
	k := s / 24
	p := newPath().transform(k, 0, 0, k, x, y)
	svgPathInto(p, "M4 7h9M17 7h3M4 17h3M11 17h9")
	c.strokePath(p, 1.9*k, solidPaint(col))
	for _, e := range [][2]float64{{15, 7}, {9, 17}} {
		q := newPath().transform(k, 0, 0, k, x, y)
		q.Ellipse(e[0], e[1], 2.2, 2.2)
		poly := q.flatten()
		for _, pl := range poly {
			pl = append(pl, pl[0])
			c.fillMask(strokePolylineIn(pl, 1.9*k, c.OX, c.OY, c.OX+c.W, c.OY+c.H), solidPaint(col))
		}
	}
}

// renderPanelForeground draws header, settings button, row card, icons,
// bars and returns the text to draw on top. scale = dpi*panelFactor.
func renderPanelForeground(c *gcanvas, d panelData, scale float64) textList {
	var tx textList
	u := scale
	S := func(v float64) float64 { return v * u }
	W := float64(c.W) / u

	// ---- header
	drawLogoTile(c, S(16), S(15), S(32))
	tx.add("AI 用量速览", grect{S(58), S(12), S(170), S(21)}, S(15.5), true, ssInk, alignLeft)
	sub := fmt.Sprintf("共 %d 项 · 按剩余天数", d.Total)
	if d.Total == 0 {
		sub = "尚未添加模型"
	}
	tx.add(sub, grect{S(58), S(33), S(170), S(16)}, S(11.5), false, ssInk2, alignLeft)

	btn := grect{S(W - 78), S(15), S(62), S(32)}
	bo := defaultGlass()
	bo.Alpha, bo.Shadow = .66, .7
	c.glassFace(btn, btn.H/2, u, bo, nil)
	drawSettingsGlyph(c, btn.X+S(9), btn.Y+S(7), S(18), ssPurpleInk)
	tx.add("设置", grect{btn.X + S(29), btn.Y, S(28), btn.H}, S(12.5), true, ssInk, alignLeft)

	// ---- row card
	n := d.Visible
	if n < 1 {
		n = 1
	}
	top := float64(previewRowTop(0)) - panelCardInset
	bot := float64(previewRowTop(n)) + panelCardInset
	card := grect{S(panelCardX), S(top), S(W - 2*panelCardX), S(bot - top)}
	cr := S(panelCardRadius)
	// Frosted glass card: tinted enough that text stays readable over any
	// desktop the OS blur lets through.
	co := defaultGlass()
	co.Alpha = .56
	if themeIsDark {
		co.Alpha = .70
	}
	c.glassFace(card, cr, u, co, nil)

	iconPx := int(math.Round(S(panelIconSize)))
	right := W - 22
	for i := 0; i < n; i++ {
		y := float64(previewRowTop(i))
		if i > 0 {
			// soft engraved divider
			c.fillPath(rrPath(grect{S(64), S(y) - S(1), S(right - 64), S(1)}, 0), solidPaint(ssSh(.10)))
			c.fillPath(rrPath(grect{S(64), S(y), S(right - 64), S(1)}, 0), solidPaint(white(glassDividerA())))
		}
		if i >= len(d.Rows) {
			tx.add("在设置中添加 AI 模型", grect{S(24), S(y), S(W - 48), S(previewRowHeight)}, S(13), false, ssInk2, alignCenter)
			continue
		}
		r := d.Rows[i]
		drawIcon(c, &tx, r.Name, S(20), S(y)+(S(previewRowHeight)-float64(iconPx))/2+S(1), iconPx)

		valW := 86.0
		nameW := right - valW - 64 - 6
		tx.add(r.Name, grect{S(64), S(y + 9), S(nameW), S(20)}, S(14), true, ssInk, alignLeft)
		dc := ssInk2
		switch r.DayTone {
		case dayToneSoon:
			dc = ssAmberInk
		case dayToneExpired:
			dc = ssRoseInk
		case dayToneUnset:
			dc = ssInk3
		}
		line := r.Days
		if r.CycleTag != "" && r.DayTone != dayToneUnset {
			line += " · " + r.CycleTag
		}
		if r.DayTone == dayToneSoon || r.DayTone == dayToneExpired {
			c.fillPath(newPath().Ellipse(S(67.5), S(y+38.5), S(3), S(3)), solidPaint(dc))
			tx.add(line, grect{S(74), S(y + 30), S(nameW - 10), S(17)}, S(11.5), false, dc, alignLeft)
		} else {
			tx.add(line, grect{S(64), S(y + 30), S(nameW), S(17)}, S(11.5), false, dc, alignLeft)
		}

		vr := grect{S(right - valW), S(y + 6), S(valW), S(24)}
		if r.Money {
			tx.addNum(moneyText(r.Balance), vr, S(16.5), true, ssInk, alignRight)
			chip := grect{S(right - 34), S(y + 34), S(34), S(17)}
			mo := defaultGlass()
			mo.Tint, mo.Alpha, mo.Shadow = ssPurpleSft, .9, .4
			c.glassFace(chip, chip.H/2, u, mo, nil)
			tx.add("余额", chip, S(10.5), true, ssPurpleInk, alignCenter)
		} else {
			p := math.Max(0, math.Min(100, r.UsedPct))
			tx.addNum(fmt.Sprintf("%.0f%%", p), vr, S(16.5), true, ssInk, alignRight)
			bar := grect{S(right - 76), S(y + 36), S(76), S(9)}
			warn := r.WarnLevel
			if warn == 0 && !showRemaining() {
				warn = p
			}
			drawGlassBar(c, bar, p, warn, u)
		}
	}
	if d.Total > d.Visible && d.Visible > 0 {
		tx.add(fmt.Sprintf("按剩余天数排序 · 显示前 %d 项，共 %d 项", d.Visible, d.Total),
			grect{S(18), S(bot + 3), S(W - 36), S(18)}, S(11), false, ssInk2, alignLeft)
	}
	return tx
}

// renderDock paints the always-visible dock pill (62x38 logical) as a
// milk-white ceramic capsule with the gradient app mark.
func renderDock(c *gcanvas, scale float64) textList {
	var tx textList
	S := func(v float64) float64 { return v * scale }
	r := grect{0, 0, float64(c.W), float64(c.H)}
	rad := math.Min(S(15.5), math.Min(r.W, r.H)/2)
	// Glass capsule: aurora tint + pane, sheen, bright rim, darker inner rim.
	paintGlassBackdrop(c, r, scale*.4, .3)
	c.fillPath(rrPath(r, 0), lin(0, 0, 0, r.H, withA(ssDock0, .70), withA(ssDock1, .62), withA(ssDock2, .70)))
	c.fillPath(rrPath(grect{S(3), S(2), r.W - S(6), r.H * .45}, rad), lin(0, S(2), 0, r.H*.47, white(glassSheenA()*1.6), white(0)))
	c.insetShadow(r, rad, shadowSpec{0, S(1.2), 0, 0, white(.95), true})
	c.insetShadow(r, rad, shadowSpec{0, 0, S(6), 0, white(.30), true})
	c.insetShadow(r, rad, shadowSpec{0, -S(2.5), S(5), 0, withA(glassDeep(), .16), true})
	c.insetShadow(r, rad, shadowSpec{0, 0, 0, S(1), withA(glassDeep(), .22), true})
	drawLogoTile(c, S(6), S(6), S(26))
	tx.add("AI", grect{S(34), S(3), S(25), S(31)}, S(14.5), true, ssInk, alignCenter)
	return tx
}

// panelLayerCache keeps the rendered foreground (on transparency) so repeated
// full repaints and the drag overlay's black/white extraction composite a
// cached layer instead of re-rasterizing. Source-over of a cached layer is
// identical to drawing directly.
type panelLayerCache struct {
	key   string
	layer *gcanvas
	tx    textList
}

func (pc *panelLayerCache) get(d panelData, w, h int, scale float64) (*gcanvas, textList) {
	key := fmt.Sprintf("%dx%d@%.5f|%s|%s|%+v", w, h, scale, cfg.Theme, cfg.ViewMode, d)
	if pc.layer == nil || pc.key != key {
		l := newCanvas(w, h)
		if isCompact() {
			pc.tx = renderCompactBar(l, d, scale)
		} else {
			pc.tx = renderPanelForeground(l, d, scale)
		}
		pc.layer, pc.key = l, key
	}
	return pc.layer, pc.tx
}

func glassDividerA() float64 {
	if themeIsDark {
		return .10
	}
	return .70
}
