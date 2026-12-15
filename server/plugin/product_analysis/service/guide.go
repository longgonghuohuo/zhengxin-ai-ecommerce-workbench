package service

import _ "embed"

// UsageGuideFileName 是下载响应中展示给用户的文件名。
const UsageGuideFileName = "产品分析助手使用说明.docx"

// 示例文档使用虚构资料，下载操作仍需鉴权。
//
//go:embed assets/usage-guide.docx
var usageGuideDocx []byte

// UsageGuideDocx 返回使用说明文档的 docx 原始字节。
func UsageGuideDocx() []byte { return usageGuideDocx }
