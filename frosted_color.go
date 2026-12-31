package main

const defaultFrostedTransmission = 42

// The amount of the blurred desktop image visible through the milky layer.
// 0 = opaque frosted white, 100 = maximally visible blurred desktop.
func normalizeFrostedTransmission(n int) int {
	if n < 0 {
		return 0
	}
	if n > 100 {
		return 100
	}
	return n
}

func frostedVeilForTransmission(transmission, y, height int) uint8 {
	transmission = normalizeFrostedTransmission(transmission)
	veil := (100 - transmission) * 255 / 100
	// Very gentle vertical diffusion, never a bright stroke at the top edge.
	if height > 0 {
		veil += (y * 7 / height) * transmission / 100
	}
	if veil > 255 {
		veil = 255
	}
	return uint8(veil)
}

// Mix blurred desktop with a cool-white haze, without chromatic edge offsets.
func frostedTint(source, target byte, veil uint8) byte {
	a := int(veil)
	return byte((int(source)*(255-a) + int(target)*a + 127) / 255)
}

// frostTintPixels applies the milky veil and a capped ambient shift to a
// blurred base. out may alias the caller's display buffer.
func frostTintPixels(base []byte, w, h, transmission int, shift [3]float64, out []byte) bool {
	if w < 1 || h < 1 || len(base) < w*h*4 || len(out) < w*h*4 {
		return false
	}
	for y := 0; y < h; y++ {
		veil := frostedVeilForTransmission(transmission, y, h)
		row := y * w
		for x := 0; x < w; x++ {
			i := (row + x) * 4
			out[i] = frostedTint(clampByte(float64(base[i])+shift[0]), 244, veil)
			out[i+1] = frostedTint(clampByte(float64(base[i+1])+shift[1]), 248, veil)
			out[i+2] = frostedTint(clampByte(float64(base[i+2])+shift[2]), 252, veil)
			out[i+3] = 255
		}
	}
	return true
}
