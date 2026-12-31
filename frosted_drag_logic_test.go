package main

import (
	"testing"
	"time"
)

func TestFrostCaptureThrottling(t *testing.T) {
	min := 155 * time.Millisecond
	if frostCaptureDue(100*time.Millisecond, min, false) {
		t.Fatal("too early")
	}
	if frostCaptureDue(200*time.Millisecond, min, true) {
		t.Fatal("worker still busy")
	}
	if !frostCaptureDue(min, min, false) {
		t.Fatal("due capture skipped")
	}
}
func TestFrostRejectsStaleFrames(t *testing.T) {
	if !frostResultNearViewport(20, 40, 48, 62, 300, 240) {
		t.Fatal("near frame rejected")
	}
	if frostResultNearViewport(20, 40, 400, 50, 300, 240) {
		t.Fatal("stale frame accepted")
	}
	if frostResultNearViewport(20, 40, 20, 40, 0, 20) {
		t.Fatal("invalid viewport")
	}
}
