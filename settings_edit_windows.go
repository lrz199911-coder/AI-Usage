//go:build windows

package main

// Theme and restyle the native EDIT controls so they always match the
// Soft3D wells, including after a theme change and on Windows 10/11
// system dark mode (which would otherwise paint some fields black with
// white text and leave others as a classic underlined edit).

import (
	"fmt"
	"math"
	"syscall"
	"unsafe"
)

const (
	GWL_STYLE          = -16
	GWL_EXSTYLE        = -20
	GWLP_WNDPROC       = -4
	WS_EX_CLIENTEDGE   = 0x00000200
	WS_EX_STATICEDGE   = 0x00020000
	WS_EX_WINDOWEDGE   = 0x00000100
	SWP_FRAMECHANGED   = 0x0020
	SWP_NOMOVE         = 0x0002
	EM_SETMARGINS      = 0x00D3
	EC_LEFTRIGHT       = 0x0003
	WM_NCPAINT         = 0x0085
	WM_THEMECHANGED    = 0x031A
	DWMWA_DARKMODE_ALT = 19 // older attribute number, also set for good measure
	OPAQUE_BK          = 2
)

var (
	uxTheme           = syscall.NewLazyDLL("uxtheme.dll")
	pSetWindowTheme   = uxTheme.NewProc("SetWindowTheme")
	pAllowDarkModeWnd = uxTheme.NewProc("AllowDarkModeForWindow")
	pGetWindowLongPtr = u32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtr = u32.NewProc("SetWindowLongPtrW")
	pCallWindowProc   = u32.NewProc("CallWindowProcW")
	pRedrawWindow     = u32.NewProc("RedrawWindow")
	editOrigProc      uintptr
	editProcCallback  = syscall.NewCallback(softEditProc)
	settingsEditIDs   = []int{IDC_NAME, IDC_USED, IDC_REMAINING, IDC_BALANCE, IDC_RESET}
)

func nIndex(v int) uintptr { return uintptr(int32(v)) }

//go:uintptrescapes
func callSoft(p *syscall.LazyProc, a ...uintptr) (ok bool, v uintptr) {
	if p == nil {
		return false, 0
	}
	defer func() {
		if rec := recover(); rec != nil {
			name := ""
			if p != nil {
				name = p.Name
			}
			logApp("api " + name + " failed: " + panicText(rec))
			ok, v = false, 0
		}
	}()
	if err := p.Find(); err != nil {
		return false, 0
	}
	r, _, _ := p.Call(a...)
	return true, r
}

func panicText(rec any) string {
	return fmt.Sprint(rec)
}

func applyEditChrome(h uintptr) {
	if h == 0 {
		return
	}
	if !enterEditChrome() {
		return
	}
	defer leaveEditChrome()
	defer func() {
		if rec := recover(); rec != nil {
			logPanic("applyEditChrome", rec)
		}
	}()
	// Empty strings (not NULL) disable visual styles on the control.
	// Must not re-enter this function: SetWindowTheme posts WM_THEMECHANGED
	// synchronously to the subclassed EDIT.
	if pSetWindowTheme.Find() == nil {
		empty := utf("")
		callSoft(pSetWindowTheme, h, uintptr(unsafe.Pointer(empty)), uintptr(unsafe.Pointer(empty)))
	}
	style := call(pGetWindowLongPtr, h, nIndex(GWL_STYLE))
	if style != 0 {
		style &^= uintptr(WS_BORDER)
		call(pSetWindowLongPtr, h, nIndex(GWL_STYLE), style)
	}
	ex := call(pGetWindowLongPtr, h, nIndex(GWL_EXSTYLE))
	if ex != 0 {
		ex &^= uintptr(WS_EX_CLIENTEDGE | WS_EX_STATICEDGE | WS_EX_WINDOWEDGE)
		call(pSetWindowLongPtr, h, nIndex(GWL_EXSTYLE), ex)
	}
	if themeIsDark {
		callSoft(pAllowDarkModeWnd, h, 1)
	} else {
		callSoft(pAllowDarkModeWnd, h, 0)
	}
	sc := settingsLayoutScale()
	if sc < 0.1 {
		sc = 0.1
	}
	pad := uintptr(int32(math.Round(4 * sc)))
	send(h, EM_SETMARGINS, EC_LEFTRIGHT, pad|(pad<<16))
	call(pSetWindowPos, h, 0, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE|SWP_FRAMECHANGED)
	call(pInvalidateRect, h, 0, 1)
}

