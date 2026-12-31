package main

import "math"

// Window size presets, independent from the physical monitor DPI.
// "medium" preserves the dimensions used by V2.7 for existing users.
const (
	sizeSmall  = "small"
	sizeMedium = "medium"
	sizeLarge  = "large"
	sizeXLarge = "xlarge"
)

func normalizeSize(v string) string {
	switch v {
	case sizeSmall, sizeMedium, sizeLarge, sizeXLarge:
		return v
	default:
		return sizeMedium
	}
}

func sizeFactor(v string) float64 {
	switch normalizeSize(v) {
	case sizeSmall:
		return 0.78
	case sizeLarge:
		return 1.22
	case sizeXLarge:
		return 1.46
	default:
		return 1.0
	}
}

// The expanded preview should offer a more meaningful difference between
// presets than the compact dock, especially for the "small" option.
func panelSizeFactor(v string) float64 {
	switch normalizeSize(v) {
	case sizeSmall:
		return 0.68
	case sizeLarge:
		return 1.22
	case sizeXLarge:
		return 1.46
	default:
		return 1.0
	}
}

func sizeIndex(v string) uintptr {
	switch normalizeSize(v) {
	case sizeSmall:
		return 0
	case sizeLarge:
		return 2
	case sizeXLarge:
		return 3
	default:
		return 1
	}
}

func indexSize(idx uintptr) string {
	switch idx {
	case 0:
		return sizeSmall
	case 2:
		return sizeLarge
	case 3:
		return sizeXLarge
	default:
		return sizeMedium
	}
}

func scaledSize(base int, preset string) int {
	return int(math.Round(float64(base) * panelSizeFactor(preset)))
}

// Independent, fine-grained preview zoom. A zero value means the user has
// not yet chosen a zoom and should inherit their saved V3.4 size preset.
const (
	minPanelScale        = 55
	maxPanelScale        = 150
	customPanelSizeIndex = 4
)

func presetPanelScale(preset string) int {
	return int(math.Round(panelSizeFactor(preset) * 100))
}
func normalizedPanelScale(percent int, preset string) int {
	if percent == 0 {
		return presetPanelScale(preset)
	}
	if percent < minPanelScale {
		return minPanelScale
	}
	if percent > maxPanelScale {
		return maxPanelScale
	}
	return percent
}
func panelZoomFactor(percent int, preset string) float64 {
	return float64(normalizedPanelScale(percent, preset)) / 100.0
}
func panelPresetForScale(percent int) (string, bool) {
	for _, name := range []string{sizeSmall, sizeMedium, sizeLarge, sizeXLarge} {
		if percent == presetPanelScale(name) {
			return name, true
		}
	}
	return "", false
}
func panelPresetIndex(preset string, percent int) uintptr {
	if name, ok := panelPresetForScale(normalizedPanelScale(percent, preset)); ok {
		return sizeIndex(name)
	}
	return customPanelSizeIndex
}
