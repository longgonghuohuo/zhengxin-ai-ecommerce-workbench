package service

import (
	"net/http"
	"testing"
)

// 图生图出口必须走 HTTP/1.1。
//
// 回归背景：出口曾用 `&http.Client{Timeout: ...}`（Transport 为 nil），落到 http.DefaultTransport
// 后启用 HTTP/2，多个并发出图被复用到同一条 h2 连接上多路复用；OpenAI 兼容网关在大体积
// multipart 上传时直接 RST_STREAM，整批任务同时失败：
//
//	stream error: stream ID 35; INTERNAL_ERROR; received from peer
//
// 这条测试守住的就是「别再改回默认 Transport」。
func TestImageEditClientForcesHTTP1(t *testing.T) {
	transport, ok := imageEditClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("图生图出口必须使用自带的 *http.Transport，而不是默认 Transport: %T", imageEditClient.Transport)
	}
	if transport.ForceAttemptHTTP2 {
		t.Fatalf("图生图出口不得启用 HTTP/2")
	}
	if transport.TLSNextProto == nil {
		t.Fatalf("TLSNextProto 为 nil 时 net/http 会自动协商 HTTP/2，必须显式置为空 map")
	}
	if len(transport.TLSNextProto) != 0 {
		t.Fatalf("TLSNextProto 必须为空，否则仍会升级到 HTTP/2: %#v", transport.TLSNextProto)
	}
	if imageEditClient.Timeout != imageEditTimeout {
		t.Fatalf("图生图超时应为 %v，实际 %v", imageEditTimeout, imageEditClient.Timeout)
	}
}
