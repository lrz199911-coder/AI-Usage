//go:build windows

package main

// Bot-AI-10: 「关闭时最小化到托盘，不退出」 notification-area icon, ported from
// the Subspace 1.4.1 tray implementation (pure syscall, no x/sys).
//
// * Option ON: the tray icon is shown; the app's close action (menu 退出 /
//   Alt+F4 on the dock) hides dock + panel + settings instead of quitting.
// * Tray left/double click restores the dock; right click: 显示 / 设置 / 退出.
// * 退出 in the tray menu really quits. TaskbarCreated re-adds the icon.
// * An external WM_CLOSE (a second launch / mode switch) still quits, so a
//   second launch replaces the hidden instance with a visible one.

import (
	"syscall"
	"unsafe"
)

var (
	shell32                = syscall.NewLazyDLL("shell32.dll")
	pShellNotifyIcon       = shell32.NewProc("Shell_NotifyIconW")
	pRegisterWindowMessage = u32.NewProc("RegisterWindowMessageW")
	pSetMenuDefaultItem    = u32.NewProc("SetMenuDefaultItem")
)

const (
	nimAdd         = 0
	nimModify      = 1
	nimDelete      = 2
	nifMessage     = 0x1
	nifIcon        = 0x2
	nifTip         = 0x4
	nifInfo        = 0x10
	niifInfo       = 0x1
	WM_TRAY        = 0x8000 + 0x42 // WM_APP + 0x42
	WM_SYSCOMMAND  = 0x0112
	SC_CLOSE       = 0xF060
	wmLButtonUpT   = 0x0202
	wmLButtonDblT  = 0x0203
	wmRButtonUpT   = 0x0205
	wmContextMenuT = 0x007B
	mfSeparator    = 0x800
	trayUID        = 1
	M_TRAY_SHOW    = 601
	M_TRAY_SET     = 602
	M_TRAY_QUIT    = 603
	M_QUIT_REAL    = 604
)

type guid16 struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         guid16
	HBalloonIcon     uintptr
}

var (
	msgTaskbarCreated uint32
	trayAdded         bool
	hiddenToTray      bool
	trayNoticeShown   bool
	trayIcon          uintptr
)

func initTray() {
	r := call(pRegisterWindowMessage, uintptr(unsafe.Pointer(utf("TaskbarCreated"))))
	msgTaskbarCreated = uint32(r)
	if cfg.CloseToTray {
		trayAdd()
	}
}

func copyUTF16(dst []uint16, s string) {
	u, _ := syscall.UTF16FromString(s)
	if len(u) > len(dst) {
		u = append(u[:len(dst)-1], 0)
	}
	copy(dst, u)
}

func trayData() notifyIconData {
	var d notifyIconData
	d.CbSize = uint32(unsafe.Sizeof(d))
	d.HWnd = dock
	d.UID = trayUID
	return d
}

func trayAdd() {
	if dock == 0 || trayAdded {
		return
	}
	if trayIcon == 0 {
		trayIcon = loadAppIcon(s(16))
		if trayIcon == 0 {
			trayIcon = appIcon
		}
	}
	d := trayData()
	d.UFlags = nifMessage | nifIcon | nifTip
	d.UCallbackMessage = WM_TRAY
	d.HIcon = trayIcon
	copyUTF16(d.SzTip[:], "AI 用量速览")
	trayAdded = call(pShellNotifyIcon, nimAdd, uintptr(unsafe.Pointer(&d))) != 0
	traceEvent("tray add")
}

func trayRemove() {
	if !trayAdded {
		return
	}
	d := trayData()
	call(pShellNotifyIcon, nimDelete, uintptr(unsafe.Pointer(&d)))
	trayAdded = false
}

