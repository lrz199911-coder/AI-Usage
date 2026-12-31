package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Crash hunt (t50u): render every glass surface across DPIs, odd sizes,
// all five themes and 透光强度 0/42/100. Any panic fails the test with the
// exact combination.

var crashDPIs = []float64{1.0, 1.25, 1.5, 1.75, 2.0, 2.25, 2.5}

func crashSetup(t *testing.T) func() {
	prevDraft, prevModels, prevTheme, prevMetric, prevFrost := draft, cfg.Models, cfg.Theme, cfg.UsageMetric, cfg.FrostedTransmission
	now := time.Now()
	draft = t45uModels(now)
	cfg.Models = t45uModels(now)
	previewFieldText = previewFields{Name: "Codex", Used: "37", Remain: "63", Reset: "2026-12-12 23:56"}
	return func() {
		draft, cfg.Models, cfg.UsageMetric, cfg.FrostedTransmission = prevDraft, prevModels, prevMetric, prevFrost
		applyTheme(prevTheme)
		svClientW, svClientH = 0, 0
		settingsScroll = 0
		applySettingsLayout(settingsClientW, settingsClientH)
		previewFieldText = previewFields{}
	}
}

func noPanic(t *testing.T, what string, f func()) {
	t.Helper()
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panic in %s: %v", what, r)
			}
		}()
		f()
	}()
}

func renderAllSurfaces(t *testing.T, theme string, frost int, sc float64, cw, ch int, scroll float64) {
	applyTheme(theme)
	cfg.FrostedTransmission = frost
	tag := fmt.Sprintf("theme=%s frost=%d dpi=%.2f size=%dx%d scroll=%.0f", theme, frost, sc, cw, ch, scroll)
	noPanic(t, "settings "+tag, func() {
		settingsScroll = scroll
		v := t45uView(theme)
		v.Frost = frost
		renderSettingsWindowPreview(v, cw, ch, sc)
	})
	now := time.Now()
	for _, metric := range []string{usageUsed, usageRemain} {
		cfg.UsageMetric = metric
		d := buildPanelData(overviewModels(), len(cfg.Models), now)
		noPanic(t, "panel "+tag, func() {
			pc, fg, _, w, h := renderPanelGlass(d, sc)
			pre := append([]byte(nil), pc.Pix...)
			pc.Pix[0] ^= 1
			p := glassPlanAlpha(pre, pc.Pix, fg, w, h, osGlassPaneAlpha(frost))
			if len(p) != w*h {
				t.Fatalf("plan size %d want %d", len(p), w*h)
			}
		})
		noPanic(t, "compact "+tag, func() {
			w := int(math.Round(compactWidth * sc))
			h := int(math.Round(float64(compactHeightFor(len(d.Rows))) * sc))
			c := newCanvas(w, h)
			paintPanelBaseScaled(c, sc)
			renderCompactBar(c, d, sc)
		})
	}
	noPanic(t, "dock "+tag, func() {
		for _, f := range []float64{.8, 1, 1.35} {
			s := sc * f
			c := newCanvas(int(math.Round(62*s)), int(math.Round(38*s)))
			renderDock(c, s)
		}
	})
}

func TestCrashMatrixAllDPIsThemesFrost(t *testing.T) {
	defer crashSetup(t)()
	sizes := [][2]float64{{660, 637}, {660, 792}, {600, 480}, {420, 504}, {1155 / 1.75, 1115 / 1.75}, {2736 / 1.75, 1260 / 1.75}, {361, 287}, {999, 333}}
	combo := 0
	for _, sc := range crashDPIs {
		for _, th := range themeCatalog {
			for _, frost := range []int{0, 42, 100} {
				// Rotate through the odd sizes (all sizes with BOTAI_CRASH_FULL=1).
				for i, sz := range sizes {
					if os.Getenv("BOTAI_CRASH_FULL") == "" && i != combo%len(sizes) {
						continue
					}
					cw, ch := int(math.Round(sz[0]*sc)), int(math.Round(sz[1]*sc))
					renderAllSurfaces(t, th.Key, frost, sc, cw, ch, float64(i*37))
				}
				combo++
			}
		}
	}
}

func TestCrashFuzzSettingsSizes(t *testing.T) {
	defer crashSetup(t)()
	r := rand.New(rand.NewSource(50))
	n := 120
	if testing.Short() {
		n = 25
	}
	for i := 0; i < n; i++ {
		sc := 1 + float64(r.Intn(13))*.125
		cw, ch := 1+r.Intn(int(2900)), 1+r.Intn(2000)
		if i%4 == 0 {
			cw, ch = 1+r.Intn(40), 1+r.Intn(40)
		}
		th := themeCatalog[r.Intn(len(themeCatalog))].Key
		frost := []int{0, 1, 42, 99, 100}[r.Intn(5)]
		applyTheme(th)
		cfg.FrostedTransmission = frost
		tag := fmt.Sprintf("#%d theme=%s frost=%d dpi=%.3f size=%dx%d", i, th, frost, sc, cw, ch)
		noPanic(t, "fuzz settings "+tag, func() {
			settingsScroll = float64(r.Intn(3000)) - 200
			v := t45uView(th)
			renderSettingsWindowPreview(v, cw, ch, sc)
		})
		noPanic(t, "fuzz glass "+tag, func() {
			c := newCanvas(cw%300+1, ch%300+1)
			paintPanelBaseScaled(c, sc)
			c.lensEdges(grect{-5, -5, float64(cw%300) + 10, float64(ch%300) + 10}, 22*sc, 16*sc, 9*sc)
			c.glassFace(grect{2, 2, float64(cw%300) - 4, float64(ch%300) - 4}, 18*sc, sc, defaultGlass(), nil)
			drawGlassBar(c, grect{1, 1, float64(cw % 90), 8 * sc}, float64(r.Intn(140)-20), float64(r.Intn(100)), sc)
			fg := newCanvas(c.W+r.Intn(3), c.H)
			glassPlanAlpha(make([]byte, r.Intn(len(c.Pix)+1)), c.Pix, fg, c.W, c.H, osGlassPaneAlpha(frost))
		})
	}
}

func TestCrashFilesPruneAndAdopt(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 12; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("crash-20261210-1000%02d.txt", i)), []byte("x"), 0600)
	}
	pruneCrashFiles(dir, maxCrashFiles)
	m, _ := filepath.Glob(filepath.Join(dir, "crash-*.txt"))
	if len(m) != maxCrashFiles || filepath.Base(m[0]) != "crash-20261210-100004.txt" {
		t.Fatalf("prune kept %v", m)
	}
	os.WriteFile(filepath.Join(dir, "crash-pending-111.log"), nil, 0600)
	os.WriteFile(filepath.Join(dir, "crash-pending-222.log"), []byte("fatal error: boom"), 0600)
	got := adoptPendingCrashOutputs(dir)
	if len(got) != 1 {
		t.Fatalf("adopted %v", got)
	}
	if b, _ := os.ReadFile(got[0]); string(b) != "fatal error: boom" {
		t.Fatalf("adopted content %q", b)
	}
	if p, _ := filepath.Glob(filepath.Join(dir, "crash-pending-*.log")); len(p) != 0 {
		t.Fatalf("pending left: %v", p)
	}
}
