package main

import (
	"testing"
)

func TestMoneyModeAndAmount(t *testing.T) {
	if normalizeDisplayMode("") != displayQuota || normalizeDisplayMode("money") != displayMoney || normalizeDisplayMode("other") != displayQuota {
		t.Fatal("mode normalization")
	}
	if moneyText(18.5) != "¥18.50" || moneyText(0.0) != "¥0.00" {
		t.Fatal("money format")
	}
	if validBalance(-1) || validBalance(1000000001) || !validBalance(18.5) {
		t.Fatal("balance range")
	}
}
