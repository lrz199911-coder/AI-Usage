package main

import (
	"math"
	"testing"
	"time"
)

// Optional override for preview EDIT stand-ins (empty = sample defaults).
type previewFields struct {
	Name, Used, Remain, Balance, Reset string
	ResetEmpty                         bool // show an empty reset EDIT (model without reset time)
}

var previewFieldText previewFields

func editorPreviewTexts(v *settingsView) (name, used, remain, balance, reset string) {
	name, used, remain, balance, reset = "ChatGPT", "37", "63", "128.50", "2026-12-03 18:00"
	if previewFieldText.Name != "" {
		name = previewFieldText.Name
	}
	if previewFieldText.Used != "" {
		used = previewFieldText.Used
	}
	if previewFieldText.Remain != "" {
		remain = previewFieldText.Remain
	}
	if previewFieldText.Balance != "" {
		balance = previewFieldText.Balance
	}
	if previewFieldText.Reset != "" {
		reset = previewFieldText.Reset
	}
	if previewFieldText.ResetEmpty {
		reset = ""
	}
	return
}

func sampleSettingsView() *settingsView {
	return &settingsView{
		Items: []settingsListItem{
			{"ChatGPT", "已用 37% · 剩余 2 天"}, {"Gemini", "已用 64% · 剩余 5 天"},
			{"Grok Bot", "已用 88% · 剩余 9 天"}, {"Muse", "¥128.50 · 剩余 12 天"},
			{"Cue", "已用 12% · 剩余 23 天"}, {"DeepSeek", "已用 5% · 未设置重置"},
		},
		Selected: 0, Cycle: 2, CycleEnabled: true, RefillEnabled: true,
		DockSize: 1, PanelPreset: 1, PanelScale: 100, Frost: 45, VisibleCount: 4,
		DisplayMode: 0, CloseToTray: true, Hover: swSave, FocusEdit: 201,
	}
}

func renderSettingsPreview(v *settingsView, sc float64) (*gcanvas, textList) {
	applySettingsLayout(settingsClientW, settingsClientH)
	w := int(math.Round(settingsClientW * sc))
	h := int(math.Round(settingsClientH * sc))
	c := newCanvas(w, h)
	renderSettingsBase(c, sc)
	tx := renderSettings(c, v, sc)
	// stand-ins for the native EDIT controls' text
	name, used, remain, balance, reset := editorPreviewTexts(v)
	edits := []struct {
		r grect
		s string
	}{{editRect(wellName, 0), name}, {editRect(wellReset, 0), reset}}
	if v.Money {
		edits = append(edits, struct {
			r grect
			s string
		}{editRect(wellBalance, 22), balance})
	} else {
		edits = append(edits, struct {
			r grect
			s string
		}{editRect(wellUsed, 22), used}, struct {
			r grect
			s string
		}{editRect(wellRemain, 22), remain})
	}
	for _, e := range edits {
		tx.add(e.s, grect{e.r.X * sc, e.r.Y * sc, e.r.W * sc, e.r.H * sc}, 14*sc, false, editInk(), alignLeft)
	}
	return c, tx
}

func TestPreviewSettings(t *testing.T) {
	dir := previewDir(t)
	for _, sc := range []float64{1, 1.5, 2.5} {
		start := time.Now()
		c, tx := renderSettingsPreview(sampleSettingsView(), sc)
		t.Logf("scale %.1f render %v", sc, time.Since(start))
		savePreview(t, dir, "settings-"+itoa(int(sc*100)), c, tx)
	}
	v := sampleSettingsView()
	v.Money, v.CycleEnabled, v.RefillEnabled, v.Selected = true, false, false, 3
	v.Hover, v.HoverRow, v.Pressed = swListRow, 1, swNone
	v.VisibleCount, v.PanelPreset, v.PanelScale, v.CloseToTray, v.DisplayMode = allVisibleCount, 4, 118, false, 0
	v.ListScroll = 40
	c, tx := renderSettingsPreview(v, 1.5)
	savePreview(t, dir, "settings-money-states-150", c, tx)
}

