//go:build windows

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOldConfigAndDualModePersistence(t *testing.T) {
	var old Model
	if err := json.Unmarshal([]byte(`{"name":"DeepSeek","remaining":65,"total":100}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.DisplayMode != displayQuota || old.Remaining != 65 {
		t.Fatal("legacy migration")
	}
	old.DisplayMode = displayMoney
	old.Balance = 18.5
	b, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"balance":18.5`) {
		t.Fatalf("missing balance: %s", b)
	}
	var got Model
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.DisplayMode != displayMoney || got.Balance != 18.5 || got.Remaining != 65 {
		t.Fatalf("lost quota or balance: %+v", got)
	}
}
