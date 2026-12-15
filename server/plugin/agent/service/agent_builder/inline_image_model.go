package agent_builder

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	pluginutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

// 图片内联：发给 OpenAI 兼容和 Anthropic 模型的远程图片统一在请求前下载并转成 data URI。
// 这同时消除“不接受远程 URL”和“Provider 无法及时回源素材”两类 NodeRunError 400。
//
// 是否会回源失败取决于素材 URL 和双方网络，不能靠 Provider 域名白名单可靠判断。
// 代价是请求体约增大 33%；同 URL 缓存、单图大小和内容类型限制用于控制开销。

const (
	maxInlineImageBytes  = 10 << 20 // 单图下载上限 10MB；超过时停止请求并返回可读错误
	inlineImageTimeout   = 30 * time.Second
	maxInlineImageCache  = 64 // 缓存条目上限：历史消息每轮都会重复带同一张图，避免反复下载
	imageReadUserMessage = "图片读取失败，请重新上传后再试"
)

var (
	inlineImageCache = newBoundedInlineImageCache(maxInlineImageCache)

	validateInlineImageURL   = pluginutils.ParsePublicHTTPURL
	newInlineImageHTTPClient = pluginutils.NewSafePublicHTTPClient
)

type boundedInlineImageCache struct {
	mu       sync.Mutex
	capacity int
	order    []string
	values   map[string]string
}

func newBoundedInlineImageCache(capacity int) *boundedInlineImageCache {
	return &boundedInlineImageCache{
		capacity: capacity,
		order:    make([]string, 0, capacity),
		values:   make(map[string]string, capacity),
	}
}

func (c *boundedInlineImageCache) Load(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.values[key]
	return value, ok
}

func (c *boundedInlineImageCache) LoadOrStore(key, value string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.values[key]; ok {
		return existing, true
	}
	if c.capacity <= 0 {
		return value, false
	}
	if len(c.order) >= c.capacity {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.values, oldest)
	}
	c.values[key] = value
	c.order = append(c.order, key)
	return value, false
}

func (c *boundedInlineImageCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.values[key]; !ok {
		return
	}
	delete(c.values, key)
	for index, cachedKey := range c.order {
		if cachedKey == key {
			c.order = append(c.order[:index], c.order[index+1:]...)
			return
		}
	}
}

// inlineImageChatModel 包装底层 ChatModel：每次调用前把消息里的远程图片换成 base64 data URI。
// 放在模型层而不是聊天服务层，是为了覆盖主对话/子 agent/工具循环/提示词优化器等所有调用路径。
type inlineImageChatModel struct {
	inner model.ToolCallingChatModel
}

// WrapInlineImages 给模型套上「图片内联成 base64」。inner 为 nil 时原样返回。
func WrapInlineImages(inner model.ToolCallingChatModel) model.ToolCallingChatModel {
	if inner == nil {
		return nil
	}
	return &inlineImageChatModel{inner: inner}
}

func (m *inlineImageChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	prepared, err := inlineRemoteImages(ctx, input)
	if err != nil {
		return nil, err
	}
	return m.inner.Generate(ctx, prepared, opts...)
}

func (m *inlineImageChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	prepared, err := inlineRemoteImages(ctx, input)
	if err != nil {
		return nil, err
	}
	return m.inner.Stream(ctx, prepared, opts...)
}

func (m *inlineImageChatModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	inner, err := m.inner.WithTools(tools)
	if err != nil {
		return nil, err
	}
	return &inlineImageChatModel{inner: inner}, nil
}

// inlineRemoteImages 把消息里 http(s) 的 image_url 换成 base64 data URI。
// 写时复制：只有真的含远程图片的消息才复制一份改，历史消息与调用方的切片不被污染
// （同一段历史还要落库/给别的模型用，就地改会把 data URI 写回去）。
func inlineRemoteImages(ctx context.Context, msgs []*schema.Message) ([]*schema.Message, error) {
	if len(msgs) == 0 {
		return msgs, nil
	}
	out := msgs
	copied := false
	for i, msg := range msgs {
		if msg == nil || len(msg.MultiContent) == 0 {
			continue
		}
		var newParts []schema.ChatMessagePart
		for j, p := range msg.MultiContent {
			if p.Type != schema.ChatMessagePartTypeImageURL || p.ImageURL == nil {
				continue
			}
			url := p.ImageURL.URL
			if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
				continue // 已经是 data URI / 文件 ID，无需处理
			}
			dataURI, err := fetchImageAsDataURI(ctx, url)
			if err != nil {
				global.GVA_LOG.Warn("图片内联失败，已停止向模型发送失效 URL",
					zap.String("url", inlineImageURLForLog(url)), zap.Error(err))
				return nil, fmt.Errorf("%s: %w", imageReadUserMessage, err)
			}
			if newParts == nil {
				newParts = make([]schema.ChatMessagePart, len(msg.MultiContent))
				copy(newParts, msg.MultiContent)
			}
			imgURL := *p.ImageURL
			imgURL.URL = dataURI
			newParts[j] = p
			newParts[j].ImageURL = &imgURL
		}
		if newParts == nil {
			continue
		}
		if !copied {
			out = make([]*schema.Message, len(msgs))
			copy(out, msgs)
			copied = true
		}
		newMsg := *msg
		newMsg.MultiContent = newParts
		out[i] = &newMsg
	}
	return out, nil
}

// fetchImageAsDataURI 下载图片并转成 data URI；同一 URL 只下载一次（历史每轮都会重复带图）。
func fetchImageAsDataURI(ctx context.Context, rawURL string) (string, error) {
	parsed, err := validateInlineImageURL(rawURL)
	if err != nil {
		return "", fmt.Errorf("图片地址不安全: %w", err)
	}
	if v, ok := inlineImageCache.Load(rawURL); ok {
		return v, nil
	}
	reqCtx, cancel := context.WithTimeout(ctx, inlineImageTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return "", err
	}
	resp, err := newInlineImageHTTPClient(inlineImageTimeout).Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			global.GVA_LOG.Warn("关闭图片内联响应失败",
				zap.String("url", inlineImageURLForLog(rawURL)), zap.Error(closeErr))
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载图片失败: HTTP %d", resp.StatusCode)
	}
	// 多读 1 字节用来判断是否超限
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxInlineImageBytes+1))
	if err != nil {
		return "", err
	}
	if len(body) > maxInlineImageBytes {
		return "", fmt.Errorf("图片超过 %dMB，放弃内联", maxInlineImageBytes>>20)
	}
	mime := http.DetectContentType(body)
	if !strings.HasPrefix(mime, "image/") {
		return "", fmt.Errorf("远程内容不是有效图片")
	}
	dataURI := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(body)
	inlineImageCache.LoadOrStore(rawURL, dataURI)
	return dataURI, nil
}

func inlineImageURLForLog(rawURL string) string {
	parsed, err := neturl.Parse(rawURL)
	if err != nil {
		return "[invalid-url]"
	}
	parsed.User = nil
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String()
}
