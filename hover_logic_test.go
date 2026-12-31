package main

import (
	"testing"
	"time"
)

func TestHoverDecision(t *testing.T) {
	tests := []struct {
		name                string
		open, dock, preview bool
		away                time.Duration
		want                int8
	}{
		{"closed dock hover opens without mouse-move event", false, true, false, 0, hoverOpen},
		{"closed elsewhere stays closed", false, false, false, time.Second, hoverNone},
		{"moving inside panel keeps it open", true, false, true, time.Second, hoverNone},
		{"small pointer gap does not close", true, false, false, 100 * time.Millisecond, hoverNone},
		{"leaving both surfaces closes", true, false, false, 400 * time.Millisecond, hoverClose},
		{"dock keeps panel expanded", true, true, false, time.Second, hoverNone},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := hoverDecision(tc.open, tc.dock, tc.preview, tc.away)
			if got != tc.want {
				t.Fatalf("got %d; want %d", got, tc.want)
			}
		})
	}
}

func TestLiveHoverGrace(t *testing.T) {
	if got := hoverDecisionProtected(true, 300*time.Millisecond, true, false, false, 700*time.Millisecond); got != hoverNone {
		t.Fatal("live pane closed during compositor startup")
	}
	if got := hoverDecisionProtected(true, 2*time.Second, true, false, false, 700*time.Millisecond); got != hoverClose {
		t.Fatal("live pane did not close after user left")
	}
	if got := hoverDecisionProtected(false, 300*time.Millisecond, true, false, false, 700*time.Millisecond); got != hoverClose {
		t.Fatal("stable mode unexpectedly held open")
	}
}
