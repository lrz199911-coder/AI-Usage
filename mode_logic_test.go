package main

import (
	"strings"
	"testing"
)

func TestDisplayModeSelection(t *testing.T) {
	cases := []struct {
		safe, native bool
		want         displayMode
	}{
		{true, false, modeStable},
		{true, true, modeStable},
		{false, true, modeFrosted},
		{false, false, modeLive},
	}
	for _, tc := range cases {
		if got := modeFromFlags(tc.safe, tc.native); got != tc.want {
			t.Fatalf("modeFromFlags(%v,%v) = %s, want %s", tc.safe, tc.native, got, tc.want)
		}
	}
	for _, mode := range []displayMode{modeStable, modeFrosted, modeLive} {
		if modeArgument(mode) == "" {
			t.Errorf("empty argument for %s", mode)
		}
	}
}
func TestStableModeDoesNotClaimUnsupported(t *testing.T) {
	description := modeDescription(modeStable, activeMode(false, false))
	if strings.Contains(description, "不支持") {
		t.Fatalf("false unsupported warning in stable: %s", description)
	}
	if !strings.Contains(description, "不会初始化") {
		t.Fatalf("missing correct description: %s", description)
	}
	failure := modeDescription(modeFrosted, activeMode(false, false))
	if !strings.Contains(failure, "采样未完成") {
		t.Fatalf("missing initialization fallback: %s", failure)
	}
}
