package main

import (
	"math"
	"testing"
	"time"
)

// t47u previews: liquid glass. Panels are composited over a colourful sample
// wallpaper; the OS blur (ACCENT_ENABLE_BLURBEHIND) is SIMULATED here with a
// Gaussian blur of the wallpaper under the panel, then the layered alpha plan
// (glassPlanAlpha) is applied exactly as on Windows.

func sampleWallpaper(w, h int) *gcanvas {
	c := newCanvas(w, h)
	full := grect{0, 0, float64(w), float64(h)}
	c.fillPath(rrPath(full, 0), cssLinear(120, full, hexc("#0F6E8C"), hexc("#3B3FA8"), hexc("#B5469A"), hexc("#F28C38")))
	W, H := float64(w), float64(h)
	for _, b := range []struct {
		x, y, r float64
		col     string
		a       float64
	}{{.15, .2, .25, "#34D1BF", .85}, {.72, .18, .18, "#FFD166", .9}, {.55, .75, .28, "#EF476F", .75}, {.9, .7, .2, "#06D6A0", .8}, {.3, .85, .16, "#118AB2", .9}, {.45, .35, .09, "#FFFFFF", .55}} {
		r := b.r * math.Min(W, H)
		c.fillPath(newPath().Ellipse(W*b.x, H*b.y, r, r), radialPaint{W*b.x - r*.3, H*b.y - r*.3, r * 1.3, r * 1.3, []gstop{{0, withA(hexc(b.col), b.a)}, {1, withA(hexc(b.col), b.a*.6)}}})
	}
	// desktop "window" and icon blocks so the blur has edges to soften
	c.fillPath(rrPath(grect{W * .05, H * .55, W * .26, H * .3}, 10), solidPaint(withA(white(1), .85)))
	for i := 0; i < 6; i++ {
		c.fillPath(rrPath(grect{W*.07 + 0, H*.6 + float64(i)*H*.035, W * (.12 + .02*float64(i%3)), H * .012}, 3), solidPaint(rgbaC(40, 40, 60, .8)))
	}
	for i := 0; i < 5; i++ {
		c.fillPath(rrPath(grect{W*.02 + float64(i)*0, H*.05 + float64(i)*72, 52, 52}, 12), lin(0, 0, 0, 52, hexc("#FFFFFF"), hexc("#BFD7FF")))
	}
	for i := 0; i < 14; i++ {
		x := W * (.35 + .045*float64(i))
		c.fillPath(rrPath(grect{x, 0, 8, H}, 0), solidPaint(white(.10)))
	}
	return c
}

// blurRegion returns a blurred copy of src's region r (simulated OS blur).
func blurRegion(src *gcanvas, x, y, w, h int, sigma float64) *gcanvas {
	pad := int(sigma * 3)
	sub := newCanvas(w+2*pad, h+2*pad)
	for yy := 0; yy < sub.H; yy++ {
		sy := y - pad + yy
		if sy < 0 {
			sy = 0
		}
		if sy >= src.H {
			sy = src.H - 1
		}
		for xx := 0; xx < sub.W; xx++ {
			sx := x - pad + xx
			if sx < 0 {
				sx = 0
			}
			if sx >= src.W {
				sx = src.W - 1
			}
			copy(sub.Pix[(yy*sub.W+xx)*4:(yy*sub.W+xx)*4+4], src.Pix[(sy*src.W+sx)*4:(sy*src.W+sx)*4+4])
		}
	}
	bl := newCanvas(sub.W, sub.H)
	blurCanvasInto(bl, sub, sigma)
	out := newCanvas(w, h)
	for yy := 0; yy < h; yy++ {
		copy(out.Pix[yy*w*4:(yy+1)*w*4], bl.Pix[((yy+pad)*bl.W+pad)*4:((yy+pad)*bl.W+pad+w)*4])
	}
	return out
}

// composeGlassWindow draws a layered glass window (opaque render + plan)
// onto desk at (x,y) over the simulated OS blur. mask = rounded corners.
func composeGlassWindow(desk, panel, fg *gcanvas, x, y int, radius float64, paneA float64) {
	blur := blurRegion(desk, x, y, panel.W, panel.H, 18)
	plan := glassPlanAlpha(nil, nil, fg, panel.W, panel.H, paneA)
	for yy := 0; yy < panel.H; yy++ {
		for xx := 0; xx < panel.W; xx++ {
			dx, dy := x+xx, y+yy
			if dx < 0 || dy < 0 || dx >= desk.W || dy >= desk.H {
				continue
			}
			m := float64(roundedMask(xx, yy, panel.W, panel.H, radius)) / 255
			if m <= 0 {
				continue
			}
			a := float64(plan[yy*panel.W+xx]) / 255
			i := (yy*panel.W + xx) * 4
			o := (dy*desk.W + dx) * 4
			for ch := 0; ch < 3; ch++ {
				glass := float64(panel.Pix[i+ch])*a + float64(blur.Pix[i+ch])*(1-a) // blur only behind the window
				desk.Pix[o+ch] = byte(glass*m + float64(desk.Pix[o+ch])*(1-m) + .5)
			}
		}
	}
}

