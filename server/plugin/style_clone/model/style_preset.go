package model

// StylePreset 是随版本发布的官方只读风格，不是用户联合分析记录。
// 与 StyleTable 分开，避免把编排式摄影规则伪装成带模型签名的训练结果。
type StylePreset struct {
	Key                string         `json:"key"`
	Version            string         `json:"version"`
	Name               string         `json:"name"`
	Category           string         `json:"category"`
	Tags               []string       `json:"tags"`
	Description        string         `json:"description"`
	ReferenceImageURLs []string       `json:"referenceImageUrls"`
	Rules              []PresetRule   `json:"rules"`
	Samples            []PresetSample `json:"samples"`
	SuitableFor        []string       `json:"suitableFor"`
	Avoid              []string       `json:"avoid"`
	Provenance         string         `json:"provenance"`
	StylePrompt        string         `json:"stylePrompt"`
}

type PresetRule struct {
	Dimension string `json:"dimension"`
	Rule      string `json:"rule"`
}

type PresetSample struct {
	ImageURL    string `json:"imageUrl"`
	Observation string `json:"observation"`
}
