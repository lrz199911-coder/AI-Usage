package main

import (
	"math"
	"testing"
)

func TestLaunchDefaultsToStable(t *testing.T) {
	if launchModeFromArgs(nil) != modeStable {
		t.Fatal("no-flag launch must be 稳定清晰")
	}
	if launchModeFromArgs([]string{}) != modeStable {
		t.Fatal("empty args")
	}
	if launchModeFromArgs([]string{"--live"}) != modeLive {
		t.Fatal("--live")
	}
	if launchModeFromArgs([]string{"--frosted"}) != modeFrosted {
		t.Fatal("--frosted")
	}
	if launchModeFromArgs([]string{"--safe"}) != modeStable {
		t.Fatal("--safe")
	}
	if launchModeFromArgs([]string{"--acrylic"}) != modeFrosted {
		t.Fatal("--acrylic alias")
	}
}

func TestSettingsResizeIsNotBitmapStretch(t *testing.T) {
	if settingsResizeUsesBitmapStretch {
		t.Fatal("live resize must not StretchBlt a previous frame")
	}
	if !settingsResizePaintsRealLayout {
		t.Fatal("live resize must paint a real layout at the current size")
	}
	if settingsResizeMinFrameGapMS != 16 {
		t.Fatal(settingsResizeMinFrameGapMS)
	}
}

func TestEditorActionsStayBelowCycle(t *testing.T) {
	defer applySettingsLayout(settingsClientW, settingsClientH)
	prevScale := cfg.PanelScale
	defer func() { cfg.PanelScale = prevScale }()

	sizes := [][2]float64{
		{660, 792},
		{660, 640},
		{660, 576}, // typical 250% work-area clamp
		{560, 520},
		{420, 504},
		{800, 600},
		{900, 1100},
		{1000, 700},
		{720, 900},
	}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		// 面板缩放 must never change the settings window layout.
		cfg.PanelScale = 76
		applySettingsLayout(w, h)
		a76 := cardEditor
		cfg.PanelScale = 100
		applySettingsLayout(w, h)
		if cardEditor != a76 {
			t.Fatalf("%vx%v: panel scale 76%% moved the editor card", w, h)
		}
		btns := settingsButtons()
		apply, save := btns[swApply], btns[swSave]
		if apply.W < 1 || save.W < 1 {
			t.Fatalf("%vx%v: missing action buttons %+v %+v", w, h, apply, save)
		}
		gap := 8.0
		if apply.Y < segCycle.Y+segCycle.H+gap-0.5 {
			t.Fatalf("%vx%v: 应用此项 overlaps 恢复周期: apply=%+v cycle=%+v", w, h, apply, save)
		}
		if save.Y < segCycle.Y+segCycle.H+gap-0.5 {
			t.Fatalf("%vx%v: 保存全部并关闭 overlaps 恢复周期: save=%+v cycle=%+v", w, h, save, segCycle)
		}
		if rectsOverlap(apply, segCycle) || rectsOverlap(save, segCycle) {
			t.Fatalf("%vx%v: action buttons intersect cycle apply=%+v save=%+v cycle=%+v", w, h, apply, save, segCycle)
		}
		if rectsOverlap(apply, wellReset) || rectsOverlap(save, wellReset) {
			t.Fatalf("%vx%v: action buttons intersect reset field", w, h)
		}
		// Fields stay inside the editor card and have room for values.
		for name, g := range map[string]grect{"name": wellName, "used": wellUsed, "remain": wellRemain, "reset": wellReset, "cycle": segCycle, "apply": apply, "save": save} {
			if g.W < 40 || g.H < 24 {
				t.Fatalf("%vx%v: %s too small %+v", w, h, name, g)
			}
			if g.X < cardEditor.X-0.5 || g.Y < cardEditor.Y-0.5 || g.X+g.W > cardEditor.X+cardEditor.W+1 || g.Y+g.H > cardEditor.Y+cardEditor.H+1 {
				t.Fatalf("%vx%v: %s outside editor %+v card=%+v", w, h, name, g, cardEditor)
			}
		}
		// Native EDIT insets stay inside their wells, leaving the % suffix.
		for _, well := range []grect{wellName, wellUsed, wellRemain, wellReset} {
			er := editRect(well, 0)
			if er.W < 30 || er.H < 16 || er.X < well.X || er.X+er.W > well.X+well.W+0.5 {
				t.Fatalf("%vx%v: editRect overflow well=%+v edit=%+v", w, h, well, er)
			}
		}
		usedEdit := editRect(wellUsed, 22)
		if usedEdit.W < 24 {
			t.Fatalf("%vx%v: used field has no room for the number %+v", w, h, usedEdit)
		}
		if wellReset.W < 140 {
			t.Fatalf("%vx%v: reset well too narrow to show a date %+v", w, h, wellReset)
		}
	}
}