func renderPanelGlass(d panelData, sc float64) (*gcanvas, *gcanvas, textList, int, int) {
	w := int(math.Round(316 * sc))
	h := int(math.Round(float64(previewLogicalHeight(d.Visible, false)) * sc))
	pc := newCanvas(w, h)
	paintPanelBaseScaled(pc, sc)
	fg := newCanvas(w, h)
	tx := renderPanelForeground(fg, d, sc)
	pc.drawImage(fg, 0, 0, 1)
	return pc, fg, tx, w, h
}

func TestPreviewT47uLiquidGlass(t *testing.T) {
	dir := previewDir(t)
	prevDraft, prevModels, prevTheme, prevMetric, prevFrost := draft, cfg.Models, cfg.Theme, cfg.UsageMetric, cfg.FrostedTransmission
	defer func() {
		draft, cfg.Models, cfg.UsageMetric, cfg.FrostedTransmission = prevDraft, prevModels, prevMetric, prevFrost
		applyTheme(prevTheme)
		svClientW, svClientH = 0, 0
		settingsScroll = 0
		applySettingsLayout(settingsClientW, settingsClientH)
		previewFieldText = previewFields{}
	}()
	now := time.Now()
	draft = t45uModels(now)
	cfg.Models = t45uModels(now)
	cfg.UsageMetric = usageRemain
	cfg.FrostedTransmission = defaultFrostedTransmission
	previewFieldText = previewFields{Name: "Codex", Used: "37", Remain: "63", Reset: now.Add(3*24*time.Hour + time.Hour).Format("2006-01-02 15:04")}
	sc := 1.5
	paneA := osGlassPaneAlpha(cfg.FrostedTransmission)

	for _, th := range themeCatalog {
		applyTheme(th.Key)
		d := buildPanelData(overviewModels(), len(cfg.Models), now)
		// hover panel + dock over the wallpaper
		pc, fg, tx, w, h := renderPanelGlass(d, sc)
		dw, dh := int(math.Round(62*sc)), int(math.Round(38*sc))
		desk := sampleWallpaper(w+dw+int(90*sc), h+int(60*sc))
		px, py := int(30*sc), int(30*sc)
		composeGlassWindow(desk, pc, fg, px, py, previewCornerRadius*sc, paneA)
		dk := newCanvas(dw, dh)
		dtx := renderDock(dk, sc)
		dxp := px + w + int(22*sc)
		composeGlassWindow(desk, dk, nil, dxp, py, 15.5*sc, 1) // dock stays opaque drawn glass
		for i := range tx {
			tx[i].X += float64(px)
			tx[i].Y += float64(py)
		}
		for i := range dtx {
			dtx[i].X += float64(dxp)
			dtx[i].Y += float64(py)
		}
		savePreview(t, dir, "t47u-hover-"+th.Key, desk, append(tx, dtx...))

		// compact bar over the wallpaper
		cw := int(math.Round(compactWidth * sc))
		ch := int(math.Round(float64(compactHeightFor(len(d.Rows))) * sc))
		cc := newCanvas(cw, ch)
		paintPanelBaseScaled(cc, sc)
		cfg2 := cfg.ViewMode
		cfg.ViewMode = viewCompact
		cfgc := newCanvas(cw, ch)
		ctx := renderCompactBar(cfgc, d, sc)
		cfg.ViewMode = cfg2
		cc.drawImage(cfgc, 0, 0, 1)
		desk2 := sampleWallpaper(cw+int(60*sc), ch+int(60*sc))
		composeGlassWindow(desk2, cc, cfgc, int(30*sc), int(30*sc), previewCornerRadius*sc, paneA)
		for i := range ctx {
			ctx[i].X += 30 * sc
			ctx[i].Y += 30 * sc
		}
		savePreview(t, dir, "t47u-compact-"+th.Key, desk2, ctx)

		// settings window (opaque drawn liquid glass) over the wallpaper
		settingsScroll = 0
		sw, sh := 660, 792
		sc1, stx := renderSettingsWindowPreview(t45uView(th.Key), sw, sh, 1)
		desk3 := sampleWallpaper(sw+80, sh+80)
		desk3.dropShadow(grect{40, 40, float64(sw), float64(sh)}, 8, shadowSpec{0, 14, 40, 0, rgbaC(0, 0, 0, .45), false}, false)
		composeGlassWindow(desk3, sc1, nil, 40, 40, 8, 1)
		for i := range stx {
			stx[i].X += 40
			stx[i].Y += 40
			if stx[i].ClipY1 > stx[i].ClipY0 {
				stx[i].ClipY0 += 40
				stx[i].ClipY1 += 40
			}
		}
		savePreview(t, dir, "t47u-settings-"+th.Key, desk3, stx)
	}
	// short window with scroll (暮紫, 1024×877 px @150%)
	applyTheme(themeDusk)
	settingsScroll = 360
	c, tx := renderSettingsWindowPreview(t45uView(themeDusk), 1024, 877, 1.5)
	savePreview(t, dir, "t47u-settings-short-scrolled-dusk", c, tx)
}
