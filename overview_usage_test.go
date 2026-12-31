package main

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestOverviewSortsByRemainingDays(t *testing.T) {
	defer func() { cfg.Models = nil }()
	// Deterministic dates relative to a fixed now: we set ResetAt far enough
	// that parse succeeds; sort uses time.Now so pick relative offsets around now.
	now := time.Now()
	d := func(days int) string {
		return now.Add(time.Duration(days) * 24 * time.Hour).Format("2006-01-02 15:04")
	}
	cfg.Models = []Model{
		{Name: "Late", Remaining: 80, Total: 100, ResetAt: d(20)},
		{Name: "NoDate", Remaining: 50, Total: 100, ResetAt: ""},
		{Name: "Due", Remaining: 10, Total: 100, ResetAt: d(-1)},
		{Name: "Soon", Remaining: 40, Total: 100, ResetAt: d(2)},
		{Name: "AlsoNoDate", Remaining: 20, Total: 100},
	}
	// Settings list order is unchanged.
	got := displayModels()
	if got[0].Name != "Late" || got[1].Name != "NoDate" || got[4].Name != "AlsoNoDate" {
		t.Fatalf("settings order %v", namesOf(got))
	}
	ov := overviewModels()
	want := []string{"Due", "Soon", "Late", "NoDate", "AlsoNoDate"}
	if namesOf(ov)[0] != "Due" || namesOf(ov)[1] != "Soon" || namesOf(ov)[2] != "Late" {
		t.Fatalf("overview order %v want prefix %v", namesOf(ov), want)
	}
	// Missing dates last, stable among themselves.
	if ov[3].Name != "NoDate" || ov[4].Name != "AlsoNoDate" {
		t.Fatalf("undated should stay last in list order: %v", namesOf(ov))
	}
	// Visible slice follows the sorted overview, not the list.
	dta := buildPanelData(ov, 3, now)
	if len(dta.Rows) != 3 || dta.Rows[0].Name != "Due" || dta.Rows[2].Name != "Late" {
		t.Fatalf("visible rows %+v", dta.Rows)
	}
}

func namesOf(ms []Model) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Name
	}
	return out
}

func TestUsageMetricToggle(t *testing.T) {
	defer func() { cfg.UsageMetric = "" }()
	m := Model{Name: "A", Remaining: 63, Total: 100}
	cfg.UsageMetric = usageUsed
	if math.Abs(usagePct(m)-37) > 0.01 || usagePhrase(m) != "已用 37%" {
		t.Fatalf("used %v %q", usagePct(m), usagePhrase(m))
	}
	cfg.UsageMetric = usageRemain
	if math.Abs(usagePct(m)-63) > 0.01 || usagePhrase(m) != "剩余 63%" {
		t.Fatalf("remain %v %q", usagePct(m), usagePhrase(m))
	}
	if normalizeUsageMetric("剩余") != usageRemain || normalizeUsageMetric("") != usageUsed {
		t.Fatal("normalize")
	}
	// Old files omit the field.
	var c Config
	if err := json.Unmarshal([]byte(`{"models":[]}`), &c); err != nil || c.UsageMetric != "" {
		t.Fatalf("%v %+v", err, c)
	}
	// Money models keep a balance label.
	money := Model{Name: "M", DisplayMode: displayMoney, Balance: 12.5}
	if usagePhrase(money) != moneyText(12.5) {
		t.Fatal(usagePhrase(money))
	}
}

func TestSettingsLayoutFillsWindow(t *testing.T) {
	defer applySettingsLayout(settingsClientW, settingsClientH)
	applySettingsLayout(900, 1100)
	ox, oy := settingsContentOrigin()
	if ox != 0 || oy != 0 {
		t.Fatal(ox, oy)
	}
	if cardLook.X < 8 || cardLook.X > 16 {
		t.Fatalf("tight pad X %v", cardLook.X)
	}
	if cardLook.Y+cardLook.H < 1100-24 {
		t.Fatalf("look card does not fill height %+v", cardLook)
	}
	if cardEditor.X+cardEditor.W < 900-24 {
		t.Fatalf("editor does not fill width %+v", cardEditor)
	}
	if cardEditor.W <= 402+20 && 900 > settingsClientW {
		// editor should have grown versus the 660 design
		if cardEditor.W <= 402 {
			t.Fatalf("editor did not grow: %v", cardEditor.W)
		}
	}
	// Min size still keeps wells inside.
	applySettingsLayout(float64(minSettingsClientW), float64(minSettingsClientH))
	for _, g := range []grect{wellName, wellUsed, wellReset, cardLook, btnClose, segUsage} {
		if g.W < 1 || g.H < 1 || g.X+g.W > settingsLayoutW+2 || g.Y+g.H > settingsLayoutH+2 {
			t.Fatalf("clipped %+v in %vx%v", g, settingsLayoutW, settingsLayoutH)
		}
	}
}

func TestGrokBotUsesOfficialMascot(t *testing.T) {
	if matchBrand("Grok Bot") != "grokbot" {
		t.Fatal(matchBrand("Grok Bot"))
	}
	if matchBrand("grok bot pro") != "grokbot" {
		t.Fatal(matchBrand("grok bot pro"))
	}
	if matchBrand("Grok") != "grok" {
		t.Fatal("plain Grok should keep the xAI mark", matchBrand("Grok"))
	}
	c := brandTile("grokbot", 64)
	if c == nil || c.W < 64 {
		t.Fatal("tile")
	}
	// A sample in the mascot body (lower-left of the tile) should be light,
	// and the upper-right field should stay dark — not the old slash-on-black mark.
	pad := iconPad(64)
	body := sampleTileRGB(c, pad+16, pad+50)
	corner := sampleTileRGB(c, pad+54, pad+8)
	if body[0] < 180 || body[1] < 180 || body[2] < 180 {
		t.Fatalf("mascot body should be white, got %v", body)
	}
	if corner[0] > 80 || corner[1] > 80 || corner[2] > 80 {
		t.Fatalf("upper-right should be dark, got %v", corner)
	}
}

func sampleTileRGB(c *gcanvas, x, y int) [3]int {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return [3]int{-1, -1, -1}
	}
	i := (y*c.W + x) * 4
	return [3]int{int(c.Pix[i+2]), int(c.Pix[i+1]), int(c.Pix[i])}
}
