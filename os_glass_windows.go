//go:build windows

package main

// Real background blur for the liquid-glass look comes only from the OS
// compositor, applied to the SAME layered hover-panel / compact-bar HWND
// (no underlay window), chosen by build number (osGlassMethodFor):
//   - Win11 22H2+ (build ≥ 22621): DWMWA_SYSTEMBACKDROP_TYPE=38 →
//     DWMSBT_TRANSIENTWINDOW (Desktop Acrylic) + DwmExtendFrameIntoClientArea(-1);
//     ACCENT_ENABLE_BLURBEHIND was removed in 22H2.
//   - Win10 1803 … Win11 21H2: SetWindowCompositionAttribute accent
//     ACCENT_ENABLE_ACRYLICBLURBEHIND (4).
//   - older Win10: accent BLURBEHIND (3).
// If the DWM call fails we try the accent; if that fails too the window stays
// opaque drawn glass. No screen capture, no WDA_EXCLUDEFROMCAPTURE, nothing
// on WM_MOUSEMOVE; the region is rebuilt only when the panel size changes.
//
// It is used only in 稳定清晰 mode (毛玻璃 / 环境响应 keep their own
// backgrounds) and only while 透光强度 > 0.

import (
	"math"
	"syscall"
	"unsafe"
)

var (
	pRtlGetVersion = ntdllGlass.NewProc("RtlGetVersion")
	ntdllGlass     = syscall.NewLazyDLL("ntdll.dll")

	osGlassChecked   bool
	osGlassSupported bool
	osGlassFailed    bool
	osGlassBlurOn    bool
	osGlassRgnW      int32
	osGlassRgnH      int32
	osGlassBuild     uint32
	osGlassActive    int
	osGlassDarkSet   bool
	osGlassAP        accentPolicy
	osGlassSyncing   bool

	// Filled by paintPreviewForegroundToDC for the plan step in draw().
	osGlassPreText []byte
	osGlassFG      *gcanvas
)

type osVersionInfo struct {
	Size                         uint32
	Major, Minor, Build, Platfom uint32
	CSD                          [128]uint16
}

func osGlassOSOK() bool {
	if osGlassChecked {
		return osGlassSupported
	}
	osGlassChecked = true
	if pRtlGetVersion.Find() != nil {
		return false
	}
	var vi osVersionInfo
	vi.Size = uint32(unsafe.Sizeof(vi))
	call(pRtlGetVersion, uintptr(unsafe.Pointer(&vi)))
	osGlassSupported = vi.Major >= 10
	osGlassBuild = vi.Build
	logApp("os glass: windows " + itoaU(vi.Major) + "." + itoaU(vi.Minor) + " build " + itoaU(vi.Build) + " supported=" + boolStr(osGlassSupported))
	return osGlassSupported
}

// osGlassWanted reports whether the panel should be translucent over the
// OS-blurred desktop right now.
func osGlassWanted() bool {
	return preview != 0 && !frostedActive && !liveRequested && !previewPlain && !legacyPreview &&
		cfg.FrostedTransmission > 0 && !osGlassFailed && osGlassOSOK()
}

// osGlassShowing: the blur is only switched on once the panel is fully
// open (or the compact bar is showing), so the hover fade never shows a
// blurred rectangle ahead of the content.
func osGlassShowing() bool {
	if !osGlassWanted() {
		return false
	}
	if isCompact() {
		return true // the compact bar is the always-visible panel
	}
	return expanded && !animating && previewProgress >= 0.98
}

func osGlassAccent(state int32) bool {
	if pSetWindowComposition.Find() != nil {
		return false
	}
	// Package-level storage: data.Data is a raw address, so the policy must
	// never live on a movable goroutine stack.
	osGlassAP = accentPolicy{AccentState: state}
	ap := &osGlassAP
	if state == ACCENT_ENABLE_ACRYLICBLURBEHIND {
		// AABBGGRR; a faint tint (alpha must be non-zero for acrylic). The
		// drawn pane on top supplies the real theme tint.
		ap.AccentFlags = 2
		ap.GradientColor = 0x10FFFFFF
		if themeIsDark {
			ap.GradientColor = 0x30201C1C
		}
	}
	data := windowCompositionAttribData{Attribute: WCA_ACCENT_POLICY, Data: uintptr(unsafe.Pointer(ap)), SizeOfData: unsafe.Sizeof(*ap)}
	return call(pSetWindowComposition, preview, uintptr(unsafe.Pointer(&data))) != 0
}

