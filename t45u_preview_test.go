package main

import (
	"math"
	"testing"
	"time"
)

// t45u previews: comfortable spacing + scroll, 5-theme comparisons.

func t45uModels(now time.Time) []Model {
	day := func(n int) string {
		return now.Add(time.Duration(n)*24*time.Hour + time.Hour).Format("2006-01-02 15:04")
	}
	return []Model{
		{Name: "Codex", Remaining: 63, Total: 100, ResetAt: day(3), Cycle: "weekly"},
		{Name: "Gemini", Remaining: 88, Total: 100, ResetAt: day(9)},
		{Name: "Grok Bot", Remaining: 41, Total: 100, ResetAt: day(5)},
		{Name: "Antigravity", Remaining: 14, Total: 100, ResetAt: day(1)},
		{Name: "Muse", Remaining: 100, Total: 100, ResetAt: day(15), DisplayMode: displayMoney, Balance: 128.5},
	}
}

func themeIndex(key string) int {
	for i, t := range themeCatalog {
		if t.Key == key {
			return i
		}
	}
	return 0
}

func t45uView(theme string) *settingsView {
	v := &settingsView{
		Items: settingsListItems(), Selected: 0, Cycle: 2, CycleEnabled: true, RefillEnabled: true,
		DockSize: 1, PanelPreset: 4, PanelScale: 76, Frost: 100, VisibleCount: allVisibleCount,
		DisplayMode: 0, CloseToTray: true, Theme: themeIndex(theme), UsageMetric: 1,
		Hover: swNone, HoverRow: -1, Pressed: swNone, FocusEdit: 0,
	}
	return v
}

func TestPreviewT45u(t *testing.T) {
	dir := previewDir(t)
	prevDraft, prevModels, prevTheme, prevMetric := draft, cfg.Models, cfg.Theme, cfg.UsageMetric
	defer func() {
		draft, cfg.Models, cfg.UsageMetric = prevDraft, prevModels, prevMetric
		applyTheme(prevTheme)
		svClientW, svClientH = 0, 0
		settingsScroll = 0
		applySettingsLayout(settingsClientW, settingsClientH)
		previewFieldText = previewFields{}
	}()
	now := time.Now()
	draft = t45uModels(now)
	cfg.Models = t45uModels(now)
	previewFieldText = previewFields{Name: "Codex", Used: "37", Remain: "63", Reset: now.Add(3*24*time.Hour + time.Hour).Format("2006-01-02 15:04")}

	// 94/95: 暮紫, the user's 1024×877 px client at 150% (≈683×585 DIP): top and bottom.
	applyTheme(themeDusk)
	settingsScroll = 0
	c, tx := renderSettingsWindowPreview(t45uView(themeDusk), 1024, 877, 1.5)
	savePreview(t, dir, "t45u-short-top", c, tx)
	settingsScroll = 1e9
	c, tx = renderSettingsWindowPreview(t45uView(themeDusk), 1024, 877, 1.5)
	savePreview(t, dir, "t45u-short-bottom", c, tx)

	// 96: narrow one-column fallback (420×504 DIP at 200%), mid scroll, 暖沙.
	applyTheme(themeSand)
	settingsScroll = 0
	renderSettingsWindowPreview(t45uView(themeSand), 840, 1008, 2) // establish layout
	settingsScroll = 980
	c, tx = renderSettingsWindowPreview(t45uView(themeSand), 840, 1008, 2)
	savePreview(t, dir, "t45u-narrow-mid", c, tx)

	// 97: five themes, settings at the default 660×792 DIP (no scroll).
	for _, th := range themeCatalog {
		applyTheme(th.Key)
		settingsScroll = 0
		c, tx = renderSettingsWindowPreview(t45uView(th.Key), 660, 792, 1)
		savePreview(t, dir, "t45u-theme-settings-"+th.Key, c, tx)
	}

	// 98: five themes, hover panel (real overview sort + panel data path).
	cfg.UsageMetric = usageRemain
	sc := 1.5
	for _, th := range themeCatalog {
		applyTheme(th.Key)
		d := buildPanelData(overviewModels(), len(cfg.Models), now)
		w := int(math.Round(316 * sc))
		h := int(math.Round(float64(previewLogicalHeight(d.Visible, false)) * sc))
		pc := newCanvas(w, h)
		paintPanelBase(pc)
		ptx := renderPanelForeground(pc, d, sc)
		applyPanelMask(pc, sc)
		bg := newCanvas(w+int(40*sc), h+int(40*sc))
		bg.fillPath(rrPath(grect{0, 0, float64(bg.W), float64(bg.H)}, 0), solidPaint(hexc("#5E7F6A")))
		off := int(20 * sc)
		bg.drawImage(pc, off, off, 1)
		for i := range ptx {
			ptx[i].X += float64(off)
			ptx[i].Y += float64(off)
		}
		savePreview(t, dir, "t45u-theme-hover-"+th.Key, bg, ptx)

		// 99: compact bar + dock per theme.
		cw := int(math.Round(compactWidth * sc))
		ch := int(math.Round(float64(compactHeightFor(len(d.Rows))) * sc))
		cc := newCanvas(cw, ch)
		paintPanelBase(cc)
		ctx := renderCompactBar(cc, d, sc)
		applyCompactMask(cc, sc)
		dw, dh := int(math.Round(62*sc)), int(math.Round(38*sc))
		dk := newCanvas(dw, dh)
		dtx := renderDock(dk, sc)
		applyDockMaskPreview(dk, sc)
		bg2 := newCanvas(cw+dw+int(60*sc), ch+int(36*sc))
		bg2.fillPath(rrPath(grect{0, 0, float64(bg2.W), float64(bg2.H)}, 0), solidPaint(hexc("#4E6A58")))
		o := int(18 * sc)
		bg2.drawImage(cc, o, o, 1)
		bg2.drawImage(dk, o+cw+int(24*sc), o, 1)
		for i := range ctx {
			ctx[i].X += float64(o)
			ctx[i].Y += float64(o)
		}
		for i := range dtx {
			dtx[i].X += float64(o + cw + int(24*sc))
			dtx[i].Y += float64(o)
		}
		savePreview(t, dir, "t45u-theme-compact-"+th.Key, bg2, append(ctx, dtx...))
	}
}

// applyDockMaskPreview rounds the dock capsule like its window region.
func applyDockMaskPreview(c *gcanvas, sc float64) {
	r := grect{0, 0, float64(c.W), float64(c.H)}
	m := c.cov(rrPath(r, math.Min(15.5*sc, r.H/2)))
	if m != nil {
		c.multiplyMask(m)
	}
}