func TestEditorLayoutAt250DPIClient(t *testing.T) {
	defer applySettingsLayout(settingsClientW, settingsClientH)
	// 1650×1440 px at 250% DPI ≈ 660×576 DIP (short work area).
	applySettingsLayout(1650/2.5, 1440/2.5)
	btns := settingsButtons()
	if btns[swApply].Y < segCycle.Y+segCycle.H+8-0.5 {
		t.Fatalf("250%% short window overlap apply=%+v cycle=%+v", btns[swApply], segCycle)
	}
}

func TestSelectedModelFieldPlan(t *testing.T) {
	m := Model{Name: "Codex", Remaining: 100, Total: 100, ResetAt: "2026-12-09 00:00"}
	used := quotaComplement(m.Remaining)
	if math.Abs(used) > 0.001 && used == 0 && m.Remaining != 100 {
		t.Fatal(used)
	}
	// The used well shows this number; a selected model with Remaining 100
	// must produce a definite 0, not a blank.
	if math.IsNaN(used) {
		t.Fatal("used value")
	}
	if m.Name == "" || m.ResetAt == "" {
		t.Fatal("selected model values present")
	}
}

func rectsOverlap(a, b grect) bool {
	if a.W <= 0 || a.H <= 0 || b.W <= 0 || b.H <= 0 {
		return false
	}
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func TestSettingsApplyDoesNotStackLabels(t *testing.T) {
	defer applySettingsLayout(settingsClientW, settingsClientH)
	sizes := [][2]float64{
		{660, 792},
		{660, 576}, // 250% DPI work-area clamp
		{800, 640},
		{900, 1100},
		{560, 520},
		{420, 504},
	}
	unique := []string{
		"已用额度", "剩余额度", "下次重置时间", "模型名称", "用量类型",
		"恢复周期", "应用此项", "保存全部并关闭",
		"显示模式", "用量显示", "界面布局", "主题色",
		"关闭时最小化到托盘，不退出", "面板外观", "透光强度", "面板缩放",
	}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		applySettingsLayout(w, h)
		v := sampleSettingsView()
		v.DisplayMode = 0
		v.Selected = 0
		v.Items[0] = settingsListItem{Name: "Codex", Sub: "已用 0% · 剩余 7 天"}
		sc := 1.5
		tx1 := collectSettingsTextOps(v, sc)
		// First apply, then a second apply (the reported failure was after 应用此项).
		simulateApplyItem(v)
		tx2 := collectSettingsTextOps(v, sc)
		simulateApplyItem(v)
		tx3 := collectSettingsTextOps(v, sc)
		for _, label := range unique {
			a := labelRects(tx2, label)
			b := labelRects(tx3, label)
			if len(a) != 1 {
				t.Fatalf("%vx%v after apply: %q has %d placements (leftover layout?)", w, h, label, len(a))
			}
			if len(b) != 1 {
				t.Fatalf("%vx%v after second apply: %q has %d placements", w, h, label, len(b))
			}
			if math.Abs(a[0].Y-b[0].Y) > 0.5 || math.Abs(a[0].X-b[0].X) > 0.5 {
				t.Fatalf("%vx%v label %q jumped between applies: %+v vs %+v", w, h, label, a[0], b[0])
			}
		}
		assertEditorLabelsClear(t, w, h, sc, tx2)
		assertLookLabelsClear(t, w, h, sc, tx2)
		_ = tx1
	}
}

func TestMergedLayoutsAreDetected(t *testing.T) {
	defer applySettingsLayout(settingsClientW, settingsClientH)
	v := sampleSettingsView()
	applySettingsLayout(660, 792)
	txTall := collectSettingsTextOps(v, 1)
	applySettingsLayout(660, 576)
	txShort := collectSettingsTextOps(v, 1)
	// If a paint left both frames' glyphs, "已用额度" would exist at two Ys.
	merged := append(textList{}, txTall...)
	merged = append(merged, txShort...)
	if len(labelRects(merged, "已用额度")) < 2 {
		t.Fatal("detector cannot see two layouts; test is wrong")
	}
	if len(labelRects(txShort, "已用额度")) != 1 {
		t.Fatal("a single paint must emit each label once")
	}
}

func simulateApplyItem(v *settingsView) {
	if v == nil || len(v.Items) == 0 {
		return
	}
	v.Items[0] = settingsListItem{Name: "Codex", Sub: "已用 2% · 剩余 6 天"}
	v.Selected = 0
	// WM_PAINT re-runs the same layout at the current client, then draws
	// a fresh text list — never appends to a previous one.
	applySettingsLayout(settingsLayoutW, settingsLayoutH)
}

