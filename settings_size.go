package main

// Pure geometry for the resizable settings window. Kept free of Win32 so
// size restore, DPI and work-area clamping can be tested on any GOOS.

func clampOuterToWork(w, h, workW, workH int32) (int32, int32) {
	if workW > 0 && w > workW {
		w = workW
	}
	if workH > 0 && h > workH {
		h = workH
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return w, h
}

func physicalFromDIPs(cw, ch int, scale float64) (int, int) {
	if scale <= 0 {
		scale = 1
	}
	w := int(float64(cw)*scale + 0.5)
	h := int(float64(ch)*scale + 0.5)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return w, h
}

// settingsClientAfterRestore is the DIP client used when opening settings,
// after normalizing a saved (or missing) settings_w / settings_h pair.
func settingsClientAfterRestore(savedW, savedH int) (int, int) {
	return normalizeSettingsClient(savedW, savedH)
}
