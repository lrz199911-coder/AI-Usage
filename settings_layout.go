package main

import "math"

// Vertical room reserved above each editor well for its caption.
const editorFieldLabelGap = 20.0

// Responsive settings layout in logical DIPs. The 660×792 design is the
// default size, not a letterboxed poster: cards and fields grow to fill a
// larger client, and shrink (with a floor) so they are not clipped.

var (
	settingsLayoutW      float64 = settingsClientW
	settingsLayoutH      float64 = settingsClientH
	headerH              float64 = 64
	btnClose             grect
	btnMax               grect
	segUsage             grect
	scaleLabel           grect
	frostLabel           grect
	btnApply             grect
	btnSave              grect
	settingsNarrowRefill grect
	lookThemeY           float64
	lookThemeH           float64
	lookTrayH            float64
	lookTrayY            float64
	lookThemePerRow      = 5
	lookHint             grect // 透光 hint (inline on wide, own line when narrow)
	lookHeaderHint       grect // 所有外观设置调节后实时生效 (empty when narrow)
	settingsNarrow       bool
)

// Comfortable minimums (DIP). The layout never compresses below these;
// when the client is shorter than the comfortable content the settings body
// scrolls under the fixed title bar instead (see settings_scroll.go).
const (
	settingsNarrowW    = 600.0 // below this: one column (cards and look rows stacked)
	comfortHeaderH     = 64.0
	comfortTopH        = 360.0 // models + editor cards (editor stack ≈ 346)
	comfortLookH       = 330.0 // look card: title + 5 bands of ≥46 + tray
	comfortLookPitch   = 46.0  // look row pitch (34 control + 12 gap)
	comfortLookCtrlH   = 34.0
	comfortRowGap      = 8.0  // min clear gap between neighbouring look rows
	comfortTitleGap    = 6.0  // card title row bottom → first label/row top
	comfortFieldGap    = 24.0 // editor well bottom → next well top (caption lives here)
	comfortListRows    = 4.0  // models list shows at least this many rows
	narrowModelsH      = 52 + 5*listRowH + 10 + 88
	narrowLookThemeRow = 44.0
)

func applySettingsLayout(w, h float64) {
	if w < float64(minSettingsClientW) {
		w = float64(minSettingsClientW)
	}
	if h < float64(minSettingsClientH) {
		h = float64(minSettingsClientH)
	}
	settingsNarrow = w < settingsNarrowW

	pad := 12.0
	gap := 12.0
	headerH = comfortHeaderH

	btnS, btnGap := 28.0, 8.0
	btnClose = grect{w - pad - btnS, (headerH - btnS) / 2, btnS, btnS}
	btnMax = grect{btnClose.X - btnGap - btnS, btnClose.Y, btnS, btnS}

	topY := headerH + 8
	bottomPad := 12.0
	gapV := 12.0
	innerW := w - 2*pad
	layoutH := h

	if !settingsNarrow {
		comfort := topY + comfortTopH + gapV + comfortLookH + bottomPad
		if layoutH < comfort {
			layoutH = comfort
		}
		avail := layoutH - topY - bottomPad - gapV
		lookH := math.Max(comfortLookH, 300+(avail-684)*0.48)
		topH := avail - lookH
		if topH < comfortTopH {
			topH = comfortTopH
			lookH = avail - topH
		}
		modelsW := 214.0
		extraW := innerW - 214 - gap - 402
		if extraW > 0 {
			modelsW = 214 + extraW*0.28
			if modelsW > 280 {
				modelsW = 280
			}
		} else if extraW < 0 {
			modelsW = math.Max(180, 214+extraW*0.35)
		}
		editorW := innerW - modelsW - gap
		cardModels = grect{pad, topY, modelsW, topH}
		cardEditor = grect{pad + modelsW + gap, topY, editorW, topH}
		cardLook = grect{pad, topY + topH + gapV, innerW, lookH}
	} else {
		lookH := narrowLookHeight()
		comfort := topY + narrowModelsH + gapV + comfortTopH + gapV + lookH + bottomPad
		if layoutH < comfort {
			layoutH = comfort
		}
		modelsH := narrowModelsH + (layoutH - comfort) // spare height → longer list
		cardModels = grect{pad, topY, innerW, modelsH}
		cardEditor = grect{pad, topY + modelsH + gapV, innerW, comfortTopH}
		cardLook = grect{pad, cardEditor.Y + cardEditor.H + gapV, innerW, lookH}
	}
	settingsLayoutW, settingsLayoutH = w, layoutH
	settingsViewH = h
	settingsContentH = layoutH
	clampSettingsScroll()

	// Models card innards.
	listTop := cardModels.Y + 52
	listBot := cardModels.Y + cardModels.H - 88
	if listBot-listTop < comfortListRows*listRowH+10 {
		listBot = listTop + comfortListRows*listRowH + 10
	}
	listWell = grect{cardModels.X + 12, listTop, cardModels.W - 24, listBot - listTop}

	// Editor wells: 应用此项 / 保存全部并关闭 always sit below 恢复周期.
	layoutEditorCard()

	if settingsNarrow {
		layoutLookNarrow()
	} else {
		layoutLookWide()
	}
}

