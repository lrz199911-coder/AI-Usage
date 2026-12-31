package main

import (
	"strings"
)

// Five Soft3D themes, including Subspace「纯黑」. Tokens feed the settings
// window, dock, hover panel and compact vertical bar.

const (
	themeCeramic = "ceramic" // 陶瓷白 (default)
	themeBlack   = "black"   // 纯黑
	themeMist    = "mist"    // 雾蓝
	themeSand    = "sand"    // 暖沙
	themeDusk    = "dusk"    // 暮紫
)

type themeInfo struct {
	Key, Name                                          string
	Dark                                               bool
	Bg, Bg2, BgHi, Card, CardLo, HL                    gcolor
	Ink, Ink2, Ink3                                    gcolor
	Purple, Pink, Peach, Mint, Amber, Rose             gcolor
	PurpleSft, PurpleInk, AccentInk, AmberInk, RoseInk gcolor
	Accent0, Accent1                                   gcolor
	Dock0, Dock1, Dock2                                gcolor
	Panel0, Panel1, Panel2                             gcolor
	Sel, SelHi                                         gcolor // list selection chip
	Logo0, Logo1, Logo2                                gcolor // app logo tile gradient
	ShR, ShG, ShB                                      int
}

// t45u: the five themes are tinted much more strongly so they read apart at
// a glance (background, cards, panel/dock, accents, selection, logo tile).
// Pairwise distances are asserted in theme_distinct_test.go.
var themeCatalog = []themeInfo{
	{
		// 陶瓷白: warm cream porcelain with the original pink→peach accent.
		Key: themeCeramic, Name: "陶瓷白",
		Bg: hexc("#F3EADF"), Bg2: hexc("#EADDCD"), BgHi: hexc("#F9F3EB"),
		Card: hexc("#FFFBF5"), CardLo: hexc("#F7EEE3"), HL: hexc("#FFFFFF"),
		Ink: hexc("#241E1D"), Ink2: hexc("#6E615B"), Ink3: hexc("#9A8B83"),
		Purple: hexc("#D2729C"), Pink: hexc("#F3A5C7"), Peach: hexc("#FFB48E"),
		Mint: hexc("#7CC9A4"), Amber: hexc("#F0A847"), Rose: hexc("#E9788F"),
		PurpleSft: hexc("#FBE3EC"), PurpleInk: hexc("#A0416B"), AccentInk: hexc("#7A3D57"),
		AmberInk: hexc("#B8741A"), RoseInk: hexc("#C2486A"),
		Accent0: hexc("#F08DB8"), Accent1: hexc("#FFA97E"),
		Dock0: hexc("#FFFCF7"), Dock1: hexc("#F8EFE4"), Dock2: hexc("#EBDDCB"),
		Panel0: hexc("#FFFCF6"), Panel1: hexc("#F8EFE4"), Panel2: hexc("#EFE3D4"),
		Sel: hexc("#FDEBF1"), SelHi: hexc("#FFFFFF"),
		Logo0: hexc("#B98BEB"), Logo1: hexc("#F08DB8"), Logo2: hexc("#FFB27E"),
		ShR: 142, ShG: 112, ShB: 98,
	},
	{
		// 纯黑: true black with a magenta→amber glow.
		Key: themeBlack, Name: "纯黑", Dark: true,
		Bg: hexc("#000000"), Bg2: hexc("#000000"), BgHi: hexc("#0A0A0C"),
		Card: hexc("#16161A"), CardLo: hexc("#121214"), HL: hexc("#24242A"),
		Ink: hexc("#F2EFF4"), Ink2: hexc("#B8B1BC"), Ink3: hexc("#948C98"),
		Purple: hexc("#B58CF0"), Pink: hexc("#E98DB6"), Peach: hexc("#C77A55"),
		Mint: hexc("#7CC9A4"), Amber: hexc("#F0A847"), Rose: hexc("#E9788F"),
		PurpleSft: hexc("#2A2236"), PurpleInk: hexc("#D3BBF8"), AccentInk: hexc("#F6D3E3"),
		AmberInk: hexc("#F6BE6A"), RoseInk: hexc("#F4B6D2"),
		Accent0: hexc("#D0467E"), Accent1: hexc("#E2922F"),
		Dock0: hexc("#232329"), Dock1: hexc("#1A1A1E"), Dock2: hexc("#121214"),
		Panel0: hexc("#1C1C21"), Panel1: hexc("#151518"), Panel2: hexc("#111113"),
		Sel: hexc("#2A2433"), SelHi: hexc("#352C42"),
		Logo0: hexc("#7A4FD0"), Logo1: hexc("#C2508A"), Logo2: hexc("#D9844F"),
		ShR: 0, ShG: 0, ShB: 0,
	},
	{
		// 雾蓝: visible blue-grey mist with a periwinkle→cyan accent.
		Key: themeMist, Name: "雾蓝",
		Bg: hexc("#CFDAE8"), Bg2: hexc("#C3D0E2"), BgHi: hexc("#DDE6F1"),
		Card: hexc("#EEF3FA"), CardLo: hexc("#E1E9F4"), HL: hexc("#FAFCFF"),
		Ink: hexc("#18202E"), Ink2: hexc("#4F5B70"), Ink3: hexc("#76829A"),
		Purple: hexc("#4F74D0"), Pink: hexc("#8FB0F0"), Peach: hexc("#7CCBE6"),
		Mint: hexc("#7CC9A4"), Amber: hexc("#F0A847"), Rose: hexc("#E9788F"),
		PurpleSft: hexc("#D9E4F8"), PurpleInk: hexc("#2F4D9C"), AccentInk: hexc("#24366E"),
		AmberInk: hexc("#B8741A"), RoseInk: hexc("#C2486A"),
		Accent0: hexc("#6F8FE6"), Accent1: hexc("#4FB9DA"),
		Dock0: hexc("#F1F5FB"), Dock1: hexc("#E0E8F3"), Dock2: hexc("#C9D5E5"),
		Panel0: hexc("#F0F4FA"), Panel1: hexc("#E0E8F3"), Panel2: hexc("#D0DBEA"),
		Sel: hexc("#DCE7FA"), SelHi: hexc("#F7FAFF"),
		Logo0: hexc("#5A7FE0"), Logo1: hexc("#6FA8EE"), Logo2: hexc("#67D0E4"),
		ShR: 74, ShG: 92, ShB: 130,
	},
	{
		// 暖沙: sand / beige with a terracotta→apricot accent.
		Key: themeSand, Name: "暖沙",
		Bg: hexc("#E4CCAD"), Bg2: hexc("#D9BF9C"), BgHi: hexc("#EEDDC6"),
		Card: hexc("#FAF1E3"), CardLo: hexc("#F0E2CD"), HL: hexc("#FFFAF2"),
		Ink: hexc("#2A1C12"), Ink2: hexc("#6E5440"), Ink3: hexc("#957A62"),
		Purple: hexc("#C9663E"), Pink: hexc("#EBA27A"), Peach: hexc("#F2BE6E"),
		Mint: hexc("#7CC9A4"), Amber: hexc("#F0A847"), Rose: hexc("#E9788F"),
		PurpleSft: hexc("#F6DCC6"), PurpleInk: hexc("#97441F"), AccentInk: hexc("#7A3A1E"),
		AmberInk: hexc("#9E6210"), RoseInk: hexc("#C2486A"),
		Accent0: hexc("#E07A4E"), Accent1: hexc("#EFAF55"),
		Dock0: hexc("#F9EFDF"), Dock1: hexc("#ECD8BB"), Dock2: hexc("#DDC4A0"),
		Panel0: hexc("#F9EFDF"), Panel1: hexc("#EDD9BC"), Panel2: hexc("#E2CAA8"),
		Sel: hexc("#F8E3CF"), SelHi: hexc("#FFF8EE"),
		Logo0: hexc("#C9663E"), Logo1: hexc("#E58A57"), Logo2: hexc("#F2BA5E"),
		ShR: 130, ShG: 92, ShB: 58,
	},
	{
		// 暮紫: noticeable lavender dusk with a violet→orchid accent.
		Key: themeDusk, Name: "暮紫",
		Bg: hexc("#DCCDEF"), Bg2: hexc("#CFBDE7"), BgHi: hexc("#E7DBF5"),
		Card: hexc("#F4ECFD"), CardLo: hexc("#E8DCF7"), HL: hexc("#FDFAFF"),
		Ink: hexc("#211630"), Ink2: hexc("#5E4F72"), Ink3: hexc("#85779A"),
		Purple: hexc("#7B4FD0"), Pink: hexc("#B98AE8"), Peach: hexc("#E58CC4"),
		Mint: hexc("#7CC9A4"), Amber: hexc("#F0A847"), Rose: hexc("#E9788F"),
		PurpleSft: hexc("#E6D6FA"), PurpleInk: hexc("#55309E"), AccentInk: hexc("#46266E"),
		AmberInk: hexc("#B8741A"), RoseInk: hexc("#C2486A"),
		Accent0: hexc("#8E5FE0"), Accent1: hexc("#D873B8"),
		Dock0: hexc("#F6EFFE"), Dock1: hexc("#E8DCF7"), Dock2: hexc("#D6C4EE"),
		Panel0: hexc("#F6EFFE"), Panel1: hexc("#E9DDF8"), Panel2: hexc("#DCCCF0"),
		Sel: hexc("#EBDDFB"), SelHi: hexc("#FCF8FF"),
		Logo0: hexc("#6E45C8"), Logo1: hexc("#A764DC"), Logo2: hexc("#E27EBE"),
		ShR: 92, ShG: 64, ShB: 130,
	},
}

