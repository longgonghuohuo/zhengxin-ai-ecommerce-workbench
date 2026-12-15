package request

// RecognizeImageRequest 图片识别(OCR)请求。
// ImageUrl / ImageBase64 二选一（同时给则以 ImageBase64 为准）。
type RecognizeImageRequest struct {
	// ImageUrl 可公开访问的图片 URL（http/https 或 data URI）
	ImageUrl string `json:"imageUrl"`
	// ImageBase64 图片 base64（可带或不带 data:image/xxx;base64, 前缀）
	ImageBase64 string `json:"imageBase64"`
	// MimeType 仅 ImageBase64 无前缀时使用，如 image/png；留空按 image/png
	MimeType string `json:"mimeType"`
	// Mode 识别模式：markdown(默认，版面转 Markdown) / text(纯文本) / grounding(带版面坐标)
	Mode string `json:"mode"`
	// Prompt 自定义提示词；非空则覆盖 Mode 的内置提示词
	Prompt string `json:"prompt"`
	// ModelId 指定用哪个 OCR 模型；0=用「默认图片识别模型」
	ModelId uint `json:"modelId"`
}
