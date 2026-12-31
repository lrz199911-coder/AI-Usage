package main

import (
	"fmt"
	"math"
	"sort"
	"testing"
)

// t45u: comfortable spacing floors, scroll alignment and theme distinctness.

type comfortCase struct {
	name    string
	clientW int // physical px
	clientH int
	scale   float64
}

var comfortCases = []comfortCase{
	{"default-100", 660, 792, 1},
	{"short-660x576", 660, 576, 1},
	{"min-420x504", 420, 504, 1},
	{"user-1024x877@250%", 1024, 877, 2.5}, // 410×351 DIP → clamped 420×504
	{"user-1024x877@200%", 1024, 877, 2},
	{"user-1024x877@150%", 1024, 877, 1.5}, // ≈683×585 DIP
	{"user-1024x877@125%", 1024, 877, 1.25},
	{"user-1024x877@100%", 1024, 877, 1},
	{"edge-599", 599, 600, 1},
	{"edge-600", 600, 600, 1},
	{"wide-short-1400x520", 1400, 520, 1},
	{"large-1800x1500", 1800, 1500, 1},
}

func applyComfortCase(cc comfortCase) {
	svClientW, svClientH = cc.clientW, cc.clientH
	applySettingsLayout(float64(cc.clientW)/cc.scale, float64(cc.clientH)/cc.scale)
}

func vOverlapGap(a, b grect) (gap float64, hOverlap bool) {
	hOverlap = a.X < b.X+b.W && b.X < a.X+a.W
	if a.Y > b.Y {
		a, b = b, a
	}
	return b.Y - (a.Y + a.H), hOverlap
}

func TestComfortGapsNeverViolated(t *testing.T) {
	defer func() {
		svClientW, svClientH = 0, 0
		settingsScroll = 0
		applySettingsLayout(settingsClientW, settingsClientH)
	}()
	for _, cc := range comfortCases {
		t.Run(cc.name, func(t *testing.T) {
			applyComfortCase(cc)
			// Editor: title row → first caption, caption → field, field → field.
			titleBot := cardEditor.Y + 42
			if wellName.Y-editorFieldLabelGap-titleBot < comfortTitleGap {
				t.Fatalf("模型名称 caption %.1f too close to 编辑模型 title bottom %.1f", wellName.Y-editorFieldLabelGap, titleBot)
			}
			if wellName.H < 34 || wellUsed.H < 34 || wellReset.H < 34 {
				t.Fatalf("wells compressed: %v %v %v", wellName.H, wellUsed.H, wellReset.H)
			}
			if g := wellUsed.Y - (wellName.Y + wellName.H); g < comfortFieldGap {
				t.Fatalf("name→used gap %.1f", g)
			}
			if g := wellReset.Y - (wellUsed.Y + wellUsed.H); g < comfortFieldGap {
				t.Fatalf("used→reset gap %.1f", g)
			}
			if g := segCycle.Y - (wellReset.Y + wellReset.H); g < 8 {
				t.Fatalf("reset→cycle gap %.1f", g)
			}
			if g := btnApply.Y - (segCycle.Y + segCycle.H); g < 8 {
				t.Fatalf("cycle→buttons gap %.1f", g)
			}
			if segCycle.H < 34 || btnApply.H < 34 {
				t.Fatalf("cycle/buttons compressed %v %v", segCycle.H, btnApply.H)
			}
			if btnSave.Y+btnSave.H > cardEditor.Y+cardEditor.H-8 {
				t.Fatalf("buttons leave the editor card")
			}
			// Models list shows at least four rows.
			if listWell.H < comfortListRows*listRowH {
				t.Fatalf("list shows %.1f rows", listWell.H/listRowH)
			}
			// Look card: title → first row, then every row keeps a clear gap.
			if segDock.Y-(cardLook.Y+42) < comfortTitleGap {
				t.Fatalf("悬浮小框 row %.1f on 面板外观 title (card %.1f)", segDock.Y, cardLook.Y)
			}
			b := settingsButtons()
			rows := []grect{segDock, segPanel, sliderScale, sliderFrost, scaleLabel, frostLabel, stepper, b[swCountAll], segDisp, segView, segUsage, b[swTray]}
			for i := range themeCatalog {
				rows = append(rows, themeChipRect(i))
			}
			if lookHint.W > 0 && lookHint.Y > b[swTray].Y+1 {
				rows = append(rows, lookHint)
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i].Y < rows[j].Y })
			for i := range rows {
				r := rows[i]
				if r.H < 18 {
					t.Fatalf("look row %d compressed: %+v", i, r)
				}
				if r.X < cardLook.X || r.X+r.W > cardLook.X+cardLook.W+0.5 || r.Y < cardLook.Y || r.Y+r.H > cardLook.Y+cardLook.H+0.5 {
					t.Fatalf("look row outside card: %+v card %+v", r, cardLook)
				}
				for j := i + 1; j < len(rows); j++ {
					g, ho := vOverlapGap(r, rows[j])
					if !ho || math.Abs(r.Y-rows[j].Y) < 0.5 {
						continue // side-by-side controls of the same row
					}
					if g < comfortRowGap-0.01 && g > -(r.H+rows[j].H) {
						t.Fatalf("look rows too close (%.1f): %+v vs %+v", g, r, rows[j])
					}
				}
			}
			// Cards never overlap; content fits the laid-out height.
			for _, p := range [][2]grect{{cardModels, cardEditor}, {cardModels, cardLook}, {cardEditor, cardLook}} {
				g, ho := vOverlapGap(p[0], p[1])
				xg := math.Max(p[1].X-(p[0].X+p[0].W), p[0].X-(p[1].X+p[1].W))
				if ho && g < 12 && xg < 12 {
					t.Fatalf("cards overlap: %+v %+v", p[0], p[1])
				}
			}
			if cardLook.Y+cardLook.H > settingsContentH+0.5 {
				t.Fatalf("look card past content height")
			}
			// Text: captions never sit on titles / row labels.
			tx := collectSettingsTextOps(sampleSettingsView(), 1)
			title, _ := firstLabelRect(tx, "编辑模型")
			name, _ := firstLabelRect(tx, "模型名称")
			if name.Y < title.Y+title.H {
				t.Fatalf("模型名称 %+v overlaps 编辑模型 %+v", name, title)
			}
			look, _ := firstLabelRect(tx, "面板外观")
			dock, _ := firstLabelRect(tx, "悬浮小框")
			if dock.Y < look.Y+look.H {
				t.Fatalf("悬浮小框 %+v overlaps 面板外观 %+v", dock, look)
			}
			// Scroll exists exactly when the client is shorter than the content.
			if (settingsViewH+0.5 < settingsContentH) != settingsScrollable() {
				t.Fatalf("scrollable mismatch view %.1f content %.1f", settingsViewH, settingsContentH)
			}
			t.Logf("view %.0fx%.0f content %.0f narrow=%v list rows %.1f", settingsLayoutW, settingsViewH, settingsContentH, settingsNarrow, listWell.H/listRowH)
		})
	}
}

