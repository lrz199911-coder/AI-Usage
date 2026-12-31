package main

// UI windows are independent of the optional capture engine.
// Neither live mode nor frosted mode creates a competing DWM underlay.
// Live mode uses an ordinary HWND; frosted uses a layered preview.
func windowPolicy(mode displayMode) (ordinaryPreview, acrylicUnderlay bool) {
	switch mode {
	case modeLive:
		return true, false
	case modeFrosted:
		// The frosted veil is drawn inside the same layered HWND.
		return false, false
	default:
		return false, false
	}
}
