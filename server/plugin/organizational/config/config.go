package config

// Config 组织管理插件配置
type Config struct {
	// 微信配置
	WxGlobal WxGlobalConfig `mapstructure:"wx-global" json:"wx-global" yaml:"wx-global"` // 微信配置
}

// WxGlobalConfig 微信全局配置
type WxGlobalConfig struct {
	AppID       string `mapstructure:"app-id" json:"app-id" yaml:"app-id"`                   // 微信AppID
	Appsecret   string `mapstructure:"app-secret" json:"app-secret" yaml:"app-secret"`       // 微信secret
	AccessToken string `mapstructure:"access-token" json:"access-token" yaml:"access-token"` // 会自动刷新计算 不用管
	Token       string `mapstructure:"token" json:"token" yaml:"token"`                      // 自定义的安全码
}
