package main

// reprojectBackdrop shifts a downscaled BGRA buffer from its captured screen
// origin into a new viewport of the same (or compatible) resolution. For each
// destination pixel the lookup order is:
//  1. the already-processed source frame at the same desktop coordinate
//  2. the clean raw cache, if it covers that coordinate
//  3. a clamp/extend of the nearest source-frame edge pixel
//
// The function always reads from the last captured source rather than from a
// previously shifted buffer, so repeated follows cannot accumulate rounding
// drift. out must have room for dstW*dstH*4 bytes.
func reprojectBackdrop(
	src []byte, srcX, srcY int32, srcW, srcH, srcScale int,
	raw rawCaptureFrame,
	dstX, dstY int32, dstW, dstH, dstScale int,
	out []byte,
) bool {
	if srcW < 1 || srcH < 1 || dstW < 1 || dstH < 1 || srcScale < 1 || dstScale < 1 {
		return false
	}
	if len(src) < srcW*srcH*4 || len(out) < dstW*dstH*4 {
		return false
	}
	rawOK := raw.w > 0 && raw.h > 0 && raw.scale > 0 && len(raw.pixels) >= raw.w*raw.h*4
	for y := 0; y < dstH; y++ {
		syScreen := dstY + int32(y*dstScale+dstScale/2)
		for x := 0; x < dstW; x++ {
			sxScreen := dstX + int32(x*dstScale+dstScale/2)
			di := (y*dstW + x) * 4
			sx := int((sxScreen - srcX) / int32(srcScale))
			sy := int((syScreen - srcY) / int32(srcScale))
			if sx >= 0 && sy >= 0 && sx < srcW && sy < srcH {
				si := (sy*srcW + sx) * 4
				copy(out[di:di+4], src[si:si+4])
				continue
			}
			if rawOK {
				rx := int((sxScreen - raw.x) / int32(raw.scale))
				ry := int((syScreen - raw.y) / int32(raw.scale))
				if rx >= 0 && ry >= 0 && rx < raw.w && ry < raw.h &&
					sxScreen >= raw.x && syScreen >= raw.y {
					ri := (ry*raw.w + rx) * 4
					copy(out[di:di+4], raw.pixels[ri:ri+4])
					continue
				}
			}
			cx, cy := sx, sy
			if cx < 0 {
				cx = 0
			} else if cx >= srcW {
				cx = srcW - 1
			}
			if cy < 0 {
				cy = 0
			} else if cy >= srcH {
				cy = srcH - 1
			}
			si := (cy*srcW + cx) * 4
			copy(out[di:di+4], src[si:si+4])
		}
	}
	return true
}

func cloneRawCapture(src rawCaptureFrame) rawCaptureFrame {
	out := src
	if len(src.pixels) > 0 {
		out.pixels = append([]byte(nil), src.pixels...)
	} else {
		out.pixels = nil
	}
	return out
}

func cloneLiveImage(src *liveImage) *liveImage {
	if src == nil {
		return nil
	}
	out := *src
	if len(src.pixels) > 0 {
		out.pixels = append([]byte(nil), src.pixels...)
	}
	return &out
}

// liveImageOrigin reports the screen-space top-left of a captured glass frame.
// Frames that predate the origin fields (zero scale) are treated as missing.
func liveImageOrigin(img *liveImage) (x, y int32, scale int, ok bool) {
	if img == nil || img.w < 1 || img.h < 1 || len(img.pixels) < img.w*img.h*4 {
		return 0, 0, 0, false
	}
	scale = img.scale
	if scale < 1 {
		scale = 1
	}
	return img.originX, img.originY, scale, true
}
