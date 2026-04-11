package config

import (
	"testing"
)

func TestGetPreset_TranslateJa(t *testing.T) {
	p, ok := GetPreset("translate-ja")
	if !ok {
		t.Fatal("translate-ja プリセットが見つかりません")
	}
	if p.SystemPrompt == "" {
		t.Error("SystemPrompt が空です")
	}
}

func TestGetPreset_SummarizeJa(t *testing.T) {
	p, ok := GetPreset("summarize-ja")
	if !ok {
		t.Fatal("summarize-ja プリセットが見つかりません")
	}
	if p.SystemPrompt == "" {
		t.Error("SystemPrompt が空です")
	}
}

func TestGetPreset_NotFound(t *testing.T) {
	_, ok := GetPreset("nonexistent")
	if ok {
		t.Error("存在しないプリセットで true が返されました")
	}
}

func TestListPresets(t *testing.T) {
	presets := ListPresets()
	if len(presets) < 2 {
		t.Errorf("プリセット数が期待値より少ない: got %d, want >= 2", len(presets))
	}
}
