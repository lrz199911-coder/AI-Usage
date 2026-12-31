package main

import "math"

// liquidTintForLuminance chooses the milky veil used after refraction.
// Kept as a pure helper so the look stays locked in unit tests.
func liquidTintForLuminance(avg int) int {
	tint := 82
	if avg < 110 {
		return 165
	}
	if avg < 165 {
		return 125
	}
	return tint
}

func liquidLuminanceSample(blurred []byte, sw, sh, padScaled, scale int) int {
	var lumSum, nSamples int
	step := 13
	if scale > 2 {
		step = 9
	}
	if sw < 1 || sh < 1 || len(blurred) < sw*sh*4 {
		return 180
	}
	for y := padScaled; y < sh-padScaled; y += step {
		for x := padScaled; x < sw-padScaled; x += step {
			i := (y*sw + x) * 4
			if i+2 >= len(blurred) {
				continue
			}
			lumSum += int(blurred[i])*11 + int(blurred[i+1])*59 + int(blurred[i+2])*30
			nSamples++
		}
	}
	if nSamples == 0 {
		return 180
	}
	return lumSum / (nSamples * 100)
}

// renderLiquidGlass writes the refracted, tinted panel (size w×h) into out
// from a padded, already-blurred desktop buffer. Horizontal lens displacement
// is preserved; vertical chromatic shift stays disabled so top/bottom edges
// cannot form a cyan hairline. out must have room for w*h*4 bytes.
func renderLiquidGlass(blurred []byte, sw, sh, padScaled, w, h int, dpi float64, scale int, out []byte) bool {
	if w < 1 || h < 1 || sw < 1 || sh < 1 || len(out) < w*h*4 || len(blurred) < sw*sh*4 {
		return false
	}
	if scale < 1 {
		scale = 1
	}
	avg := liquidLuminanceSample(blurred, sw, sh, padScaled, scale)
	tint := liquidTintForLuminance(avg)
	rim := clampInt(int(math.Round(7*dpi*float64(scale)/2)), 6, 16)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Horizontal lens displacement only. The top/bottom are intentionally
			// neutral: vertical displacement and colored RGB shifts created an
			// intermittent cyan hairline when the window moved across the desktop.
			d := x
			if w-1-x < d {
				d = w - 1 - x
			}
			edge := rim - d
			if edge < 0 {
				edge = 0
			}
			disp := 0
			if rim > 0 {
				disp = edge * edge * 3 / (rim * rim)
			}
			dx, dy := 0, 0
			if x < w/2 {
				dx = -disp
			} else {
				dx = disp
			}
			shift := chromaticShift(x, w-1-x, y, h-1-y, rim)
			sx := clampInt(x+padScaled+dx, 0, sw-1)
			sy := clampInt(y+padScaled+dy, 0, sh-1)
			sb := clampInt(sx-shift, 0, sw-1)
			sr := clampInt(sx+shift, 0, sw-1)
			row := sy * sw * 4
			bi, gi, ri := row+sb*4, row+sx*4+1, row+sr*4+2
			o := (y*w + x) * 4
			fog := tint + ((h-y)*12)/h
			if fog > 225 {
				fog = 225
			}
			inv := 255 - fog
			light := 0 // no top glow/stripe; only ambient light changes the glass
			out[o] = byte((int(blurred[bi])*inv + (244+light)*fog) / 255)
			out[o+1] = byte((int(blurred[gi])*inv + (249+light)*fog) / 255)
			out[o+2] = byte((int(blurred[ri])*inv + (253+light)*fog) / 255)
			out[o+3] = 255
		}
	}
	return true
}
