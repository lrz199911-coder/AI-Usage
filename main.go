//go:build windows

// AI Quota Float - a small native Windows floating AI usage dashboard.
// No network access, no third-party modules, and no runtime installation.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	WS_POPUP                        = 0x80000000
	WS_VISIBLE                      = 0x10000000
	WS_CHILD                        = 0x40000000
	WS_BORDER                       = 0x00800000
	WS_VSCROLL                      = 0x00200000
	WS_TABSTOP                      = 0x00010000
	WS_CAPTION                      = 0x00C00000
	WS_SYSMENU                      = 0x00080000
	WS_MINIMIZEBOX                  = 0x00020000
	WS_EX_TOPMOST                   = 0x00000008
	WS_EX_TOOLWINDOW                = 0x00000080
	WS_EX_APPWINDOW                 = 0x00040000
	WS_EX_LAYERED                   = 0x00080000
	WS_EX_NOREDIRECTIONBITMAP       = 0x00200000
	LWA_ALPHA                       = 0x00000002
	DWMWA_SYSTEMBACKDROP_TYPE       = 38
	DWMWA_WINDOW_CORNER_PREFERENCE  = 33
	DWMWA_USE_IMMERSIVE_DARK_MODE   = 20
	DWMSBT_TRANSIENTWINDOW          = 3
	ES_AUTOHSCROLL                  = 0x0080
	LBS_NOTIFY                      = 0x0001
	CBS_DROPDOWNLIST                = 0x0003
	BS_PUSHBUTTON                   = 0x0000
	WM_CREATE                       = 0x0001
	WM_DESTROY                      = 0x0002
	WM_DPICHANGED                   = 0x02E0
	WM_MOVE                         = 0x0003
	WM_PAINT                        = 0x000F
	WM_CLOSE                        = 0x0010
	WM_ERASEBKGND                   = 0x0014
	WM_COMMAND                      = 0x0111
	WM_HSCROLL                      = 0x0114
	TBS_NOTICKS                     = 0x0010
	TBM_GETPOS                      = 0x0400
	TBM_SETPOS                      = 0x0405
	TBM_SETRANGEMIN                 = 0x0407
	TBM_SETRANGEMAX                 = 0x0408
	TIMER_SLIDER_APPLY              = 10
	TIMER_SETTINGS_LAYOUT           = 11
	WM_TIMER                        = 0x0113
	WM_MOUSEMOVE                    = 0x0200
	WM_LBUTTONDOWN                  = 0x0201
	WM_LBUTTONUP                    = 0x0202
	WM_RBUTTONUP                    = 0x0205
	WM_MOUSELEAVE                   = 0x02A3
	TIMER_IDLE_HOVER                = 5 // run even while the preview is closed
	TIMER_AMBIENT_SAMPLE            = 6
	TIMER_FROSTED_AMBIENT           = 7 // slow UI-thread environmental sampling
	TIMER_FROST_DRAG                = 8 // asynchronous drag background worker
	WM_SETFONT                      = 0x0030
	LB_ADDSTRING                    = 0x0180
	LB_RESETCONTENT                 = 0x0184
	LB_SETCURSEL                    = 0x0186
	LB_GETCURSEL                    = 0x0188
	LBN_SELCHANGE                   = 1
	EN_CHANGE                       = 0x0300
	CB_ADDSTRING                    = 0x0143
	CB_GETCURSEL                    = 0x0147
	CB_SETCURSEL                    = 0x014E
	EM_SETLIMITTEXT                 = 0x00C5
	SW_SHOW                         = 5
	SW_SHOWNOACTIVATE               = 4
	SW_HIDE                         = 0
	SWP_NOACTIVATE                  = 0x0010
	SWP_NOZORDER                    = 0x0004
	SWP_SHOWWINDOW                  = 0x0040
	DT_LEFT                         = 0x0000
	DT_CENTER                       = 0x0001
	DT_RIGHT                        = 0x0002
	DT_VCENTER                      = 0x0004
	DT_SINGLELINE                   = 0x0020
	DT_END_ELLIPSIS                 = 0x8000
	DT_NOPREFIX                     = 0x0800
	TRANSPARENT                     = 1
	TME_LEAVE                       = 0x00000002
	PS_SOLID                        = 0
	SRCCOPY                         = 0x00CC0020
	IDC_LIST                        = 101
	IDC_NAME                        = 201
	IDC_REMAINING                   = 202
	IDC_USED                        = 203
	IDC_RESET                       = 204
	IDC_CYCLE                       = 205
	IDC_DISPLAY_MODE                = 206
	IDC_BALANCE                     = 207
	IDC_LABEL_USED                  = 208
	IDC_LABEL_REMAIN                = 209
	IDC_LABEL_BALANCE               = 210
	IDC_LABEL_CYCLE                 = 211
	IDC_ADD                         = 301
	IDC_DELETE                      = 302
	IDC_APPLY                       = 303
	IDC_SAVE                        = 304
	IDC_REFILL                      = 305
	IDC_DOCK_SIZE                   = 401
	IDC_PANEL_SIZE                  = 402
	IDC_VISIBLE_COUNT               = 403
	IDC_PANEL_SLIDER                = 404
	IDC_PANEL_SCALE_LABEL           = 405
	IDC_FROSTED_SLIDER              = 406
	IDC_FROSTED_LABEL               = 407
	M_SETTINGS                      = 501
	M_COLLAPSE                      = 502
	M_EXIT                          = 503
	M_MODE_SAFE                     = 510
	M_MODE_FROSTED                  = 511
	M_MODE_LIVE                     = 512
	M_MODE_INFO                     = 513
	M_GLASS_FROSTED                 = 514
	M_GLASS_LIQUID                  = 515
	MF_STRING                       = 0x00000000
	MF_CHECKED                      = 0x00000008
	TPM_LEFTALIGN                   = 0
	TPM_RIGHTBUTTON                 = 2
	TPM_RETURNCMD                   = 0x0100
	SWP_NOSIZE                      = 0x0001
	MONITOR_DEFAULTTONEAREST        = 2
	WCA_ACCENT_POLICY               = 19
	ACCENT_DISABLED                 = 0
	ACCENT_ENABLE_BLURBEHIND        = 3
	ACCENT_ENABLE_ACRYLICBLURBEHIND = 4
)

var (
	comctl                  = syscall.NewLazyDLL("comctl32.dll")
	pInitCommonControls     = comctl.NewProc("InitCommonControls")
	pInitCommonControlsEx   = comctl.NewProc("InitCommonControlsEx")
	u32                     = syscall.NewLazyDLL("user32.dll")
	g32                     = syscall.NewLazyDLL("gdi32.dll")
	k32                     = syscall.NewLazyDLL("kernel32.dll")
	pRegisterClassEx        = u32.NewProc("RegisterClassExW")
	pCreateWindow           = u32.NewProc("CreateWindowExW")
	pDefWindowProc          = u32.NewProc("DefWindowProcW")
	pDispatchMessage        = u32.NewProc("DispatchMessageW")
	pTranslateMessage       = u32.NewProc("TranslateMessage")
	pGetMessage             = u32.NewProc("GetMessageW")
	pShowWindow             = u32.NewProc("ShowWindow")
	pEnableWindow           = u32.NewProc("EnableWindow")
	pUpdateWindow           = u32.NewProc("UpdateWindow")
	pDestroyWindow          = u32.NewProc("DestroyWindow")
	pPostQuitMessage        = u32.NewProc("PostQuitMessage")
	pSetWindowPos           = u32.NewProc("SetWindowPos")
	pSetWindowText          = u32.NewProc("SetWindowTextW")
	pGetWindowText          = u32.NewProc("GetWindowTextW")
	pGetWindowTextLength    = u32.NewProc("GetWindowTextLengthW")
	pSendMessage            = u32.NewProc("SendMessageW")
	pInvalidateRect         = u32.NewProc("InvalidateRect")
	pBeginPaint             = u32.NewProc("BeginPaint")
	pEndPaint               = u32.NewProc("EndPaint")
	pGetClientRect          = u32.NewProc("GetClientRect")
	pGetSystemMetrics       = u32.NewProc("GetSystemMetrics")
	pGetCursorPos           = u32.NewProc("GetCursorPos")
	pGetWindowRect          = u32.NewProc("GetWindowRect")
	pPostMessage            = u32.NewProc("PostMessageW")
	pFindWindow             = u32.NewProc("FindWindowW")
	pIsWindowVisible        = u32.NewProc("IsWindowVisible")
	pSetLayeredWindowAttrs  = u32.NewProc("SetLayeredWindowAttributes")
	pSetCapture             = u32.NewProc("SetCapture")
	pReleaseCapture         = u32.NewProc("ReleaseCapture")
	pTrackMouseEvent        = u32.NewProc("TrackMouseEvent")
	pSetWindowRgn           = u32.NewProc("SetWindowRgn")
	pCreateRoundRectRgn     = g32.NewProc("CreateRoundRectRgn")
	pCreateCompatibleDC     = g32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = g32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = g32.NewProc("SelectObject")
	pDeleteObject           = g32.NewProc("DeleteObject")
	pDeleteDC               = g32.NewProc("DeleteDC")
	pCreateSolidBrush       = g32.NewProc("CreateSolidBrush")
	pCreatePen              = g32.NewProc("CreatePen")
	pRoundRect              = g32.NewProc("RoundRect")
	pFillRect               = u32.NewProc("FillRect")
	pBitBlt                 = g32.NewProc("BitBlt")
	pSetBkMode              = g32.NewProc("SetBkMode")
	pSetTextColor           = g32.NewProc("SetTextColor")
	pDrawText               = u32.NewProc("DrawTextW")
	pCreateFont             = g32.NewProc("CreateFontW")
	pDeleteMenu             = u32.NewProc("DeleteMenu")
	pCreatePopupMenu        = u32.NewProc("CreatePopupMenu")
	pAppendMenu             = u32.NewProc("AppendMenuW")
	pTrackPopupMenu         = u32.NewProc("TrackPopupMenu")
	pDestroyMenu            = u32.NewProc("DestroyMenu")
	pSetForegroundWindow    = u32.NewProc("SetForegroundWindow")
	pMessageBox             = u32.NewProc("MessageBoxW")
	pLoadCursor             = u32.NewProc("LoadCursorW")
	pSetTimer               = u32.NewProc("SetTimer")
	pKillTimer              = u32.NewProc("KillTimer")
	pGetDpiForSystem        = u32.NewProc("GetDpiForSystem")
	pMonitorFromPoint       = u32.NewProc("MonitorFromPoint")
	pGetMonitorInfo         = u32.NewProc("GetMonitorInfoW")
	pSetDpiAware            = u32.NewProc("SetProcessDPIAware")
	pSetDpiContext          = u32.NewProc("SetProcessDpiAwarenessContext")
	pSetWindowComposition   = u32.NewProc("SetWindowCompositionAttribute")
	dwmDLL                  = syscall.NewLazyDLL("dwmapi.dll")
	pDwmSetWindowAttribute  = dwmDLL.NewProc("DwmSetWindowAttribute")
	pDwmExtendFrame         = dwmDLL.NewProc("DwmExtendFrameIntoClientArea")
	pGetModuleHandle        = k32.NewProc("GetModuleHandleW")
	pLoadImage              = u32.NewProc("LoadImageW")
	pDrawIconEx             = u32.NewProc("DrawIconEx")
)

