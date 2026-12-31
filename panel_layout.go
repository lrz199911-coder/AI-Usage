package main

// One shared layout grid for geometry, dividers, progress and reset labels.
// This keeps the final row tight to the panel edge at every zoom level.
const (
	previewHeader       = 62
	previewRowHeight    = 58
	previewBottomPad    = 11
	previewFooterHeight = 30
)

func previewRowTop(index int) int {
	if index < 0 {
		index = 0
	}
	return previewHeader + index*previewRowHeight
}
func previewLogicalHeight(rows int, hasHidden bool) int {
	if rows < 1 {
		rows = 1
	}
	h := previewHeader + rows*previewRowHeight
	if hasHidden {
		return h + previewFooterHeight
	}
	return h + previewBottomPad
}

// Bot-AI-10: every row (percent or money) now shows icon + value + remaining
// days, so all rows share the same height and the tail is never trimmed.
func previewHeightForTail(rows int, hasHidden, moneyTail bool) int {
	return previewLogicalHeight(rows, hasHidden)
}
