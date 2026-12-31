package main

import "testing"

func TestVisibleCountDefaultAndLegacyConfig(t *testing.T) {
	for _, invalid := range []int{-5, 0, 13, 31, 33} {
		if got := normalizeVisibleCount(invalid); got != 4 {
			t.Fatalf("invalid %d should default to 4, got %d", invalid, got)
		}
	}
}
func TestVisibleCountComboRoundTrip(t *testing.T) {
	for _, selected := range []int{1, 2, 3, 4, 8, 12, 32} {
		got := visibleCountFromIndex(int(visibleCountIndex(selected)))
		if got != selected {
			t.Fatalf("round trip %d -> %d", selected, got)
		}
	}
}
func TestVisibleRowsBoundaryAndMonitor(t *testing.T) {
	cases := []struct{ requested, models, height, want int }{
		{4, 6, 8, 4}, {8, 6, 8, 6}, {32, 15, 8, 8},
		{12, 10, 2, 2}, {4, 0, 6, 1}, {4, 7, 0, 1},
		{0, 6, 8, 4}, {3, 5, 8, 3},
	}
	for _, c := range cases {
		if got := visibleRows(c.requested, c.models, c.height); got != c.want {
			t.Fatalf("visibleRows(%d, %d, %d) got %d want %d", c.requested, c.models, c.height, got, c.want)
		}
	}
}
