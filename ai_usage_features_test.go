package main

import (
	"encoding/json"
	"math"
	"testing"
)

func TestThemeCatalogAndApply(t *testing.T) {
	if len(themeCatalog) != 5 {
		t.Fatalf("want 5 themes, got %d", len(themeCatalog))
	}
	seen := map[string]bool{}
	for _, th := range themeCatalog {
		if seen[th.Key] || th.Name == "" {
			t.Fatalf("bad theme %+v", th)
		}
		seen[th.Key] = true
		applyTheme(th.Key)
		if ssBg != th.Bg || ssInk != th.Ink || ssAccent0 != th.Accent0 {
			t.Fatalf("%s tokens not applied", th.Name)
		}
		if (th.Key == themeBlack) != themeIsDark {
			t.Fatalf("dark flag for %s", th.Key)
		}
	}
	applyTheme(themeCeramic)
	if normalizeTheme("纯黑") != themeBlack || normalizeTheme("fog") != themeCeramic {
		t.Fatal("normalize")
	}
}

func TestSettingsSizeAndEditWells(t *testing.T) {
	// dip() is Windows DPI only; it no longer multiplies a UI scale.
	cfg.UIScale = 150
	dpi = 2.5
	if math.Abs(dip()-2.5) > 1e-9 {
		t.Fatal("dip should ignore ui_scale", dip())
	}
	w, h := normalizeSettingsClient(0, 0)
	if w != settingsClientW || h != settingsClientH {
		t.Fatal("default client", w, h)
	}
	w, h = normalizeSettingsClient(200, 300)
	if w != minSettingsClientW || h != minSettingsClientH {
		t.Fatal("min clamp", w, h)
	}
	w, h = normalizeSettingsClient(800, 900)
	if w != 800 || h != 900 {
		t.Fatal(w, h)
	}
	w, h = normalizeSettingsClient(3000, 3000)
	if w != maxSettingsClient || h != maxSettingsClient {
		t.Fatal("max clamp", w, h)
	}

	svClientW, svClientH = 0, 0
	if math.Abs(settingsLayoutScale()-2.5) > 1e-9 {
		t.Fatal("fallback scale", settingsLayoutScale())
	}
	svClientW, svClientH = 990, 1188
	if math.Abs(settingsLayoutScale()-2.5) > 1e-9 {
		t.Fatal("scale is DPI only, got", settingsLayoutScale())
	}
	ox, oy := settingsContentOrigin()
	if ox != 0 || oy != 0 {
		t.Fatal("exact fit origin", ox, oy)
	}
	svClientW, svClientH = 1200, 1188
	ox, oy = settingsContentOrigin()
	if ox != 0 || oy != 0 {
		t.Fatal("no letterbox origin", ox, oy)
	}
	svClientW, svClientH = 0, 0
	cfg.UIScale = 0
	dpi = 1

	applyTheme(themeMist)
	if editWellRGB() != (uint32(ssCard.R+0.5)<<16 | uint32(ssCard.G+0.5)<<8 | uint32(ssCard.B+0.5)) {
		t.Fatal("mist well should follow card")
	}
	applyTheme(themeBlack)
	if !themeIsDark {
		t.Fatal("black should be dark")
	}
	if editWellRGB() != 0x0D0D0F {
		t.Fatalf("dark well %#x", editWellRGB())
	}
	if editInk() != ssInk {
		t.Fatal("ink")
	}
	applyTheme(themeCeramic)
}

