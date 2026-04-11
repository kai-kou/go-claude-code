package config

// Preset はビルトインプリセットを表す。
type Preset struct {
	Name         string
	SystemPrompt string
}

var builtinPresets = map[string]Preset{
	"translate-ja": {
		Name:         "translate-ja",
		SystemPrompt: "あなたは優秀な英日翻訳者です。入力された英語のテキストを自然な日本語に翻訳してください。翻訳文のみを出力し、説明や注釈は不要です。",
	},
	"summarize-ja": {
		Name:         "summarize-ja",
		SystemPrompt: "あなたは優秀な要約者です。入力されたテキストを日本語で簡潔に要約してください。",
	},
}

// GetPreset はプリセット名からシステムプロンプトを返す。存在しない場合は false を返す。
func GetPreset(name string) (Preset, bool) {
	p, ok := builtinPresets[name]
	return p, ok
}

// ListPresets は全ビルトインプリセットを返す。
func ListPresets() []Preset {
	presets := make([]Preset, 0, len(builtinPresets))
	for _, p := range builtinPresets {
		presets = append(presets, p)
	}
	return presets
}
