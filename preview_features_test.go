package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestPreviewThemes(t *testing.T) {
	dir := previewDir(t)
	defer applyTheme(themeCeramic)
	v := sampleSettingsView()
	d := samplePanelData()
	for i, th := range themeCatalog {
		applyTheme(th.Key)
		v.Theme = i
		c, tx := renderSettingsPreview(v, 1.5)
		savePreview(t, dir, "theme-"+th.Key+"-settings-150", c, tx)

		w := int(math.Round(316 * 1.5))
		h := int(math.Round(float64(previewLogicalHeight(d.Visible, false)) * 1.5))
		p := newCanvas(w, h)
		paintPanelBase(p)
		ptx := renderPanelForeground(p, d, 1.5)
		applyPanelMask(p, 1.5)
		savePreview(t, dir, "theme-"+th.Key+"-panel-150", p, ptx)
	}
}

func TestPreviewCompactBar(t *testing.T) {
	dir := previewDir(t)
	defer applyTheme(themeCeramic)
	d := samplePanelData()
	for _, theme := range []string{themeCeramic, themeBlack} {
		applyTheme(theme)
		for _, sc := range []float64{1, 1.5, 2.5} {
			w := int(math.Round(compactWidth * sc))
			h := int(math.Round(float64(compactHeightFor(len(d.Rows))) * sc))
			c := newCanvas(w, h)
			paintPanelBase(c)
			tx := renderCompactBar(c, d, sc)
			applyCompactMask(c, sc)
			bg := newCanvas(w+int(36*sc), h+int(36*sc))
			bg.fillPath(rrPath(grect{0, 0, float64(bg.W), float64(bg.H)}, 0), solidPaint(hexc("#4E6A58")))
			off := int(18 * sc)
			bg.drawImage(c, off, off, 1)
			for i := range tx {
				tx[i].X += float64(off)
				tx[i].Y += float64(off)
			}
			tag := "light"
			if theme == themeBlack {
				tag = "black"
			}
			savePreview(t, dir, "compact-"+tag+"-"+itoa(int(sc*100)), bg, tx)
		}
	}
}

func applyCompactMask(c *gcanvas, scale float64) {
	rad := 16 * scale
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			a := float64(roundedMask(x, y, c.W, c.H, rad)) / 255
			i := (y*c.W + x) * 4
			for k := 0; k < 4; k++ {
				c.Pix[i+k] = clampByte(float64(c.Pix[i+k]) * a)
			}
		}
	}
}

func TestPreviewEditWells(t *testing.T) {
	dir := previewDir(t)
	defer applyTheme(themeCeramic)
	for i, th := range themeCatalog {
		applyTheme(th.Key)
		// Unfocused fields (no ring) vs focused 模型名称.
		v := sampleSettingsView()
		v.Theme, v.Hover, v.FocusEdit = i, swNone, 0
		c, tx := renderSettingsPreview(v, 1.5)
		savePreview(t, dir, "theme-"+th.Key+"-edits-blur-150", c, tx)
		// Crop the editor card so the wells are easy to inspect.
		dg := grect{cardEditor.X * 1.5, cardEditor.Y * 1.5, cardEditor.W * 1.5, cardEditor.H * 1.5}
		cc, ctx := cropPreview(c, tx, dg.inset(-8*1.5))
		savePreview(t, dir, "theme-"+th.Key+"-edits-blur-crop-150", cc, ctx)

		v.FocusEdit = 201
		c, tx = renderSettingsPreview(v, 1.5)
		savePreview(t, dir, "theme-"+th.Key+"-edits-focus-150", c, tx)
		cc, ctx = cropPreview(c, tx, dg.inset(-8*1.5))
		savePreview(t, dir, "theme-"+th.Key+"-edits-focus-crop-150", cc, ctx)
	}
	// Extra-clear 雾蓝 / 纯黑 wells at 250% (the reported failure case).
	for _, key := range []string{themeMist, themeBlack, themeCeramic} {
		applyTheme(key)
		v := sampleSettingsView()
		v.FocusEdit = 201
		c, tx := renderSettingsPreview(v, 2.5)
		dg := grect{cardEditor.X * 2.5, cardEditor.Y * 2.5, cardEditor.W * 2.5, (wellReset.Y + wellReset.H - cardEditor.Y + 16) * 2.5}
		cc, ctx := cropPreview(c, tx, dg)
		savePreview(t, dir, "theme-"+key+"-edits-focus-crop-250", cc, ctx)
		v.FocusEdit = 0
		c, tx = renderSettingsPreview(v, 2.5)
		cc, ctx = cropPreview(c, tx, dg)
		savePreview(t, dir, "theme-"+key+"-edits-blur-crop-250", cc, ctx)
	}
}

