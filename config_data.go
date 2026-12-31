package main

// Portable config and drag state so Linux preview tests can compile.

type point struct{ X, Y int32 }

type Model struct {
	Name        string  `json:"name"`
	Remaining   float64 `json:"remaining"`
	Total       float64 `json:"total"`
	ResetAt     string  `json:"reset_at"`
	Cycle       string  `json:"cycle"` // none, daily, weekly, monthly
	DisplayMode string  `json:"display_mode"`
	Balance     float64 `json:"balance"`
}

type Config struct {
	Models              []Model `json:"models"`
	Right               int32   `json:"right"`
	Top                 int32   `json:"top"`
	DockSize            string  `json:"dock_size"`
	PanelSize           string  `json:"panel_size"`
	VisibleCount        int     `json:"visible_count"`
	PanelScale          int     `json:"panel_scale,omitempty"`
	FrostedTransmission int     `json:"frosted_transmission"`
	CloseToTray         bool    `json:"close_to_tray,omitempty"`
	Theme               string  `json:"theme,omitempty"`
	ViewMode            string  `json:"view_mode,omitempty"`
	UIScale             int     `json:"ui_scale,omitempty"`   // ignored; kept so old files still parse
	SettingsW           int     `json:"settings_w,omitempty"` // logical DIP client
	SettingsH           int     `json:"settings_h,omitempty"`
	UsageMetric         string  `json:"usage_metric,omitempty"`        // used (default) or remaining
	GlassStyle          string  `json:"glass_style,omitempty"`         // frosted (default) or liquid
	AntigravityOffered  bool    `json:"antigravity_offered,omitempty"` // one-time: Antigravity appended for existing configs
}

var (
	cfg                      Config
	draft                    []Model
	selected                 = -1
	dragging                 = false
	moved                    = false
	dragAt                   point
	initialRight, initialTop int32
	dpi                      = 1.0
)

func dockFactor() float64  { return sizeFactor(cfg.DockSize) }
func panelFactor() float64 { return panelZoomFactor(cfg.PanelScale, cfg.PanelSize) }
