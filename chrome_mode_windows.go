//go:build windows

package main

import "math"

func compactGeometry() (x, y, w, h int32) {
	n := len(cfg.Models)
	w = int32(math.Round(compactWidth * dpi * compactFactor()))
	h = int32(math.Round(float64(compactHeightFor(n)) * dpi * compactFactor()))
	screen := activeMonitorRect()
	if h > screen.B-screen.T-s(16) && screen.B > screen.T {
		h = screen.B - screen.T - s(16)
		if h < s(160) {
			h = s(160)
		}
	}
	if cfg.Right > screen.R-s(8) {
		cfg.Right = screen.R - s(8)
	}
	if cfg.Right < screen.L+w {
		cfg.Right = screen.L + w
	}
	if cfg.Top < screen.T {
		cfg.Top = screen.T
	}
	if cfg.Top+h > screen.B-s(10) {
		cfg.Top = screen.B - h - s(10)
	}
	return cfg.Right - w, cfg.Top, w, h
}

func applyThemeLive(key string) {
	cfg.Theme = normalizeTheme(key)
	applyTheme(cfg.Theme)
	disposeEditBrush()
	if settings != 0 {
		applySettingsCaptionTheme()
		colorSettingsEdits()
		svBase = nil
		settingsInvalidate()
	}
	saveConfig()
	refreshChrome()
}

func applyUsageMetricLive(metric string) {
	cfg.UsageMetric = normalizeUsageMetric(metric)
	saveConfig()
	refreshChrome()
	if settings != 0 {
		if sv.Items != nil {
			sv.Items = settingsListItems()
		}
		settingsInvalidate()
	}
}

func applyViewMode(mode string) {
	cfg.ViewMode = normalizeViewMode(mode)
	saveConfig()
	applyChromeLayout()
}

func applyChromeLayout() {
	if dock == 0 && preview == 0 {
		return
	}
	if isCompact() {
		enterCompactMode()
	} else {
		leaveCompactMode()
	}
}

func enterCompactMode() {
	expanded = true
	previewProgress = 1
	animating = false
	if preview != 0 {
		call(pShowWindow, preview, SW_SHOWNOACTIVATE)
		invalidateGlassOverlay()
		presentLayered(preview, true)
	}
	if dock != 0 {
		call(pShowWindow, dock, SW_HIDE)
	}
	reposition()
}

func leaveCompactMode() {
	expanded = false
	previewProgress = 0
	animating = false
	if preview != 0 {
		call(pShowWindow, preview, SW_HIDE)
	}
	if backdrop != 0 {
		call(pShowWindow, backdrop, SW_HIDE)
	}
	if dock != 0 {
		call(pShowWindow, dock, SW_SHOWNOACTIVATE)
		presentLayered(dock, true)
	}
	reposition()
}

// applyGlassStyleLive switches 玻璃质感 (frosted / liquid) from the
// right-click menu: caches are dropped once, nothing runs on mouse move.
func applyGlassStyleLive(style string) {
	style = normalizeGlassStyle(style)
	if cfg.GlassStyle == style {
		return
	}
	cfg.GlassStyle = style
	setGlassStyle(style)
	saveConfig()
	refreshChrome()
}

func refreshChrome() {
	panelFG = panelLayerCache{}
	svBase = nil
	invalidateGlassOverlay()
	if dock != 0 && !isCompact() {
		presentLayered(dock, true)
		invalidate(dock)
	}
	if preview != 0 {
		presentLayered(preview, true)
		invalidate(preview)
	}
	if settings != 0 {
		settingsInvalidate()
	}
}