func narrowLookHeight() float64 {
	// title + 8 single-column rows + 2 wrapped theme-chip rows + tray + hint line
	return 50 + 8*comfortLookPitch + 2*narrowLookThemeRow + 4 + 36 + 26 + 10
}

func layoutLookWide() {
	lx, ly, lw, lh := cardLook.X, cardLook.Y, cardLook.W, cardLook.H
	titleH := 50.0
	trayH := 36.0
	row0 := ly + titleH
	lookTrayH = trayH
	trayTop := ly + lh - trayH
	lookTrayY = trayTop
	// Five equal bands between the title and the tray: dock/panel, sliders,
	// count/mode, usage/layout, and theme chips. The card is never shorter
	// than comfortLookH, so every band keeps a ≥8 DIP clear gap.
	inner := trayTop - row0 - 6
	band := inner / 5
	if band > 50 {
		band = 50
	}
	ctrlH := comfortLookCtrlH
	if band-ctrlH < comfortRowGap {
		ctrlH = band - comfortRowGap
	}
	pitch := band
	leftX := lx + 14
	rightX := lx + lw*0.5 + 8
	leftCtl := (rightX - 10) - (leftX + 66)
	rightCtl := (lx + lw - 16) - (rightX + 66)
	if leftCtl < 80 {
		leftCtl = 80
	}
	if rightCtl < 80 {
		rightCtl = 80
	}
	segDock = grect{leftX + 66, row0, leftCtl, ctrlH}
	segPanel = grect{rightX + 66, row0, rightCtl, ctrlH}
	sliderScale = grect{leftX + 66, row0 + pitch, math.Min(160, leftCtl), ctrlH}
	sliderFrost = grect{rightX + 66, row0 + pitch, math.Min(168, rightCtl), ctrlH}
	if lw > 628 {
		sliderScale.W = math.Min(leftCtl, 160+(lw-628)*0.2)
		sliderFrost.W = math.Min(rightCtl, 168+(lw-628)*0.2)
	}
	scaleLabel = grect{sliderScale.X + sliderScale.W + 8, sliderScale.Y, 72, ctrlH}
	frostLabel = grect{sliderFrost.X + sliderFrost.W + 8, sliderFrost.Y, 52, ctrlH}
	if scaleLabel.X+scaleLabel.W > rightX-12 {
		scaleLabel.W = math.Max(56, rightX-12-scaleLabel.X)
		sliderScale.W = math.Max(80, scaleLabel.X-8-sliderScale.X)
		scaleLabel.X = sliderScale.X + sliderScale.W + 8
		scaleLabel.W = math.Max(56, rightX-12-scaleLabel.X)
	}
	if frostLabel.X+frostLabel.W > lx+lw-12 {
		frostLabel.W = math.Max(36, lx+lw-12-frostLabel.X)
	}
	stepper = grect{leftX + 66, row0 + pitch*2, 112, ctrlH}
	segDisp = grect{rightX + 66, row0 + pitch*2, rightCtl, ctrlH}
	segUsage = grect{leftX + 66, row0 + pitch*3, leftCtl, ctrlH}
	segView = grect{rightX + 66, row0 + pitch*3, rightCtl, ctrlH}
	lookThemeH = ctrlH
	lookThemeY = row0 + pitch*4
	lookThemePerRow = 5
	if lookThemeY+lookThemeH > trayTop-2 {
		lookThemeY = trayTop - lookThemeH - 2
	}
	lookHint = grect{lx + lw - 308, trayTop, 292, trayH}
	lookHeaderHint = grect{lx + lw - 246, ly + 14, 230, 28}
}

