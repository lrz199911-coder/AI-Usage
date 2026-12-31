package main

// dragOverlay is the cached screen-space foreground (text, icons, bars) and
// the rounded coverage mask. Mid-drag presents composite a shifted glass
// background with this overlay and never re-run GDI+ text drawing.
type dragOverlay struct {
	fg   []byte // straight (non-premultiplied) BGRA
	mask []byte // 0..255 rounded coverage, one byte per pixel
	w, h int
}

func (o *dragOverlay) validFor(w, h int) bool {
	return o != nil && o.w == w && o.h == h && w > 0 && h > 0 &&
		len(o.fg) >= w*h*4 && len(o.mask) >= w*h
}

func (o *dragOverlay) reset() { *o = dragOverlay{} }

// extractForegroundAlpha recovers straight-alpha foreground pixels from a
// pair of paints over black and white. Pixels that match the backdrop in
// both paints become fully transparent.
func extractForegroundAlpha(overBlack, overWhite, out []byte) bool {
	n := len(overBlack)
	if n < 4 || n%4 != 0 || len(overWhite) < n || len(out) < n {
		return false
	}
	for i := 0; i < n; i += 4 {
		aSum := 0
		for c := 0; c < 3; c++ {
			d := int(overWhite[i+c]) - int(overBlack[i+c])
			if d < 0 {
				d = 0
			}
			if d > 255 {
				d = 255
			}
			aSum += 255 - d
		}
		a := (aSum + 1) / 3
		if a < 2 {
			out[i], out[i+1], out[i+2], out[i+3] = 0, 0, 0, 0
			continue
		}
		if a > 255 {
			a = 255
		}
		for c := 0; c < 3; c++ {
			out[i+c] = byte((int(overBlack[i+c])*255 + a/2) / a)
		}
		out[i+3] = byte(a)
	}
	return true
}

func fillRoundedMask(mask []byte, w, h int, radius float64) bool {
	if w < 1 || h < 1 || len(mask) < w*h {
		return false
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			mask[y*w+x] = roundedMask(x, y, w, h, radius)
		}
	}
	return true
}

// compositeDragFrame draws straight-alpha foreground over an opaque glass
// background, then applies the rounded mask. When premultiply is set (layered
// windows), RGB is multiplied by the final alpha; otherwise alpha is written
// but RGB is left unscaled for a BitBlt into a plain HWND.
func compositeDragFrame(glass, fg, mask, out []byte, w, h int, premultiply bool) bool {
	n := w * h * 4
	if w < 1 || h < 1 || len(glass) < n || len(fg) < n || len(out) < n {
		return false
	}
	hasMask := len(mask) >= w*h
	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			i := (row + x) * 4
			fa := int(fg[i+3])
			var b, g, r int
			switch {
			case fa == 0:
				b, g, r = int(glass[i]), int(glass[i+1]), int(glass[i+2])
			case fa == 255:
				b, g, r = int(fg[i]), int(fg[i+1]), int(fg[i+2])
			default:
				inv := 255 - fa
				b = (int(fg[i])*fa + int(glass[i])*inv + 127) / 255
				g = (int(fg[i+1])*fa + int(glass[i+1])*inv + 127) / 255
				r = (int(fg[i+2])*fa + int(glass[i+2])*inv + 127) / 255
			}
			a := 255
			if hasMask {
				a = int(mask[row+x])
			}
			if premultiply && a != 255 {
				if a == 0 {
					out[i], out[i+1], out[i+2], out[i+3] = 0, 0, 0, 0
					continue
				}
				out[i] = byte((b*a + 127) / 255)
				out[i+1] = byte((g*a + 127) / 255)
				out[i+2] = byte((r*a + 127) / 255)
				out[i+3] = byte(a)
				continue
			}
			out[i] = byte(b)
			out[i+1] = byte(g)
			out[i+2] = byte(r)
			out[i+3] = byte(a)
		}
	}
	return true
}

func previewMaskRadius(width, height int, dpi, factor float64) float64 {
	radius := previewCornerRadius * dpi * factor
	halfW, halfH := float64(width)/2, float64(height)/2
	if radius > halfW {
		radius = halfW
	}
	if radius > halfH {
		radius = halfH
	}
	if radius < 0 {
		return 0
	}
	return radius
}

// previewCornerRadius is the hover panel's logical corner radius. Bot-AI-10
// uses ~60% of the former 22px for a tighter Subspace-like silhouette; the
// layered mask, the drag overlay mask and the legacy HRGN all derive from it.
const previewCornerRadius = 13.0
