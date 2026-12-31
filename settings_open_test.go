package main

import (
	"math"
	"strings"
	"testing"
)

func TestEditChromeReentrancyGuard(t *testing.T) {
	editChromeDepth = 0
	if !enterEditChrome() {
		t.Fatal("first enter")
	}
	if enterEditChrome() {
		t.Fatal("reentry must be rejected (this is the Settings 闪退 guard)")
	}
	leaveEditChrome()
	if editChromeDepth != 0 {
		t.Fatal(editChromeDepth)
	}
	if !enterEditChrome() {
		t.Fatal("enter after leave")
	}
	leaveEditChrome()
}

func TestSettingsSizeRestoreAndHighDPI(t *testing.T) {
	defer func() {
		dpi, cfg.SettingsW, cfg.SettingsH = 1, 0, 0
		svClientW, svClientH = 0, 0
	}()

	w, h := settingsClientAfterRestore(0, 0)
	if w != settingsClientW || h != settingsClientH {
		t.Fatalf("empty restore %d×%d", w, h)
	}
	w, h = settingsClientAfterRestore(900, 1100)
	if w != 900 || h != 1100 {
		t.Fatalf("saved restore %d×%d", w, h)
	}
	w, h = settingsClientAfterRestore(-8, 0)
	if w != settingsClientW || h != settingsClientH {
		t.Fatalf("both missing %d×%d", w, h)
	}
	w, h = settingsClientAfterRestore(-8, 900)
	if w != minSettingsClientW || h != 900 {
		t.Fatalf("partial/invalid %d×%d", w, h)
	}
	w, h = settingsClientAfterRestore(99999, 99999)
	if w != maxSettingsClient || h != maxSettingsClient {
		t.Fatalf("huge saved %d×%d", w, h)
	}

	for _, sc := range []float64{1, 1.5, 2.5} {
		pw, ph := physicalFromDIPs(settingsClientW, settingsClientH, sc)
		wantW, wantH := int(math.Round(settingsClientW*sc)), int(math.Round(settingsClientH*sc))
		if pw != wantW || ph != wantH || pw < 1 || ph < 1 {
			t.Fatalf("dpi %.1f physical %d×%d want %d×%d", sc, pw, ph, wantW, wantH)
		}
	}

	// 250% DPI, 16" 2560×1440 work area: default 660×792 DIP client is
	// 1650×1980 px, taller than the work area, so the outer size must shrink.
	outerW, outerH := int32(1650+16), int32(1980+40)
	gotW, gotH := clampOuterToWork(outerW, outerH, 2560, 1440)
	if gotW != outerW || gotH != 1440 {
		t.Fatalf("250%% clamp got %d×%d", gotW, gotH)
	}
	// Already small enough: unchanged.
	gotW, gotH = clampOuterToWork(800, 900, 2560, 1440)
	if gotW != 800 || gotH != 900 {
		t.Fatal(gotW, gotH)
	}
	// Degenerate / inverted work area must still return a positive size.
	gotW, gotH = clampOuterToWork(-10, 0, 0, 0)
	if gotW < 1 || gotH < 1 {
		t.Fatal(gotW, gotH)
	}
	gotW, gotH = clampOuterToWork(2000, 2000, 100, 80)
	if gotW != 100 || gotH != 80 {
		t.Fatal(gotW, gotH)
	}
}

func TestSettingsOpenLayoutNoPanic(t *testing.T) {
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("settings layout panicked: %v", rec)
		}
		dpi, cfg.SettingsW, cfg.SettingsH = 1, 0, 0
		svClientW, svClientH = 0, 0
		applyTheme(themeCeramic)
	}()

	v := sampleSettingsView()
	cases := []struct {
		name    string
		dpi     float64
		savedW  int
		savedH  int
		clientW int
		clientH int
		theme   string
	}{
		{"default-100", 1, 0, 0, 660, 792, themeCeramic},
		{"default-150", 1.5, 0, 0, 990, 1188, themeMist},
		{"default-250", 2.5, 0, 0, 1650, 1980, themeBlack},
		// After auto-shrink on a short 250% desktop (work height 1440).
		{"250-clamped-workarea", 2.5, 0, 0, 1650, 1360, themeMist},
		{"restored-900x1100", 1, 900, 1100, 900, 1100, themeSand},
		{"restored-at-250", 2.5, 900, 1100, 2250, 2750, themeDusk},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if rec := recover(); rec != nil {
					t.Fatalf("%s: %v", tc.name, rec)
				}
			}()
			dpi = tc.dpi
			cfg.SettingsW, cfg.SettingsH = tc.savedW, tc.savedH
			cw, ch := settingsClientAfterRestore(cfg.SettingsW, cfg.SettingsH)
			if cw < minSettingsClientW || ch < minSettingsClientH {
				t.Fatalf("restore too small %d×%d", cw, ch)
			}
			applyTheme(tc.theme)
			svClientW, svClientH = tc.clientW, tc.clientH
			sc := settingsLayoutScale()
			if sc <= 0 || math.IsNaN(sc) || math.IsInf(sc, 0) {
				t.Fatalf("bad scale %v", sc)
			}
			ox, oy := settingsContentOrigin()
			if ox != 0 || oy != 0 {
				t.Fatalf("letterbox origin %d,%d", ox, oy)
			}
			c, tx := renderSettingsWindowPreview(v, tc.clientW, tc.clientH, tc.dpi)
			if c == nil || c.W != tc.clientW || c.H != tc.clientH {
				t.Fatalf("canvas %+v", c)
			}
			if len(tx) == 0 {
				t.Fatal("no text ops")
			}
			// Edit wells must stay inside the client (no panic, no clip math blow-up).
			for _, g := range []grect{wellName, wellUsed, wellRemain, wellReset} {
				er := editRect(g, 0)
				x := er.X * tc.dpi
				y := er.Y * tc.dpi
				if x < -1 || y < -1 || x+er.W*tc.dpi > float64(tc.clientW)+1 || y+er.H*tc.dpi > float64(tc.clientH)+1 {
					t.Fatalf("edit well outside client: %v scale=%v well=%+v", g, tc.dpi, er)
				}
			}
			// Layout fills the client: look card reaches the bottom padding.
			bottom := cardLook.Y + cardLook.H
			if bottom < float64(tc.clientH)/tc.dpi-24 {
				t.Fatalf("look card does not fill height: bottom=%v clientDIP=%v", bottom, float64(tc.clientH)/tc.dpi)
			}
			right := cardEditor.X + cardEditor.W
			if right < float64(tc.clientW)/tc.dpi-24 {
				t.Fatalf("editor card does not fill width: right=%v clientDIP=%v", right, float64(tc.clientW)/tc.dpi)
			}
		})
	}
}

func TestAppLogWritesUnderLogsDir(t *testing.T) {
	logApp("test: settings-open diagnostic")
	dir := appLogDir()
	if dir == "" {
		t.Skip("no user config dir")
	}
	// logApp must be a no-crash side effect; path shape is the contract.
	if !containsPath(dir, "AIQuotaFloat") || !containsPath(dir, "logs") {
		t.Fatalf("log dir %s", dir)
	}
}

func containsPath(s, part string) bool { return strings.Contains(s, part) }
