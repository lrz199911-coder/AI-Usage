package main

// displayModels returns models in the persisted list order (user-reorderable).
func displayModels() []Model {
	out := make([]Model, len(cfg.Models))
	copy(out, cfg.Models)
	return out
}

// previewChromeHit reports whether (x,y) in logical panel/compact units is the
// settings button (so a click should open settings rather than start a drag).
func previewChromeHit(x, y float64) bool {
	if isCompact() {
		hit, _ := compactHit(x, y, 0, len(cfg.Models))
		return hit
	}
	// Hover panel: settings chip at (W−78, 15, 62, 32); logical width 316.
	return y >= 10 && y < 50 && x >= 316-82
}

func moveModels(models []Model, from, to int) []Model {
	n := len(models)
	if from < 0 || from >= n || to < 0 || to >= n || from == to {
		return models
	}
	out := append([]Model(nil), models...)
	item := out[from]
	if from < to {
		copy(out[from:to], out[from+1:to+1])
	} else {
		copy(out[to+1:from+1], out[to:from])
	}
	out[to] = item
	return out
}

func reorderDraft(from, to int) (newSel int, ok bool) {
	if from < 0 || from >= len(draft) || to < 0 || to >= len(draft) || from == to {
		return from, false
	}
	draft = moveModels(draft, from, to)
	if len(cfg.Models) == len(draft) {
		cfg.Models = moveModels(cfg.Models, from, to)
	} else {
		cfg.Models = append([]Model(nil), draft...)
	}
	return to, true
}