func TestSettingsNarrowWrapsInsteadOfOverlapping(t *testing.T) {
	defer applySettingsLayout(settingsClientW, settingsClientH)
	applySettingsLayout(420, 504)
	if !settingsNarrow {
		t.Fatal("420 DIP should use the one-column layout")
	}
	if cardEditor.Y < cardModels.Y+cardModels.H || cardLook.Y < cardEditor.Y+cardEditor.H {
		t.Fatal("narrow cards must stack")
	}
	// theme chips wrap 3 + 2 and never overlap
	for i := range themeCatalog {
		for j := i + 1; j < len(themeCatalog); j++ {
			a, b := themeChipRect(i), themeChipRect(j)
			if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
				t.Fatalf("chips %d/%d overlap", i, j)
			}
		}
		if themeChipRect(i).W < 80 {
			t.Fatalf("chip %d too narrow for its name: %v", i, themeChipRect(i).W)
		}
	}
	// tray hint on its own line below the toggle
	tr := settingsButtons()[swTray]
	if lookHint.Y < tr.Y+tr.H {
		t.Fatalf("hint %+v on the tray row %+v", lookHint, tr)
	}
	tx := collectSettingsTextOps(sampleSettingsView(), 1)
	if _, ok := firstLabelRect(tx, "所有外观设置调节后实时生效"); ok {
		t.Fatal("header hint must not collide with 面板外观 in narrow mode")
	}
}

