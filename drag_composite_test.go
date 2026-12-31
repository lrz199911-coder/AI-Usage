package main

import "testing"

func TestExtractForegroundAlpha(t *testing.T) {
	// One transparent pixel (black=white=backdrop) and one opaque red pixel.
	overBlack := []byte{
		0, 0, 0, 255,
		0, 0, 200, 255,
	}
	overWhite := []byte{
		255, 255, 255, 255,
		0, 0, 200, 255,
	}
	out := make([]byte, 8)
	if !extractForegroundAlpha(overBlack, overWhite, out) {
		t.Fatal("extract failed")
	}
	if out[3] != 0 {
		t.Fatalf("backdrop pixel should be transparent, a=%d", out[3])
	}
	if out[4] != 0 || out[5] != 0 || out[6] != 200 || out[7] != 255 {
		t.Fatalf("opaque pixel: %v", out[4:8])
	}
}

func TestExtractForegroundHalfAlpha(t *testing.T) {
	// 50% grey over black is 128, over white is 255-(255-128)=128+127?
	// C_b = F*a; C_w = F*a + 255*(1-a). For F=0, a=128/255: C_b=0, C_w=255-128.
	overBlack := []byte{0, 0, 0, 255}
	overWhite := []byte{127, 127, 127, 255}
	out := make([]byte, 4)
	if !extractForegroundAlpha(overBlack, overWhite, out) {
		t.Fatal("extract failed")
	}
	if int(out[3]) < 120 || int(out[3]) > 136 {
		t.Fatalf("expected ~50%% alpha, got %d", out[3])
	}
}

func TestExtractForegroundRejectsShortBuffers(t *testing.T) {
	if extractForegroundAlpha([]byte{1, 2, 3}, []byte{1, 2, 3, 4}, make([]byte, 4)) {
		t.Fatal("short black buffer")
	}
}

func TestCompositeDragFrameLayeredAndPlain(t *testing.T) {
	w, h := 2, 1
	glass := []byte{10, 20, 30, 255, 10, 20, 30, 255}
	fg := []byte{0, 0, 0, 0, 0, 0, 250, 255}
	mask := []byte{255, 128}
	out := make([]byte, 8)
	if !compositeDragFrame(glass, fg, mask, out, w, h, true) {
		t.Fatal("layered composite failed")
	}
	// First pixel: glass, full mask, premultiply is identity at a=255.
	if out[0] != 10 || out[1] != 20 || out[2] != 30 || out[3] != 255 {
		t.Fatalf("glass pixel: %v", out[:4])
	}
	// Second pixel: opaque red fg, mask 128, premultiplied.
	if out[6] != byte((250*128+127)/255) || out[7] != 128 {
		t.Fatalf("masked fg: %v", out[4:8])
	}
	plain := make([]byte, 8)
	if !compositeDragFrame(glass, fg, nil, plain, w, h, false) {
		t.Fatal("plain composite failed")
	}
	if plain[0] != 10 || plain[4] != 0 || plain[6] != 250 || plain[7] != 255 {
		t.Fatalf("plain composite: %v", plain)
	}
}

func TestCompositeRejectsBadSize(t *testing.T) {
	if compositeDragFrame(make([]byte, 4), make([]byte, 4), nil, make([]byte, 4), 2, 1, false) {
		t.Fatal("short buffers should fail")
	}
}

func TestFillRoundedMaskAndPreviewRadius(t *testing.T) {
	w, h := 20, 16
	mask := make([]byte, w*h)
	r := previewMaskRadius(w, h, 1, 1)
	if r <= 0 || r > 10 {
		t.Fatalf("unexpected radius %v", r)
	}
	if !fillRoundedMask(mask, w, h, r) {
		t.Fatal("mask fill failed")
	}
	// Centre is opaque; a far corner is more transparent.
	if mask[h/2*w+w/2] != 255 {
		t.Fatalf("centre coverage %d", mask[h/2*w+w/2])
	}
	if mask[0] == 255 {
		t.Fatal("corner should not be fully opaque")
	}
	var o dragOverlay
	if o.validFor(w, h) {
		t.Fatal("empty overlay must be invalid")
	}
	o.fg, o.mask, o.w, o.h = make([]byte, w*h*4), mask, w, h
	if !o.validFor(w, h) {
		t.Fatal("populated overlay should be valid")
	}
	o.reset()
	if o.validFor(w, h) {
		t.Fatal("reset overlay still valid")
	}
}
