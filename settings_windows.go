//go:build windows

package main

// Win32 host for the owner-drawn settings window (settings_ui.go).

import (
	"math"
	"time"
	"unsafe"
)

var (
	pAdjustWindowRectEx = u32.NewProc("AdjustWindowRectEx")
	pSetCursor          = u32.NewProc("SetCursor")
	pSetFocus           = u32.NewProc("SetFocus")
	pSetBkColor         = g32.NewProc("SetBkColor")
	pScreenToClient     = u32.NewProc("ScreenToClient")
	pIsZoomed           = u32.NewProc("IsZoomed")
)

const (
	WM_SETCURSOR      = 0x0020
	WM_NCHITTEST      = 0x0084
	HTCAPTION         = 2
	SWP_NOMOVE_EX     = 0x0002
	WM_MOUSEWHEEL     = 0x020A
	WM_CTLCOLOREDIT   = 0x0133
	WM_CTLCOLORSTATIC = 0x0138
	WM_SIZE           = 0x0005
	WM_GETMINMAXINFO  = 0x0024
	WM_ENTERSIZEMOVE  = 0x0231
	WM_EXITSIZEMOVE   = 0x0232
	SIZE_RESTORED     = 0
	SIZE_MINIMIZED    = 1
	SIZE_MAXIMIZED    = 2
	WS_CLIPCHILDREN   = 0x02000000
	WS_THICKFRAME     = 0x00040000
	WS_MAXIMIZEBOX    = 0x00010000
	EN_SETFOCUS       = 0x0100
	EN_KILLFOCUS      = 0x0200
	WM_NCCALCSIZE     = 0x0083
	HTLEFT            = 10
	HTRIGHT           = 11
	HTTOP             = 12
	HTTOPLEFT         = 13
	HTTOPRIGHT        = 14
	HTBOTTOM          = 15
	HTBOTTOMLEFT      = 16
	HTBOTTOMRIGHT     = 17
	SW_MAXIMIZE       = 3
	SW_RESTORE        = 9
	DWMWCP_ROUND      = 2
)

func settingsStyle() uint32 {
	// Frameless custom chrome: no system title bar. WS_THICKFRAME still
	// lets WM_NCHITTEST size codes resize the window.
	return uint32(WS_POPUP | WS_SYSMENU | WS_MINIMIZEBOX | WS_MAXIMIZEBOX | WS_THICKFRAME | WS_CLIPCHILDREN)
}

func settingsExStyle() uint32 { return uint32(WS_EX_APPWINDOW | WS_EX_TOPMOST) }

type minMaxInfo struct {
	Reserved, MaxSize, MaxPos, MinTrack, MaxTrack point
}

var (
	sv                settingsView
	svPendingSel      = -1
	svSliderDrag      swID
	svLastCount       = defaultVisibleCount
	svTracking        bool
	svBase            *gcanvas
	svBaseScale       float64
	svDC, svBitmap    uintptr
	svOldBitmap       uintptr
	svBits            unsafe.Pointer
	svW, svH          int
	svWellBrush       uintptr
	svEditFont        uintptr
	svEditFontDPI     float64
	svEnterOuterW     int32
	svEnterOuterH     int32
	svOpening         bool
	svLayoutBusy      bool
	svInSizeMove      bool
	svLayoutDirty     bool
	svLayoutTimer     bool
	svLastLayoutAt    time.Time
	svEditsAtW        int
	svEditsAtH        int
	svPainting        bool
	svPaintAgain      bool
	svPlaceAfterPaint bool
	svBaseSig         uint64
	svFrame           settingsFrameCache
	svScrollHover     bool
	svScrollDrag      bool
	svScrollDragOff   float64
)

func displayModeIndex() int {
	switch modeFromFlags(safeMode, preferNative) {
	case modeFrosted:
		return 1
	case modeLive:
		return 2
	}
	return 0
}

func initSettingsView() {
	sv = settingsView{Selected: -1, CycleEnabled: true, RefillEnabled: true}
	sv.DockSize = int(sizeIndex(cfg.DockSize))
	sv.PanelPreset = int(panelPresetIndex(cfg.PanelSize, cfg.PanelScale))
	sv.PanelScale = cfg.PanelScale
	sv.Frost = cfg.FrostedTransmission
	sv.VisibleCount = normalizeVisibleCount(cfg.VisibleCount)
	if sv.VisibleCount != allVisibleCount {
		svLastCount = sv.VisibleCount
	}
	sv.DisplayMode = displayModeIndex()
	sv.CloseToTray = cfg.CloseToTray
	if normalizeUsageMetric(cfg.UsageMetric) == usageRemain {
		sv.UsageMetric = 1
	} else {
		sv.UsageMetric = 0
	}
	if normalizeViewMode(cfg.ViewMode) == viewCompact {
		sv.ViewMode = 1
	} else {
		sv.ViewMode = 0
	}
	key := normalizeTheme(cfg.Theme)
	sv.Theme = 0
	for i, th := range themeCatalog {
		if th.Key == key {
			sv.Theme = i
			break
		}
	}
	sv.Hover, sv.Pressed = swNone, swNone
	svPendingSel = -1
	svSliderDrag = swNone
}

