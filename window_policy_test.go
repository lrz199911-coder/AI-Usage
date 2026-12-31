package main

import "testing"

func TestWindowPolicyIsolation(t *testing.T) {
	tests := []struct {
		mode    displayMode
		plain   bool
		acrylic bool
	}{
		{modeStable, false, false},
		{modeFrosted, false, false},
		{modeLive, true, false},
	}
	for _, tt := range tests {
		plain, acrylic := windowPolicy(tt.mode)
		if plain != tt.plain || acrylic != tt.acrylic {
			t.Fatalf("%v -> plain %v/acrylic %v; want %v/%v", tt.mode, plain, acrylic, tt.plain, tt.acrylic)
		}
		if plain && acrylic {
			t.Fatal("live preview must not overlap another backdrop")
		}
	}
}
