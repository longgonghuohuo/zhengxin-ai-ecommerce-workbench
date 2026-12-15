package config

type Config struct {
	TextinConfig    TextinConfig    `mapstructure:"textin" yaml:"textin"`
	EmbeddingConfig EmbeddingConfig `mapstructure:"embedding" yaml:"embedding"`
	RerankConfig    RerankConfig    `mapstructure:"rerank" yaml:"rerank"`
}

type TextinConfig struct {
	AppID     string `mapstructure:"app-id" yaml:"app-id"`
	AppSecret string `mapstructure:"app-secret" yaml:"app-secret"`
	Host      string `mapstructure:"host" yaml:"host"`
}

type EmbeddingConfig struct {
	APIKey  string `mapstructure:"api-key" yaml:"api-key"`
	Model   string `mapstructure:"model" yaml:"model"`
	BaseURL string `mapstructure:"base-url" yaml:"base-url"`
	// Dimensions 可选：>0 才向接口传 dimensions 参数。
	// BGE-M3 等固定维度模型留 0；OpenAI / Doubao 可变维度模型会按模型名自动请求 1024 维。
	Dimensions int `mapstructure:"dimensions" yaml:"dimensions"`
}

type RerankConfig struct {
	APIKey  string `mapstructure:"api-key" yaml:"api-key"`
	Model   string `mapstructure:"model" yaml:"model"`
	BaseURL string `mapstructure:"base-url" yaml:"base-url"`
}