func softEdit(id int, r grect) uintptr {
	sc := settingsLayoutScale()
	ox, oy := settingsContentOrigin()
	ew := int32(math.Round(r.W * sc))
	eh := int32(math.Round(r.H * sc))
	if ew < 1 {
		ew = 1
	}
	if eh < 1 {
		eh = 1
	}
	h := makeWindow(0, "EDIT", "", WS_CHILD|WS_VISIBLE|WS_TABSTOP|ES_AUTOHSCROLL,
		int32(math.Round(float64(ox)+r.X*sc)), int32(math.Round(float64(oy)+r.Y*sc)),
		ew, eh, settings, id)
	if h == 0 {
		logApp("softEdit: CreateWindow failed")
		return 0
	}
	ensureSettingsEditFont(sc)
	send(h, WM_SETFONT, svEditFont, 1)
	send(h, EM_SETLIMITTEXT, 256, 0)
	ctl[id] = h
	// Theme before subclass so SetWindowTheme's WM_THEMECHANGED hits the
	// default EDIT proc, not our hook. hook + apply again is still guarded.
	applyEditChrome(h)
	hookEdit(h)
	applyEditChrome(h)
	return h
}

func ensureSettingsEditFont(sc float64) {
	if svEditFont != 0 && svEditFontDPI == sc {
		return
	}
	if svEditFont != 0 {
		call(pDeleteObject, svEditFont)
		svEditFont = 0
	}
	svEditFont = call(pCreateFont, uintptr(-int32(math.Round(14*sc))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 6, 0, uintptr(unsafe.Pointer(utf("Microsoft YaHei UI"))))
	svEditFontDPI = sc
}

// buildSettings creates the native inputs; everything else is owner-drawn.
func buildSettings() {
	ctl = make(map[int]uintptr)
	initSettingsView()
	softEdit(IDC_NAME, editRect(wellName, 0))
	softEdit(IDC_USED, editRect(wellUsed, 22))
	softEdit(IDC_REMAINING, editRect(wellRemain, 22))
	softEdit(IDC_BALANCE, editRect(wellBalance, 22))
	softEdit(IDC_RESET, editRect(wellReset, 0))
	applySettingsCaptionTheme()
	colorSettingsEdits()
}

func settingsInvalidate() {
	if settings != 0 {
		call(pInvalidateRect, settings, 0, 0)
	}
}

func disposeSettingsSurface() {
	if svDC != 0 {
		if svOldBitmap != 0 {
			call(pSelectObject, svDC, svOldBitmap)
		}
		if svBitmap != 0 {
			call(pDeleteObject, svBitmap)
		}
		call(pDeleteDC, svDC)
	}
	svDC, svBitmap, svOldBitmap, svBits, svW, svH = 0, 0, 0, nil, 0, 0
	svBase, svBaseSig = nil, 0
}

func ensureSettingsSurface(w, h int) bool {
	if svDC != 0 && svW == w && svH == h {
		return true
	}
	disposeSettingsSurface()
	screen := call(pGetDC, 0)
	dc := call(pCreateCompatibleDC, screen)
	call(pReleaseDC, 0, screen)
	if dc == 0 {
		return false
	}
	desc := dibInfo{Header: dibHeader{Size: uint32(unsafe.Sizeof(dibHeader{})), Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}}
	var px unsafe.Pointer
	bmp := call(pCreateDIBSection, dc, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&px)), 0, 0)
	if bmp == 0 || px == nil {
		call(pDeleteDC, dc)
		return false
	}
	svDC, svBitmap, svBits, svW, svH = dc, bmp, px, w, h
	svOldBitmap = call(pSelectObject, dc, bmp)
	return true
}

