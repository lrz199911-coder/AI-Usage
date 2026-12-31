package main

import (
	"math"
	"testing"
)

func samplePanelData() panelData {
	mk := func(name string, used float64, days int, cyc string) panelRow {
		s, tone := dayInfo(days, true, false)
		return panelRow{Name: name, UsedPct: used, WarnLevel: used, Days: s, DayTone: tone, CycleTag: cycleTag(cyc)}
	}
	rows := []panelRow{
		mk("ChatGPT", 37, 2, "weekly"),
		mk("Gemini", 64, 5, "daily"),
		mk("Grok Bot", 88, 9, "monthly"),
		{Name: "Muse", Money: true, Balance: 128.5, Days: "剩余 12 天", DayTone: dayToneNormal},
		mk("Cue", 12, 23, "monthly"),
	}
	return panelData{Rows: rows, Visible: len(rows), Total: len(rows)}
}

// fakeFrosted mimics the frosted backdrop: blurred colourful desktop + milky tint.
func fakeFrosted(c *gcanvas) {
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			fx, fy := float64(x)/float64(c.W), float64(y)/float64(c.H)
			r := 90 + 60*math.Sin(fx*3+1)
			g := 150 + 50*math.Cos(fy*4)
			b := 120 + 70*math.Sin((fx+fy)*2)
			// milky tint toward warm white (frosted_color target)
			k := 0.62
			i := (y*c.W + x) * 4
			c.Pix[i] = clampByte(b*(1-k) + 244*k)
			c.Pix[i+1] = clampByte(g*(1-k) + 248*k)
			c.Pix[i+2] = clampByte(r*(1-k) + 252*k)
			c.Pix[i+3] = 255
		}
	}
}

func applyPanelMask(c *gcanvas, scale float64) {
	rad := previewMaskRadius(c.W, c.H, scale, 1)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			a := float64(roundedMask(x, y, c.W, c.H, rad)) / 255
			i := (y*c.W + x) * 4
			for k := 0; k < 4; k++ {
				c.Pix[i+k] = clampByte(float64(c.Pix[i+k]) * a)
			}
		}
	}
}

func TestPreviewPanel(t *testing.T) {
	dir := previewDir(t)
	for _, sc := range []float64{1, 1.5, 2.5} {
		d := samplePanelData()
		w := int(math.Round(316 * sc))
		h := int(math.Round(float64(previewLogicalHeight(d.Visible, false)) * sc))
		for _, mode := range []string{"stable", "frosted"} {
			c := newCanvas(w, h)
			if mode == "stable" {
				paintPanelBase(c)
			} else {
				fakeFrosted(c)
			}
			tx := renderPanelForeground(c, d, sc)
			applyPanelMask(c, sc)
			// place on a desktop-ish background for viewing
			bg := newCanvas(w+int(40*sc), h+int(40*sc))
			bg.fillPath(rrPath(grect{0, 0, float64(bg.W), float64(bg.H)}, 0), solidPaint(hexc("#5E7F6A")))
			off := int(20 * sc)
			bg.drawImage(c, off, off, 1)
			for i := range tx {
				tx[i].X += float64(off)
				tx[i].Y += float64(off)
			}
			savePreview(t, dir, "panel-"+mode+"-"+itoa(int(sc*100)), bg, tx)
		}
	}
	// hidden rows + footer
	d := samplePanelData()
	d.Total = 8
	d.Visible = 3
	d.Rows = d.Rows[:3]
	sc := 1.5
	w := int(math.Round(316 * sc))
	h := int(math.Round(float64(previewLogicalHeight(3, true)) * sc))
	c := newCanvas(w, h)
	paintPanelBase(c)
	tx := renderPanelForeground(c, d, sc)
	applyPanelMask(c, sc)
	savePreview(t, dir, "panel-footer-150", c, tx)
}

func TestPreviewDock(t *testing.T) {
	dir := previewDir(t)
	for _, sc := range []float64{1, 1.5, 2.5} {
		w, h := int(math.Round(62*sc)), int(math.Round(38*sc))
		c := newCanvas(w, h)
		for i := 3; i < len(c.Pix); i += 4 {
			c.Pix[i] = 255
		}
		tx := renderDock(c, sc)
		rad := math.Min(15.5*sc, float64(h)/2)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				a := float64(roundedMask(x, y, w, h, rad)) / 255
				i := (y*w + x) * 4
				for k := 0; k < 4; k++ {
					c.Pix[i+k] = clampByte(float64(c.Pix[i+k]) * a)
				}
			}
		}
		bg := newCanvas(w+int(24*sc), h+int(24*sc))
		bg.fillPath(rrPath(grect{0, 0, float64(bg.W), float64(bg.H)}, 0), solidPaint(hexc("#5E7F6A")))
		off := int(12 * sc)
		bg.drawImage(c, off, off, 1)
		for i := range tx {
			tx[i].X += float64(off)
			tx[i].Y += float64(off)
		}
		savePreview(t, dir, "dock-"+itoa(int(sc*100)), bg, tx)
	}
}
