package main

import (
	"encoding/json"
	"testing"
)

func TestDefaultModelsHaveBrandIcons(t *testing.T) {
	want := map[string]string{"ChatGPT": "chatgpt", "Gemini": "gemini", "Grok Bot": "grokbot", "Muse": "muse", "Cue": "cue", "Antigravity": "antigravity"}
	if len(defaultModelNames) != 6 {
		t.Fatal(defaultModelNames)
	}
	for _, n := range defaultModelNames {
		if got := matchBrand(n); got != want[n] {
			t.Fatalf("%s -> %q", n, got)
		}
	}
}

func TestMatchBrandExistingNames(t *testing.T) {
	cases := map[string]string{
		"ChatGPT / GPT-6": "chatgpt", "Codex": "chatgpt", "GPT-5": "chatgpt", "Claude": "claude",
		"Grok": "grok", "grok bot pro": "grokbot", "Grok Bot": "grokbot", "DeepSeek": "deepseek", "Kimi 月之暗面": "kimi",
		"Manus": "", "Cue by Manus": "cue", "Rescue tool": "", "通义千问": "", "Meta Muse": "muse", "X": "x",
	}
	for in, want := range cases {
		if got := matchBrand(in); got != want {
			t.Errorf("%q -> %q want %q", in, got, want)
		}
	}
}

func TestBrandTilesRenderAndCache(t *testing.T) {
	for _, b := range brandSpecs {
		for _, sz := range []int{20, 34, 85} {
			c := brandTile(b.Key, sz)
			pad := iconPad(sz)
			if c.W != sz+2*pad {
				t.Fatal("size")
			}
			// tile centre must be opaque and the corner transparent-ish
			ctr := (c.H/2*c.W + c.W/2) * 4
			if c.Pix[ctr+3] < 250 {
				t.Fatalf("%s %d centre alpha %d", b.Key, sz, c.Pix[ctr+3])
			}
			if c.Pix[3] != 0 {
				t.Fatalf("%s corner not transparent", b.Key)
			}
			if brandTile(b.Key, sz) != c {
				t.Fatal("not cached")
			}
		}
	}
	// glyph contrast: ChatGPT tile centre region has white pixels
	c := brandTile("chatgpt", 64)
	white := 0
	for i := 0; i < len(c.Pix); i += 4 {
		if c.Pix[i] > 240 && c.Pix[i+1] > 240 && c.Pix[i+2] > 240 && c.Pix[i+3] > 240 {
			white++
		}
	}
	if white < 200 {
		t.Fatalf("chatgpt knot missing (%d white px)", white)
	}
}

func TestConfigCloseToTrayBackwardCompatible(t *testing.T) {
	type cfgLike struct {
		Models      []string `json:"models"`
		CloseToTray bool     `json:"close_to_tray,omitempty"`
	}
	var c cfgLike
	if err := json.Unmarshal([]byte(`{"models":["a"],"frosted_transmission":40}`), &c); err != nil || c.CloseToTray {
		t.Fatal("old config must default to OFF")
	}
	b, _ := json.Marshal(cfgLike{Models: []string{"a"}})
	if string(b) != `{"models":["a"]}` {
		t.Fatalf("default OFF must not add a field: %s", b)
	}
}
