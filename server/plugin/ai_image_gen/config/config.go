package config

// Config 媒体生成 driver 的网关参数。
// ApiURL/ApiKey 由 media_driver.go 从 model_manager 的 provider(base_url + api_key) 注入，
// 不再来自本插件的 config.yaml。
type Config struct {
	ApiURL string
	ApiKey string
}