func TestSettingsScrollKeepsEditsAligned(t *testing.T) {
	defer func() {
		svClientW, svClientH = 0, 0
		settingsScroll = 0
		applySettingsLayout(settingsClientW, settingsClientH)
	}()
	for _, cc := range []comfortCase{{"250", 1024, 877, 2.5}, {"150", 1024, 877, 1.5}, {"short", 660, 576, 1}} {
		applyComfortCase(cc)
		if !settingsScrollable() {
			t.Fatalf("%s: expected scroll", cc.name)
		}
		v := sampleSettingsView()
		v.Hover, v.FocusEdit = swNone, 0
		for _, f := range []float64{0, 0.37, 1} {
			settingsScroll = f * settingsMaxScroll()
			clampSettingsScroll()
			c := newCanvas(cc.clientW, cc.clientH)
			var fc settingsFrameCache
			fc.Render(c, v, cc.scale, false)
			for _, w := range []struct {
				well grect
				suf  float64
			}{{wellName, 0}, {wellUsed, 22}, {wellRemain, 22}, {wellReset, 0}} {
				r, v0, v1, ok := settingsEditClientRect(w.well, w.suf)
				wellClient := grect{w.well.X, w.well.Y - settingsScroll, w.well.W, w.well.H}
				if r.X < wellClient.X || r.Y < wellClient.Y || r.X+r.W > wellClient.X+wellClient.W || r.Y+r.H > wellClient.Y+wellClient.H {
					t.Fatalf("%s scroll %.0f: edit %+v outside well %+v", cc.name, settingsScroll, r, wellClient)
				}
				if !ok {
					if wellClient.Y+wellClient.H > headerH+r.H && wellClient.Y < settingsViewH-r.H {
						t.Fatalf("%s: edit hidden while its well is in view", cc.name)
					}
					continue
				}
				if r.Y+v0 < headerH-0.01 || r.Y+v1 > settingsViewH+0.01 {
					t.Fatalf("%s: edit visible span leaks onto the title bar / past bottom", cc.name)
				}
				// Pixel check: the frame shows the well fill where the EDIT sits.
				py := int((r.Y + (v0+v1)/2) * cc.scale)
				px := int((r.X + 4) * cc.scale)
				if py < int(headerH*cc.scale)+1 || py >= c.H {
					continue
				}
				i := (py*c.W + px) * 4
				got := c.Pix[i : i+3]
				wf := editWellFill()
				want := []byte{byte(wf.B + .5), byte(wf.G + .5), byte(wf.R + .5)}
				for k := 0; k < 3; k++ {
					if d := int(got[k]) - int(want[k]); d > 6 || d < -6 {
						t.Fatalf("%s scroll %.0f: pixel under EDIT %v is not the well fill %v", cc.name, settingsScroll, got, want)
					}
				}
			}
			// Hit testing follows the scroll (save button centre in client coords).
			sb := settingsButtons()[swSave]
			cy := sb.cy() - settingsScroll
			if cy > headerH && cy < settingsViewH {
				x, y := settingsClientToContent(sb.cx(), cy)
				if id, _ := settingsHit(v, x, y); id != swSave {
					t.Fatalf("%s: hit after scroll = %v", cc.name, id)
				}
			}
		}
	}
}

func TestSettingsTitleBarFixedWhileScrolling(t *testing.T) {
	defer func() {
		svClientW, svClientH = 0, 0
		settingsScroll = 0
		applySettingsLayout(settingsClientW, settingsClientH)
	}()
	cc := comfortCase{"short", 660, 576, 1}
	applyComfortCase(cc)
	v := sampleSettingsView()
	v.Hover = swNone
	frame := func(s float64) (*gcanvas, textList) {
		settingsScroll = s
		clampSettingsScroll()
		c := newCanvas(cc.clientW, cc.clientH)
		var fc settingsFrameCache
		tx := fc.Render(c, v, 1, false)
		return c, tx
	}
	a, ta := frame(0)
	b, tb := frame(1e9)
	hp := int(headerH)
	for y := 0; y < hp; y++ {
		for x := 0; x < a.W-20; x++ { // ignore the scrollbar column
			i := (y*a.W + x) * 4
			if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] {
				t.Fatalf("title bar pixel (%d,%d) changed with scroll", x, y)
			}
		}
	}
	ra, _ := firstLabelRect(ta, "AI 用量速览 / 设置")
	rb, _ := firstLabelRect(tb, "AI 用量速览 / 设置")
	if ra != rb {
		t.Fatal("title text moved with scroll")
	}
	for _, o := range tb {
		if o.Y+o.H > float64(hp)+0.5 && (o.ClipY1 <= o.ClipY0 || o.ClipY0 < float64(hp)-0.01) {
			t.Fatalf("body text %q not clipped below the title bar", o.S)
		}
	}
	if _, thumb, ok := settingsScrollbarRect(); !ok || thumb.Y+thumb.H < settingsViewH-10 {
		t.Fatalf("thumb should be at the bottom when fully scrolled: %+v", thumb)
	}
}

