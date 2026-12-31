package main

import (
	"fmt"
	"math"
	"time"
)

// settingsListItems builds the 我的模型 rows from the draft models (portable
// so previews use the same path as WM_PAINT).
func settingsListItems() []settingsListItem {
	now := time.Now()
	out := make([]settingsListItem, 0, len(draft))
	for _, m := range draft {
		days, ok, expired := 0, false, false
		if t, good := dateParse(m.ResetAt); good {
			ok = true
			if rem := t.Sub(now); rem <= 0 {
				expired = true
			} else {
				days = int(math.Ceil(rem.Hours() / 24))
			}
		}
		d, _ := dayInfo(days, ok, expired)
		sub := fmt.Sprintf("%s · %s", usagePhrase(m), d)
		if normalizeDisplayMode(m.DisplayMode) == displayMoney {
			sub = fmt.Sprintf("%s · %s", moneyText(m.Balance), d)
		}
		out = append(out, settingsListItem{Name: m.Name, Sub: sub})
	}
	return out
}