func hookEdit(h uintptr) {
	if h == 0 {
		return
	}
	orig := call(pGetWindowLongPtr, h, nIndex(GWLP_WNDPROC))
	if orig == 0 || orig == editProcCallback {
		logApp("hookEdit skipped: missing original proc")
		return
	}
	if editOrigProc == 0 {
		editOrigProc = orig
	}
	if call(pSetWindowLongPtr, h, nIndex(GWLP_WNDPROC), editProcCallback) == 0 {
		logApp("hookEdit SetWindowLongPtr failed")
	}
}

func softEditProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	defer func() {
		if rec := recover(); rec != nil {
			logPanic("softEditProc", rec)
		}
	}()
	switch m {
	case WM_NCPAINT:
		return 0
	case WM_ERASEBKGND:
		paintEditBackground(hwnd, wp)
		return 1
	case WM_THEMECHANGED:
		// Do not call SetWindowTheme again here (that is what crashed
		// Settings open). Just drop the system frame and repaint.
		if enterEditChrome() {
			style := call(pGetWindowLongPtr, hwnd, nIndex(GWL_STYLE))
			if style != 0 {
				style &^= uintptr(WS_BORDER)
				call(pSetWindowLongPtr, hwnd, nIndex(GWL_STYLE), style)
			}
			ex := call(pGetWindowLongPtr, hwnd, nIndex(GWL_EXSTYLE))
			if ex != 0 {
				ex &^= uintptr(WS_EX_CLIENTEDGE | WS_EX_STATICEDGE | WS_EX_WINDOWEDGE)
				call(pSetWindowLongPtr, hwnd, nIndex(GWL_EXSTYLE), ex)
			}
			leaveEditChrome()
		}
		call(pInvalidateRect, hwnd, 0, 1)
		if editOrigProc != 0 {
			return call(pCallWindowProc, editOrigProc, hwnd, uintptr(m), wp, lp)
		}
		return 0
	}
	if editOrigProc != 0 {
		return call(pCallWindowProc, editOrigProc, hwnd, uintptr(m), wp, lp)
	}
	return call(pDefWindowProc, hwnd, uintptr(m), wp, lp)
}

func paintEditBackground(hwnd, dc uintptr) {
	if dc == 0 {
		return
	}
	var rr rect
	call(pGetClientRect, hwnd, uintptr(unsafe.Pointer(&rr)))
	br := editWellBrush()
	if br != 0 {
		call(pFillRect, dc, uintptr(unsafe.Pointer(&rr)), br)
	}
}

func editWellBrush() uintptr {
	if svWellBrush == 0 {
		svWellBrush = call(pCreateSolidBrush, rgb(editWellRGB()))
	}
	return svWellBrush
}

func disposeEditBrush() {
	if svWellBrush != 0 {
		call(pDeleteObject, svWellBrush)
		svWellBrush = 0
	}
}

func colorSettingsEdits() {
	defer func() {
		if rec := recover(); rec != nil {
			logPanic("colorSettingsEdits", rec)
		}
	}()
	disposeEditBrush()
	settingsWellColor = editWellRGB()
	_ = editWellBrush()
	for _, id := range settingsEditIDs {
		if h := ctl[id]; h != 0 {
			applyEditChrome(h)
			call(pInvalidateRect, h, 0, 1)
			callSoft(pRedrawWindow, h, 0, 0, 0x0105) // RDW_INVALIDATE|RDW_ERASE|RDW_UPDATENOW
		}
	}
}

func applySettingsCaptionTheme() {
	if settings == 0 {
		return
	}
	defer func() {
		if rec := recover(); rec != nil {
			logPanic("applySettingsCaptionTheme", rec)
		}
	}()
	var dark int32
	if themeIsDark {
		dark = 1
	}
	callSoft(pDwmSetWindowAttribute, settings, DWMWA_USE_IMMERSIVE_DARK_MODE, uintptr(unsafe.Pointer(&dark)), 4)
	callSoft(pDwmSetWindowAttribute, settings, DWMWA_DARKMODE_ALT, uintptr(unsafe.Pointer(&dark)), 4)
}
