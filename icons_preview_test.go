package main

import "testing"

func TestPreviewIconSheet(t *testing.T) {
	dir := previewDir(t)
	names := []string{"ChatGPT", "Gemini", "Grok Bot", "Grok", "Muse", "Cue", "Claude", "DeepSeek", "Kimi", "Cursor", "Perplexity", "通义千问", "Manus"}
	for _, sz := range []int{36, 54, 90} {
		cell := sz * 2
		c := newCanvas(cell*len(names), cell)
		c.fillPath(newPath().RoundRect(0, 0, float64(c.W), float64(c.H), 0), solidPaint(ssBg))
		var tx textList
		for i, n := range names {
			drawIcon(c, &tx, n, float64(i*cell+sz/2), float64(sz/2), sz)
		}
		savePreview(t, dir, "icons-"+itoa(sz), c, tx)
	}
}

func itoa(i int) string {
	s := ""
	if i == 0 {
		return "0"
	}
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	return s
}
