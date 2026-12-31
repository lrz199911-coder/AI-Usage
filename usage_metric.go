package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	usageUsed   = "used"
	usageRemain = "remaining"
)

func normalizeUsageMetric(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case usageRemain, "remain", "left", "剩余":
		return usageRemain
	default:
		return usageUsed
	}
}

func showRemaining() bool { return normalizeUsageMetric(cfg.UsageMetric) == usageRemain }

func usedPct(m Model) float64 { return math.Max(0, math.Min(100, pct(m))) }

// usagePct is the percentage shown in the overview and settings list,
// following the 已用 / 剩余 toggle. Money models do not use this.
func usagePct(m Model) float64 {
	u := usedPct(m)
	if showRemaining() {
		return math.Max(0, 100-u)
	}
	return u
}

func usagePhrase(m Model) string {
	if normalizeDisplayMode(m.DisplayMode) == displayMoney {
		return moneyText(m.Balance)
	}
	tag := "已用"
	if showRemaining() {
		tag = "剩余"
	}
	return fmt.Sprintf("%s %.0f%%", tag, usagePct(m))
}

// remainingDaysRank is the overview sort key: fewer days first, already
// due / 0 days at the top, missing reset dates last.
func remainingDaysRank(m Model, now time.Time) (days int, hasDate bool) {
	t, ok := dateParse(m.ResetAt)
	if !ok {
		return 0, false
	}
	rem := t.Sub(now)
	if rem <= 0 {
		return 0, true
	}
	return int(math.Ceil(rem.Hours() / 24)), true
}

// overviewModels is the hover-panel / compact-bar order: remaining days
// ascending. The settings list keeps the user-defined displayModels order.
func overviewModels() []Model {
	out := displayModels()
	now := time.Now()
	for i := 1; i < len(out); i++ {
		cur := out[i]
		j := i
		for j > 0 && overviewLess(cur, out[j-1], now) {
			out[j] = out[j-1]
			j--
		}
		out[j] = cur
	}
	return out
}

func overviewLess(a, b Model, now time.Time) bool {
	da, oka := remainingDaysRank(a, now)
	db, okb := remainingDaysRank(b, now)
	if oka != okb {
		return oka
	}
	if !oka {
		return false
	}
	return da < db
}

func dateParse(v string) (time.Time, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02"} {
		x, e := time.ParseInLocation(layout, v, time.Local)
		if e == nil {
			return x, true
		}
	}
	return time.Time{}, false
}

func pct(m Model) float64 {
	if m.Total <= 0 {
		return 0
	}
	return 100 * (m.Total - m.Remaining) / m.Total
}