func osGlassDWM(on bool) bool {
	if pDwmSetWindowAttribute.Find() != nil || pDwmExtendFrame.Find() != nil {
		return false
	}
	v := int32(1) // DWMSBT_NONE
	margins := frameMargins{}
	if on {
		v = DWMSBT_TRANSIENTWINDOW
		margins = frameMargins{-1, -1, -1, -1}
		dark := int32(0)
		if themeIsDark {
			dark = 1
		}
		call(pDwmSetWindowAttribute, preview, DWMWA_USE_IMMERSIVE_DARK_MODE, uintptr(unsafe.Pointer(&dark)), 4)
		corner := int32(2) // DWMWCP_ROUND
		call(pDwmSetWindowAttribute, preview, DWMWA_WINDOW_CORNER_PREFERENCE, uintptr(unsafe.Pointer(&corner)), 4)
		osGlassDarkSet = themeIsDark
	}
	hr := call(pDwmSetWindowAttribute, preview, DWMWA_SYSTEMBACKDROP_TYPE, uintptr(unsafe.Pointer(&v)), 4)
	if hr != 0 {
		return false
	}
	return call(pDwmExtendFrame, preview, uintptr(unsafe.Pointer(&margins))) == 0
}

func setOSGlassBlur(on bool) {
	if preview == 0 || on == osGlassBlurOn {
		return
	}
	if !on {
		switch osGlassActive {
		case osGlassMethodDWM:
			osGlassDWM(false)
		case osGlassMethodAcrylic, osGlassMethodBlur:
			osGlassAccent(ACCENT_DISABLED)
		}
		osGlassActive = osGlassMethodNone
		osGlassBlurOn = false
		if osGlassRgnW != 0 {
			call(pSetWindowRgn, preview, 0, 1)
			osGlassRgnW, osGlassRgnH = 0, 0
		}
		return
	}
	m := osGlassMethodFor(osGlassBuild)
	ok := false
	if m == osGlassMethodDWM {
		if ok = osGlassDWM(true); !ok {
			logApp("os glass: DWM system backdrop failed; trying accent acrylic")
			osGlassDWM(false)
			m = osGlassMethodAcrylic
		}
	}
	if !ok && m == osGlassMethodAcrylic {
		ok = osGlassAccent(ACCENT_ENABLE_ACRYLICBLURBEHIND)
	}
	if !ok && m == osGlassMethodBlur {
		ok = osGlassAccent(ACCENT_ENABLE_BLURBEHIND)
	}
	if !ok {
		osGlassFailed = true // opaque drawn glass for this run
		logApp("os glass: no OS backdrop available; opaque drawn-glass fallback")
		osGlassBlurOn = false
		previewSurface.valid = false
		return
	}
	logApp("os glass: on via " + osGlassMethodName(m))
	osGlassActive = m
	osGlassBlurOn = true
}

// syncOSGlass turns the accent blur on/off to match the current state and
// clips it to the rounded panel. Cheap: only acts on a change.
func syncOSGlass() {
	// DWM / SetWindowRgn calls can send synchronous messages back into the
	// window procedures; never re-enter (no recursion → no stack overflow).
	if preview == 0 || osGlassSyncing {
		return
	}
	osGlassSyncing = true
	defer func() { osGlassSyncing = false }()
	want := osGlassShowing()
	if want != osGlassBlurOn {
		setOSGlassBlur(want)
		previewSurface.valid = false
	}
	if osGlassBlurOn && osGlassActive == osGlassMethodDWM && osGlassDarkSet != themeIsDark {
		dark := int32(0)
		if themeIsDark {
			dark = 1
		}
		call(pDwmSetWindowAttribute, preview, DWMWA_USE_IMMERSIVE_DARK_MODE, uintptr(unsafe.Pointer(&dark)), 4)
		osGlassDarkSet = themeIsDark
	}
	if osGlassBlurOn {
		// Rounded clip, rebuilt only when the panel SIZE changes (never on
		// mouse move / drag; moving the window does not touch it).
		_, _, pw, ph, _ := previewGeometry()
		if pw != osGlassRgnW || ph != osGlassRgnH {
			r := int(math.Round(2 * previewCornerRadius * panelFactor() * dpi))
			if region := call(pCreateRoundRectRgn, 0, 0, uintptr(pw+1), uintptr(ph+1), uintptr(r), uintptr(r)); region != 0 {
				if call(pSetWindowRgn, preview, region, 1) == 0 {
					call(pDeleteObject, region)
				} else {
					osGlassRgnW, osGlassRgnH = pw, ph
				}
			}
		}
	}
}

func itoaU(v uint32) string {
	if v == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
