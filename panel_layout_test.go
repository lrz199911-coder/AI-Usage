package main

import "testing"

func TestPanelGeometryNoLargeBottomGap(t *testing.T) {
	for rows := 1; rows <= 12; rows++ {
		cardBottom := previewRowTop(rows) + int(panelCardInset)
		got := previewLogicalHeight(rows, false) - cardBottom
		if got < 4 || got > 10 {
			t.Fatalf("rows=%d bottom gap=%d", rows, got)
		}
		for i := 1; i < rows; i++ {
			if previewRowTop(i)-previewRowTop(i-1) != previewRowHeight {
				t.Fatal("uneven row spacing")
			}
		}
		footerBottom := cardBottom + 3 + 18
		if gap := previewLogicalHeight(rows, true) - footerBottom; gap < 2 || gap > 10 {
			t.Fatalf("footer bottom gap %d", gap)
		}
	}
}

func TestMoneyRowsShareRowHeight(t *testing.T) {
	for rows := 1; rows <= 12; rows++ {
		if previewHeightForTail(rows, false, true) != previewLogicalHeight(rows, false) {
			t.Fatal("money tail must use the same uniform row layout")
		}
		if previewHeightForTail(rows, true, true) != previewLogicalHeight(rows, true) {
			t.Fatal("footer must not be trimmed")
		}
	}
}

func TestHeaderFitsAboveCard(t *testing.T) {
	// settings button (y 15..47) and the subtitle must end above the card
	if float64(previewRowTop(0))-panelCardInset < 50 {
		t.Fatal("card overlaps header")
	}
}