var (
	themeIsDark         bool
	ssBgHi                     = hexc("#F5F0EC")
	ssCardLo                   = hexc("#F8F3EE")
	ssAccent0                  = hexc("#F6A2C6")
	ssAccent1                  = hexc("#FFB48E")
	ssDock0                    = hexc("#FFFFFF")
	ssDock1                    = hexc("#FAF6F2")
	ssDock2                    = hexc("#EFE7E1")
	ssPanel0                   = hexc("#FFFDFB")
	ssPanel1                   = hexc("#FAF6F2")
	ssPanel2                   = hexc("#F2ECE7")
	ssSel                      = hexc("#FDEBF1")
	ssSelHi                    = hexc("#FFFFFF")
	ssLogo0                    = hexc("#B98BEB")
	ssLogo1                    = hexc("#F08DB8")
	ssLogo2                    = hexc("#FFB27E")
	ssShR, ssShG, ssShB int    = 142, 112, 98
	settingsWellColor   uint32 = 0xF8F4F1
)

func normalizeTheme(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case themeCeramic, "陶瓷白", "white", "cream", "default", "":
		return themeCeramic
	case themeBlack, "纯黑", "dark":
		return themeBlack
	case themeMist, "雾蓝", "blue":
		return themeMist
	case themeSand, "暖沙", "peach", "warm":
		return themeSand
	case themeDusk, "暮紫", "purple":
		return themeDusk
	default:
		return themeCeramic
	}
}