func TestPreviewReorderControls(t *testing.T) {
	dir := previewDir(t)
	v := sampleSettingsView()
	v.Selected, v.Hover, v.HoverRow = 2, swMoveUp, -1
	c, tx := renderSettingsPreview(v, 1.5)
	savePreview(t, dir, "settings-reorder-150", c, tx)
}

func TestPreviewDockThemes(t *testing.T) {
	dir := previewDir(t)
	defer applyTheme(themeCeramic)
	for _, th := range themeCatalog {
		applyTheme(th.Key)
		sc := 1.5
		w := int(math.Round(62 * sc))
		h := int(math.Round(38 * sc))
		c := newCanvas(w, h)
		tx := renderDock(c, sc)
		savePreview(t, dir, "dock-"+th.Key+"-150", c, tx)
	}
}

func TestPreviewUsageMetric(t *testing.T) {
	dir := previewDir(t)
	defer func() {
		applyTheme(themeCeramic)
		cfg.UsageMetric = usageUsed
	}()
	for _, remain := range []bool{false, true} {
		tag := "used"
		metric := 0
		cfg.UsageMetric = usageUsed
		if remain {
			tag = "remain"
			metric = 1
			cfg.UsageMetric = usageRemain
		}
		v := sampleSettingsView()
		v.UsageMetric = metric
		if remain {
			v.Items = []settingsListItem{
				{"ChatGPT", "剩余 63% · 剩余 2 天"}, {"Gemini", "剩余 36% · 剩余 5 天"},
				{"Grok Bot", "剩余 12% · 剩余 9 天"}, {"Muse", "¥128.50 · 剩余 12 天"},
				{"Cue", "剩余 88% · 剩余 23 天"}, {"DeepSeek", "剩余 95% · 未设置重置"},
			}
		}
		applyTheme(themeCeramic)
		c, tx := renderSettingsPreview(v, 1.5)
		savePreview(t, dir, "usage-"+tag+"-settings-150", c, tx)
		dg := grect{cardLook.X * 1.5, (segUsage.Y - 24) * 1.5, cardLook.W * 1.5, (segView.Y + segView.H - segUsage.Y + 48) * 1.5}
		cc, ctx := cropPreview(c, tx, dg)
		savePreview(t, dir, "usage-"+tag+"-toggle-crop-150", cc, ctx)

		applyTheme(themeBlack)
		models := []Model{
			{Name: "ChatGPT", Remaining: 63, Total: 100, ResetAt: "2026-12-05 18:00"},
			{Name: "Gemini", Remaining: 36, Total: 100, ResetAt: "2026-12-08 18:00"},
			{Name: "Grok Bot", Remaining: 12, Total: 100, ResetAt: "2026-12-12 18:00"},
		}
		d := buildPanelData(models, 3, dateMust("2026-12-03 18:00"))
		w := int(math.Round(316 * 1.5))
		h := int(math.Round(float64(previewLogicalHeight(d.Visible, false)) * 1.5))
		p := newCanvas(w, h)
		paintPanelBase(p)
		ptx := renderPanelForeground(p, d, 1.5)
		applyPanelMask(p, 1.5)
		savePreview(t, dir, "usage-"+tag+"-black-panel-150", p, ptx)

		cw := int(math.Round(compactWidth * 1.5))
		ch := int(math.Round(float64(compactHeightFor(len(d.Rows))) * 1.5))
		cb := newCanvas(cw, ch)
		paintPanelBase(cb)
		ctxb := renderCompactBar(cb, d, 1.5)
		applyCompactMask(cb, 1.5)
		savePreview(t, dir, "usage-"+tag+"-black-compact-150", cb, ctxb)
	}
}

func TestPreviewOverviewSort(t *testing.T) {
	dir := previewDir(t)
	defer func() {
		cfg.Models = nil
		cfg.UsageMetric = usageUsed
		applyTheme(themeCeramic)
	}()
	cfg.UsageMetric = usageUsed
	cfg.Models = []Model{
		{Name: "Late", Remaining: 80, Total: 100, ResetAt: "2026-12-23 18:00"},
		{Name: "NoDate", Remaining: 50, Total: 100},
		{Name: "Due", Remaining: 10, Total: 100, ResetAt: "2026-12-01 18:00"},
		{Name: "Soon", Remaining: 40, Total: 100, ResetAt: "2026-12-05 18:00"},
	}
	now := dateMust("2026-12-03 12:00")
	d := buildPanelData(overviewModels(), 4, now)
	applyTheme(themeCeramic)
	sc := 1.5
	w := int(math.Round(316 * sc))
	h := int(math.Round(float64(previewLogicalHeight(d.Visible, false)) * sc))
	c := newCanvas(w, h)
	paintPanelBase(c)
	tx := renderPanelForeground(c, d, sc)
	applyPanelMask(c, sc)
	savePreview(t, dir, "overview-sort-days-150", c, tx)
}

