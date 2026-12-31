package main

import (
	"testing"
	"time"
)

func TestAntigravityNameMatching(t *testing.T) {
	cases := map[string]string{
		"Antigravity":             "antigravity",
		"antigravity":             "antigravity",
		"Google Antigravity":      "antigravity",
		"GOOGLE ANTIGRAVITY":      "antigravity",
		"反重力":                     "antigravity",
		"Gemini 3 in Antigravity": "antigravity",
		"Antigravity · Gemini":    "antigravity",
		"Gemini":                  "gemini",
		"Gemini Pro":              "gemini",
		"Google AI":               "gemini",
		"Grok Bot":                "grokbot",
	}
	for in, want := range cases {
		if got := matchBrand(in); got != want {
			t.Errorf("%q -> %q want %q", in, got, want)
		}
	}
}

func TestOfferAntigravityOnce(t *testing.T) {
	base := []Model{{Name: "Codex"}, {Name: "Gemini"}, {Name: "Grok Bot"}}
	got, flag := offerAntigravity(base, false)
	if !flag || len(got) != 4 || got[3].Name != "Antigravity" {
		t.Fatalf("first offer: %+v flag=%v", got, flag)
	}
	if got[0].Name != "Codex" || got[1].Name != "Gemini" || got[2].Name != "Grok Bot" {
		t.Fatalf("existing order changed: %+v", got)
	}
	// Deleted afterwards: flag keeps it deleted.
	deleted := []Model{{Name: "Codex"}, {Name: "Gemini"}}
	got, flag = offerAntigravity(deleted, true)
	if !flag || len(got) != 2 {
		t.Fatalf("re-added after deletion: %+v", got)
	}
	// Already present under another spelling: do not duplicate.
	have := []Model{{Name: "Google Antigravity"}}
	got, flag = offerAntigravity(have, false)
	if !flag || len(got) != 1 {
		t.Fatalf("duplicated existing Antigravity: %+v", got)
	}
	// Cap: do not append, do not mark offered.
	full := make([]Model, 32)
	for i := range full {
		full[i] = Model{Name: "m"}
	}
	got, flag = offerAntigravity(full, false)
	if flag || len(got) != 32 {
		t.Fatalf("cap handling: len=%d flag=%v", len(got), flag)
	}
}

func TestAntigravityIconIsOfficialArt(t *testing.T) {
	src := antigravitySource()
	if src == nil {
		t.Fatal("embedded official Antigravity PNG did not decode")
	}
	if src.Bounds().Dx() < 200 || src.Bounds().Dy() < 200 {
		t.Fatalf("source too small %v", src.Bounds())
	}
	c := brandTile("antigravity", 90)
	// The mark is multicolour: look for blue-dominant and warm (yellow/red) pixels.
	blue, warm := 0, 0
	for i := 0; i+3 < len(c.Pix); i += 4 {
		b, g, r, a := int(c.Pix[i]), int(c.Pix[i+1]), int(c.Pix[i+2]), int(c.Pix[i+3])
		if a < 200 {
			continue
		}
		if b > 200 && b > r+40 && b > g+20 {
			blue++
		}
		if r > 200 && g > 120 && b < 120 {
			warm++
		}
	}
	if blue < 50 || warm < 10 {
		t.Fatalf("antigravity tile lacks official colours: blue=%d warm=%d", blue, warm)
	}
}

func TestAppendedAntigravitySortsInOverview(t *testing.T) {
	prev := cfg.Models
	defer func() { cfg.Models = prev }()
	now := time.Now()
	day := func(n int) string { return now.Add(time.Duration(n) * 24 * time.Hour).Format("2006-01-02 15:04") }
	base := []Model{
		{Name: "ChatGPT", Remaining: 63, Total: 100, ResetAt: day(2)},
		{Name: "Gemini", Remaining: 36, Total: 100, ResetAt: day(5)},
		{Name: "Grok Bot", Remaining: 12, Total: 100, ResetAt: day(9)},
		{Name: "Muse", Remaining: 100, Total: 100, ResetAt: day(12)},
		{Name: "Cue", Remaining: 88, Total: 100, ResetAt: day(23)},
	}
	offered, flag := offerAntigravity(base, false)
	if !flag || len(offered) != 6 || offered[5].Name != "Antigravity" {
		t.Fatalf("offer: %+v", offered)
	}
	if offered[5].ResetAt != "" {
		t.Fatalf("appended Antigravity must have empty reset, got %q", offered[5].ResetAt)
	}
	// User later sets a reset 4 days out.
	offered[5].ResetAt = day(4)
	cfg.Models = offered
	ov := overviewModels()
	want := []string{"ChatGPT", "Antigravity", "Gemini", "Grok Bot", "Muse", "Cue"}
	got := namesOf(ov)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("overview order %v want %v", got, want)
		}
	}
	d := buildPanelData(ov, len(ov), now)
	if d.Rows[1].Name != "Antigravity" || d.Rows[1].Days != "剩余 4 天" {
		t.Fatalf("panel rows %+v", d.Rows)
	}
	// Settings list keeps stored order: appended at the end.
	if displayModels()[5].Name != "Antigravity" {
		t.Fatalf("settings order changed: %v", namesOf(displayModels()))
	}
	// Appended but no reset date: last in the overview.
	offered[5].ResetAt = ""
	cfg.Models = offered
	ov = overviewModels()
	if ov[len(ov)-1].Name != "Antigravity" {
		t.Fatalf("undated Antigravity should be last: %v", namesOf(ov))
	}
}