// layoutLookNarrow stacks every appearance row in one column so a narrow
// window wraps instead of overlapping (theme chips wrap 3 + 2, the tray hint
// gets its own line).
func layoutLookNarrow() {
	lx, ly, lw := cardLook.X, cardLook.Y, cardLook.W
	row0 := ly + 50
	p := comfortLookPitch
	h := comfortLookCtrlH
	x := lx + 14 + 66
	ctl := lw - 14 - 66 - 16
	segDock = grect{x, row0, ctl, h}
	segPanel = grect{x, row0 + p, ctl, h}
	sliderScale = grect{x, row0 + 2*p, ctl - 84, h}
	scaleLabel = grect{sliderScale.X + sliderScale.W + 8, sliderScale.Y, 76, h}
	sliderFrost = grect{x, row0 + 3*p, ctl - 84, h}
	frostLabel = grect{sliderFrost.X + sliderFrost.W + 8, sliderFrost.Y, 76, h}
	stepper = grect{x, row0 + 4*p, 112, h}
	segDisp = grect{x, row0 + 5*p, ctl, h}
	segView = grect{x, row0 + 6*p, ctl, h}
	segUsage = grect{x, row0 + 7*p, ctl, h}
	lookThemeY = row0 + 8*p
	lookThemeH = h
	lookThemePerRow = 3
	lookTrayH = 36
	lookTrayY = lookThemeY + 2*narrowLookThemeRow + 4
	lookHint = grect{lx + 14, lookTrayY + lookTrayH + 6, lw - 28, 20}
	lookHeaderHint = grect{} // no room beside the title; the hint line covers it
}

