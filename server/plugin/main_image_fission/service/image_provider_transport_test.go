package service

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"testing"
	"time"
)

// 本插件的图生图出口必须走强制 HTTP/1.1 的安全客户端。
//
// 回归背景：newImageEditClient 曾是 pluginutils.NewSafePublicHTTPClient(timeout) 加一次
// ResponseHeaderTimeout 改写。那个基础构造器带着 ForceAttemptHTTP2: true，
// 并发出图被复用到同一条 h2 连接上多路复用后，OpenAI 兼容网关在大体积 multipart 上传时
// 直接 RST_STREAM，整批任务同时失败：
//
//	stream error: stream ID 35; INTERNAL_ERROR; received from peer
func TestImageEditClientForcesHTTP1(t *testing.T) {
	client := newImageEditClient(9 * time.Minute)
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
	if client.Timeout != 9*time.Minute {
		t.Fatalf("整体超时应为 9m，实际 %v", client.Timeout)
	}
}

// 响应头预算必须仍然等于整体超时。这一条原先靠插件自己改写 Transport 保证，
// 现在下沉到了 NewSafePublicImageEditClient —— 下沉过程中不能把它弄丢。
// 配套的真实往返回归见 TestImageClientWaitsForSlowGenerationHeaders。
func TestImageEditClientKeepsFullHeaderBudget(t *testing.T) {
	transport := newImageEditClient(9 * time.Minute).Transport.(*http.Transport)
	if transport.ResponseHeaderTimeout != 9*time.Minute {
		t.Fatalf("响应头预算应为 9m，实际 %v；同步出图在图片出完前不发响应头", transport.ResponseHeaderTimeout)
	}
}

// 每次调用必须拿到全新的 Transport：本包的既有用例会改写返回 Transport 的 DialContext，
// 一旦换成共享实例，那次改写就会污染整个测试二进制乃至生产上的其它插件。
func TestImageEditClientReturnsFreshTransport(t *testing.T) {
	if newImageEditClient(time.Minute).Transport == newImageEditClient(time.Minute).Transport {
		t.Fatal("图生图出口返回了共享 Transport：调用方对它的字段改写会变成全局副作用")
	}
}

// 出口文件里不许再出现自建的 http.Client，也不许退回基础版安全客户端。
// 走 AST 而不是文本匹配，是为了让注释里可以照抄当年那行错误代码而不误伤。
func TestImageProviderUsesOnlyImageEditClient(t *testing.T) {
	const filename = "image_provider.go"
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
