package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
)

// MCP 工具调用：沙箱在 /mcp 暴露 browser_* 等高级工具(browser-use 风格)。
// 走 JSON-RPC 2.0 tools/call，无需 initialize/session(已实测直连可用)。
// 响应可能是 application/json 或 text/event-stream(SSE)，两种都解析。

var mcpReqID int64

// MCPResult MCP 工具调用的结果：文本片段合并 + 图片(base64) 列表。
type MCPResult struct {
	Text      string   // 所有 text content 合并
	ImagesB64 []string // image content 的 base64 数据
	ImageMime string   // 图片 mime(通常 image/png|jpeg)
	IsError   bool
}

type mcpContentItem struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Data     string `json:"data"`     // image: base64
	MimeType string `json:"mimeType"` // image mime
}

type mcpRPCResponse struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Result  *struct {
		Content []mcpContentItem `json:"content"`
		IsError bool             `json:"isError"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// CallMCPTool 调用沙箱 MCP 工具，返回合并文本 + 图片。
func (c *Client) CallMCPTool(ctx context.Context, name string, args map[string]any) (*MCPResult, error) {
	if args == nil {
		args = map[string]any{}
	}
	id := atomic.AddInt64(&mcpReqID, 1)
	reqBody, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  "tools/call",
		"params":  map[string]any{"name": name, "arguments": args},
	})
	tok, err := c.token()
	if err != nil {
		return nil, fmt.Errorf("签发沙箱令牌失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/mcp", bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20)) // 截图 base64 可能较大
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("沙箱 MCP 返回 HTTP %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	payload := extractJSONRPC(raw)
	var rpc mcpRPCResponse
	if err := json.Unmarshal(payload, &rpc); err != nil {
		return nil, fmt.Errorf("解析 MCP 响应失败: %w; raw=%s", err, truncate(string(raw), 300))
	}
	if rpc.Error != nil {
		return nil, fmt.Errorf("MCP 工具错误: %s", rpc.Error.Message)
	}
	if rpc.Result == nil {
		return nil, errors.New("MCP 响应无 result")
	}
	out := &MCPResult{IsError: rpc.Result.IsError}
	var texts []string
	for _, it := range rpc.Result.Content {
		switch it.Type {
		case "text":
			if it.Text != "" {
				texts = append(texts, it.Text)
			}
		case "image":
			if it.Data != "" {
				out.ImagesB64 = append(out.ImagesB64, it.Data)
				if it.MimeType != "" {
					out.ImageMime = it.MimeType
				}
			}
		}
	}
	out.Text = strings.Join(texts, "\n")
	return out, nil
}

// extractJSONRPC 从响应体里取出 JSON-RPC 报文：SSE(text/event-stream)时取最后一个 data: 行，否则原样。
func extractJSONRPC(raw []byte) []byte {
	s := strings.TrimSpace(string(raw))
	if !strings.Contains(s, "data:") {
		return raw
	}
	var last string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "data:") {
			last = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		}
	}
	if last != "" {
		return []byte(last)
	}
	return raw
}
