package main

import (
	"fmt"
	"math"
)

const (
	displayQuota = "quota"
	displayMoney = "money"
)

func normalizeDisplayMode(m string) string {
	if m == displayMoney {
		return displayMoney
	}
	return displayQuota
}

func validBalance(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 1000000000
}

func moneyText(v float64) string { return fmt.Sprintf("¥%.2f", math.Round(v*100)/100) }

func validQuotaPair(used, remaining float64) bool {
	return !math.IsNaN(used) && !math.IsInf(used, 0) && !math.IsNaN(remaining) && !math.IsInf(remaining, 0) && used >= 0 && used <= 100 && remaining >= 0 && remaining <= 100 && math.Abs(used+remaining-100) < 0.0001
}