func trayBalloon(title, text string) {
	if !trayAdded {
		return
	}
	d := trayData()
	d.UFlags = nifInfo
	d.DwInfoFlags = niifInfo
	copyUTF16(d.SzInfoTitle[:], title)
	copyUTF16(d.SzInfo[:], text)
	call(pShellNotifyIcon, nimModify, uintptr(unsafe.Pointer(&d)))
}

// setCloseToTray applies the setting: the icon exists while the option is on.
func setCloseToTray(on bool) {
	if on {
		trayAdd()
		return
	}
	if hiddenToTray {
		restoreFromTray()
	}
	trayRemove()
}

// closeAction is what the app's own close/exit command does.
func closeAction() {
	if cfg.CloseToTray {
		hideToTray()
		return
	}
	call(pDestroyWindow, dock)
}

func hideToTray() {
	trayAdd()
	if !trayAdded { // never strand the user without any visible UI
		call(pDestroyWindow, dock)
		return
	}
	requestPreview(false)
	if preview != 0 {
		call(pShowWindow, preview, SW_HIDE)
	}
	if settings != 0 {
		call(pShowWindow, settings, SW_HIDE)
	}
	hiddenToTray = true
	call(pShowWindow, dock, SW_HIDE)
	saveConfig()
	if !trayNoticeShown {
		trayNoticeShown = true
		trayBalloon("AI 用量速览仍在运行", "已最小化到托盘。单击图标恢复悬浮窗，右键可选择「退出」。")
	}
}

func restoreFromTray() {
	wasHidden := hiddenToTray
	hiddenToTray = false
	if isCompact() {
		enterCompactMode()
	} else {
		reposition()
		if dock != 0 {
			call(pShowWindow, dock, SW_SHOWNOACTIVATE)
			presentLayered(dock, true)
		}
	}
	if wasHidden && settings != 0 { // it was open when we hid; bring it back
		call(pShowWindow, settings, SW_SHOW)
	}
}

func trayMenu() {
	menu := call(pCreatePopupMenu)
	if menu == 0 {
		return
	}
	add := func(id int, label string) {
		call(pAppendMenu, menu, MF_STRING, uintptr(id), uintptr(unsafe.Pointer(utf(label))))
	}
	add(M_TRAY_SHOW, "显示")
	add(M_TRAY_SET, "设置")
	call(pAppendMenu, menu, mfSeparator, 0, 0)
	add(M_TRAY_QUIT, "退出")
	call(pSetMenuDefaultItem, menu, M_TRAY_SHOW, 0)
	var p point
	call(pGetCursorPos, uintptr(unsafe.Pointer(&p)))
	call(pSetForegroundWindow, dock)
	id := call(pTrackPopupMenu, menu, TPM_LEFTALIGN|TPM_RIGHTBUTTON|TPM_RETURNCMD, uintptr(p.X), uintptr(p.Y), 0, dock, 0)
	call(pPostMessage, dock, 0, 0, 0) // WM_NULL so the menu dismisses correctly
	call(pDestroyMenu, menu)
	switch id {
	case M_TRAY_SHOW:
		restoreFromTray()
	case M_TRAY_SET:
		restoreFromTray()
		openSettings(-1)
	case M_TRAY_QUIT:
		call(pDestroyWindow, dock)
	}
}

// trayDockMessage handles tray-related dock messages; ok=true if consumed.
func trayDockMessage(m uint32, wp, lp uintptr) (uintptr, bool) {
	if msgTaskbarCreated != 0 && m == msgTaskbarCreated {
		trayAdded = false
		if cfg.CloseToTray {
			trayAdd()
		}
		return 0, true
	}
	switch m {
	case WM_TRAY:
		switch uint32(lp) & 0xFFFF {
		case wmLButtonUpT, wmLButtonDblT:
			restoreFromTray()
		case wmRButtonUpT, wmContextMenuT:
			trayMenu()
		}
		return 0, true
	case WM_SYSCOMMAND:
		if wp&0xFFF0 == SC_CLOSE {
			closeAction()
			return 0, true
		}
	}
	return 0, false
}
