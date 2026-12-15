package utils

import (
	"net/http"
	"time"
)

// NewSafePublicImageEditClient 返回一个用于 OpenAI 兼容 /images/edits 的安全客户端：
// 与 NewSafePublicHTTPClient 完全相同的 SSRF 防护（受限地址 dial 守卫、重定向复验、
// 禁用环境代理），但**强制 HTTP/1.1**，并把响应头预算放宽到整体超时。
//
// 为什么必须关掉 HTTP/2：
//
// 并发出图会被复用到同一条 h2 连接上多路复用，OpenAI 兼容网关（new-api 系）在大体积
// multipart 上传时直接 RST_STREAM，表现为整批任务同时失败：
//
//	Post ".../v1/images/edits": stream error: stream ID 35; INTERNAL_ERROR; received from peer
//
// stream ID 是 HTTP/2 独有概念，同批次里 35/39/41/43 这种递增的奇数流，
// 就是「多路并发挤在同一条连接上」的铁证。
//
// 为什么响应头预算等于整体超时：
//
// 同步图生图在图片出完之前不发任何响应头。基础版把 ResponseHeaderTimeout 钉在
// min(timeout, 15s)，会切断任何慢于 15 秒的正常出图 —— main_image_fission 已在生产上
// 踩过这一条（见其 TestImageClientWaitsForSlowGenerationHeaders）。
//
// 相关：`visual_core/service/http_client.go` 的图生图 Transport 出于同一原因关闭 h2，
// 服务的是不需要 SSRF 守卫、但需要共享连接池的那批插件。两处只有「关 h2」这 2 行配置重合；
// 改动其中一处时请同步看另一处。
func NewSafePublicImageEditClient(timeout time.Duration) *http.Client {
	return newSafePublicHTTPClient(timeout, safePublicClientOptions{
		forceHTTP1:                 true,
		fullTimeoutResponseHeaders: true,
	})
}
