package main

import (
	"math"
	"testing"
	"time"
)

// t51u previews: frosted glass vs liquid glass over the Juice AI "ice" /
// "midnight" scene colours. OS blur is simulated (see t47u_preview_test.go).

func sceneWallpaper(w, h int, midnight bool) *gcanvas {
	c := newCanvas(w, h)
	bg, orbs := "#dfe9f5", []struct {
		x, y, r float64
		col     string
		a       float64
	}{{.22, .28, .34, "#06367F", .52}, {.78, .32, .36, "#9D87BD", .56}, {.52, .76, .38, "#6998E0", .50}, {.85, .78, .26, "#D7F9F1", .85}}
	if midnight {
		bg = "#030003"
		orbs = []struct {
			x, y, r float64
			col     string
			a       float64
		}{{.25, .30, .36, "#1A5ED6", .65}, {.76, .28, .34, "#9D87BD", .55}, {.48, .78, .38, "#1FA65A", .32}, {.82, .76, .28, "#06367F", .72}}
	}
	c.fillPath(rrPath(grect{0, 0, float64(w), float64(h)}, 0), solidPaint(withA(hexc(bg), 1)))
	m := math.Min(float64(w), float64(h)) * 1.15
	for _, o := range orbs {
		r := o.r * m
		cx, cy := o.x*float64(w), o.y*float64(h)
		c.fillPath(newPath().Ellipse(cx, cy, r, r), radialPaint{cx, cy, r, r, []gstop{{0, withA(hexc(o.col), o.a)}, {1, withA(hexc(o.col), 0)}}})
	}
	return c
}

func TestPreviewT51uFrosted(t *testing.T) {
	dir := previewDir(t)
	defer crashSetup(t)()
	prev := glassFrosted
	defer func() { glassFrosted = prev }()
	sc := 1.5
	now := time.Now()
	cfg.FrostedTransmission = defaultFrostedTransmission
	paneA := osGlassPaneAlpha(cfg.FrostedTransmission)
	for _, fr := range []bool{true, false} {
		glassFrosted = fr
		sfx := "frosted"
		if !fr {
			sfx = "liquid"
		}
		for _, th := range []string{themeMist, themeBlack} {
			applyTheme(th)
			d := buildPanelData(overviewModels(), len(cfg.Models), now)
			pc, fg, tx, w, h := renderPanelGlass(d, sc)
			desk := sceneWallpaper(w+int(60*sc), h+int(60*sc), th == themeBlack)
			composeGlassWindow(desk, pc, fg, int(30*sc), int(30*sc), previewCornerRadius*sc, paneA)
			for i := range tx {
				tx[i].X += 30 * sc
				tx[i].Y += 30 * sc
			}
			savePreview(t, dir, "t51u-hover-"+th+"-"+sfx, desk, tx)
		}
		applyTheme(themeMist)
		d := buildPanelData(overviewModels(), len(cfg.Models), now)
		cw := int(math.Round(compactWidth * sc))
		ch := int(math.Round(float64(compactHeightFor(len(d.Rows))) * sc))
		cc := newCanvas(cw, ch)
		paintPanelBaseScaled(cc, sc)
		cfgc := newCanvas(cw, ch)
		vm := cfg.ViewMode
		cfg.ViewMode = viewCompact
		ctx := renderCompactBar(cfgc, d, sc)
		cfg.ViewMode = vm
		cc.drawImage(cfgc, 0, 0, 1)
		desk2 := sceneWallpaper(cw+int(60*sc), ch+int(60*sc), false)
		composeGlassWindow(desk2, cc, cfgc, int(30*sc), int(30*sc), previewCornerRadius*sc, paneA)
		for i := range ctx {
			ctx[i].X += 30 * sc
			ctx[i].Y += 30 * sc
		}
		savePreview(t, dir, "t51u-compact-mist-"+sfx, desk2, ctx)
		for _, th := range []string{themeCeramic, themeBlack} {
			applyTheme(th)
			settingsScroll = 0
			sw, sh := 660, 792
			s1, stx := renderSettingsWindowPreview(t45uView(th), sw, sh, 1)
			desk3 := sceneWallpaper(sw+80, sh+80, th == themeBlack)
			desk3.dropShadow(grect{40, 40, float64(sw), float64(sh)}, 8, shadowSpec{0, 14, 40, 0, rgbaC(0, 0, 0, .35), false}, false)
			composeGlassWindow(desk3, s1, nil, 40, 40, 8, 1)
			for i := range stx {
				stx[i].X += 40
				stx[i].Y += 40
				if stx[i].ClipY1 > stx[i].ClipY0 {
					stx[i].ClipY0 += 40
					stx[i].ClipY1 += 40
				}
			}
			savePreview(t, dir, "t51u-settings-"+th+"-"+sfx, desk3, stx)
		}
	}
}