type rect struct{ L, T, R, B int32 }
type paintStruct struct {
	HDC       uintptr
	Erase     int32
	RcPaint   rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}
type wndClass struct {
	Size                               uint32
	Style                              uint32
	Callback                           uintptr
	ClassExtra                         int32
	WindowExtra                        int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}
type msg struct {
	Hwnd           uintptr
	Message        uint32
	_              uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type trackMouse struct {
	Size      uint32
	Flags     uint32
	Hwnd      uintptr
	HoverTime uint32
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

func activeMonitorRect() rect {
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	cx := cfg.Right - s(20)
	cy := cfg.Top + s(20)
	coords := uintptr(uint64(uint32(cx)) | uint64(uint32(cy))<<32)
	hm := call(pMonitorFromPoint, coords, MONITOR_DEFAULTTONEAREST)
	if hm != 0 && call(pGetMonitorInfo, hm, uintptr(unsafe.Pointer(&mi))) != 0 {
		return mi.Work
	}
	sw, sh := int32(call(pGetSystemMetrics, 0)), int32(call(pGetSystemMetrics, 1))
	if sw < 1 {
		sw = 1920
	}
	if sh < 1 {
		sh = 1080
	}
	return rect{0, 0, sw, sh}
}

type accentPolicy struct {
	AccentState   int32
	AccentFlags   int32
	GradientColor uint32
	AnimationId   int32
}
type windowCompositionAttribData struct {
	Attribute  uint32
	Data       uintptr
	SizeOfData uintptr
}

type frameMargins struct{ Left, Right, Top, Bottom int32 }

type initCommonControlsEx struct {
	Size    uint32
	Classes uint32
}

// Read both v1.0 ("used") and v1.1 ("remaining") config files.
// When upgrading, keep the existing actual usage: remaining = total - used.
// Saving always writes the new "remaining" field only.
func (m *Model) UnmarshalJSON(data []byte) error {
	var raw struct {
		Name        string   `json:"name"`
		Used        *float64 `json:"used"`
		Remaining   *float64 `json:"remaining"`
		Total       float64  `json:"total"`
		ResetAt     string   `json:"reset_at"`
		Cycle       string   `json:"cycle"`
		DisplayMode string   `json:"display_mode"`
		Balance     float64  `json:"balance"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*m = Model{Name: raw.Name, Total: raw.Total, ResetAt: raw.ResetAt, Cycle: raw.Cycle, DisplayMode: normalizeDisplayMode(raw.DisplayMode), Balance: raw.Balance}
	switch {
	case raw.Remaining != nil:
		m.Remaining = *raw.Remaining
	case raw.Used != nil:
		m.Remaining = raw.Total - *raw.Used
	default:
		m.Remaining = raw.Total
	}
	return nil
}

var (
	dock                                                                                    uintptr
	preview                                                                                 uintptr
	backdrop                                                                                uintptr
	nativeAcrylic                                                                           bool
	glassEnabled                                                                            bool
	safeMode                                                                                bool
	preferNative                                                                            bool
	settings                                                                                uintptr
	ctl                                                                                     map[int]uintptr
	hInst                                                                                   uintptr
	expanded                                                                                = false // target expanded state
	previewProgress                                                                         float64 // 0 hidden, 1 completely visible
	transitionFrom, transitionTo                                                            float64
	transitionStarted                                                                       time.Time
	transitionDuration                                                                      time.Duration
	animating                                                                               = false
	lastInside                                                                              time.Time
	fontRegular, fontBold, fontSmall, fontSettingTitle                                      uintptr
	fontCompact, fontMini, fontPreviewTitle, fontPercent, fontDock, fontGlassSmall, appIcon uintptr
	liveRequested, liveInitAttempted                                                        bool
	liveOpenedAt                                                                            time.Time
	previewPlain                                                                            bool   // Real-time mode uses a normal, paintable HWND; capture never owns its visibility.
	loading                                                                                        = false
	editorDisplayedMode                                                                     string = displayQuota
	utfSlots                                                                                [256]*uint16
	utfIndex                                                                                int
	sliderDirty                                                                             bool
	sliderAppliedAt                                                                         time.Time
)

func utf(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	// Retain temporary UTF-16 buffers across the Win32 API boundary.
	utfSlots[utfIndex%len(utfSlots)] = p
	utfIndex++
	return p
}
func s(n int) int32          { return int32(math.Round(float64(n) * dip())) }
func ir(l, t, r, b int) rect { return rect{s(l), s(t), s(r), s(b)} }

// call / send take pointers converted to uintptr (uintptr(unsafe.Pointer(&x))).
// go:uintptrescapes makes such operands escape to the heap so a goroutine
// stack move (stack growth inside deep window-procedure callbacks) can never
// leave Windows writing to / reading from a stale stack address.
//
//go:uintptrescapes
func call(p *syscall.LazyProc, a ...uintptr) uintptr { v, _, _ := p.Call(a...); return v }
func cr(r, g, b uint32) uintptr                      { return uintptr(r | (g << 8) | (b << 16)) }
func rgb(hex uint32) uintptr                         { return cr((hex>>16)&255, (hex>>8)&255, hex&255) }
func getText(h uintptr) string {
	n := call(pGetWindowTextLength, h)
	buf := make([]uint16, n+2)
	call(pGetWindowText, h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return strings.TrimSpace(syscall.UTF16ToString(buf))
}
func setText(h uintptr, v string) { call(pSetWindowText, h, uintptr(unsafe.Pointer(utf(v)))) }

//go:uintptrescapes
func send(h uintptr, m uint32, w, l uintptr) uintptr { return call(pSendMessage, h, uintptr(m), w, l) }
func invalidate(h uintptr)                           { call(pInvalidateRect, h, 0, 0) }
func message(title, body string) {
	call(pMessageBox, settings, uintptr(unsafe.Pointer(utf(body))), uintptr(unsafe.Pointer(utf(title))), 0x30)
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "AIQuotaFloat", "usage.json")
}
func defaults() Config {
	sw := int32(call(pGetSystemMetrics, 0))
	if sw < 500 {
		sw = 1280
	}
	// AI用量 defaults (new installs only; an existing usage.json is kept).
	names := defaultModelNames
	models := make([]Model, len(names))
	for i, n := range names {
		models[i] = Model{Name: n, Remaining: 100, Total: 100, ResetAt: "", Cycle: "none"}
	}
	return Config{Models: models, Right: sw - s(26), Top: s(145), DockSize: sizeMedium, PanelSize: sizeMedium, VisibleCount: defaultVisibleCount, PanelScale: 100, FrostedTransmission: defaultFrostedTransmission, Theme: themeCeramic, ViewMode: viewFull, AntigravityOffered: true}
}
func executableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}
func loadAppIcon(size int32) uintptr {
	// Prefer a sidecar ICO in the executable directory so icon redesigns can be
	// updated without relying on stale Windows resource caches.
	candidates := []string{"AIQuotaFloat_runtime.ico", "AIQuotaFloat.ico"}
	for _, name := range candidates {
		path := filepath.Join(executableDir(), name)
		if _, err := os.Stat(path); err == nil {
			if h := call(pLoadImage, 0, uintptr(unsafe.Pointer(utf(path))), 1, uintptr(size), uintptr(size), 0x0010); h != 0 {
				return h
			}
		}
	}
	return call(pLoadImage, hInst, 1, 1, uintptr(size), uintptr(size), 0)
}

func loadConfig() {
	cfg = defaults()
	applyTheme(cfg.Theme)
	data, err := os.ReadFile(configPath())
	if err != nil {
		return
	}
	var c Config
	if json.Unmarshal(data, &c) != nil {
		return
	}
	if c.Models == nil {
		c.Models = []Model{}
	}
	if len(c.Models) > 32 {
		c.Models = c.Models[:32]
	}
	for i := range c.Models {
		c.Models[i].DisplayMode = normalizeDisplayMode(c.Models[i].DisplayMode)
		if !validBalance(c.Models[i].Balance) {
			c.Models[i].Balance = 0
		}
		// The new editor always uses a 100-point scale. Preserve the prior
		// consumed percentage when loading any older non-100-unit model.
		c.Models[i].Remaining = normalizeRemaining(c.Models[i].Remaining, c.Models[i].Total)
		c.Models[i].Total = quotaTotal
		if c.Models[i].Cycle == "" {
			c.Models[i].Cycle = "none"
		}
	}
	if c.Right > 0 {
		cfg.Right = c.Right
	}
	if c.Top >= 0 {
		cfg.Top = c.Top
	}
	cfg.Models = c.Models
	cfg.DockSize = normalizeSize(c.DockSize)
	cfg.PanelSize = normalizeSize(c.PanelSize)
	cfg.PanelScale = normalizedPanelScale(c.PanelScale, cfg.PanelSize)
	cfg.VisibleCount = normalizeVisibleCount(c.VisibleCount)
	cfg.CloseToTray = c.CloseToTray
	cfg.Theme = normalizeTheme(c.Theme)
	cfg.ViewMode = normalizeViewMode(c.ViewMode)
	cfg.SettingsW, cfg.SettingsH = c.SettingsW, c.SettingsH
	cfg.UsageMetric = normalizeUsageMetric(c.UsageMetric)
	cfg.GlassStyle = c.GlassStyle
	setGlassStyle(cfg.GlassStyle)
	applyTheme(cfg.Theme)
	// Preserve the old V3.8 look if an earlier config has no opacity setting.
	var extra struct {
		FrostedTransmission *int `json:"frosted_transmission"`
	}
	if json.Unmarshal(data, &extra) == nil && extra.FrostedTransmission != nil {
		cfg.FrostedTransmission = normalizeFrostedTransmission(*extra.FrostedTransmission)
	}
	// Existing configs: append one Antigravity model once (never reorder or
	// remove anything). The persisted flag keeps a later deletion permanent.
	models, offered := offerAntigravity(cfg.Models, c.AntigravityOffered)
	changed := len(models) != len(cfg.Models) || offered != c.AntigravityOffered
	cfg.Models = models
	cfg.AntigravityOffered = offered
	if changed {
		saveConfig()
	}
}
func saveConfig() {
	path := configPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return
	}
	// Atomic replace: a crash or power loss mid-write can never leave a
	// truncated usage.json (settings are never silently wiped).
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		_ = os.WriteFile(path, data, 0644)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.WriteFile(path, data, 0644)
		_ = os.Remove(tmp)
	}
}
func dateStr(t time.Time) string { return t.Format("2006-01-02 15:04") }
func updateResets() bool {
	now := time.Now()
	changed := false
	for i := range cfg.Models {
		m := &cfg.Models[i]
		if normalizeDisplayMode(m.DisplayMode) == displayMoney {
			continue
		} // Money balances never refill automatically.
		if m.Cycle == "none" {
			continue
		}
		dt, ok := dateParse(m.ResetAt)
		if !ok || dt.After(now) {
			continue
		}
		switch m.Cycle {
		case "daily":
			days := int(now.Sub(dt).Hours()/24) + 1
			if days < 1 {
				days = 1
			}
			dt = dt.AddDate(0, 0, days)
			for !dt.After(now) {
				dt = dt.AddDate(0, 0, 1)
			}
		case "weekly":
			weeks := int(now.Sub(dt).Hours()/168) + 1
			if weeks < 1 {
				weeks = 1
			}
			dt = dt.AddDate(0, 0, 7*weeks)
			for !dt.After(now) {
				dt = dt.AddDate(0, 0, 7)
			}
		case "monthly":
			// Preserve a valid next future local date, including month-end dates.
			for n := 0; n < 2400 && !dt.After(now); n++ {
				yy, mm, _ := dt.Date()
				next := time.Date(yy, mm+1, 1, dt.Hour(), dt.Minute(), 0, 0, time.Local)
				maxDay := next.AddDate(0, 1, -1).Day()
				day := dt.Day()
				if day > maxDay {
					day = maxDay
				}
				dt = time.Date(next.Year(), next.Month(), day, dt.Hour(), dt.Minute(), 0, 0, time.Local)
			}
		default:
			continue
		}
		m.Remaining = m.Total
		m.ResetAt = dateStr(dt)
		changed = true
	}
	return changed
}
func sortedPreviewModels() []Model {
	out := make([]Model, len(cfg.Models))
	copy(out, cfg.Models)
	now := time.Now()
	priority := func(m Model) (int, time.Time) {
		date, ok := dateParse(m.ResetAt)
		if !ok {
			return 2, time.Time{}
		}
		if !date.After(now) {
			return 1, date
		}
		return 0, date
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, ti := priority(out[i])
		pj, tj := priority(out[j])
		if pi != pj {
			return pi < pj
		}
		if pi == 0 && !ti.Equal(tj) {
			return ti.Before(tj)
		}
		if pi == 1 && !ti.Equal(tj) {
			return ti.After(tj)
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func countVisible() int {
	screen := activeMonitorRect()
	maxRows := allVisibleCount
	if screen.B > screen.T {
		available := int(float64(screen.B-screen.T) / dpi / panelFactor())
		// Keep the header, optional footer and outer screen margin visible.
		maxRows = (available - (previewHeader + previewFooterHeight + 10)) / previewRowHeight
	}
	return visibleRows(cfg.VisibleCount, len(cfg.Models), maxRows)
}

// The small icon never changes size. A separate popup panel animates next to it,
// avoiding the blurry text and accidental mouse-leave caused by resizing one HWND.
func dockWidth() int    { return scaledSize(62, cfg.DockSize) }
func dockHeight() int   { return scaledSize(38, cfg.DockSize) }
func previewWidth() int { return int(math.Round(316 * panelFactor())) }
func previewHeight() int {
	n := countVisible()
	hidden := len(cfg.Models) > n
	moneyTail := false
	if !hidden && n > 0 && len(cfg.Models) > 0 {
		models := overviewModels()
		moneyTail = normalizeDisplayMode(models[n-1].DisplayMode) == displayMoney
	}
	return int(math.Round(float64(previewHeightForTail(n, hidden, moneyTail)) * panelFactor()))
}
func dockGeometry() (int32, int32, int32, int32) {
	w, h := s(dockWidth()), s(dockHeight())
	screen := activeMonitorRect()
	if cfg.Right > screen.R-s(8) {
		cfg.Right = screen.R - s(8)
	}
	if cfg.Right < screen.L+w {
		cfg.Right = screen.L + w
	}
	if cfg.Top < screen.T {
		cfg.Top = screen.T
	}
	if cfg.Top+h > screen.B-s(10) {
		cfg.Top = screen.B - h - s(10)
	}
	return cfg.Right - w, cfg.Top, w, h
}

// Position the preview adjacent to the compact icon; shift the preview by a
// few pixels as it fades in and out. It remains fully sized and legible.
func previewGeometry() (x, y, w, h int32, opensOnRight bool) {
	if isCompact() {
		x, y, w, h = compactGeometry()
		return
	}
	dockX, dockY, dockW, dockH := dockGeometry()
	w, h = s(previewWidth()), s(previewHeight())
	screen := activeMonitorRect()
	x = dockX - w
	if x < screen.L {
		x = dockX + dockW
		opensOnRight = true
	}
	if x+w > screen.R {
		x = screen.R - w
	}
	if x < screen.L {
		x = screen.L
	}
	y = dockY
	if y+h > screen.B-s(8) {
		y = dockY + dockH - h
	}
	if y < screen.T {
		y = screen.T
	}
	return
}

// Native DWM Desktop Acrylic is compositor-driven (not sampled or painted by
// this process). It can track wallpaper and windows continuously without
// hiding the popup or capturing the desktop.
func applyNativeAcrylic(hwnd uintptr) bool {
	if hwnd == 0 || pDwmSetWindowAttribute.Find() != nil || pDwmExtendFrame.Find() != nil {
		return false
	}
	v := int32(DWMSBT_TRANSIENTWINDOW)
	hr := call(pDwmSetWindowAttribute, hwnd, DWMWA_SYSTEMBACKDROP_TYPE, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	if hr != 0 { // HRESULT S_OK
		return false
	}
	corner := int32(2) // DWMWCP_ROUND
	call(pDwmSetWindowAttribute, hwnd, DWMWA_WINDOW_CORNER_PREFERENCE, uintptr(unsafe.Pointer(&corner)), unsafe.Sizeof(corner))
	light := int32(0)
	call(pDwmSetWindowAttribute, hwnd, DWMWA_USE_IMMERSIVE_DARK_MODE, uintptr(unsafe.Pointer(&light)), unsafe.Sizeof(light))
	margins := frameMargins{-1, -1, -1, -1}
	call(pDwmExtendFrame, hwnd, uintptr(unsafe.Pointer(&margins)))
	return true
}

var previewRegionW, previewRegionH int32

func repositionPreview() {
	if preview == 0 {
		return
	}
	x, y, w, h, opensOnRight := previewGeometry()
	shift := s(int(math.Round(14 * (1 - previewProgress))))
	if opensOnRight {
		shift = -shift
	}
	yShift := s(int(math.Round(5 * (1 - previewProgress))))
	if backdrop != 0 {
		call(pSetWindowPos, backdrop, 0, uintptr(x+shift), uintptr(y+yShift), uintptr(w), uintptr(h), SWP_NOACTIVATE|SWP_NOZORDER)
	}
	call(pSetWindowPos, preview, 0, uintptr(x+shift), uintptr(y+yShift), uintptr(w), uintptr(h), SWP_NOACTIVATE|SWP_NOZORDER)
	// The live preview is an ordinary HWND: slide animation only, no layered
	// opacity nor UpdateLayeredWindow and no capture/alpha side effects.
	// Other modes retain their cached per-pixel fade-in/fade-out.
	if !previewPlain && !dragging {
		presentLayered(preview, false)
	}
}
func reposition() {
	if dock == 0 && preview == 0 {
		return
	}
	if dock != 0 && !isCompact() {
		x, y, w, h := dockGeometry()
		call(pSetWindowPos, dock, ^uintptr(0), uintptr(x), uintptr(y), uintptr(w), uintptr(h), SWP_NOACTIVATE|SWP_SHOWWINDOW)
		if !dragging {
			presentLayered(dock, false)
		}
	}
	if preview != 0 {
		_, _, pw, ph, _ := previewGeometry()
		if previewPlain && (pw != previewRegionW || ph != previewRegionH) {
			// SetWindowRgn is only needed when dimensions change. Recreating
			// it on every mouse-move triggered edge re-composition and flashes.
			region := call(pCreateRoundRectRgn, 0, 0, uintptr(pw+1), uintptr(ph+1), uintptr(s(int(math.Round(2*previewCornerRadius*panelFactor())))), uintptr(s(int(math.Round(2*previewCornerRadius*panelFactor())))))
			if region != 0 {
				call(pSetWindowRgn, preview, region, 1)
				previewRegionW, previewRegionH = pw, ph
			}
		}
		if backdrop != 0 && !dragging {
			// Only the native compositor underlay needs a physical region.
			// Never rebuild it from WM_MOUSEMOVE: that hitchs the pointer path.
			region := call(pCreateRoundRectRgn, 0, 0, uintptr(pw+1), uintptr(ph+1), uintptr(s(int(math.Round(2*previewCornerRadius*panelFactor())))), uintptr(s(int(math.Round(2*previewCornerRadius*panelFactor())))))
			if region != 0 {
				call(pSetWindowRgn, backdrop, region, 1)
			}
		}
		repositionPreview()
	}
}

// The eased time-driven transition is reversible even in the middle of a hover.
// Win32 timers execute on the owning UI thread; no goroutines touch HWNDs.
// Live capture is a post-open enhancement, not a prerequisite for opening.
// This keeps the stable hover surface usable even if an OS/driver rejects
// WDA_EXCLUDEFROMCAPTURE or the capture worker fails.
func ensureLiveAfterOpening() {
	if preview == 0 || !expanded || previewProgress < 0.98 {
		return
	}
	if osGlassWanted() && !osGlassBlurOn {
		presentLayered(preview, false) // fully open: switch the OS blur on
	}
	// The live background was captured BEFORE ShowWindow, not on the
	// first visible frame. Never set WDA_EXCLUDEFROMCAPTURE on the
	// foreground popup: remote desktop and screen capture can make it vanish.
	// The foreground window must stay visible even when sampling fails.
	if frostedActive {
		call(pSetTimer, dock, TIMER_FROSTED_AMBIENT, 150, 0)
	}
	if liveRequested && liquidActive {
		// Separate low-cost sampling from a smooth 30fps color transition.
		// Timers stay active while the panel is open: no mouse movement needed.
		call(pSetTimer, dock, TIMER_AMBIENT_SAMPLE, ambientSamplePeriodMs, 0)
		call(pSetTimer, dock, 4, 33, 0)
	}
}

func requestPreview(open bool) {
	if isCompact() {
		return
	}
	if dock == 0 || preview == 0 || (open && (settings != 0 || hiddenToTray)) {
		return
	}
	if expanded == open {
		// Self-heal a stale state (expanded=true but an invisible/zero-alpha HWND).
		if open && !animating && (call(pIsWindowVisible, preview) == 0 || previewProgress < 0.98) {
			expanded = false
		} else {
			return
		}
	}
	expanded = open
	if !open {
		traceEvent("preview close requested")
	}
	if open {
		traceEvent("preview open requested")
		lastInside = time.Now()
		liveOpenedAt = lastInside
		// Frosted-glass mode takes a single clean background sample *before*
		// showing the panel. It never takes feedback-prone captures while visible.
		if frostedActive && call(pIsWindowVisible, preview) == 0 {
			recentSelfWindows.reset()
			if prepareFrostedBackdrop() {
				traceEvent("frosted backdrop captured before popup open")
			} else {
				traceEvent("frosted backdrop unavailable; using soft veil fallback")
			}
			previewSurface.valid = false
			presentLayered(preview, true)
		}
		// Live mode has a separate background-processing pipeline. Neither
		// mode captures the visible popup to avoid ghost trails.
		if liveRequested && call(pIsWindowVisible, preview) == 0 {
			if prepareVisibleLiveBackdrop() {
				liveInitAttempted, liquidSupported, liquidActive = true, true, true
				traceEvent("live backdrop prepared before preview became visible")
			} else {
				liveInitAttempted, liquidSupported, liquidActive = true, false, false
				traceEvent("live backdrop capture unavailable; foreground retained")
			}
		}
		if backdrop != 0 && glassEnabled && !liquidActive {
			call(pShowWindow, backdrop, SW_SHOWNOACTIVATE)
		}
		// A successful hover always opens a visible popup, regardless of
		// desktop-capture initialization, worker progress, or frame arrival.
		call(pShowWindow, preview, SW_SHOWNOACTIVATE)
		if previewPlain {
			// Force an initial fully visible frame before attempting to start
			// any capture. A normal HWND never depends on UpdateLayeredWindow.
			invalidate(preview)
			call(pUpdateWindow, preview)
		}
		if call(pIsWindowVisible, preview) == 0 {
			traceEvent("warning: popup still hidden after ShowWindow")
		}
	}
	transitionFrom = previewProgress
	if open {
		transitionTo = 1
	} else {
		transitionTo = 0
	}
	transitionStarted = time.Now()
	// Opening 225 ms, closing 185 ms. Reverse transitions use proportionally
	// shorter durations so a quick pointer movement cannot cause a jump.
	baseDuration := 225 * time.Millisecond
	if !open {
		baseDuration = 185 * time.Millisecond
	}
	transitionDuration = time.Duration(math.Max(1, math.Abs(transitionTo-transitionFrom)*float64(baseDuration)))
	animating = true
	call(pSetTimer, dock, 2, 16, 0)
	advancePreviewAnimation()
}
func advancePreviewAnimation() {
	if !animating || preview == 0 {
		return
	}
	t := float64(time.Since(transitionStarted)) / float64(transitionDuration)
	if t > 1 {
		t = 1
	}
	if t < 0 {
		t = 0
	}
	// Smoothstep: zero acceleration at both ends.
	ease := t * t * (3 - 2*t)
	previewProgress = transitionFrom + (transitionTo-transitionFrom)*ease
	if t >= 1 {
		previewProgress = transitionTo
		animating = false
		call(pKillTimer, dock, 2)
	}
	repositionPreview()
	if !animating && expanded && previewProgress >= 0.98 {
		ensureLiveAfterOpening()
	}
	if !animating && !expanded {
		call(pKillTimer, dock, TIMER_FROSTED_AMBIENT)
		recentSelfWindows.reset()
		call(pKillTimer, dock, 4)
		call(pKillTimer, dock, TIMER_AMBIENT_SAMPLE)
		call(pShowWindow, preview, SW_HIDE)
		if backdrop != 0 {
			call(pShowWindow, backdrop, SW_HIDE)
		}
	}
}
func insideWindow(h uintptr, p point) bool {
	if h == 0 {
		return false
	}
	var r rect
	if call(pGetWindowRect, h, uintptr(unsafe.Pointer(&r))) == 0 {
		return false
	}
	return p.X >= r.L && p.X < r.R && p.Y >= r.T && p.Y < r.B
}

// Timer-backed hover detection works even if Windows delivers no initial
// WM_MOUSEMOVE for the small dock. The 75 ms timer starts at window creation
// and remains active regardless of preview visibility or animation state.
func pollPreviewHover() {
	if isCompact() {
		return
	}
	if dock == 0 || preview == 0 || settings != 0 || dragging {
		return
	}
	var p point
	if call(pGetCursorPos, uintptr(unsafe.Pointer(&p))) == 0 {
		return
	}
	overDock := insideWindow(dock, p)
	overPreview := (expanded || animating) && call(pIsWindowVisible, preview) != 0 && insideWindow(preview, p)
	// While the panel slides out, temporarily bridge its small animation gap
	// to the dock so the cursor can reach the settings button without a close.
	overBridge := (expanded || animating) && !overDock && !overPreview && insideHoverBridge(p)
	if overDock || overPreview || overBridge {
		lastInside = time.Now()
	}
	stateIsActuallyOpen := expanded && (animating || (previewProgress >= 0.98 && call(pIsWindowVisible, preview) != 0))
	action := hoverDecisionProtected(liveRequested, time.Since(liveOpenedAt), stateIsActuallyOpen, overDock || overBridge, overPreview, time.Since(lastInside))
	switch action {
	case hoverOpen:
		requestPreview(true)
	case hoverClose:
		traceEvent("auto-close: cursor outside dock and preview after hover grace")
		requestPreview(false)
	}
}

func insideHoverBridge(p point) bool {
	if (!expanded && !animating) || preview == 0 || dock == 0 {
		return false
	}
	var d, r rect
	if call(pGetWindowRect, dock, uintptr(unsafe.Pointer(&d))) == 0 || call(pGetWindowRect, preview, uintptr(unsafe.Pointer(&r))) == 0 {
		return false
	}
	// Only the horizontal corridor between adjacent windows, not the whole
	// bounding box (which would make the panel awkward to dismiss).
	top := d.T
	if r.T > top {
		top = r.T
	}
	bottom := d.B
	if r.B < bottom {
		bottom = r.B
	}
	if p.Y < top-4 || p.Y >= bottom+4 {
		return false
	}
	if r.R <= d.L {
		return p.X >= r.R-2 && p.X < d.L+2
	}
	if d.R <= r.L {
		return p.X >= d.R-2 && p.X < r.L+2
	}
	return false
}

func refreshList() {
	if settings == 0 {
		return
	}
	sv.Items = settingsListItems()
	if sv.Selected >= len(sv.Items) {
		sv.Selected = len(sv.Items) - 1
	}
	sv.ListScroll = math.Max(0, math.Min(listMaxScroll(len(sv.Items)), sv.ListScroll))
	settingsInvalidate()
}

// The independent size selectors apply immediately without changing any model
// draft fields. Redraw at native output pixels, never stretch old cached bitmaps.
func applyWindowSizes() {
	recreateVisualFonts()
	// On the next hover, sample the desktop again at the new panel size.
	// The environment-response frame must not keep V2.7 dimensions.
	if frostedActive {
		frostedBase, frostedFrame = nil, nil
		frostedAmbientReady = false
		rawBackdrop = rawCaptureFrame{}
		recentSelfWindows.reset()
	}
	if liveRequested {
		initialLiveFrame = nil
		liveLatest.Store(nil)
		liquidActive = false
		ambientAvailable = false
		liveInitAttempted = false
	}
	// A visible panel may be resizing while the user changes settings via
	// another window; invalidate the cached per-pixel alpha surfaces first.
	dockSurface.valid = false
	previewSurface.valid = false
	invalidateGlassOverlay()
	reposition()
	presentLayered(dock, true)
	if preview != 0 {
		presentLayered(preview, true)
		invalidate(preview)
	}
	saveConfig()
}

func updateScreen() {
	if updateResets() {
		saveConfig()
	}
	reposition()
	// UpdateLayeredWindow caches the bitmap. Repositioning with dirty=false
	// merely moves it: it cannot reflect newly saved quota percentages.
	if preview != 0 {
		invalidateGlassOverlay()
		presentLayered(preview, true)
	}
}
func recreateVisualFonts() {
	old := []uintptr{fontCompact, fontMini, fontPreviewTitle, fontPercent, fontDock, fontGlassSmall}
	fontCompact = createFontScaled(14, false, panelFactor())
	fontMini = createFontScaled(11, false, panelFactor())
	fontPreviewTitle = createFontScaled(16, true, panelFactor())
	fontPercent = createFontScaled(16, true, panelFactor())
	fontGlassSmall = createFontScaled(12, false, panelFactor())
	fontDock = createFontScaled(14, true, dockFactor())
	for _, f := range old {
		if f != 0 {
			call(pDeleteObject, f)
		}
	}
}
func recreateFonts() {
	old := []uintptr{fontRegular, fontBold, fontSmall, fontSettingTitle, fontCompact, fontMini, fontPreviewTitle, fontPercent, fontDock, fontGlassSmall}
	fontRegular = createFont(15, false)
	fontBold = createFont(18, true)
	fontSmall = createFont(12, false)
	fontSettingTitle = createFont(21, true)
	fontCompact = createFontScaled(14, false, panelFactor())
	fontMini = createFontScaled(11, false, panelFactor())
	fontPreviewTitle = createFontScaled(16, true, panelFactor())
	fontPercent = createFontScaled(16, true, panelFactor())
	fontGlassSmall = createFontScaled(12, false, panelFactor())
	fontDock = createFontScaled(14, true, dockFactor())
	for _, f := range old {
		if f != 0 {
			call(pDeleteObject, f)
		}
	}
}
func createFont(pt int, bold bool) uintptr { return createFontScaled(pt, bold, 1) }
func createFontScaled(pt int, bold bool, factor float64) uintptr {
	weight := uintptr(400)
	if bold {
		weight = 700
	}
	height := int32(math.Round(float64(pt) * dpi * factor))
	return call(pCreateFont, uintptr(-height), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 6, 0, uintptr(unsafe.Pointer(utf("Microsoft YaHei"))))
}
func rounded(dc uintptr, l, t, r, b, round int, fill, border uint32) {
	brush := call(pCreateSolidBrush, rgb(fill))
	pen := call(pCreatePen, PS_SOLID, uintptr(s(1)), rgb(border))
	oldBrush := call(pSelectObject, dc, brush)
	oldPen := call(pSelectObject, dc, pen)
	call(pRoundRect, dc, uintptr(s(l)), uintptr(s(t)), uintptr(s(r)), uintptr(s(b)), uintptr(s(round)), uintptr(s(round)))
	call(pSelectObject, dc, oldPen)
	call(pSelectObject, dc, oldBrush)
	call(pDeleteObject, pen)
	call(pDeleteObject, brush)
}
func txt(dc uintptr, msg string, r rect, fg uint32, font uintptr, flags uintptr) {
	old := call(pSelectObject, dc, font)
	call(pSetBkMode, dc, TRANSPARENT)
	call(pSetTextColor, dc, rgb(fg))
	call(pDrawText, dc, uintptr(unsafe.Pointer(utf(msg))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|DT_SINGLELINE|DT_VCENTER|DT_NOPREFIX)
	call(pSelectObject, dc, old)
}
func fmtValue(v float64) string {
	if math.Abs(v-math.Round(v)) < 0.000001 {
		return fmt.Sprintf("%.0f", v)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
func resetLabel(m Model) string {
	return compactResetLabel(m)
}

// Render via anti-aliased GDI+ vector shapes and a frosted backdrop.
func drawMain(hwnd uintptr) { paintGlass(hwnd) }
func compactResetLabel(m Model) string {
	d, ok := dateParse(m.ResetAt)
	if !ok {
		return "未设置"
	}
	remaining := d.Sub(time.Now())
	if remaining <= 0 {
		return "已到期"
	}
	// Only a day count is shown in the hover panel. Exact dates remain
	// editable in the Settings window for scheduled automatic resets.
	return fmt.Sprintf("%d天", int(math.Ceil(remaining.Hours()/24)))
}
func modeLabel(m displayMode) string {
	switch m {
	case modeFrosted:
		return "毛玻璃"
	case modeLive:
		return "环境响应玻璃"
	default:
		return "稳定清晰"
	}
}

func restartMode(next displayMode) {
	// Modes are initialized when the Windows windows are created. Restarting
	// is safer than trying to attach DWM materials to an existing layered HWND.
	current := activeMode(frostedActive, liquidActive)
	requested := modeFromFlags(safeMode, preferNative)
	// A live mode that has not yet initialized (or has fallen back) must
	// still be switchable to stable mode or the independent frosted glass mode.
	if current == next && requested == next {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		message("切换失败", "无法找到当前可执行程序："+err.Error())
		return
	}
	saveConfig()
	cmd := exec.Command(exe, modeArgument(next))
	cmd.Dir = filepath.Dir(exe)
	if err = cmd.Start(); err != nil {
		message("切换失败", "无法启动指定显示模式："+err.Error())
		return
	}
	_ = cmd.Process.Release()
	// The newly launched instance loads the saved configuration. The original
	// is closed immediately to avoid overlapped docks or conflicting hover.
	call(pDestroyWindow, dock)
}

func showModeInfo() {
	requested := modeFromFlags(safeMode, preferNative)
	current := activeMode(frostedActive, liquidActive)
	status := modeDescription(requested, current)
	if frostedActive && frostedFrame == nil {
		status = "毛玻璃已选择；面板首次展开时会采样桌面。如果采样失败，会保留柔白背景，不影响用量查看。"
	}
	if liveRequested && !liveInitAttempted {
		status = "环境背景将在首次展开前采样；此模式不会隐藏或排除面板本身。"
	}
	text := fmt.Sprintf("请求模式：%s\n当前模式：%s\n\n%s", modeLabel(requested), modeLabel(current), status)
	message("显示模式状态", text)
}

func showMenu() {
	menu := call(pCreatePopupMenu)
	if menu == 0 {
		return
	}
	appendItem := func(id int, label string, checked bool) {
		flags := uintptr(MF_STRING)
		if checked {
			flags |= MF_CHECKED
		}
		call(pAppendMenu, menu, flags, uintptr(id), uintptr(unsafe.Pointer(utf(label))))
	}
	// Checkmark indicates the selected mode, not whether the optional
	// capture worker has initialized after the first hover.
	selectedMode := modeFromFlags(safeMode, preferNative)
	appendItem(M_SETTINGS, "设置 / 编辑用量", false)
	appendItem(M_COLLAPSE, "展开 / 收起", false)
	appendItem(M_MODE_SAFE, "显示：稳定清晰", selectedMode == modeStable)
	appendItem(M_MODE_FROSTED, "显示：毛玻璃", selectedMode == modeFrosted)
	appendItem(M_MODE_LIVE, "显示：实时环境玻璃（流畅版）", selectedMode == modeLive)
	appendItem(M_MODE_INFO, "显示模式状态 / 说明", false)
	appendItem(M_GLASS_FROSTED, "玻璃质感：磨砂（默认）", glassFrosted)
	appendItem(M_GLASS_LIQUID, "玻璃质感：液态", !glassFrosted)
	if cfg.CloseToTray {
		appendItem(M_EXIT, "关闭（最小化到托盘）", false)
		appendItem(M_QUIT_REAL, "彻底退出", false)
	} else {
		appendItem(M_EXIT, "退出软件", false)
	}
	var p point
	call(pGetCursorPos, uintptr(unsafe.Pointer(&p)))
	call(pSetForegroundWindow, dock)
	id := call(pTrackPopupMenu, menu, TPM_LEFTALIGN|TPM_RIGHTBUTTON|TPM_RETURNCMD, uintptr(p.X), uintptr(p.Y), 0, dock, 0)
	call(pDestroyMenu, menu)
	switch id {
	case M_SETTINGS:
		openSettings(-1)
	case M_COLLAPSE:
		requestPreview(!expanded)
	case M_MODE_SAFE:
		restartMode(modeStable)
	case M_MODE_FROSTED:
		restartMode(modeFrosted)
	case M_MODE_LIVE:
		restartMode(modeLive)
	case M_MODE_INFO:
		showModeInfo()
	case M_GLASS_FROSTED:
		applyGlassStyleLive(glassStyleFrosted)
	case M_GLASS_LIQUID:
		applyGlassStyleLive(glassStyleLiquid)
	case M_EXIT:
		closeAction()
	case M_QUIT_REAL:
		call(pDestroyWindow, dock)
	}
}

// Click or scroll on the expanded panel without blocking the compact dock.
func backdropProc(hwnd uintptr, m uint32, wp, lp uintptr) (r uintptr) {
	defer guardProc("backdropProc", hwnd, m, &r)
	return backdropProcInner(hwnd, m, wp, lp)
}

func backdropProcInner(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case WM_PAINT:
		var ps paintStruct
		dc := call(pBeginPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			call(pEndPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
		}
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_DESTROY:
		backdrop = 0
		return 0
	}
	return call(pDefWindowProc, hwnd, uintptr(m), wp, lp)
}

func previewProc(hwnd uintptr, m uint32, wp, lp uintptr) (r uintptr) {
	defer guardProc("previewProc", hwnd, m, &r)
	return previewProcInner(hwnd, m, wp, lp)
}

func previewProcInner(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case WM_MOUSEMOVE:
		if dragging {
			var p point
			call(pGetCursorPos, uintptr(unsafe.Pointer(&p)))
			if _, _, ok := applyDockDragTo(p); ok {
				rememberSelfBeforeMove()
				onGlassDragMove()
				reposition()
			}
			return 0
		}
		lastInside = time.Now()
		if !expanded && !isCompact() {
			requestPreview(true)
		}
		return 0
	case WM_LBUTTONDOWN:
		scale := dpi * panelFactor()
		if scale <= 0 {
			scale = 1
		}
		x := float64(int16(uint16(lp))) / scale
		y := float64(int16(uint16(lp>>16))) / scale
		if previewChromeHit(x, y) {
			openSettings(-1)
			return 0
		}
		// Record the cursor and take capture *before* any glass work so a
		// quick drag is never lost while the first follow frame is prepared.
		var p point
		call(pGetCursorPos, uintptr(unsafe.Pointer(&p)))
		startDockDragAt(p, cfg.Right, cfg.Top)
		call(pSetCapture, hwnd)
		onGlassDragStart()
		return 0
	case WM_LBUTTONUP:
		if dragging {
			did := endDockDrag()
			onGlassDragEnd()
			call(pReleaseCapture)
			if did {
				saveConfig()
			}
			lastInside = time.Now()
		}
		return 0
	case WM_RBUTTONUP:
		showMenu()
		return 0
	case WM_PAINT:
		drawMain(hwnd)
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_DESTROY:
		preview = 0
		return 0
	}
	return call(pDefWindowProc, hwnd, uintptr(m), wp, lp)
}
func dockProc(hwnd uintptr, m uint32, wp, lp uintptr) (r uintptr) {
	defer guardProc("dockProc", hwnd, m, &r)
	return dockProcInner(hwnd, m, wp, lp)
}

func dockProcInner(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := trayDockMessage(m, wp, lp); ok {
		return r
	}
	switch m {
	case WM_DPICHANGED:
		newDpi := float64(uint16(wp)) / 96.0
		if newDpi >= 1 && newDpi <= 4 && math.Abs(newDpi-dpi) > 0.001 {
			dpi = newDpi
			// Re-query geometry without converting a callback uintptr to a Go pointer.
			var bounds rect
			if call(pGetWindowRect, hwnd, uintptr(unsafe.Pointer(&bounds))) != 0 {
				cfg.Right = bounds.R
				cfg.Top = bounds.T
			}
			recreateFonts()
			// Reload icon at the new physical DPI instead of stretching it.
			newIcon := loadAppIcon(s(128))
			if newIcon != 0 {
				appIcon = newIcon
			}
			reposition()
			if preview != 0 {
				if frostedActive {
					frostedBase, frostedFrame = nil, nil
				}
				invalidateGlassOverlay()
				invalidate(preview)
			}
			saveConfig()
		}
		return 0
	case WM_CREATE:
		call(pSetTimer, hwnd, 1, 60000, 0)
		// Hover detection is initialized after both windows are created.
		return 0
	case WM_TIMER:
		switch wp {
		case 1:
			if updateResets() {
				saveConfig()
			}
			invalidate(hwnd)
			if preview != 0 && !dragging {
				invalidateGlassOverlay()
				presentLayered(preview, true)
			}
		case 2:
			advancePreviewAnimation()
		case 3, TIMER_IDLE_HOVER:
			pollPreviewHover()
			if liveRequested && expanded && !animating && call(pIsWindowVisible, preview) == 0 {
				traceEvent("watchdog: popup not visible; restoring without capture restart")
				call(pShowWindow, preview, SW_SHOWNOACTIVATE)
				invalidate(preview)
			}
		case TIMER_FROSTED_AMBIENT:
			if !dragging && !frostWorkPending && updateFrostedAmbient() {
				presentLayered(preview, true)
			}
		case TIMER_FROST_DRAG:
			pumpFrostDrag()
		case TIMER_AMBIENT_SAMPLE:
			if liquidActive && expanded && !animating && !dragging && previewProgress > 0.98 && settings == 0 {
				// Sample outside the visible panel; never hide it or capture itself.
				sampleLiveAmbientTarget()
			}
		case 4:
			if liquidActive && expanded && !animating && !dragging && previewProgress > 0.98 && settings == 0 {
				// Interpolate between sampled colors on a separate timer.
				// WM_PAINT keeps UI fonts/icons at physical display resolution.
				if animateLiveAmbientFrame() {
					invalidate(preview)
				}
			}
		}
		return 0
	case WM_MOUSEMOVE:
		if dragging {
			var p point
			call(pGetCursorPos, uintptr(unsafe.Pointer(&p)))
			if _, _, ok := applyDockDragTo(p); ok {
				rememberSelfBeforeMove()
				// IMPORTANT: never capture, blur, refract or present in
				// WM_MOUSEMOVE. Only update geometry and SetWindowPos, matching
				// 稳定清晰. The 16ms timer reprojects glass and the worker
				// recaptures off the UI thread.
				onGlassDragMove()
				reposition()
			}
		} else {
			lastInside = time.Now()
			if !isCompact() {
				requestPreview(true)
			}
		}
		return 0
	case WM_LBUTTONDOWN:
		var p point
		call(pGetCursorPos, uintptr(unsafe.Pointer(&p)))
		startDockDragAt(p, cfg.Right, cfg.Top)
		call(pSetCapture, hwnd)
		onGlassDragStart()
		return 0
	case WM_LBUTTONUP:
		if dragging {
			did := endDockDrag()
			onGlassDragEnd()
			call(pReleaseCapture)
			if did {
				saveConfig()
			} else if !isCompact() {
				// Click is an accessible fallback to hover: no drag occurred.
				requestPreview(true)
			}
			lastInside = time.Now()
		}
		return 0
	case WM_RBUTTONUP:
		showMenu()
		return 0
	case WM_PAINT:
		drawMain(hwnd)
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_CLOSE:
		call(pDestroyWindow, hwnd)
		return 0
	case WM_DESTROY:
		trayRemove()
		stopLiveLiquid()
		call(pKillTimer, hwnd, 1)
		call(pKillTimer, hwnd, 2)
		call(pKillTimer, hwnd, 3)
		call(pKillTimer, hwnd, 4)
		call(pKillTimer, hwnd, TIMER_AMBIENT_SAMPLE)
		call(pKillTimer, hwnd, TIMER_FROSTED_AMBIENT)
		call(pKillTimer, hwnd, TIMER_FROST_DRAG)
		call(pKillTimer, hwnd, TIMER_IDLE_HOVER)
		if preview != 0 {
			call(pDestroyWindow, preview)
		}
		if backdrop != 0 {
			call(pDestroyWindow, backdrop)
		}
		if settings != 0 {
			call(pDestroyWindow, settings)
		}
		saveConfig()
		call(pPostQuitMessage, 0)
		return 0
	}
	return call(pDefWindowProc, hwnd, uintptr(m), wp, lp)
}
func makeWindow(ex uint32, class, title string, style uint32, x, y, w, h int32, parent uintptr, id int) uintptr {
	return call(pCreateWindow, uintptr(ex), uintptr(unsafe.Pointer(utf(class))), uintptr(unsafe.Pointer(utf(title))), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), hInst, 0)
}
func addControl(class, label string, style uint32, id, x, y, w, h int) uintptr {
	hwnd := makeWindow(0, class, label, WS_CHILD|WS_VISIBLE|style, s(x), s(y), s(w), s(h), settings, id)
	if fontRegular != 0 {
		send(hwnd, WM_SETFONT, fontRegular, 1)
	}
	if id != 0 {
		ctl[id] = hwnd
	}
	return hwnd
}
func stat(label string, x, y, w int) { addControl("STATIC", label, 0, 0, x, y, w, 24) }
func edit(id, x, y, w int) uintptr {
	h := addControl("EDIT", "", WS_BORDER|WS_TABSTOP|ES_AUTOHSCROLL, id, x, y, w, 32)
	send(h, EM_SETLIMITTEXT, 256, 0)
	return h
}
func button(label string, id, x, y, w, h int) uintptr {
	return addControl("BUTTON", label, WS_TABSTOP|BS_PUSHBUTTON, id, x, y, w, h)
}
func editorMode() string {
	if sv.Money {
		return displayMoney
	}
	return displayQuota
}
func showEditorMode() {
	if settings == 0 {
		return
	}
	isMoney := editorMode() == displayMoney
	quotaShow, moneyShow := uintptr(SW_SHOW), uintptr(SW_HIDE)
	if isMoney {
		quotaShow, moneyShow = SW_HIDE, SW_SHOW
	}
	for _, id := range []int{IDC_LABEL_USED, IDC_LABEL_REMAIN, IDC_USED, IDC_REMAINING} {
		if ctl[id] != 0 {
			c := quotaShow
			if !editInView(id) {
				c = SW_HIDE // scrolled out of the settings body
			}
			call(pShowWindow, ctl[id], c)
		}
	}
	for _, id := range []int{IDC_LABEL_BALANCE, IDC_BALANCE} {
		if ctl[id] != 0 {
			c := moneyShow
			if !editInView(id) {
				c = SW_HIDE
			}
			call(pShowWindow, ctl[id], c)
		}
	}
	// Money mode: cycle selector and refill are disabled (drawn at 45%).
	sv.CycleEnabled = !isMoney
	sv.RefillEnabled = !isMoney
	colorSettingsEdits()
	settingsInvalidate()
}

func cycleIdx(c string) uintptr {
	switch c {
	case "daily":
		return 1
	case "weekly":
		return 2
	case "monthly":
		return 3
	}
	return 0
}
func idxCycle(i uintptr) string {
	switch i {
	case 1:
		return "daily"
	case 2:
		return "weekly"
	case 3:
		return "monthly"
	}
	return "none"
}
func loadSelected(i int) {
	selected = i
	wasLoading := loading
	loading = true
	defer func() { loading = wasLoading }()
	if i < 0 || i >= len(draft) {
		for _, id := range []int{IDC_NAME, IDC_USED, IDC_REMAINING, IDC_RESET, IDC_BALANCE} {
			setText(ctl[id], "")
		}
		sv.Cycle = 0
		sv.Money = false
		sv.Selected = -1
		editorDisplayedMode = displayQuota
		showEditorMode()
		return
	}
	m := draft[i]
	setText(ctl[IDC_NAME], m.Name)
	setText(ctl[IDC_USED], fmtValue(quotaComplement(m.Remaining)))
	setText(ctl[IDC_REMAINING], fmtValue(m.Remaining))
	setText(ctl[IDC_RESET], m.ResetAt)
	setText(ctl[IDC_BALANCE], fmt.Sprintf("%.2f", m.Balance))
	modeIdx := uintptr(0)
	if normalizeDisplayMode(m.DisplayMode) == displayMoney {
		modeIdx = 1
	}
	sv.Money = modeIdx == 1
	sv.Cycle = int(cycleIdx(m.Cycle))
	sv.Selected = i
	editorDisplayedMode = editorMode()
	showEditorMode()
}
func choose(i int) {
	if i < 0 || i >= len(draft) {
		loadSelected(-1)
		return
	}
	wasLoading := loading
	loading = true
	defer func() { loading = wasLoading }()
	refreshList()
	sv.Selected = i
	sv.ensureListVisible(i)
	loadSelected(i)
}
func saveSelected() bool {
	if selected < 0 || selected >= len(draft) {
		return true
	}
	name := getText(ctl[IDC_NAME])
	if name == "" {
		message("输入错误", "模型名称不能为空。")
		return false
	}
	old := draft[selected]
	mode := editorMode()
	if mode == displayMoney {
		balance, err := strconv.ParseFloat(getText(ctl[IDC_BALANCE]), 64)
		if err != nil || !validBalance(balance) {
			message("金额错误", "请输入有效的金额余额（0～1,000,000,000），例如 18.50。")
			return false
		}
		old.Balance = math.Round(balance*100) / 100
	} else {
		used, err1 := strconv.ParseFloat(getText(ctl[IDC_USED]), 64)
		remain, err2 := strconv.ParseFloat(getText(ctl[IDC_REMAINING]), 64)
		if err1 != nil || err2 != nil || !validQuotaPair(used, remain) {
			message("额度错误", "已用和剩余额度须在 0 到 100 之间，且总和为 100。")
			return false
		}
		old.Remaining = remain
		old.Total = quotaTotal
	}
	reset := getText(ctl[IDC_RESET])
	if reset != "" {
		if d, ok := dateParse(reset); ok {
			reset = dateStr(d)
		} else {
			message("日期格式不正确", "请输入 2026-11-20 18:00，或者留空。")
			return false
		}
	}
	cycle := idxCycle(uintptr(sv.Cycle))
	if mode == displayQuota && cycle != "none" && reset == "" {
		message("缺少日期", "启用自动恢复周期时，请填写下次重置时间。")
		return false
	}
	old.Name = name
	old.ResetAt = reset
	old.DisplayMode = mode
	if mode == displayQuota {
		old.Cycle = cycle
	} else {
		old.Cycle = "none"
	}
	draft[selected] = old
	return true
}

func copyModels(models []Model) []Model {
	out := make([]Model, len(models))
	copy(out, models)
	return out
}
func openSettings(wanted int) {
	defer recoverSettingsOpen()
	requestPreview(false)
	if settings != 0 {
		logApp("settings: already open, show")
		if wanted >= 0 && wanted < len(draft) {
			if saveSelected() {
				choose(wanted)
			}
		}
		call(pShowWindow, settings, SW_SHOW)
		call(pSetForegroundWindow, settings)
		return
	}
	svOpening = true
	defer func() { svOpening = false }()
	cw, ch := settingsClientAfterRestore(cfg.SettingsW, cfg.SettingsH)
	settingsScroll = 0 // each open starts at the top of the settings body
	logApp(fmt.Sprintf("settings: open begin dpi=%.2f saved=%dx%d clientDIPs=%dx%d theme=%s", dip(), cfg.SettingsW, cfg.SettingsH, cw, ch, cfg.Theme))
	draft = copyModels(cfg.Models)
	selected = -1
	sw, sh := int32(call(pGetSystemMetrics, 0)), int32(call(pGetSystemMetrics, 1))
	style := settingsStyle()
	ex := settingsExStyle()
	w, h := settingsWindowSize(style, ex)
	logApp(fmt.Sprintf("settings: desired outer %dx%d screen %dx%d", w, h, sw, sh))
	w, h = clampSettingsOuter(w, h)
	if w < 1 || h < 1 {
		logApp("settings: abort, invalid outer size")
		message("窗口错误", "无法打开设置窗口（尺寸无效）。")
		return
	}
	x := (sw - w) / 2
	y := (sh - h) / 2
	if y < 0 {
		y = 0
	}
	if x < 0 {
		x = 0
	}
	hwnd := makeWindow(ex, "AIQuotaSettings", "AI用量 设置", style, x, y, w, h, 0, 0)
	if hwnd == 0 {
		logApp("settings: CreateWindow failed")
		message("窗口错误", "无法打开设置窗口。")
		return
	}
	settings = hwnd
	applySettingsFrameChrome()
	logApp("settings: hwnd created")
	var cr rect
	if call(pGetClientRect, settings, uintptr(unsafe.Pointer(&cr))) != 0 {
		svClientW, svClientH = int(cr.R-cr.L), int(cr.B-cr.T)
	}
	applyLiveSettingsLayout()
	// Controls are created after the settings HWND exists, at the live layout.
	call(pInitCommonControls)
	if pInitCommonControlsEx.Find() == nil {
		cc := initCommonControlsEx{Size: 8, Classes: 0x00000004} // ICC_BAR_CLASSES: trackbar
		call(pInitCommonControlsEx, uintptr(unsafe.Pointer(&cc)))
	}
	buildSettings()
	logApp("settings: edits ready")
	refreshList()
	if len(draft) > 0 {
		if wanted < 0 || wanted >= len(draft) {
			wanted = 0
		}
		choose(wanted)
	} else {
		loadSelected(-1)
	}
	svOpening = false
	relayoutSettingsWindow()
	showSettingsEdits(true)
	if selected >= 0 {
		loadSelected(selected)
	}
	call(pShowWindow, settings, SW_SHOW)
	call(pUpdateWindow, settings)
	call(pSetForegroundWindow, settings)
	logApp("settings: open done")
}

func recoverSettingsOpen() {
	rec := recover()
	if rec == nil {
		return
	}
	logPanic("openSettings", rec)
	svOpening = false
	if settings != 0 {
		h := settings
		settings = 0
		call(pDestroyWindow, h)
	}
	message("设置窗口出错", "打开设置时发生错误，详情已写入日志：\n%APPDATA%\\AIQuotaFloat\\logs\\ai-usage.log")
}
func settingsPaint(hwnd uintptr) { softSettingsPaint(hwnd) }
func settingsProc(hwnd uintptr, m uint32, wp, lp uintptr) (r uintptr) {
	defer guardProc("settingsProc", hwnd, m, &r)
	return settingsProcInner(hwnd, m, wp, lp)
}

func settingsProcInner(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	if r, ok := softSettingsMouse(hwnd, m, wp, lp); ok {
		return r
	}
	switch m {
	case WM_NCCALCSIZE:
		// Keep the entire window as the client so the custom Soft3D header
		// is the only chrome (no system title bar).
		return 0
	case WM_GETMINMAXINFO:
		settingsMinMax(lp)
		return 0
	case WM_SIZE:
		onSettingsSize(wp)
		return 0
	case WM_ENTERSIZEMOVE:
		onSettingsEnterSizeMove()
		return 0
	case WM_EXITSIZEMOVE:
		onSettingsExitSizeMove()
		return 0
	case WM_TIMER:
		if wp == TIMER_SETTINGS_LAYOUT {
			onSettingsLayoutTimer()
			return 0
		}
		if wp == TIMER_SLIDER_APPLY {
			call(pKillTimer, settings, TIMER_SLIDER_APPLY)
			if sliderDirty {
				sliderDirty = false
				sliderAppliedAt = time.Now()
				applyWindowSizes()
			}
			return 0
		}
	case WM_COMMAND:
		id := int(uint16(wp))
		notif := int(uint16(wp >> 16))
		if (notif == EN_SETFOCUS || notif == EN_KILLFOCUS) && lp != 0 {
			if notif == EN_SETFOCUS {
				sv.FocusEdit = id
			} else if sv.FocusEdit == id {
				sv.FocusEdit = 0
			}
			settingsInvalidate()
			return 0
		}
		switch id {
		case IDC_DISPLAY_MODE:
			if notif == LBN_SELCHANGE && !loading {
				// Preserve pending edits of the mode being left. Each model
				// owns separate quota and currency values; switching must not
				// discard changes to the previously visible input.
				if selected >= 0 && selected < len(draft) {
					m := &draft[selected]
					if editorDisplayedMode == displayMoney {
						if balance, err := strconv.ParseFloat(getText(ctl[IDC_BALANCE]), 64); err == nil && validBalance(balance) {
							m.Balance = math.Round(balance*100) / 100
						}
					} else {
						used, err1 := strconv.ParseFloat(getText(ctl[IDC_USED]), 64)
						remaining, err2 := strconv.ParseFloat(getText(ctl[IDC_REMAINING]), 64)
						if err1 == nil && err2 == nil && validQuotaPair(used, remaining) {
							m.Remaining = remaining
						}
					}
				}
				editorDisplayedMode = editorMode()
				showEditorMode()
			}
			return 0
		case IDC_DOCK_SIZE, IDC_PANEL_SIZE, IDC_VISIBLE_COUNT:
			if notif == LBN_SELCHANGE && !loading {
				if id == IDC_VISIBLE_COUNT {
					count := normalizeVisibleCount(sv.VisibleCount)
					if cfg.VisibleCount != count {
						cfg.VisibleCount = count
						applyWindowSizes()
					}
				} else {
					selection := uintptr(sv.DockSize)
					if id == IDC_PANEL_SIZE {
						selection = uintptr(sv.PanelPreset)
					}
					if id == IDC_DOCK_SIZE {
						which := indexSize(selection)
						if cfg.DockSize != which {
							cfg.DockSize = which
							applyWindowSizes()
						}
					} else if id == IDC_PANEL_SIZE && selection != customPanelSizeIndex {
						which := indexSize(selection)
						newScale := presetPanelScale(which)
						if cfg.PanelScale != newScale || cfg.PanelSize != which {
							cfg.PanelSize = which
							cfg.PanelScale = newScale
							sv.PanelScale = newScale
							sliderDirty = false
							call(pKillTimer, settings, TIMER_SLIDER_APPLY)
							applyWindowSizes()
						}
					}
				}
			}
			return 0
		case IDC_USED, IDC_REMAINING:
			if notif == EN_CHANGE && !loading && editorMode() == displayQuota && selected >= 0 && selected < len(draft) {
				textValue := getText(ctl[id])
				value, err := strconv.ParseFloat(textValue, 64)
				// Do not overwrite a field during partial input or invalid input.
				if err == nil && !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && value <= quotaTotal {
					otherID := IDC_USED
					if id == IDC_USED {
						otherID = IDC_REMAINING
					}
					next := fmtValue(quotaComplement(value))
					if getText(ctl[otherID]) != next {
						loading = true // SetWindowText triggers a synchronous EN_CHANGE.
						setText(ctl[otherID], next)
						loading = false
					}
				}
			}
			return 0
		case IDC_LIST:
			if notif == LBN_SELCHANGE && !loading {
				i := svPendingSel
				svPendingSel = -1
				if i < 0 || i >= len(draft) {
					return 0
				}
				old := selected
				if !saveSelected() {
					sv.Selected = old
					return 0
				}
				// Do not rebuild the entire list while handling its own
				// selection event: it can synchronously reenter WM_COMMAND.
				choose(i)
			}
		case IDC_ADD:
			if !saveSelected() {
				return 0
			}
			if len(draft) >= 32 {
				message("已达上限", "最多可添加 32 个模型。")
				return 0
			}
			draft = append(draft, Model{Name: "新 AI 模型", Remaining: 100, Total: 100, Cycle: "none"})
			refreshList()
			choose(len(draft) - 1)
		case IDC_DELETE:
			if selected >= 0 && selected < len(draft) {
				draft = append(draft[:selected], draft[selected+1:]...)
				i := selected
				refreshList()
				if i >= len(draft) {
					i = len(draft) - 1
				}
				choose(i)
			}
		case IDC_APPLY:
			if saveSelected() {
				// "Apply" is a real commit, not just a draft-only update.
				cfg.Models = copyModels(draft)
				saveConfig()
				updateScreen()
				refreshList()
				sv.Selected = selected
				// Commit can run after a hover/press repaint. Force one
				// clean full-frame paint so leftover GDI labels cannot
				// stay composited on the new edit / appearance layout.
				forceSettingsFullRepaint()
			}
		case IDC_REFILL:
			if selected >= 0 {
				loading = true
				setText(ctl[IDC_USED], "0")
				setText(ctl[IDC_REMAINING], "100")
				loading = false
			}
		case IDC_SAVE:
			if sliderDirty {
				sliderDirty = false
				call(pKillTimer, settings, TIMER_SLIDER_APPLY)
				applyWindowSizes()
			}
			if !saveSelected() {
				return 0
			}
			cfg.Models = copyModels(draft)
			if updateResets() { /* Resets are persisted below. */
			}
			saveConfig()
			updateScreen()
			call(pDestroyWindow, settings)
		}
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		settingsPaint(hwnd)
		return 0
	case WM_CLOSE:
		call(pDestroyWindow, hwnd)
		return 0
	case WM_DESTROY:
		call(pKillTimer, hwnd, TIMER_SLIDER_APPLY)
		if sliderDirty {
			sliderDirty = false
			applyWindowSizes()
		}
		persistSettingsSize()
		settings = 0
		draft = nil
		selected = -1
		svClientW, svClientH = 0, 0
		disposeEditBrush()
		if svEditFont != 0 {
			call(pDeleteObject, svEditFont)
			svEditFont, svEditFontDPI = 0, 0
		}
		disposeSettingsSurface()
		sv = settingsView{Selected: -1}
		return 0
	}
	return call(pDefWindowProc, hwnd, uintptr(m), wp, lp)
}
func registerClass(name string, callback uintptr) bool {
	cname := utf(name)
	cls := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Callback: callback, Instance: hInst, Cursor: call(pLoadCursor, 0, 32512), ClassName: cname, Icon: appIcon, SmallIcon: appIcon}
	if call(pRegisterClassEx, uintptr(unsafe.Pointer(&cls))) == 0 {
		return false
	}
	runtime.KeepAlive(cname)
	return true
}
func main() {
	// Double-click / no-flag launch is 稳定清晰. The three Chinese
	// mode-launcher bats still pass --safe, --frosted or --live.
	switch launchModeFromArgs(os.Args[1:]) {
	case modeFrosted:
		safeMode, preferNative = false, true
	case modeLive:
		safeMode, preferNative = false, false
	default:
		safeMode, preferNative = true, false
	}
	// The Win32 message loop must stay on the OS thread that created the
	// windows. Migrating goroutines can otherwise freeze native input.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// Crash logs: logs/crash-*.txt (panics and fatal runtime errors).
	initCrashCapture()
	defer closeCrashCapture()
	// Native Win32, no administrator permissions and no telemetry.
	if pSetDpiContext.Find() == nil {
		if call(pSetDpiContext, ^uintptr(3)) == 0 {
			call(pSetDpiAware)
		}
	} else {
		call(pSetDpiAware)
	}
	got := call(pGetDpiForSystem)
	if got >= 96 && got <= 288 {
		dpi = float64(got) / 96.0
	}
	// A previous version and the stable-mode shortcut can otherwise create
	// two overlapping docks at the exact same coordinates. The top dock will
	// consume hover while the user sees a panel from the other process.
	// Close any older AIQuotaDock before this version loads its saved config.
	if existing := call(pFindWindow, uintptr(unsafe.Pointer(utf("AIQuotaDock"))), 0); existing != 0 {
		call(pPostMessage, existing, WM_CLOSE, 0, 0)
		for n := 0; n < 20; n++ {
			if call(pFindWindow, uintptr(unsafe.Pointer(utf("AIQuotaDock"))), 0) == 0 {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if call(pFindWindow, uintptr(unsafe.Pointer(utf("AIQuotaDock"))), 0) != 0 {
			call(pMessageBox, 0, uintptr(unsafe.Pointer(utf("检测到旧版 AI 用量悬浮窗仍在运行，请先在任务管理器中结束旧版程序。"))), uintptr(unsafe.Pointer(utf("请先关闭旧版"))), 0x30)
			return
		}
	}
	hInst = call(pGetModuleHandle, 0)
	// Icon group resource ID 1 is embedded in the EXE, including Explorer icon.
	appIcon = loadAppIcon(s(128))
	loadConfig()
	if updateResets() {
		saveConfig()
	}
	recreateFonts()
	initGlassGraphics()
	if !registerClass("AIQuotaDock", syscall.NewCallback(dockProc)) {
		return
	}
	if !registerClass("AIQuotaSettings", syscall.NewCallback(settingsProc)) {
		return
	}
	if !registerClass("AIQuotaPreview", syscall.NewCallback(previewProc)) {
		return
	}
	if !registerClass("AIQuotaBackdrop", syscall.NewCallback(backdropProc)) {
		return
	}
	x, y, w, h := dockGeometry()
	dock = makeWindow(WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_LAYERED, "AIQuotaDock", "AI用量", WS_POPUP|WS_VISIBLE, x, y, w, h, 0, 0)
	if dock == 0 {
		return
	}
	px, py, pw, ph, _ := previewGeometry()
	// Frosted and live modes render into a single foreground popup; no
	// competing DWM underlay can obscure or intercept its pointer input.
	requestedMode := modeFromFlags(safeMode, preferNative)
	frostedActive = requestedMode == modeFrosted
	previewPlain, _ = windowPolicy(requestedMode)
	// Frosted mode paints its own blurred, milky desktop backdrop in the
	// preview layered surface. No DWM underlay HWND is created: it previously
	// covered or intercepted the popup on some Windows configurations.
	glassEnabled = false
	nativeAcrylic = false

	// Live capture must never control whether the preview window can open.
	// Initialize capture only AFTER the popup becomes visible and its opening
	// animation has completed. Until then it uses the stable display path.
	liveRequested = requestedMode == modeLive
	previewEx := uint32(WS_EX_TOPMOST | WS_EX_TOOLWINDOW)
	if !previewPlain {
		previewEx |= WS_EX_LAYERED
	}
	// Critical fix: live preview is a normal WS_POPUP painted by WM_PAINT.
	// CPU capture may change its pixels, never its visibility or alpha.
	preview = makeWindow(previewEx,
		"AIQuotaPreview", "AI用量", WS_POPUP, px, py, pw, ph, 0, 0)
	if preview == 0 {
		if backdrop != 0 {
			call(pDestroyWindow, backdrop)
		}
		call(pDestroyWindow, dock)
		return
	}
	if !previewPlain {
		presentLayered(preview, true)
	}
	// Never show an alpha-zero popup during startup: on some drivers this
	// interferes with the capture-exclusion and layered-window state.
	// The popup is first shown normally by requestPreview(true).
	reposition()
	call(pShowWindow, dock, SW_SHOWNOACTIVATE)
	presentLayered(dock, true)
	call(pUpdateWindow, dock)
	// Late-start the always-on hover polling after *both* HWNDs exist.
	call(pSetTimer, dock, TIMER_IDLE_HOVER, 60, 0)
	initTray()
	if isCompact() {
		enterCompactMode()
	}
	traceEvent(fmt.Sprintf("AI用量 started: live=%v; plainWindow=%v; frosted=%v; theme=%s; view=%s", liveRequested, previewPlain, frostedActive, cfg.Theme, cfg.ViewMode))
	var m msg
	for {
		r := call(pGetMessage, uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || r == ^uintptr(0) {
			break
		}
		call(pTranslateMessage, uintptr(unsafe.Pointer(&m)))
		call(pDispatchMessage, uintptr(unsafe.Pointer(&m)))
	}
	disposeLayers()
	closeGlassGraphics()
	for _, f := range []uintptr{fontRegular, fontBold, fontSmall, fontSettingTitle, fontCompact, fontMini, fontPreviewTitle, fontPercent, fontDock, fontGlassSmall} {
		if f != 0 {
			call(pDeleteObject, f)
		}
	}
}