func themeByKey(key string) themeInfo {
	key = normalizeTheme(key)
	for _, t := range themeCatalog {
		if t.Key == key {
			return t
		}
	}
	return themeCatalog[0]
}

func applyTheme(key string) themeInfo {
	t := themeByKey(key)
	ssBg, ssBg2, ssBgHi = t.Bg, t.Bg2, t.BgHi
	ssCard, ssCardLo, ssHL = t.Card, t.CardLo, t.HL
	ssInk, ssInk2, ssInk3 = t.Ink, t.Ink2, t.Ink3
	ssPurple, ssPink, ssPeach = t.Purple, t.Pink, t.Peach
	ssMint, ssAmber, ssRose = t.Mint, t.Amber, t.Rose
	ssPurpleSft, ssPurpleInk, ssAccentInk = t.PurpleSft, t.PurpleInk, t.AccentInk
	ssAmberInk, ssRoseInk = t.AmberInk, t.RoseInk
	ssAccent0, ssAccent1 = t.Accent0, t.Accent1
	ssDock0, ssDock1, ssDock2 = t.Dock0, t.Dock1, t.Dock2
	ssPanel0, ssPanel1, ssPanel2 = t.Panel0, t.Panel1, t.Panel2
	ssShR, ssShG, ssShB = t.ShR, t.ShG, t.ShB
	ssSel, ssSelHi = t.Sel, t.SelHi
	ssLogo0, ssLogo1, ssLogo2 = t.Logo0, t.Logo1, t.Logo2
	themeIsDark = t.Dark
	settingsWellColor = editWellRGB()
	return t
}

