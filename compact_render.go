package main

import (
	"fmt"
	"math"
)

// Compact vertical sidebar (Subspace 简洁竖栏 / QQ-style buddy list):
// a single always-visible column with icon + usage + remaining days.

const (
	compactWidth  = 236.0
	compactHeader = 58.0
	compactRowH   = 58.0
	compactBottom = 12.0
	compactIcon   = 34.0
	compactPadX   = 12.0
)

func compactFactor() float64 {
	// Follow the hover-panel zoom so 「展开面板 / 面板缩放」 still matter,
	// on top of the global interface scale already folded into panelFactor.
	return panelFactor()
}

func compactHeightFor(n int) int {
	if n < 0 {
		n = 0
	}
	return int(math.Round(compactHeader + float64(n)*compactRowH + compactBottom))
}

func compactWidthLogical() int { return int(math.Round(compactWidth)) }

// compactSettingsHit is the settings button in the compact header, in logical
// units (origin at the bar's top-left).
func compactSettingsRect() grect { return grect{compactWidth - 74, 13, 62, 32} }

func compactRowRect(i int, scroll float64) grect {
	return grect{8, compactHeader + float64(i)*compactRowH - scroll, compactWidth - 16, compactRowH - 6}
}

func compactHit(x, y, scroll float64, n int) (settings bool, row int) {
	if compactSettingsRect().contains(x, y) {
		return true, -1
	}
	for i := 0; i < n; i++ {
		if compactRowRect(i, scroll).contains(x, y) && y >= compactHeader && y < compactHeader+float64(n)*compactRowH {
			return false, i
		}
	}
	return false, -1
}

func renderCompactBar(c *gcanvas, d panelData, scale float64) textList {
	var tx textList
	u := scale
	S := func(v float64) float64 { return v * u }
	W := float64(c.W)

	// header
	drawLogoTile(c, S(14), S(13), S(32))
	tx.add("AI用量", grect{S(54), S(12), S(110), S(22)}, S(16), true, ssInk, alignLeft)
	tx.add("简洁竖栏", grect{S(54), S(32), S(110), S(16)}, S(11), false, ssInk2, alignLeft)

	btn := grect{S(compactWidth-74) + (W - S(compactWidth)), S(13), S(62), S(32)}
	if c.W > 0 {
		btn = grect{W - S(74), S(13), S(62), S(32)}
	}
	bo := defaultGlass()
	bo.Alpha, bo.Shadow = .66, .7
	c.glassFace(btn, btn.H/2, u, bo, nil)
	drawSettingsGlyph(c, btn.X+S(10), btn.Y+S(7), S(16), ssInk2)
	tx.add("设置", grect{btn.X + S(26), btn.Y, S(30), btn.H}, S(11.5), true, ssInk2, alignLeft)

	n := len(d.Rows)
	card := grect{S(8), S(compactHeader) - S(2), W - S(16), S(float64(n)*compactRowH) + S(4)}
	if n == 0 {
		card.H = S(64)
	}
	co := defaultGlass()
	co.Alpha = .56
	if themeIsDark {
		co.Alpha = .70
	}
	c.glassFace(card, S(16), u, co, nil)

	if n == 0 {
		tx.add("还没有模型", card, S(12), false, ssInk3, alignCenter)
		return tx
	}

	for i, row := range d.Rows {
		rr := grect{card.X + S(6), S(compactHeader) + S(float64(i)*compactRowH), card.W - S(12), S(compactRowH - 6)}
		drawIcon(c, &tx, row.Name, rr.X+S(4), rr.cy()-S(compactIcon)/2, int(math.Round(S(compactIcon))))
		tx.add(row.Name, grect{rr.X + S(44), rr.Y + S(4), rr.W - S(100), S(18)}, S(13), true, ssInk, alignLeft)

		dayCol := ssInk2
		switch row.DayTone {
		case dayToneSoon:
			dayCol = ssAmberInk
		case dayToneExpired:
			dayCol = ssRoseInk
		}
		tx.add(row.Days, grect{rr.X + S(44), rr.Y + S(24), rr.W - S(100), S(16)}, S(11), false, dayCol, alignLeft)

		if row.Money {
			chip := grect{rr.X + rr.W - S(86), rr.cy() - S(12), S(80), S(24)}
			mo := defaultGlass()
			mo.Tint, mo.Alpha, mo.Shadow = ssPurpleSft, .9, .4
			c.glassFace(chip, chip.H/2, u, mo, nil)
			tx.addNum(moneyText(row.Balance), chip, S(12), true, ssPurpleInk, alignCenter)
		} else {
			tx.addNum(fmt.Sprintf("%.0f%%", math.Max(0, row.UsedPct)), grect{rr.X + rr.W - S(56), rr.Y + S(3), S(52), S(18)}, S(13), true, ssInk, alignRight)
			bar := grect{rr.X + rr.W - S(72), rr.Y + S(27), S(64), S(8)}
			warn := row.WarnLevel
			if warn == 0 && !showRemaining() {
				warn = row.UsedPct
			}
			drawGlassBar(c, bar, math.Max(0, math.Min(100, row.UsedPct)), warn, u)
		}
	}
	return tx
}
