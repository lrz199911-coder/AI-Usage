package main

// Google Antigravity icon: the official full-color icon from the Antigravity
// press page (https://antigravity.google/press/ ->
// https://antigravity.google/assets/image/brand/antigravity-icon__full-color.png),
// cropped to the logo bounds and embedded unchanged, then scaled into the
// same Soft3D rounded tile used by the other brand marks.

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"math"
	"sync"
)

//go:embed antigravity_icon.png
var antigravityIconPNG []byte

var (
	antigravityOnce sync.Once
	antigravityImg  *image.NRGBA
)

func antigravitySource() *image.NRGBA {
	antigravityOnce.Do(func() {
		img, err := png.Decode(bytes.NewReader(antigravityIconPNG))
		if err != nil {
			return
		}
		b := img.Bounds()
		n := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				r, g, bl, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
				i := n.PixOffset(x, y)
				n.Pix[i] = uint8(r >> 8)
				n.Pix[i+1] = uint8(g >> 8)
				n.Pix[i+2] = uint8(bl >> 8)
				n.Pix[i+3] = uint8(a >> 8)
			}
		}
		antigravityImg = n
	})
	return antigravityImg
}

// resampleArea scales the source into a premultiplied BGRA float buffer of
// dw x dh using box (area) filtering, which keeps small tiles smooth.
func resampleArea(src *image.NRGBA, dw, dh int) []float64 {
	out := make([]float64, dw*dh*4)
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	if sw < 1 || sh < 1 || dw < 1 || dh < 1 {
		return out
	}
	fx := float64(sw) / float64(dw)
	fy := float64(sh) / float64(dh)
	for dy := 0; dy < dh; dy++ {
		y0 := float64(dy) * fy
		y1 := float64(dy+1) * fy
		for dx := 0; dx < dw; dx++ {
			x0 := float64(dx) * fx
			x1 := float64(dx+1) * fx
			var sr, sg, sb, sa, wsum float64
			for sy := int(math.Floor(y0)); sy < int(math.Ceil(y1)) && sy < sh; sy++ {
				wy := math.Min(y1, float64(sy+1)) - math.Max(y0, float64(sy))
				if wy <= 0 {
					continue
				}
				for sx := int(math.Floor(x0)); sx < int(math.Ceil(x1)) && sx < sw; sx++ {
					wx := math.Min(x1, float64(sx+1)) - math.Max(x0, float64(sx))
					if wx <= 0 {
						continue
					}
					w := wx * wy
					i := src.PixOffset(sx, sy)
					a := float64(src.Pix[i+3]) / 255
					// premultiply before averaging so transparent pixels do not bleed colour
					sr += float64(src.Pix[i]) * a * w
					sg += float64(src.Pix[i+1]) * a * w
					sb += float64(src.Pix[i+2]) * a * w
					sa += a * w
					wsum += w
				}
			}
			if wsum <= 0 {
				continue
			}
			o := (dy*dw + dx) * 4
			out[o] = sb / wsum / 255   // B, premultiplied 0..1
			out[o+1] = sg / wsum / 255 // G
			out[o+2] = sr / wsum / 255 // R
			out[o+3] = sa / wsum       // A 0..1
		}
	}
	return out
}

// drawAntigravityArt draws the official Antigravity arch mark centred on the
// tile, with the same soft glyph shadow as the other light brand tiles.
func drawAntigravityArt(g *gcanvas, tile grect) {
	src := antigravitySource()
	if src == nil {
		return
	}
	sw, sh := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	// Fit the logo into ~72% of the tile (similar visual weight to Gemini).
	box := tile.W * 0.72
	sc := math.Min(box/sw, box/sh)
	dw := int(math.Round(sw * sc))
	dh := int(math.Round(sh * sc))
	if dw < 1 || dh < 1 {
		return
	}
	buf := resampleArea(src, dw, dh)
	ox := int(math.Round(tile.cx() - float64(dw)/2))
	oy := int(math.Round(tile.cy() - float64(dh)/2))

	// soft shadow from the logo alpha
	shadow := &gmask{X: ox - g.OX, Y: oy - g.OY, W: dw, H: dh, A: make([]float32, dw*dh)}
	for i := 0; i < dw*dh; i++ {
		shadow.A[i] = float32(buf[i*4+3])
	}
	sm := shadow.blur(tile.W*.025).shift(0, int(math.Round(tile.W*.02)))
	g.fillMask(sm, solidPaint(ssSh(.20)))

	for y := 0; y < dh; y++ {
		ty := oy + y - g.OY
		if ty < 0 || ty >= g.H {
			continue
		}
		for x := 0; x < dw; x++ {
			tx := ox + x - g.OX
			if tx < 0 || tx >= g.W {
				continue
			}
			o := (y*dw + x) * 4
			sa := buf[o+3] * 255
			if sa <= 0 {
				continue
			}
			di := (ty*g.W + tx) * 4
			ia := 1 - sa/255
			g.Pix[di] = clampByte(buf[o]*255 + float64(g.Pix[di])*ia)
			g.Pix[di+1] = clampByte(buf[o+1]*255 + float64(g.Pix[di+1])*ia)
			g.Pix[di+2] = clampByte(buf[o+2]*255 + float64(g.Pix[di+2])*ia)
			g.Pix[di+3] = clampByte(sa + float64(g.Pix[di+3])*ia)
		}
	}
}