func TestDisplayModelsOrderAndReorder(t *testing.T) {
	cfg.Models = []Model{{Name: "A"}, {Name: "B"}, {Name: "C"}}
	got := displayModels()
	if len(got) != 3 || got[0].Name != "A" || got[2].Name != "C" {
		t.Fatalf("%v", got)
	}
	got[0].Name = "mut"
	if cfg.Models[0].Name != "A" {
		t.Fatal("displayModels must copy")
	}
	moved := moveModels(cfg.Models, 2, 0)
	if moved[0].Name != "C" || moved[1].Name != "A" || moved[2].Name != "B" {
		t.Fatalf("move to top %v", moved)
	}
	draft = append([]Model(nil), cfg.Models...)
	if sel, ok := reorderDraft(0, 2); !ok || sel != 2 || draft[2].Name != "A" || cfg.Models[2].Name != "A" {
		t.Fatalf("reorderDraft %v %v %v", sel, ok, draft)
	}
	// ends are no-ops
	if _, ok := reorderDraft(2, 2); ok {
		t.Fatal("same index")
	}
	if _, ok := reorderDraft(-1, 0); ok {
		t.Fatal("bad from")
	}
}

func TestConfigJSONBackwardCompatible(t *testing.T) {
	old := []byte(`{"models":[{"name":"ChatGPT","remaining":60,"total":100}],"right":100,"top":20,"dock_size":"medium","panel_size":"medium","visible_count":4}`)
	var c Config
	if err := json.Unmarshal(old, &c); err != nil {
		t.Fatal(err)
	}
	if c.Theme != "" || c.ViewMode != "" || c.UIScale != 0 || c.CloseToTray {
		t.Fatalf("old file should omit new fields: %+v", c)
	}
	c.Theme, c.ViewMode, c.UIScale, c.CloseToTray = themeBlack, viewCompact, 125, true
	c.SettingsW, c.SettingsH = 900, 1100
	b, _ := json.Marshal(c)
	var c2 Config
	json.Unmarshal(b, &c2)
	if c2.Theme != themeBlack || c2.ViewMode != viewCompact || c2.UIScale != 125 || !c2.CloseToTray {
		t.Fatalf("%+v", c2)
	}
	if c2.SettingsW != 900 || c2.SettingsH != 1100 {
		t.Fatalf("settings size %+v", c2)
	}
	old2 := []byte(`{"models":[{"name":"ChatGPT","remaining":60,"total":100}],"right":100,"top":20,"dock_size":"medium","panel_size":"medium","visible_count":4,"ui_scale":150}`)
	var c3 Config
	if err := json.Unmarshal(old2, &c3); err != nil || c3.UIScale != 150 || c3.SettingsW != 0 {
		t.Fatalf("old ui_scale still parses: %v %+v", err, c3)
	}
}

func TestDragGeometryIsImmediate(t *testing.T) {
	cfg.Right, cfg.Top = 400, 80
	startDockDragAt(point{100, 50}, cfg.Right, cfg.Top)
	if !dragging || moved {
		t.Fatal("start")
	}
	if _, _, ok := applyDockDragTo(point{100, 50}); ok {
		t.Fatal("zero delta")
	}
	dx, dy, ok := applyDockDragTo(point{130, 40})
	if !ok || dx != 30 || dy != -10 || cfg.Right != 430 || cfg.Top != 70 || !moved {
		t.Fatal(dx, dy, ok, cfg.Right, cfg.Top)
	}
	if !endDockDrag() || dragging {
		t.Fatal("end")
	}
}

func TestCompactLayoutAndHit(t *testing.T) {
	if compactHeightFor(5) != int(compactHeader+5*compactRowH+compactBottom) {
		t.Fatal(compactHeightFor(5))
	}
	if hit, _ := compactHit(compactWidth-20, 20, 0, 3); !hit {
		t.Fatal("settings")
	}
	if hit, row := compactHit(40, compactHeader+compactRowH+4, 0, 3); hit || row != 1 {
		t.Fatal(hit, row)
	}
	cfg.ViewMode = viewCompact
	if !previewChromeHit(compactWidth-20, 20) {
		t.Fatal("chrome")
	}
	cfg.ViewMode = viewFull
	if !previewChromeHit(250, 20) || previewChromeHit(10, 20) {
		t.Fatal("panel settings chip")
	}
}

func TestPreviewChromeHitDoesNotUseSettingsOnRows(t *testing.T) {
	cfg.ViewMode = viewFull
	if previewChromeHit(20, 80) {
		t.Fatal("row area is not settings")
	}
}
