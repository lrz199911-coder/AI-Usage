package main

import (
	"encoding/json"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// previewDir is where offscreen renders are written (only when
// BOTAI_PREVIEW_DIR is set, so normal `go test` stays side-effect free).
func previewDir(t *testing.T) string {
	d := os.Getenv("BOTAI_PREVIEW_DIR")
	if d == "" {
		t.Skip("BOTAI_PREVIEW_DIR not set")
	}
	os.MkdirAll(d, 0o755)
	return d
}

func canvasImage(c *gcanvas) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	for i := 0; i < c.W*c.H; i++ {
		img.Pix[i*4] = c.Pix[i*4+2]
		img.Pix[i*4+1] = c.Pix[i*4+1]
		img.Pix[i*4+2] = c.Pix[i*4]
		img.Pix[i*4+3] = c.Pix[i*4+3]
	}
	return img
}

// savePreview writes name.png (shapes) and, when texts exist, runs the PIL
// text compositor so the final PNG contains real CJK text.
func savePreview(t *testing.T, dir, name string, c *gcanvas, texts textList) string {
	shape := filepath.Join(dir, name+".shapes.png")
	f, err := os.Create(shape)
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(f, canvasImage(c))
	f.Close()
	out := filepath.Join(dir, name+".png")
	js := filepath.Join(dir, name+".text.json")
	b, _ := json.Marshal(texts)
	os.WriteFile(js, b, 0o644)
	cmd := exec.Command("python3", "tools/text_compose.py", shape, js, out)
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("text compose: %v %s", err, o)
	}
	os.Remove(shape)
	os.Remove(js)
	return out
}