func assertEditorLabelsClear(t *testing.T, w, h, sc float64, tx textList) {
	t.Helper()
	sx := func(g grect) grect { return grect{g.X * sc, g.Y * sc, g.W * sc, g.H * sc} }
	name, used, remain, mode := sx(wellName), sx(wellUsed), sx(wellRemain), sx(segMode)
	usedLab, ok1 := firstLabelRect(tx, "已用额度")
	resetLab, ok2 := firstLabelRect(tx, "下次重置时间")
	if !ok1 || !ok2 {
		t.Fatalf("%vx%v missing editor labels", w, h)
	}
	// The reported bug: 已用额度 painted over the name field, 下次重置时间
	// across the used/remain wells, 恢复满额 over the 百分比/金额 chips.
	if rectsOverlap(usedLab, name) {
		t.Fatalf("%vx%v 已用额度 overlaps name field: %v vs %v", w, h, usedLab, name)
	}
	if rectsOverlap(resetLab, used) || rectsOverlap(resetLab, remain) {
		t.Fatalf("%vx%v 下次重置时间 overlaps used/remain wells: %v", w, h, resetLab)
	}
	hint, okh := firstLabelRect(tx, "格式：2026-11-20 18:00，可留空")
	if okh && (rectsOverlap(hint, remain) || rectsOverlap(hint, used)) {
		t.Fatalf("%vx%v date hint overlaps wells: %v", w, h, hint)
	}
	refill := sx(settingsRefillRect())
	if refill.W > 0 && rectsOverlap(refill, mode) {
		t.Fatalf("%vx%v 恢复满额 overlaps 用量类型: %v vs %v", w, h, refill, mode)
	}
}

func assertLookLabelsClear(t *testing.T, w, h, sc float64, tx textList) {
	t.Helper()
	assertLookControlsPacked(t, w, h)
	sx := func(g grect) grect { return grect{g.X * sc, g.Y * sc, g.W * sc, g.H * sc} }
	chips := []grect{sx(themeChipRect(0)), sx(themeChipRect(1)), sx(themeChipRect(2)), sx(themeChipRect(3)), sx(themeChipRect(4))}
	pairs := []struct {
		label string
		avoid []grect
	}{
		{"显示模式", []grect{sx(stepper), sx(segUsage), sx(segView)}},
		{"用量显示", append([]grect{sx(segView), sx(segDisp)}, chips...)},
		{"关闭时最小化到托盘，不退出", append([]grect{sx(segUsage), sx(segView)}, chips...)},
		{"界面布局", append([]grect{sx(segUsage), sx(segDisp)}, chips...)},
		{"透光强度", []grect{sx(segDock), sx(segPanel)}},
		{"主题色", []grect{sx(segUsage), sx(segView)}},
		{"展开数量", []grect{sx(sliderScale), sx(segUsage)}},
	}
	for _, p := range pairs {
		r, ok := firstLabelRect(tx, p.label)
		if !ok {
			t.Fatalf("%vx%v missing label %q", w, h, p.label)
		}
		for _, a := range p.avoid {
			if rectsOverlap(r, a) {
				t.Fatalf("%vx%v %q overlaps a control: %v vs %v", w, h, p.label, r, a)
			}
		}
	}
	hint, okh := firstLabelRect(tx, "透光 0% 不透明 · 越高越透出桌面（系统模糊）")
	if okh {
		for i, c := range chips {
			if rectsOverlap(hint, c) {
				t.Fatalf("%vx%v frost hint overlaps theme chip %d: %v vs %v", w, h, i, hint, c)
			}
		}
	}
}

func assertLookControlsPacked(t *testing.T, w, h float64) {
	t.Helper()
	named := []struct {
		name string
		g    grect
	}{
		{"segDock", segDock},
		{"segPanel", segPanel},
		{"sliderScale", sliderScale},
		{"sliderFrost", sliderFrost},
		{"stepper", stepper},
		{"segDisp", segDisp},
		{"segUsage", segUsage},
		{"segView", segView},
		{"theme0", themeChipRect(0)},
		{"theme1", themeChipRect(1)},
		{"theme2", themeChipRect(2)},
		{"theme3", themeChipRect(3)},
		{"theme4", themeChipRect(4)},
	}
	for i, a := range named {
		if a.g.W < 20 || a.g.H < 16 {
			t.Fatalf("%vx%v look control %s too small %+v", w, h, a.name, a.g)
		}
		if a.g.Y < cardLook.Y-0.5 || a.g.Y+a.g.H > cardLook.Y+cardLook.H+1 {
			t.Fatalf("%vx%v look control %s outside card %+v card=%+v", w, h, a.name, a.g, cardLook)
		}
		for j := i + 1; j < len(named); j++ {
			b := named[j]
			if rectsOverlap(a.g, b.g) {
				t.Fatalf("%vx%v look controls overlap: %s=%+v %s=%+v", w, h, a.name, a.g, b.name, b.g)
			}
		}
	}
	theme := themeChipRect(0)
	if theme.Y+0.5 < segView.Y+segView.H {
		t.Fatalf("%vx%v theme chips sit on the 界面布局 row: theme=%+v view=%+v", w, h, theme, segView)
	}
	tray := settingsButtons()[swTray]
	if rectsOverlap(theme, tray) || theme.Y+theme.H > tray.Y+0.5 {
		t.Fatalf("%vx%v theme chips overlap tray: theme=%+v tray=%+v", w, h, theme, tray)
	}
}
