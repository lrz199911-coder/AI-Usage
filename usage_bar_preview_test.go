package main

import (
	"math"
	"testing"
	"time"
)

// barBandModels: remaining 95 / 65 / 35 / 10 plus a money model (Muse).
func barBandModels(now time.Time) []Model {
	day := func(n int) string { return now.Add(time.Duration(n) * 24 * time.Hour).Format("2006-01-02 15:04") }
	return []Model{
		{Name: "ChatGPT", Remaining: 95, Total: 100, ResetAt: day(12)},
		{Name: "Gemini", Remaining: 65, Total: 100, ResetAt: day(8)},
		{Name: "Antigravity", Remaining: 35, Total: 100, ResetAt: day(5)},
		{Name: "Grok Bot", Remaining: 10, Total: 100, ResetAt: day(2)},
		{Name: "Muse", Remaining: 100, Total: 100, ResetAt: day(15), DisplayMode: displayMoney, Balance: 128.5},
	}
}

func TestPreviewUsageBarBands(t *testing.T) {
	dir := previewDir(t)
	prevModels, prevMetric, prevTheme := cfg.Models, cfg.UsageMetric, cfg.Theme
	defer func() { cfg.Models, cfg.UsageMetric = prevModels, prevMetric; applyTheme(prevTheme) }()
	now := time.Now()
	cfg.Models = barBandModels(now)
	sc := 1.5

	for _, theme := range []struct{ key, label string }{{themeCeramic, "陶瓷白"}, {themeBlack, "纯黑"}} {
		applyTheme(theme.key)
		for _, metric := range []string{usageUsed, usageRemain} {
			cfg.UsageMetric = metric
			d := buildPanelData(overviewModels(), len(cfg.Models), now)
			w := int(math.Round(316 * sc))
			h := int(math.Round(float64(previewLogicalHeight(d.Visible, false)) * sc))
			pc := newCanvas(w, h)
			paintPanelBase(pc)
			tx := renderPanelForeground(pc, d, sc)
			applyPanelMask(pc, sc)
			bg := newCanvas(w+int(40*sc), h+int(40*sc))
			desk := "#5E7F6A"
			if theme.key == themeBlack {
				desk = "#2A2A2E"
			}
			bg.fillPath(rrPath(grect{0, 0, float64(bg.W), float64(bg.H)}, 0), solidPaint(hexc(desk)))
			off := int(20 * sc)
			bg.drawImage(pc, off, off, 1)
			for i := range tx {
				tx[i].X += float64(off)
				tx[i].Y += float64(off)
			}
			tag := "已用"
			if metric == usageRemain {
				tag = "剩余"
			}
			savePreview(t, dir, "bars-hover-"+theme.label+"-显示"+tag+"-150", bg, tx)
		}
	}

	// Compact vertical bar, both themes, 已用 display.
	cfg.UsageMetric = usageUsed
	for _, theme := range []struct{ key, label string }{{themeCeramic, "陶瓷白"}, {themeBlack, "纯黑"}} {
		applyTheme(theme.key)
		d := buildPanelData(overviewModels(), len(cfg.Models), now)
		w := int(math.Round(compactWidth * sc))
		h := int(math.Round(float64(compactHeightFor(len(d.Rows))) * sc))
		c := newCanvas(w, h)
		paintPanelBase(c)
		tx := renderCompactBar(c, d, sc)
		applyCompactMask(c, sc)
		bg := newCanvas(w+int(36*sc), h+int(36*sc))
		desk := "#4E6A58"
		if theme.key == themeBlack {
			desk = "#2A2A2E"
		}
		bg.fillPath(rrPath(grect{0, 0, float64(bg.W), float64(bg.H)}, 0), solidPaint(hexc(desk)))
		off := int(18 * sc)
		bg.drawImage(c, off, off, 1)
		for i := range tx {
			tx[i].X += float64(off)
			tx[i].Y += float64(off)
		}
		savePreview(t, dir, "bars-compact-"+theme.label+"-150", bg, tx)
	}
}