func softSettingsPaint(hwnd uintptr) {
	if svPainting {
		// Nested WM_PAINT (e.g. SetWindowPos of EDITs) must not BeginPaint
		// again; that is a known way to leave two frames composited.
		svPaintAgain = true
		return
	}
	svPainting = true
	var ps paintStruct
	dc := call(pBeginPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
	defer func() {
		if rec := recover(); rec != nil {
			logPanic("softSettingsPaint", rec)
		}
		if dc != 0 {
			call(pEndPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
		}
		place := svPlaceAfterPaint
		svPlaceAfterPaint = false
		svPainting = false
		if place {
			placeSettingsEdits(false)
		}
		if svPaintAgain {
			svPaintAgain = false
			settingsInvalidate()
		}
	}()
	var rr rect
	call(pGetClientRect, hwnd, uintptr(unsafe.Pointer(&rr)))
	w, h := int(rr.R-rr.L), int(rr.B-rr.T)
	if w <= 0 || h <= 0 {
		return
	}
	svClientW, svClientH = w, h
	applyLiveSettingsLayout()
	// Moving native EDITs during BeginPaint can re-enter WM_PAINT and
	// clip against stale child rects. Defer that until EndPaint.
	if svEditsAtW != w || svEditsAtH != h {
		svPlaceAfterPaint = true
	}
	if !ensureSettingsSurface(w, h) {
		return
	}
	bits := dibBytes(svBits, w, h)
	c := wrapCanvas(bits, w, h)
	if c == nil {
		return
	}
	gdiFlush()
	sc := settingsLayoutScale()
	if sc < 0.1 {
		sc = 0.1
	}
	if svBase == nil {
		svFrame.Reset() // svBase=nil is the long-standing "drop the backdrop" signal
	}
	sv.Items = settingsListItems()
	// Comfortable layout + vertical scroll: the body is rendered at its full
	// content height and shown below the fixed title bar (settings_scroll.go).
	tx := svFrame.Render(c, &sv, sc, svScrollHover || svScrollDrag)
	svBase = svFrame.Base
	// Pixel writes via c.Pix must be visible to GDI before transparent text.
	gdiResyncDIB(svDC, svBitmap, svOldBitmap)
	drawTextOps(svDC, tx)
	gdiFlush()
	call(pBitBlt, dc, 0, 0, uintptr(w), uintptr(h), svDC, 0, 0, SRCCOPY)
}

// forceSettingsFullRepaint drops cached frames and paints one complete
// settings frame. Used after 应用此项 so leftover glyphs cannot linger.
func forceSettingsFullRepaint() {
	svBase = nil
	svBaseSig = 0
	svEditsAtW, svEditsAtH = 0, 0
	if settings == 0 {
		return
	}
	var rr rect
	if call(pGetClientRect, settings, uintptr(unsafe.Pointer(&rr))) != 0 {
		cw, ch := int(rr.R-rr.L), int(rr.B-rr.T)
		if cw > 0 && ch > 0 {
			svClientW, svClientH = cw, ch
		}
	}
	applyLiveSettingsLayout()
	if !svPainting {
		placeSettingsEdits(false)
	} else {
		svPlaceAfterPaint = true
	}
	call(pInvalidateRect, settings, 0, 1)
	if !svPainting {
		call(pUpdateWindow, settings)
	}
}

// lpClientPoint converts lParam to client DIP (no scroll).
func lpClientPoint(lp uintptr) (float64, float64) {
	sc := settingsLayoutScale()
	if sc <= 0 {
		sc = 1
	}
	ox, oy := settingsContentOrigin()
	return (float64(int16(uint16(lp))) - float64(ox)) / sc, (float64(int16(uint16(lp>>16))) - float64(oy)) / sc
}

// lpPoint converts lParam to content DIP (body rows shifted by the scroll;
// the custom title bar is fixed).
func lpPoint(lp uintptr) (float64, float64) {
	return settingsClientToContent(lpClientPoint(lp))
}

// applySettingsScroll moves the body; EDITs follow outside BeginPaint.
func applySettingsScroll(d float64) {
	if !scrollSettingsBy(d) {
		return
	}
	afterSettingsScroll()
}

func afterSettingsScroll() {
	if svPainting {
		svPlaceAfterPaint = true
	} else {
		placeSettingsEdits(false)
	}
	settingsInvalidate()
}

func settingsCommand(id, notif int) {
	if settings == 0 {
		return
	}
	settingsProc(settings, WM_COMMAND, uintptr(id)|uintptr(notif)<<16, 0)
	settingsInvalidate()
}

func applyPanelSliderValue(pos int) {
	pos = normalizedPanelScale(pos, cfg.PanelSize)
	if pos == cfg.PanelScale {
		return
	}
	cfg.PanelScale = pos
	if preset, ok := panelPresetForScale(pos); ok {
		cfg.PanelSize = preset
	}
	sv.PanelScale = pos
	sv.PanelPreset = int(panelPresetIndex(cfg.PanelSize, pos))
	sliderDirty = true
	if time.Since(sliderAppliedAt) >= 85*time.Millisecond {
		call(pKillTimer, settings, TIMER_SLIDER_APPLY)
		sliderDirty = false
		sliderAppliedAt = time.Now()
		applyWindowSizes()
	} else {
		call(pSetTimer, settings, TIMER_SLIDER_APPLY, 90, 0)
	}
}

func applyFrostSliderValue(pos int) {
	pos = normalizeFrostedTransmission(pos)
	if pos == cfg.FrostedTransmission {
		return
	}
	cfg.FrostedTransmission = pos
	sv.Frost = pos
	saveConfig()
	if frostedActive && frostRetint() {
		presentLayered(preview, true)
	} else if !frostedActive && !liveRequested && preview != 0 {
		// Stable mode: 透光强度 sets the liquid-glass pane opacity over the
		// OS-blurred desktop (0% = opaque, OS blur off).
		previewSurface.valid = false
		presentLayered(preview, true)
	}
}

func sliderDragTo(id swID, x float64) {
	if id == swScaleSlider {
		applyPanelSliderValue(sliderValueAt(sliderScale, x, minPanelScale, maxPanelScale))
	} else if id == swFrostSlider {
		applyFrostSliderValue(sliderValueAt(sliderFrost, x, 0, 100))
	}
	settingsInvalidate()
}

func activateSettingsWidget(id swID, row int) {
	switch {
	case id == swListRow:
		if row != sv.Selected && row >= 0 && row < len(draft) {
			svPendingSel = row
			settingsCommand(IDC_LIST, LBN_SELCHANGE)
		}
	case id == swAdd:
		settingsCommand(IDC_ADD, 0)
	case id == swDelete:
		settingsCommand(IDC_DELETE, 0)
	case id == swRefill:
		settingsCommand(IDC_REFILL, 0)
	case id == swApply:
		settingsCommand(IDC_APPLY, 0)
	case id == swSave:
		settingsCommand(IDC_SAVE, 0)
	case id == swModeQuota || id == swModeMoney:
		money := id == swModeMoney
		if money != sv.Money {
			sv.Money = money
			settingsCommand(IDC_DISPLAY_MODE, LBN_SELCHANGE)
		}
	case id >= swCycle0 && id <= swCycle3:
		sv.Cycle = int(id - swCycle0)
	case id >= swDock0 && id <= swDock3:
		sv.DockSize = int(id - swDock0)
		settingsCommand(IDC_DOCK_SIZE, LBN_SELCHANGE)
	case id >= swPanel0 && id <= swPanel3:
		sv.PanelPreset = int(id - swPanel0)
		settingsCommand(IDC_PANEL_SIZE, LBN_SELCHANGE)
	case id == swCountMinus || id == swCountPlus:
		n := sv.VisibleCount
		if id == swCountMinus {
			n--
		} else {
			n++
		}
		if n >= 1 && n <= maxSelectableCount {
			sv.VisibleCount, svLastCount = n, n
			settingsCommand(IDC_VISIBLE_COUNT, LBN_SELCHANGE)
		}
	case id == swCountAll:
		if sv.VisibleCount == allVisibleCount {
			sv.VisibleCount = svLastCount
		} else {
			sv.VisibleCount = allVisibleCount
		}
		settingsCommand(IDC_VISIBLE_COUNT, LBN_SELCHANGE)
	case id >= swDisp0 && id <= swDisp2:
		next := []displayMode{modeStable, modeFrosted, modeLive}[id-swDisp0]
		if int(id-swDisp0) == sv.DisplayMode {
			return
		}
		r := call(pMessageBox, settings, uintptr(unsafe.Pointer(utf("切换显示模式需要重新启动悬浮窗。\n当前编辑会先保存，是否继续？"))), uintptr(unsafe.Pointer(utf("切换显示模式"))), 0x24) // MB_YESNO|MB_ICONQUESTION
		if r != 6 {                                                                                                                                      // IDYES
			return
		}
		if !saveSelected() {
			return
		}
		cfg.Models = copyModels(draft)
		saveConfig()
		restartMode(next)
	case id == swTray:
		sv.CloseToTray = !sv.CloseToTray
		cfg.CloseToTray = sv.CloseToTray
		saveConfig()
		setCloseToTray(cfg.CloseToTray)
	case id == swMoveUp || id == swMoveDown || id == swMoveTop || id == swMoveBottom:
		from := sv.Selected
		to := from
		switch id {
		case swMoveUp:
			to = from - 1
		case swMoveDown:
			to = from + 1
		case swMoveTop:
			to = 0
		case swMoveBottom:
			to = len(draft) - 1
		}
		if sel, ok := reorderDraft(from, to); ok {
			sv.Selected = sel
			selected = sel
			sv.Items = settingsListItems()
			sv.ensureListVisible(sel)
			saveConfig()
			refreshChrome()
		}
	case id == swViewFull || id == swViewCompact:
		mode := viewFull
		if id == swViewCompact {
			mode = viewCompact
		}
		sv.ViewMode = int(id - swViewFull)
		applyViewMode(mode)
	case id == swUsageUsed || id == swUsageRemain:
		metric := usageUsed
		if id == swUsageRemain {
			metric = usageRemain
		}
		sv.UsageMetric = int(id - swUsageUsed)
		applyUsageMetricLive(metric)
	case id == swClose:
		call(pDestroyWindow, settings)
		return
	case id == swMaximize:
		toggleSettingsMaximize()
		return
	case id >= swTheme0 && id <= swTheme4:
		idx := int(id - swTheme0)
		if idx >= 0 && idx < len(themeCatalog) {
			sv.Theme = idx
			applyThemeLive(themeCatalog[idx].Key)
		}
	}
	settingsInvalidate()
}

func relayoutSettingsWindow() {
	if settings == 0 {
		return
	}
	if svLayoutBusy {
		return
	}
	svLayoutBusy = true
	defer func() {
		svLayoutBusy = false
		if rec := recover(); rec != nil {
			logPanic("relayoutSettingsWindow", rec)
		}
	}()
	var rr rect
	if call(pGetClientRect, settings, uintptr(unsafe.Pointer(&rr))) != 0 {
		cw, ch := int(rr.R-rr.L), int(rr.B-rr.T)
		if cw > 0 && ch > 0 {
			svClientW, svClientH = cw, ch
		}
	}
	applyLiveSettingsLayout()
	svBase = nil
	placeSettingsEdits(false)
	svLayoutDirty = false
	svLastLayoutAt = time.Now()
	settingsInvalidate()
}

// placeSettingsEdits moves native EDIT HWNDs onto the current DIP wells.
// They stay visible; restyle (SetWindowTheme) is only done when the font
// scale changes, not on every live-resize tick.
func placeSettingsEdits(restyle bool) {
	if settings == 0 {
		return
	}
	sc := settingsLayoutScale()
	if sc < 0.1 {
		sc = 0.1
	}
	ox, oy := settingsContentOrigin()
	fontChanged := svEditFont == 0 || svEditFontDPI != sc
	ensureSettingsEditFont(sc)
	if fontChanged {
		restyle = true
	}
	place := func(id int, well grect, suffix float64) {
		h := ctl[id]
		if h == 0 {
			return
		}
		// Content → client: shifted by the body scroll; clipped at the fixed
		// title bar and the client bottom (hidden when fully out of view).
		er, v0, v1, ok := settingsEditClientRect(well, suffix)
		svEditInView[id] = ok
		px := int32(math.Round(float64(ox) + er.X*sc))
		py := int32(math.Round(float64(oy) + er.Y*sc))
		pw := int32(math.Round(er.W * sc))
		ph := int32(math.Round(er.H * sc))
		call(pSetWindowPos, h, 0, uintptr(px), uintptr(py), uintptr(pw), uintptr(ph),
			SWP_NOZORDER|SWP_NOACTIVATE|SWP_NOCOPYBITS)
		clipped := ok && (v0 > 0.01 || v1 < er.H-0.01)
		if clipped {
			r0 := int32(math.Floor(v0 * sc))
			r1 := int32(math.Ceil(v1 * sc))
			if rgn := call(pCreateRectRgn, 0, uintptr(r0), uintptr(pw), uintptr(r1)); rgn != 0 {
				// The system owns rgn after a successful SetWindowRgn.
				if call(pSetWindowRgn, h, rgn, 1) == 0 {
					call(pDeleteObject, rgn)
				}
				svEditClipped[id] = true
			}
		} else if svEditClipped[id] {
			call(pSetWindowRgn, h, 0, 1)
			svEditClipped[id] = false
		}
		if restyle {
			send(h, WM_SETFONT, svEditFont, 1)
			applyEditChrome(h)
		} else if svEditFont != 0 {
			send(h, WM_SETFONT, svEditFont, 0)
		}
	}
	place(IDC_NAME, wellName, 0)
	place(IDC_USED, wellUsed, 22)
	place(IDC_REMAINING, wellRemain, 22)
	place(IDC_BALANCE, wellBalance, 22)
	place(IDC_RESET, wellReset, 0)
	svEditsAtW, svEditsAtH = svClientW, svClientH
	// Keep quota vs money visibility in sync, but do not hide everything
	// and do not invalidate (the caller or WM_PAINT already paints).
	syncEditorEditVisibility()
}

func syncEditorEditVisibility() {
	if settings == 0 {
		return
	}
	isMoney := editorMode() == displayMoney
	show := func(id int, on bool) {
		h := ctl[id]
		if h == 0 {
			return
		}
		cmd := uintptr(SW_HIDE)
		if on {
			cmd = SW_SHOW
		}
		call(pShowWindow, h, cmd)
	}
	show(IDC_NAME, editInView(IDC_NAME))
	show(IDC_RESET, editInView(IDC_RESET))
	show(IDC_USED, !isMoney && editInView(IDC_USED))
	show(IDC_REMAINING, !isMoney && editInView(IDC_REMAINING))
	show(IDC_BALANCE, isMoney && editInView(IDC_BALANCE))
}

// editInView reports whether the EDIT's well is (partly) inside the scrolled
// body. Unknown (never placed) counts as visible.
func editInView(id int) bool {
	v, ok := svEditInView[id]
	return !ok || v
}

var (
	svEditInView   = map[int]bool{}
	svEditClipped  = map[int]bool{}
	pCreateRectRgn = g32.NewProc("CreateRectRgn")
)

const SWP_NOCOPYBITS = 0x0100

func rememberSettingsOuterSize() {
	if settings == 0 {
		return
	}
	var wr rect
	if call(pGetWindowRect, settings, uintptr(unsafe.Pointer(&wr))) != 0 {
		svEnterOuterW, svEnterOuterH = wr.R-wr.L, wr.B-wr.T
	}
}

func persistSettingsSize() {
	if settings == 0 {
		return
	}
	var wr rect
	if call(pGetWindowRect, settings, uintptr(unsafe.Pointer(&wr))) == 0 {
		return
	}
	// Skip persist while maximised: keep the last restored DIP size.
	if call(pIsZoomed, settings) != 0 {
		return
	}
	// Moving the window also sends WM_EXITSIZEMOVE; only persist a real resize
	// so an auto-fit at 250% DPI is not written back as a tiny DIP size.
	if svEnterOuterW != 0 && wr.R-wr.L == svEnterOuterW && wr.B-wr.T == svEnterOuterH {
		return
	}
	d := dip()
	if d <= 0 {
		d = 1
	}
	cw, ch := svClientW, svClientH
	if cw <= 0 || ch <= 0 {
		var cr rect
		if call(pGetClientRect, settings, uintptr(unsafe.Pointer(&cr))) != 0 {
			cw, ch = int(cr.R-cr.L), int(cr.B-cr.T)
		}
	}
	if cw <= 0 || ch <= 0 {
		return
	}
	w, h := normalizeSettingsClient(int(math.Round(float64(cw)/d)), int(math.Round(float64(ch)/d)))
	if cfg.SettingsW == w && cfg.SettingsH == h {
		return
	}
	cfg.SettingsW, cfg.SettingsH = w, h
	saveConfig()
}

func settingsMinMax(lp uintptr) {
	if lp == 0 {
		return
	}
	info := (*minMaxInfo)(*(*unsafe.Pointer)(unsafe.Pointer(&lp)))
	minW, minH := settingsWindowSizeForClient(minSettingsClientW, minSettingsClientH)
	screen := activeMonitorRect()
	if screen.R > screen.L && screen.B > screen.T {
		sw, sh := screen.R-screen.L, screen.B-screen.T
		info.MaxTrack = point{sw, sh}
		if minW > sw {
			minW = sw
		}
		if minH > sh {
			minH = sh
		}
	}
	info.MinTrack = point{minW, minH}
}

func clampSettingsOuter(w, h int32) (int32, int32) {
	screen := activeMonitorRect()
	return clampOuterToWork(w, h, screen.R-screen.L, screen.B-screen.T)
}

func onSettingsSize(wp uintptr) {
	if wp == SIZE_MINIMIZED {
		return
	}
	if settings != 0 {
		var rr rect
		if call(pGetClientRect, settings, uintptr(unsafe.Pointer(&rr))) != 0 {
			cw, ch := int(rr.R-rr.L), int(rr.B-rr.T)
			if cw > 0 && ch > 0 {
				svClientW, svClientH = cw, ch
			}
		}
		sv.Maximized = wp == SIZE_MAXIMIZED
	}
	if svOpening {
		return
	}
	if svInSizeMove {
		// True layout at the new size (never a stretched bitmap). Throttle
		// the expensive raster to ~one frame / 16ms; WM_PAINT still lays
		// out at the current client size if a paint arrives sooner.
		scheduleSettingsLiveLayout()
		return
	}
	relayoutSettingsWindow()
}

// softSettingsMouse handles owner-drawn widget input. Returns true if handled.
func softSettingsMouse(hwnd uintptr, m uint32, wp, lp uintptr) (uintptr, bool) {
	switch m {
	case WM_MOUSEMOVE:
		x, y := lpPoint(lp)
		if !svTracking {
			tm := trackMouse{Size: uint32(unsafe.Sizeof(trackMouse{})), Flags: TME_LEAVE, Hwnd: hwnd}
			call(pTrackMouseEvent, uintptr(unsafe.Pointer(&tm)))
			svTracking = true
		}
		if svScrollDrag {
			_, cy := lpClientPoint(lp)
			if d := settingsScrollFromThumb(cy-svScrollDragOff) - settingsScroll; math.Abs(d) > 0.01 {
				applySettingsScroll(d)
			}
			return 0, true
		}
		if svSliderDrag != swNone {
			sliderDragTo(svSliderDrag, x)
			return 0, true
		}
		cx, cy := lpClientPoint(lp)
		if hv := settingsScrollbarHit(cx, cy); hv != svScrollHover {
			svScrollHover = hv
			settingsInvalidate()
		}
		id, row := settingsHit(&sv, x, y)
		if id != sv.Hover || row != sv.HoverRow {
			sv.Hover, sv.HoverRow = id, row
			settingsInvalidate()
		}
		return 0, true
	case WM_MOUSELEAVE:
		svTracking = false
		if svScrollHover && !svScrollDrag {
			svScrollHover = false
			settingsInvalidate()
		}
		if sv.Hover != swNone && svSliderDrag == swNone {
			sv.Hover, sv.HoverRow = swNone, -1
			settingsInvalidate()
		}
		return 0, true
	case WM_LBUTTONDOWN:
		x, y := lpPoint(lp)
		call(pSetFocus, hwnd)
		if cx, cy := lpClientPoint(lp); settingsScrollbarHit(cx, cy) {
			// Grab the thumb where it was clicked; a track click jumps there.
			_, thumb, _ := settingsScrollbarRect()
			svScrollDragOff = 0
			if thumb.contains(thumb.X+1, cy) {
				svScrollDragOff = cy - thumb.cy()
			} else {
				applySettingsScroll(settingsScrollFromThumb(cy) - settingsScroll)
			}
			svScrollDrag = true
			call(pSetCapture, hwnd)
			settingsInvalidate()
			return 0, true
		}
		id, row := settingsHit(&sv, x, y)
		if id == swNone || id == swListWell || !sv.widgetEnabled(id) {
			return 0, true
		}
		sv.Pressed, sv.PressedRow = id, row
		call(pSetCapture, hwnd)
		if id == swScaleSlider || id == swFrostSlider {
			svSliderDrag = id
			sliderDragTo(id, x)
		}
		settingsInvalidate()
		return 0, true
	case WM_LBUTTONUP:
		x, y := lpPoint(lp)
		call(pReleaseCapture)
		if svScrollDrag {
			svScrollDrag = false
			settingsInvalidate()
			return 0, true
		}
		pressed, prow := sv.Pressed, sv.PressedRow
		sv.Pressed = swNone
		if svSliderDrag != swNone {
			svSliderDrag = swNone
			settingsInvalidate()
			return 0, true
		}
		id, row := settingsHit(&sv, x, y)
		if pressed != swNone && id == pressed && row == prow && sv.widgetEnabled(id) {
			activateSettingsWidget(id, row)
		}
		settingsInvalidate()
		return 0, true
	case WM_MOUSEWHEEL:
		delta := float64(int16(uint16(wp >> 16)))
		var pt point
		call(pGetCursorPos, uintptr(unsafe.Pointer(&pt)))
		call(pScreenToClient, hwnd, uintptr(unsafe.Pointer(&pt)))
		sc := settingsLayoutScale()
		if sc <= 0 {
			sc = 1
		}
		ox, oy := settingsContentOrigin()
		clx, cly := (float64(pt.X)-float64(ox))/sc, (float64(pt.Y)-float64(oy))/sc
		x, y := settingsClientToContent(clx, cly)
		listMax := listMaxScroll(len(draft))
		listCan := listMax > 0 && ((delta > 0 && sv.ListScroll > 0) || (delta < 0 && sv.ListScroll < listMax))
		switch {
		case listWell.contains(x, y) && listCan:
			sv.ListScroll = math.Max(0, math.Min(listMax, sv.ListScroll-delta/120*listRowH))
			id, row := settingsHit(&sv, x, y)
			sv.Hover, sv.HoverRow = id, row
		case sliderScale.contains(x, y):
			applyPanelSliderValue(cfg.PanelScale + int(delta/120))
		case sliderFrost.contains(x, y):
			applyFrostSliderValue(cfg.FrostedTransmission + int(delta/120))
		default:
			// Everything else (and a list already at its end) scrolls the body.
			if settingsScrollable() {
				applySettingsScroll(-delta / 120 * 56)
				hx, hy := settingsClientToContent(clx, cly) // hover follows the content under the pointer
				id, row := settingsHit(&sv, hx, hy)
				sv.Hover, sv.HoverRow = id, row
			}
		}
		settingsInvalidate()
		return 0, true
	case WM_NCHITTEST:
		var pt point
		pt.X, pt.Y = int32(int16(uint16(lp))), int32(int16(uint16(lp>>16)))
		call(pScreenToClient, hwnd, uintptr(unsafe.Pointer(&pt)))
		var cr rect
		call(pGetClientRect, hwnd, uintptr(unsafe.Pointer(&cr)))
		if ht := settingsResizeHit(int(pt.X), int(pt.Y), int(cr.R-cr.L), int(cr.B-cr.T)); ht != 0 {
			return ht, true
		}
		applyLiveSettingsLayout()
		sc := settingsLayoutScale()
		if sc <= 0 {
			sc = 1
		}
		x, y := float64(pt.X)/sc, float64(pt.Y)/sc
		if settingsHeaderRect().contains(x, y) {
			id, _ := settingsHit(&sv, x, y)
			if id == swClose || id == swMaximize {
				return 0, false
			}
			if id == swNone {
				return HTCAPTION, true
			}
		}
	case WM_SETCURSOR:
		if uint16(lp) == 1 { // HTCLIENT
			var pt point
			call(pGetCursorPos, uintptr(unsafe.Pointer(&pt)))
			call(pScreenToClient, hwnd, uintptr(unsafe.Pointer(&pt)))
			sc2 := settingsLayoutScale()
			if sc2 <= 0 {
				sc2 = 1
			}
			ox2, oy2 := settingsContentOrigin()
			hx, hy := settingsClientToContent((float64(pt.X)-float64(ox2))/sc2, (float64(pt.Y)-float64(oy2))/sc2)
			id, _ := settingsHit(&sv, hx, hy)
			if id != swNone && id != swListWell && sv.widgetEnabled(id) {
				call(pSetCursor, call(pLoadCursor, 0, 32649)) // IDC_HAND
				return 1, true
			}
		}
	case WM_CTLCOLOREDIT, WM_CTLCOLORSTATIC:
		br := editWellBrush()
		ink := editInk()
		call(pSetTextColor, wp, cr(uint32(ink.R+0.5), uint32(ink.G+0.5), uint32(ink.B+0.5)))
		call(pSetBkColor, wp, rgb(editWellRGB()))
		if pSetBkMode != nil {
			call(pSetBkMode, wp, OPAQUE_BK)
		}
		return br, true
	}
	return 0, false
}

// settingsWindowSize returns the outer size for the persisted (or default) client.
func settingsWindowSize(style, ex uint32) (int32, int32) {
	cw, ch := settingsClientDIPs()
	return settingsWindowSizeForClient(cw, ch)
}

func settingsWindowSizeForClient(cw, ch int) (int32, int32) {
	// Frameless: WM_NCCALCSIZE makes the client equal the window.
	w := int32(math.Round(float64(cw) * dip()))
	h := int32(math.Round(float64(ch) * dip()))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return w, h
}

func settingsResizeHit(px, py, cw, ch int) uintptr {
	b := int(math.Round(8 * dip()))
	if b < 6 {
		b = 6
	}
	if cw < 1 || ch < 1 {
		return 0
	}
	left, right := px < b, px >= cw-b
	top, bot := py < b, py >= ch-b
	switch {
	case top && left:
		return HTTOPLEFT
	case top && right:
		return HTTOPRIGHT
	case bot && left:
		return HTBOTTOMLEFT
	case bot && right:
		return HTBOTTOMRIGHT
	case left:
		return HTLEFT
	case right:
		return HTRIGHT
	case top:
		return HTTOP
	case bot:
		return HTBOTTOM
	}
	return 0
}

func showSettingsEdits(show bool) {
	cmd := uintptr(SW_HIDE)
	if show {
		cmd = SW_SHOW
	}
	for _, id := range settingsEditIDs {
		if h := ctl[id]; h != 0 {
			c := cmd
			if show && !editInView(id) {
				c = SW_HIDE
			}
			call(pShowWindow, h, c)
		}
	}
	// Quota vs money visibility is owned by showEditorMode; re-apply after
	// a blanket show so the unused well does not come back.
	if show {
		showEditorMode()
		syncEditorEditVisibility()
	}
}

func scheduleSettingsLiveLayout() {
	svLayoutDirty = true
	if !svLastLayoutAt.IsZero() && time.Since(svLastLayoutAt) < 16*time.Millisecond {
		if settings != 0 && !svLayoutTimer {
			svLayoutTimer = true
			call(pSetTimer, settings, TIMER_SETTINGS_LAYOUT, 16, 0)
		}
		settingsInvalidate()
		return
	}
	relayoutSettingsWindow()
}

func onSettingsLayoutTimer() {
	if settings != 0 {
		call(pKillTimer, settings, TIMER_SETTINGS_LAYOUT)
	}
	svLayoutTimer = false
	if svLayoutDirty {
		relayoutSettingsWindow()
	}
}

func onSettingsEnterSizeMove() {
	rememberSettingsOuterSize()
	svInSizeMove = true
}

func onSettingsExitSizeMove() {
	svInSizeMove = false
	if svLayoutTimer && settings != 0 {
		call(pKillTimer, settings, TIMER_SETTINGS_LAYOUT)
		svLayoutTimer = false
	}
	relayoutSettingsWindow()
	showSettingsEdits(true)
	persistSettingsSize()
}

func toggleSettingsMaximize() {
	if settings == 0 {
		return
	}
	if call(pIsZoomed, settings) != 0 {
		call(pShowWindow, settings, SW_RESTORE)
		sv.Maximized = false
	} else {
		call(pShowWindow, settings, SW_MAXIMIZE)
		sv.Maximized = true
	}
}

func applySettingsFrameChrome() {
	if settings == 0 {
		return
	}
	corner := int32(DWMWCP_ROUND)
	callSoft(pDwmSetWindowAttribute, settings, DWMWA_WINDOW_CORNER_PREFERENCE, uintptr(unsafe.Pointer(&corner)), 4)
	margins := frameMargins{1, 1, 1, 1}
	callSoft(pDwmExtendFrame, settings, uintptr(unsafe.Pointer(&margins)))
	applySettingsCaptionTheme()
}
