package main

import (
	"math"
	"testing"
	"time"
)

func TestPreviewAntigravity(t *testing.T) {
	dir := previewDir(t)
	defer applyTheme(themeCeramic)
	applyTheme(themeCeramic)

	// Settings: Antigravity selected so the list row and the edit card both show it.
	v := sampleSettingsView()
	v.Items = append(v.Items, settingsListItem{Name: "Antigravity", Sub: "已用 0% · 未设置重置"})
	v.Selected = len(v.Items) - 1
	v.Hover = swNone
	v.ensureListVisible(v.Selected)
	previewFieldText.Name, previewFieldText.Used, previewFieldText.Remain = "Antigravity", "0", "100"
	previewFieldText.ResetEmpty = true
	defer func() { previewFieldText = previewFields{} }()
	sc := 1.5
	cw := int(math.Round(settingsClientW * sc))
	ch := int(math.Round(settingsClientH * sc))
	c, tx := renderSettingsWindowPreview(v, cw, ch, sc)
	savePreview(t, dir, "antigravity-settings-150", c, tx)

	// Hover panel: build real models, append Antigravity through the same
	// one-time offer used for existing configs (empty reset time), give it a
	// reset 4 days out, then use the app's overview sort.
	prevModels := cfg.Models
	defer func() { cfg.Models = prevModels }()
	now := time.Now()
	day := func(n int) string { return now.Add(time.Duration(n) * 24 * time.Hour).Format("2006-01-02 15:04") }
	base := []Model{
		{Name: "ChatGPT", Remaining: 63, Total: 100, ResetAt: day(2), Cycle: "weekly"},
		{Name: "Gemini", Remaining: 36, Total: 100, ResetAt: day(5), Cycle: "daily"},
		{Name: "Grok Bot", Remaining: 12, Total: 100, ResetAt: day(9), Cycle: "monthly"},
		{Name: "Muse", Remaining: 100, Total: 100, ResetAt: day(12), DisplayMode: displayMoney, Balance: 128.5},
		{Name: "Cue", Remaining: 88, Total: 100, ResetAt: day(23), Cycle: "monthly"},
	}
	offered, _ := offerAntigravity(base, false)
	for i := range offered {
		if offered[i].Name == "Antigravity" {
			offered[i].Remaining = 82
			offered[i].ResetAt = day(4)
		}
	}
	cfg.Models = offered
	d := buildPanelData(overviewModels(), len(offered), now)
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
	savePreview(t, dir, "antigravity-hover-panel-150", bg, ptx)
}