func currentTheme() themeInfo { return themeByKey(cfg.Theme) }

const (
	viewFull    = "full"
	viewCompact = "compact"
	minUIScale  = 50
	maxUIScale  = 150
	defUIScale  = 100
)

func normalizeViewMode(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case viewCompact, "简洁竖栏", "sidebar", "bar":
		return viewCompact
	default:
		return viewFull
	}
}

func isCompact() bool { return normalizeViewMode(cfg.ViewMode) == viewCompact }

func normalizeUIScale(v int) int {
	if v == 0 {
		return defUIScale
	}
	if v < minUIScale {
		return minUIScale
	}
	if v > maxUIScale {
		return maxUIScale
	}
	return v
}

// dip is the logical-to-physical factor for dock geometry and default
// window sizes: Windows DPI only. Settings content uses settingsLayoutScale.
func dip() float64 {
	d := dpi
	if d <= 0 {
		d = 1
	}
	return d
}

// editWellFill is the solid colour of a settings text field (and of the
// native EDIT sitting inside it). It must stay in lockstep with CTLCOLOREDIT.
func editWellFill() gcolor {
	if themeIsDark {
		return hexc("#0D0D0F")
	}
	return ssCard
}

func editWellRGB() uint32 {
	c := editWellFill()
	return uint32(c.R+0.5)<<16 | uint32(c.G+0.5)<<8 | uint32(c.B+0.5)
}

func editInk() gcolor { return ssInk }

const (
	minSettingsClientW = 420
	minSettingsClientH = 504
	maxSettingsClient  = 2400
)

func normalizeSettingsClient(w, h int) (int, int) {
	if w <= 0 && h <= 0 {
		return settingsClientW, settingsClientH
	}
	if w < minSettingsClientW {
		w = minSettingsClientW
	}
	if h < minSettingsClientH {
		h = minSettingsClientH
	}
	if w > maxSettingsClient {
		w = maxSettingsClient
	}
	if h > maxSettingsClient {
		h = maxSettingsClient
	}
	return w, h
}

func settingsClientDIPs() (int, int) {
	return normalizeSettingsClient(cfg.SettingsW, cfg.SettingsH)
}

// settingsLayoutScale maps the 660×792 design onto the current settings
// client (physical pixels per design unit). When the HWND is closed, it
// falls back to DPI so previews and tests can still call it.
// settingsLayoutScale is Windows DPI only. Cards reflow in DIP; they are
// not uniformly scaled and letterboxed inside the client.
func settingsLayoutScale() float64 { return dip() }

func settingsContentOrigin() (ox, oy int) { return 0, 0 }

func applyLiveSettingsLayout() {
	d := dip()
	if d <= 0 {
		d = 1
	}
	if svClientW > 0 && svClientH > 0 {
		applySettingsLayout(float64(svClientW)/d, float64(svClientH)/d)
		return
	}
	cw, ch := settingsClientDIPs()
	applySettingsLayout(float64(cw), float64(ch))
}

// svClientW/H are the current settings client size in physical pixels.
// Tests and the Windows host update them; zero means “use DPI defaults”.
var svClientW, svClientH int

func cardGrad(r grect) linearPaint {
	return cssLinearStops(165, r, []gstop{{0, ssHL}, {.45, ssCard}, {1, ssCardLo}})
}

func pageGrad(r grect) linearPaint {
	return lin(0, r.Y, 0, r.Y+r.H, ssBgHi, ssBg)
}
