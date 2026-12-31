package main

// Pixel helpers are platform-independent and tested on Linux as well as Windows.

func clampInt(x, l, r int) int {
	if x < l {
		return l
	}
	if x > r {
		return r
	}
	return x
}
func clampByte(v float64) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v + 0.5)
}

// Reused blur scratch buffers. Callers that keep the result must copy it
// before the next blur, or use fastBlur which returns an owned slice.
var blurScratchTmp, blurScratchDst []byte

func acquireBlurScratch(n int) (tmp, dst []byte) {
	if cap(blurScratchTmp) < n {
		blurScratchTmp = make([]byte, n)
	}
	if cap(blurScratchDst) < n {
		blurScratchDst = make([]byte, n)
	}
	return blurScratchTmp[:n], blurScratchDst[:n]
}

func fastBlur(src []byte, w, h, radius int) []byte {
	if radius <= 0 {
		return src
	}
	tmp := make([]byte, len(src))
	dst := make([]byte, len(src))
	fastBlurInto(src, tmp, dst, w, h, radius)
	return dst
}

// fastBlurInto is a separable box blur that writes into caller-provided
// scratch buffers, avoiding per-frame allocations on the live glass path.
func fastBlurInto(src, tmp, dst []byte, w, h, radius int) {
	if radius <= 0 || w < 1 || h < 1 {
		if len(dst) >= len(src) {
			copy(dst, src)
		}
		return
	}
	nPix := w * h * 4
	if len(src) < nPix || len(tmp) < nPix || len(dst) < nPix {
		return
	}
	n := 2*radius + 1
	for y := 0; y < h; y++ {
		var b, g, r int
		for k := -radius; k <= radius; k++ {
			i := (y*w + clampInt(k, 0, w-1)) * 4
			b += int(src[i])
			g += int(src[i+1])
			r += int(src[i+2])
		}
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			tmp[i] = byte(b / n)
			tmp[i+1] = byte(g / n)
			tmp[i+2] = byte(r / n)
			tmp[i+3] = 255
			out := (y*w + clampInt(x-radius, 0, w-1)) * 4
			in := (y*w + clampInt(x+radius+1, 0, w-1)) * 4
			b += int(src[in]) - int(src[out])
			g += int(src[in+1]) - int(src[out+1])
			r += int(src[in+2]) - int(src[out+2])
		}
	}
	for x := 0; x < w; x++ {
		var b, g, r int
		for k := -radius; k <= radius; k++ {
			i := (clampInt(k, 0, h-1)*w + x) * 4
			b += int(tmp[i])
			g += int(tmp[i+1])
			r += int(tmp[i+2])
		}
		for y := 0; y < h; y++ {
			i := (y*w + x) * 4
			dst[i] = byte(b / n)
			dst[i+1] = byte(g / n)
			dst[i+2] = byte(r / n)
			dst[i+3] = 255
			out := (clampInt(y-radius, 0, h-1)*w + x) * 4
			in := (clampInt(y+radius+1, 0, h-1)*w + x) * 4
			b += int(tmp[in]) - int(tmp[out])
			g += int(tmp[in+1]) - int(tmp[out+1])
			r += int(tmp[in+2]) - int(tmp[out+2])
		}
	}
}

// chromaticShift returns a 1px RGB dispersion only along the left/right rims.
// Applying it on the top or bottom edge produced a sharp cyan/magenta hairline
// after the downscaled backdrop was stretched up with COLORONCOLOR.
func chromaticShift(distL, distR, distT, distB, rim int) int {
	if rim <= 0 {
		return 0
	}
	dLR := distL
	if distR < dLR {
		dLR = distR
	}
	dTB := distT
	if distB < dTB {
		dTB = distB
	}
	if dTB <= dLR {
		return 0
	}
	edge := rim - dLR
	if edge > rim/2 {
		return 1
	}
	return 0
}