// renderSettingsWindowPreview draws the settings page at a real client size
// (uniform scale + centered leftover), matching the resizable HWND.
func renderSettingsWindowPreview(v *settingsView, clientW, clientH int, scale float64) (*gcanvas, textList) {
	if scale <= 0 {
		scale = 1
	}
	prevW, prevH := svClientW, svClientH
	svClientW, svClientH = clientW, clientH
	defer func() { svClientW, svClientH = prevW, prevH }()
	applySettingsLayout(float64(clientW)/scale, float64(clientH)/scale)
	c := newCanvas(clientW, clientH)
	// Same path as WM_PAINT: tall content canvas + fixed title bar + scroll.
	var fc settingsFrameCache
	tx := fc.Render(c, v, scale, false)
	name, used, remain, balance, reset := editorPreviewTexts(v)
	type ed struct {
		well   grect
		suffix float64
		s      string
	}
	edits := []ed{{wellName, 0, name}, {wellReset, 0, reset}}
	if v.Money {
		edits = append(edits, ed{wellBalance, 22, balance})
	} else {
		edits = append(edits, ed{wellUsed, 22, used}, ed{wellRemain, 22, remain})
	}
	for _, e := range edits {
		// Stand-ins for the native EDITs, placed exactly like placeSettingsEdits.
		r, v0, v1, ok := settingsEditClientRect(e.well, e.suffix)
		if !ok {
			continue
		}
		op := len(tx)
		tx.add(e.s, grect{r.X * scale, r.Y * scale, r.W * scale, r.H * scale}, 14*scale, false, editInk(), alignLeft)
		tx[op].ClipY0, tx[op].ClipY1 = (r.Y+v0)*scale, (r.Y+v1)*scale
	}
	return c, tx
}

func cropPreview(c *gcanvas, tx textList, r grect) (*gcanvas, textList) {
	x, y := int(math.Floor(r.X)), int(math.Floor(r.Y))
	w, h := int(math.Ceil(r.W)), int(math.Ceil(r.H))
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x+w > c.W {
		w = c.W - x
	}
	if y+h > c.H {
		h = c.H - y
	}
	if w < 1 || h < 1 {
		return c, tx
	}
	out := newCanvas(w, h)
	for row := 0; row < h; row++ {
		src := ((y+row)*c.W + x) * 4
		dst := row * w * 4
		copy(out.Pix[dst:dst+w*4], c.Pix[src:src+w*4])
	}
	var nt textList
	for _, op := range tx {
		op.X -= float64(x)
		op.Y -= float64(y)
		if op.ClipY1 > op.ClipY0 {
			op.ClipY0 -= float64(y)
			op.ClipY1 -= float64(y)
		}
		nt = append(nt, op)
	}
	return out, nt
}

func TestPreviewSettingsResize(t *testing.T) {
	dir := previewDir(t)
	defer applyTheme(themeCeramic)
	v := sampleSettingsView()
	c, tx := renderSettingsWindowPreview(v, settingsClientW, settingsClientH, 1)
	savePreview(t, dir, "settings-window-default-100", c, tx)
	c, tx = renderSettingsWindowPreview(v, 900, 1100, 1)
	savePreview(t, dir, "settings-window-resized-100", c, tx)
	c, tx = renderSettingsWindowPreview(v, int(math.Round(900*1.5)), int(math.Round(1100*1.5)), 1.5)
	savePreview(t, dir, "settings-window-resized-150", c, tx)
}

func TestSettingsHitTesting(t *testing.T) {
	v := sampleSettingsView()
	applySettingsLayout(settingsClientW, settingsClientH)
	sv := settingsButtons()[swSave]
	if id, _ := settingsHit(v, sv.X+sv.W/2, sv.Y+sv.H/2); id != swSave {
		t.Fatalf("save hit %v at %+v", id, sv)
	}
	if id, row := settingsHit(v, 100, 129+44+10); id != swListRow || row != 1 {
		t.Fatalf("list hit %v %d", id, row)
	}
	if id, _ := settingsHit(v, segCycle.X+segCycle.W-10, segCycle.cy()); id != swCycle3 {
		t.Fatalf("cycle hit %v", id)
	}
	if got := sliderValueAt(sliderScale, sliderTrack(sliderScale).X+sliderTrack(sliderScale).W, minPanelScale, maxPanelScale); got != maxPanelScale {
		t.Fatal(got)
	}
	v.ensureListVisible(5)
	if listRowRect(5, v.ListScroll).Y+listRowH > listWell.Y+listWell.H+5 {
		t.Fatal("row 5 not visible")
	}
	v.Money, v.CycleEnabled = true, false
	if v.widgetEnabled(swCycle1) {
		t.Fatal("cycle must be disabled in money mode")
	}
}

func TestSettingsLayoutInsideClient(t *testing.T) {
	applySettingsLayout(settingsClientW, settingsClientH)
	rects := []grect{cardModels, cardEditor, cardLook, listWell, wellName, segMode, wellUsed, wellRemain, wellBalance, wellReset, segCycle, segDock, segPanel, sliderScale, sliderFrost, stepper, segDisp, segView, themeChipRect(0), themeChipRect(4)}
	for _, b := range settingsButtons() {
		rects = append(rects, b)
	}
	for _, r := range rects {
		if r.X < 0 || r.Y < 0 || r.X+r.W > settingsLayoutW+1 || r.Y+r.H > settingsLayoutH+1 {
			t.Fatalf("rect outside client: %+v", r)
		}
	}
}
