package main

// Coordinate-only routines for feedback-free live drag refraction. These can
// be unit-tested without a Windows desktop or graphical session.

type screenRect struct{ L, T, R, B int32 }

// The saved *unpainted* desktop is used to repair old-preview pixels when
// capturing a new position during a drag. It prevents repeated sampling of our
// own frosted window without changing window visibility or capture affinity.
type rawCaptureFrame struct {
	pixels      []byte
	x, y        int32
	w, h, scale int
}

// Project the old hidden desktop image under the *old* popup into a new
// capture. The exposed parts come from live desktop pixels, while old-popup
// pixels are replaced from the previous raw background instead of feeding the
// UI back into the refraction. All coordinates are physical screen pixels.
func patchOldPopupPixels(raw []byte, srcX, srcY int32, sw, sh, scale int, old screenRect, previous rawCaptureFrame) {
	if previous.w < 1 || previous.h < 1 || len(previous.pixels) < previous.w*previous.h*4 {
		return
	}
	if len(raw) < sw*sh*4 || scale < 1 || previous.scale < 1 {
		return
	}
	for y := 0; y < sh; y++ {
		py := srcY + int32(y*scale+scale/2)
		if py < old.T || py >= old.B {
			continue
		}
		for x := 0; x < sw; x++ {
			px := srcX + int32(x*scale+scale/2)
			if px < old.L || px >= old.R {
				continue
			}
			oldX := int((px - previous.x) / int32(previous.scale))
			oldY := int((py - previous.y) / int32(previous.scale))
			if oldX < 0 || oldX >= previous.w || oldY < 0 || oldY >= previous.h {
				continue
			}
			i := (y*sw + x) * 4
			j := (oldY*previous.w + oldX) * 4
			copy(raw[i:i+4], previous.pixels[j:j+4])
		}
	}
}
