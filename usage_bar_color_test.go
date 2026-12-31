package main

import (
	"testing"
	"time"
)

func TestRemainingBandThresholds(t *testing.T) {
	cases := []struct {
		remaining float64
		want      int
	}{
		{100, remainBandBlue}, {95, remainBandBlue}, {80, remainBandBlue},
		{79.9, remainBandGreen}, {65, remainBandGreen}, {50, remainBandGreen},
		{49.9, remainBandYellow}, {35, remainBandYellow}, {20, remainBandYellow},
		{19.9, remainBandRed}, {10, remainBandRed}, {0, remainBandRed},
	}
	for _, c := range cases {
		if got := remainingBand(c.remaining); got != c.want {
			t.Errorf("remaining %.1f -> band %d want %d", c.remaining, got, c.want)
		}
	}
}

func barColors(p paint) []gcolor {
	lp, ok := p.(linearPaint)
	if !ok {
		return nil
	}
	out := make([]gcolor, len(lp.Stops))
	for i, s := range lp.Stops {
		out[i] = s.C
	}
	return out
}

func TestBarColorFollowsRemainingNotToggle(t *testing.T) {
	prevMetric, prevTheme := cfg.UsageMetric, cfg.Theme
	defer func() { cfg.UsageMetric = prevMetric; applyTheme(prevTheme) }()
	bar := grect{0, 0, 76, 8}
	now := time.Now()
	for _, theme := range []string{themeCeramic, themeBlack} {
		applyTheme(theme)
		for _, remaining := range []float64{95, 80, 65, 50, 35, 20, 10} {
			m := Model{Name: "X", Remaining: remaining, Total: 100}
			var ref []gcolor
			for _, metric := range []string{usageUsed, usageRemain} {
				cfg.UsageMetric = metric
				d := buildPanelData(overviewModels(), 1, now)
				_ = d
				cfg.Models = []Model{m}
				d = buildPanelData(overviewModels(), 1, now)
				row := d.Rows[0]
				warn := row.WarnLevel
				if warn == 0 && !showRemaining() {
					warn = row.UsedPct
				}
				cols := barColors(usageBarFill(bar, warn))
				if ref == nil {
					ref = cols
				} else {
					for i := range cols {
						if cols[i] != ref[i] {
							t.Fatalf("%s remaining %.0f: bar colour differs between 已用/剩余 toggle", theme, remaining)
						}
					}
				}
				want := remainingBand(remaining)
				if got := remainingBand(remainingFromUsed(warn)); got != want {
					t.Fatalf("%s metric %s remaining %.0f: band %d want %d (warn %.1f)", theme, metric, remaining, got, want, warn)
				}
			}
			// 纯黑 must no longer be white.
			if theme == themeBlack {
				for _, c := range ref {
					if c == hexc("#FFFFFF") || c == hexc("#E6E6E8") {
						t.Fatalf("纯黑 bar still white at remaining %.0f", remaining)
					}
				}
			}
		}
	}
}

func TestBarBandsAreDistinctColours(t *testing.T) {
	prev := cfg.Theme
	defer applyTheme(prev)
	bar := grect{0, 0, 76, 8}
	for _, theme := range []string{themeCeramic, themeBlack} {
		applyTheme(theme)
		seen := map[gcolor]float64{}
		for _, remaining := range []float64{95, 65, 35, 10} {
			cols := barColors(usageBarFill(bar, 100-remaining))
			if len(cols) == 0 {
				t.Fatal("no gradient")
			}
			if prevRem, ok := seen[cols[0]]; ok {
				t.Fatalf("%s: remaining %.0f and %.0f share a colour", theme, remaining, prevRem)
			}
			seen[cols[0]] = remaining
		}
	}
}
