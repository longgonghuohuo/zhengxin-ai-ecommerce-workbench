package service

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"testing"
	"time"

	pluginutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

const imageProviderFilename = "image_provider.go"

// 本插件的图生图出口必须走强制 HTTP/1.1 的安全客户端。
//
// 回归背景：这里曾直接用 pluginutils.NewSafePublicHTTPClient(9 * time.Minute)，
// 那个构造器带着 ForceAttemptHTTP2: true；并发出图被复用到同一条 h2 连接上多路复用后，
// OpenAI 兼容网关在大体积 multipart 上传时直接 RST_STREAM，整批任务同时失败：
//
//	stream error: stream ID 35; INTERNAL_ERROR; received from peer
//
// 同一个构造器还把 ResponseHeaderTimeout 钉在 min(timeout, 15s)，
// 而同步出图在图片出完之前不发响应头 —— 9 分钟的客户端实际带着 15 秒的响应头预算。
func TestImageEditClientForcesHTTP1AndFullHeaderBudget(t *testing.T) {
	client := pluginutils.NewSafePublicImageEditClient(imageEditTimeout)
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("图生图出口必须自带 *http.Transport: %T", client.Transport)
	}
	if transport.ForceAttemptHTTP2 {
		t.Fatal("图生图出口不得启用 HTTP/2")
	}
	if transport.TLSNextProto == nil || len(transport.TLSNextProto) != 0 {
		t.Fatalf("TLSNextProto 必须为空 map，否则仍会升级到 HTTP/2: %#v", transport.TLSNextProto)
	}
	if transport.ResponseHeaderTimeout != imageEditTimeout {
		t.Fatalf("响应头预算应为 %v，实际 %v；15 秒会切断正常出图", imageEditTimeout, transport.ResponseHeaderTimeout)
	}
	if client.Timeout != imageEditTimeout {
		t.Fatalf("整体超时应为 %v，实际 %v", imageEditTimeout, client.Timeout)
	}
	if imageEditTimeout != 9*time.Minute {
		t.Fatalf("出图超时不应被悄悄改短，期望 9m，实际 %v", imageEditTimeout)
	}
}

// 出口文件里不许再出现自建的 http.Client，也不许退回基础版安全客户端。
// 走 AST 而不是文本匹配，是为了让注释里可以照抄当年那行错误代码而不误伤。
func TestImageProviderUsesOnlyImageEditClient(t *testing.T) {
	assertImageEditClientOnly(t, imageProviderFilename)
}

func assertImageEditClientOnly(t *testing.T, filename string) {
	t.Helper()
	fileSet := token.NewFileSet()
	// mode 0：不解析注释，Inspect 自然看不到注释里的示例代码。
	parsed, err := parser.ParseFile(fileSet, filename, nil, 0)
	if err != nil {
		t.Fatalf("解析 %s 失败: %v", filename, err)
	}
	usesImageEditClient := false
	ast.Inspect(parsed, func(node ast.Node) bool {
		line := func(pos token.Pos) int { return fileSet.Position(pos).Line }

		if literal, ok := node.(*ast.CompositeLit); ok {
			if selector, ok := literal.Type.(*ast.SelectorExpr); ok {
				if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == "http" && selector.Sel.Name == "Client" {
					t.Errorf("%s:%d 出现了自建 http.Client：裸客户端会落到 http.DefaultTransport 并启用 HTTP/2",
						filename, line(literal.Pos()))
				}
			}
			return true
		}

		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		switch selector.Sel.Name {
		case "NewSafePublicImageEditClient":
			usesImageEditClient = true
		case "NewSafePublicHTTPClient":
			t.Errorf("%s:%d 用了基础版安全客户端：它启用 HTTP/2，且把响应头预算钉在 15 秒，"+
				"图生图必须改用 NewSafePublicImageEditClient", filename, line(selector.Pos()))
		}
		return true
	})
	if !usesImageEditClient {
		t.Errorf("%s 没有从 NewSafePublicImageEditClient 取客户端："+
			"图生图出口必须走强制 HTTP/1.1 的那一个", filename)
	}
}