func layoutEditorCard() {
	ex, ey, ew, eh := cardEditor.X, cardEditor.Y, cardEditor.W, cardEditor.H
	in := 16.0
	bottomPad := 16.0
	btnH := 36.0
	cycleH := 36.0
	gapBtn := 12.0 // cycle bottom → action buttons
	saveW, applyW := 134.0, 110.0
	availBtn := ew - in*2
	if applyW+8+saveW > availBtn {
		scale := availBtn / (applyW + 8 + saveW)
		applyW = math.Max(72, applyW*scale)
		saveW = math.Max(88, availBtn-8-applyW)
	}

	wellH := 38.0
	labelH := editorFieldLabelGap
	titleH := 52.0
	gapField := 26.0 // well bottom → next well (label lives in this gap)
	if eh < 340 {
		wellH = 34
		titleH = 46
	}
	minGap := editorFieldLabelGap + 4
	if gapField < minGap {
		gapField = minGap
	}
	// On a short window, shrink chrome and wells so the caption gap never
	// collapses (that is what painted 下次重置时间 across the used wells).
	stackH := func() float64 {
		return titleH + labelH + 3*wellH + 2*gapField + 8 + cycleH + gapBtn + btnH + bottomPad
	}
	if stackH() > eh {
		if bottomPad > 10 {
			bottomPad = 10
		}
		if gapBtn > 8 {
			gapBtn = 8
		}
		if btnH > 28 {
			btnH = 28
		}
		if cycleH > 28 {
			cycleH = 28
		}
		if titleH > 36 {
			titleH = 36
		}
	}
	if stackH() > eh {
		if btnH > 26 {
			btnH = 26
		}
		if cycleH > 26 {
			cycleH = 26
		}
		if bottomPad > 8 {
			bottomPad = 8
		}
		if titleH > 32 {
			titleH = 32
		}
		if wellH > 24 {
			over := stackH() - eh
			d := math.Min(wellH-24, math.Ceil(over/3))
			wellH -= d
		}
	}

	btnY := ey + eh - bottomPad - btnH
	if btnY < ey+120 {
		btnY = ey + 120
	}
	btnSave = grect{ex + ew - in - saveW, btnY, saveW, btnH}
	btnApply = grect{btnSave.X - 8 - applyW, btnY, applyW, btnH}
	if btnApply.X < ex+in {
		btnApply.X = ex + in
		btnApply.W = math.Max(64, btnSave.X-8-btnApply.X)
	}

	cycleY := btnY - gapBtn - cycleH
	cycleW := math.Min(300, ew-in*2-80)
	if cycleW < 160 {
		cycleW = math.Max(120, ew-in*2-70)
	}
	segCycle = grect{ex + ew - in - cycleW, cycleY, cycleW, cycleH}

	// Field stack (name, used/remain, reset) sits above the cycle row.
	// Labels are drawn at well.Y-editorFieldLabelGap; the gap between wells
	// must stay large enough that "已用额度" cannot sit on the name field.
	y1 := ey + titleH + labelH
	need := 3*wellH + 2*gapField
	if y1+need > cycleY-8 {
		y1 = math.Max(ey+titleH, cycleY-8-need)
	}

	modeW := 140.0
	if ew < 330 {
		modeW = 120
	}
	nameW := ew - in*2 - 10 - modeW
	if nameW < 120 {
		nameW = math.Max(90, ew-in*2-10-100)
		modeW = ew - in*2 - 10 - nameW
	}
	wellName = grect{ex + in, y1, nameW, wellH}
	segMode = grect{ex + in + nameW + 10, y1, modeW, wellH}

	y2 := y1 + wellH + gapField
	// Used / remain wells must stay wide enough for the number plus the
	// painted "%" suffix (editRect subtracts 26 + 22). When the editor is
	// narrow, give the pair the full inner width and park 恢复满额 on the
	// label row instead of squeezing the fields.
	inner := ew - in*2
	refillW := 130.0
	pairW := inner - 10 - refillW
	if pairW < 170 {
		refillW = 0
		pairW = inner
	}
	half := (pairW - 10) / 2
	if half < 70 {
		half = math.Max(70, (inner-10)/2)
		pairW = half*2 + 10
		refillW = 0
	}
	wellUsed = grect{ex + in, y2, half, wellH}
	wellRemain = grect{ex + in + half + 10, y2, half, wellH}
	wellBalance = grect{ex + in, y2, pairW, wellH}
	// Stash a narrow-card refill on the label row; settingsRefillRect reads this.
	if refillW <= 0 {
		settingsNarrowRefill = grect{ex + ew - in - 100, y2 - 26, 100, 24}
	} else {
		settingsNarrowRefill = grect{}
	}

	y3 := y2 + wellH + gapField
	if y3+wellH > cycleY-8 {
		// Keep the caption gap. Never pull the reset well up onto used/remain.
		y3 = y2 + wellH + gapField
	}
	wellReset = grect{ex + in, y3, ew - in*2, wellH}
}

func init() {
	applySettingsLayout(settingsClientW, settingsClientH)
}

// settingsRefillRect is the 一键满额 button, tied to the used/remain row.
func settingsRefillRect() grect {
	if settingsNarrowRefill.W > 0 {
		return settingsNarrowRefill
	}
	return grect{wellBalance.X + wellBalance.W + 10, wellBalance.Y, cardEditor.X + cardEditor.W - 16 - (wellBalance.X + wellBalance.W + 10), wellBalance.H}
}

// settingsLayoutSig fingerprints card and field geometry so a cached
// settings backdrop is rebuilt when the reflow changes, even if the
// window size and DPI stayed the same.
func settingsLayoutSig() uint64 {
	var h uint64 = 14695981039346656037
	mix := func(v float64) {
		u := uint64(int64(v * 64))
		h ^= u
		h *= 1099511628211
	}
	for _, r := range []grect{cardModels, cardEditor, cardLook, wellName, wellUsed, wellRemain, wellReset, segCycle, btnApply, btnSave, segDock, segPanel, sliderScale, sliderFrost, stepper, segDisp, segView, segUsage} {
		mix(r.X)
		mix(r.Y)
		mix(r.W)
		mix(r.H)
	}
	mix(headerH)
	mix(settingsLayoutW)
	mix(settingsLayoutH)
	mix(lookThemeY)
	mix(lookThemeH)
	mix(lookTrayH)
	mix(lookTrayY)
	mix(float64(lookThemePerRow))
	mix(cardModels.H)
	return h
}
