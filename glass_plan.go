package main

// Per-pixel opacity plan for the hover panel / compact bar when the OS
// compositor blurs the desktop behind the window (os_glass_windows.go).
//
// The layered DIB is first rendered fully opaque (backdrop tint + glass
// pane + foreground layer + GDI text). The plan then decides how much of
// each pixel stays: the bare pane keeps paneAlpha (the real blurred desktop
// shows through the rest), glass cards/icons/bars keep their own coverage on
// top of that, and every pixel the GDI text touched stays fully opaque so
// glyphs are never washed out.

// OS backdrop methods, picked by Windows build number.
const (
	osGlassMethodNone    = 0
	osGlassMethodDWM     = 1 // DWMWA_SYSTEMBACKDROP_TYPE = TRANSIENTWINDOW (Win11 22H2+)
	osGlassMethodAcrylic = 2 // accent ACRYLICBLURBEHIND (Win10 1803 … Win11 21H2)
	osGlassMethodBlur    = 3 // accent BLURBEHIND (Win10 before 1803)
)

func osGlassMethodFor(build uint32) int {
	switch {
	case build >= 22621:
		return osGlassMethodDWM
	case build >= 17134:
		return osGlassMethodAcrylic
	default:
		return osGlassMethodBlur
	}
}

func osGlassMethodName(m int) string {
	switch m {
	case osGlassMethodDWM:
		return "DWM system backdrop (transient/acrylic)"
	case osGlassMethodAcrylic:
		return "accent acrylic blur"
	case osGlassMethodBlur:
		return "accent blur"
	}
	return "none"
}

// osGlassPaneAlpha maps 透光强度 (1..100) to the pane opacity while the OS
// blur is active: 0.60 … 0.45 (opaque layered pixels would hide the blur).
// 透光 0 turns the OS blur off entirely (fully opaque window).
func osGlassPaneAlpha(frost int) float64 {
	f := float64(normalizeFrostedTransmission(frost)) / 100
	return 0.60 - 0.15*f
}

// drawnGlassPaneAlpha is the pane opacity over the drawn aurora backdrop
// (drawn glass only): 0.78 … 0.62.
func drawnGlassPaneAlpha(frost int) float64 {
	f := float64(normalizeFrostedTransmission(frost)) / 100
	return 0.78 - 0.16*f
}

// glassPlanAlpha returns the planned alpha (0..255) per pixel.
// pre/post are the BGRA bytes before/after the GDI text pass; fg is the
// foreground layer (premultiplied, same size) or nil.
func glassPlanAlpha(pre, post []byte, fg *gcanvas, w, h int, paneA float64) []uint8 {
	if w <= 0 || h <= 0 {
		return nil
	}
	out := make([]uint8, w*h)
	// Stale or mismatched buffers (resize / DPI change between the text
	// snapshot and this pass) are ignored rather than indexed past the end.
	if len(pre) < w*h*4 || len(post) < w*h*4 {
		pre, post = nil, nil
	}
	if fg != nil && (fg.W != w || fg.H != h || len(fg.Pix) < w*h*4) {
		fg = nil
	}
	if paneA >= 0.999 {
		for i := range out {
			out[i] = 255
		}
		return out
	}
	for i := 0; i < w*h; i++ {
		fa := 0.0
		if fg != nil {
			fa = float64(fg.Pix[i*4+3]) / 255
		}
		a := paneA + (1-paneA)*fa
		j := i * 4
		if pre != nil && post != nil && (pre[j] != post[j] || pre[j+1] != post[j+1] || pre[j+2] != post[j+2]) {
			a = 1 // text pixel
		}
		v := int(a*255 + .5)
		if v > 255 {
			v = 255
		}
		out[i] = uint8(v)
	}
	return out
}
