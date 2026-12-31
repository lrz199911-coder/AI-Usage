package main

import "testing"

func TestNormalizeRemaining(t *testing.T) {
	for _, v := range []struct{ rem, total, want float64 }{
		{50, 100, 50},
		{3, 12, 25},
		{2, 20, 10},
		{120, 100, 100},
		{-10, 100, 0},
	} {
		if got := normalizeRemaining(v.rem, v.total); got != v.want {
			t.Errorf("normalizeRemaining(%v, %v) = %v, want %v", v.rem, v.total, got, v.want)
		}
	}
}

func TestQuotaComplement(t *testing.T) {
	for _, v := range []struct{ input, want float64 }{{35, 65}, {37.5, 62.5}, {0, 100}, {100, 0}, {35.125, 64.875}} {
		if got := quotaComplement(v.input); got != v.want {
			t.Errorf("quotaComplement(%v) = %v, want %v", v.input, got, v.want)
		}
	}
}