func dateMust(s string) time.Time {
	t, ok := dateParse(s)
	if !ok {
		panic("bad date " + s)
	}
	return t
}

func TestPreviewEditorBottom(t *testing.T) {
	dir := previewDir(t)
	defer applyTheme(themeCeramic)
	v := sampleSettingsView()
	v.DisplayMode = 0
	v.Selected = 0
	// Default and a short (250%-clamped) window, plus a dragged-larger size.
	for _, tc := range []struct {
		name string
		w, h int
		sc   float64
	}{
		{"editor-bottom-default-150", 660, 792, 1.5},
		{"editor-bottom-short-150", 660, 576, 1.5},
		{"editor-fields-default-150", 660, 792, 1.5},
		{"settings-midresize-unstretched-100", 800, 640, 1},
	} {
		applyTheme(themeMist)
		if tc.name != "editor-bottom-short-150" && tc.name != "settings-midresize-unstretched-100" {
			applyTheme(themeCeramic)
		}
		c, tx := renderSettingsWindowPreview(v, int(math.Round(float64(tc.w)*tc.sc)), int(math.Round(float64(tc.h)*tc.sc)), tc.sc)
		if strings.HasPrefix(tc.name, "editor-bottom") {
			top := (segCycle.Y - 16) * tc.sc
			bot := (btnApply.Y + btnApply.H + 16) * tc.sc
			left := (cardEditor.X - 8) * tc.sc
			dg := grect{left, top, (cardEditor.X+cardEditor.W+8)*tc.sc - left, bot - top}
			cc, ctx := cropPreview(c, tx, dg)
			savePreview(t, dir, tc.name, cc, ctx)
			continue
		}
		if tc.name == "editor-fields-default-150" {
			dg := grect{(cardEditor.X - 8) * tc.sc, (cardEditor.Y - 8) * tc.sc, (cardEditor.W + 16) * tc.sc, (cardEditor.H + 16) * tc.sc}
			cc, ctx := cropPreview(c, tx, dg)
			savePreview(t, dir, tc.name, cc, ctx)
			continue
		}
		savePreview(t, dir, tc.name, c, tx)
	}
}

func TestPreviewAfterApply(t *testing.T) {
	dir := previewDir(t)
	defer applyTheme(themeCeramic)
	v := sampleSettingsView()
	v.DisplayMode = 0
	v.Selected = 0
	v.Items[0] = settingsListItem{Name: "Codex", Sub: "已用 2% · 剩余 6 天"}
	v.PanelPreset = 4
	v.PanelScale = 76
	simulateApplyItem(v)
	previewFieldText = previewFields{Name: "Codex", Used: "2", Remain: "98", Reset: "2026-12-09 00:00"}
	defer func() { previewFieldText = previewFields{} }()
	cases := []struct {
		name  string
		w, h  int
		sc    float64
		theme string
	}{
		{"after-apply-default-150", 660, 792, 1.5, themeCeramic},
		{"after-apply-short-150", 660, 576, 1.5, themeCeramic},
		{"after-apply-editor-150", 660, 792, 1.5, themeCeramic},
		{"after-apply-look-150", 660, 792, 1.5, themeCeramic},
	}
	for _, tc := range cases {
		applyTheme(tc.theme)
		cw := int(math.Round(float64(tc.w) * tc.sc))
		ch := int(math.Round(float64(tc.h) * tc.sc))
		c, tx := renderSettingsWindowPreview(v, cw, ch, tc.sc)
		switch {
		case strings.Contains(tc.name, "editor"):
			dg := grect{(cardEditor.X - 8) * tc.sc, (cardEditor.Y - 8) * tc.sc, (cardEditor.W + 16) * tc.sc, (cardEditor.H + 16) * tc.sc}
			cc, ctx := cropPreview(c, tx, dg)
			savePreview(t, dir, tc.name, cc, ctx)
		case strings.Contains(tc.name, "look"):
			dg := grect{(cardLook.X - 8) * tc.sc, (cardLook.Y - 8) * tc.sc, (cardLook.W + 16) * tc.sc, (cardLook.H + 16) * tc.sc}
			cc, ctx := cropPreview(c, tx, dg)
			savePreview(t, dir, tc.name, cc, ctx)
		default:
			savePreview(t, dir, tc.name, c, tx)
		}
	}
}
