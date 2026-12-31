package main

// The visible-count control is independent of window-size presets. 32 means
// 'show all' (still bounded by the number of saved models and screen height).
const (
	defaultVisibleCount = 4
	allVisibleCount     = 32
	maxSelectableCount  = 12
)

func normalizeVisibleCount(value int) int {
	if value == allVisibleCount || (value >= 1 && value <= maxSelectableCount) {
		return value
	}
	return defaultVisibleCount
}

func visibleCountFromIndex(index int) int {
	if index == maxSelectableCount { // final option: all
		return allVisibleCount
	}
	return normalizeVisibleCount(index + 1)
}

func visibleCountIndex(value int) uintptr {
	value = normalizeVisibleCount(value)
	if value == allVisibleCount {
		return uintptr(maxSelectableCount)
	}
	return uintptr(value - 1)
}

// Return the number of rows to actually show. Requested rows are constrained
// by saved models, then by the current monitor's usable height.
func visibleRows(requested, models, screenRows int) int {
	if models < 1 {
		return 1 // show the existing 'add a model' prompt
	}
	n := normalizeVisibleCount(requested)
	if n > models {
		n = models
	}
	if screenRows < 1 {
		screenRows = 1
	}
	if n > screenRows {
		n = screenRows
	}
	return n
}