// ---------------------------------------------------------------- themes

func toLab(c gcolor) (L, A, B float64) {
	lin := func(v float64) float64 {
		v /= 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b := lin(c.R), lin(c.G), lin(c.B)
	x := (0.4124*r + 0.3576*g + 0.1805*b) / 0.95047
	y := 0.2126*r + 0.7152*g + 0.0722*b
	z := (0.0193*r + 0.1192*g + 0.9505*b) / 1.08883
	f := func(t float64) float64 {
		if t > 0.008856 {
			return math.Cbrt(t)
		}
		return 7.787*t + 16.0/116
	}
	fx, fy, fz := f(x), f(y), f(z)
	return 116*fy - 16, 500 * (fx - fy), 200 * (fy - fz)
}

func deltaE(a, b gcolor) float64 {
	l1, a1, b1 := toLab(a)
	l2, a2, b2 := toLab(b)
	return math.Sqrt((l1-l2)*(l1-l2) + (a1-a2)*(a1-a2) + (b1-b2)*(b1-b2))
}

func relLum(c gcolor) float64 {
	f := func(v float64) float64 {
		v /= 255
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
}

func contrast(a, b gcolor) float64 {
	la, lb := relLum(a), relLum(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func TestThemesPairwiseDistinct(t *testing.T) {
	type tok struct {
		name string
		get  func(themeInfo) gcolor
		min  float64
	}
	toks := []tok{
		{"background", func(t themeInfo) gcolor { return t.Bg }, 12},
		{"card", func(t themeInfo) gcolor { return t.Card }, 5},
		{"panel", func(t themeInfo) gcolor { return t.Panel1 }, 8},
		{"dock", func(t themeInfo) gcolor { return t.Dock1 }, 8},
		{"accent", func(t themeInfo) gcolor { return lerpColor(t.Accent0, t.Accent1, .5) }, 20},
		{"primary", func(t themeInfo) gcolor { return t.Purple }, 20},
		{"logo", func(t themeInfo) gcolor { return t.Logo1 }, 15},
	}
	for _, k := range toks {
		for i := range themeCatalog {
			for j := i + 1; j < len(themeCatalog); j++ {
				d := deltaE(k.get(themeCatalog[i]), k.get(themeCatalog[j]))
				if d < k.min {
					t.Errorf("%s: %s vs %s ΔE=%.1f < %.0f", k.name, themeCatalog[i].Name, themeCatalog[j].Name, d, k.min)
				}
			}
		}
	}
}

func TestThemeTextContrastAndBars(t *testing.T) {
	defer applyTheme(themeCeramic)
	for _, th := range themeCatalog {
		for _, bg := range []gcolor{th.Card, th.Bg, th.Panel1} {
			if c := contrast(th.Ink, bg); c < 7 {
				t.Errorf("%s ink contrast %.2f", th.Name, c)
			}
			if c := contrast(th.Ink2, bg); c < 4.5 {
				t.Errorf("%s ink2 contrast %.2f on %v", th.Name, c, bg)
			}
			if c := contrast(th.Ink3, bg); c < 2.5 {
				t.Errorf("%s ink3 contrast %.2f on %v", th.Name, c, bg)
			}
		}
		// Primary (accent) buttons carry white text.
		if c := contrast(white(1), th.Accent0); c < 1.9 && !th.Dark {
			t.Errorf("%s accent too pale for white text: %.2f", th.Name, c)
		}
		// The four bar colours stay distinguishable on every panel background.
		applyTheme(th.Key)
		for _, used := range []float64{10, 35, 65, 90} {
			p := usageBarFill(grect{0, 0, 100, 6}, used).(linearPaint)
			for _, st := range p.Stops {
				if d := deltaE(st.C, th.Panel1); d < 20 {
					t.Errorf("%s: bar %.0f%% stop %v too close to panel (ΔE %.1f)", th.Name, used, st.C, d)
				}
			}
		}
	}
}

func TestBrandTileCacheFollowsTheme(t *testing.T) {
	defer applyTheme(themeCeramic)
	applyTheme(themeCeramic)
	a := brandTile("gemini", 28)
	applyTheme(themeMist)
	b := brandTile("gemini", 28)
	if a == b {
		t.Fatal("tile cache must be keyed by theme")
	}
	same := true
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			same = false
			break
		}
	}
	if same {
		t.Fatal("tile rim/shadow should tint with the theme")
	}
}

var _ = fmt.Sprintf
