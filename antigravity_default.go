package main

import "strings"

// offerAntigravity appends one Antigravity model to an existing model list,
// once. It never reorders or removes existing models. offered is the
// persisted one-time flag: once true, a user who deleted Antigravity keeps
// it deleted. Returns the (possibly extended) list and the new flag value.
func offerAntigravity(models []Model, offered bool) ([]Model, bool) {
	if offered {
		return models, true
	}
	for _, m := range models {
		if matchBrand(m.Name) == "antigravity" || strings.Contains(strings.ToLower(m.Name), "antigravity") {
			return models, true
		}
	}
	if len(models) >= 32 {
		// At the model cap: do not mark offered, so it can be offered later
		// if the user frees a slot. Nothing is removed.
		return models, false
	}
	out := make([]Model, 0, len(models)+1)
	out = append(out, models...)
	out = append(out, Model{Name: "Antigravity", Remaining: 100, Total: 100, Cycle: "none"})
	return out, true
}
