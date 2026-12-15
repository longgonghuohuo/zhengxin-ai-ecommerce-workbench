package external_api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"go.uber.org/zap"
)

// 匹配 Markdown 图片语法 ![alt](url) 里的 url。
// 火山/阿里云返回的图片是预签名 URL(3天过期)，必须转存到七牛才能长期保存。
var mdImageRe = regexp.MustCompile(`!\[[^\]]*\]\((https?://[^)\s]+)\)`)

// rehostHTTPClient 下载预签名图片用；预签名 URL 偶发慢，超时给足
var rehostHTTPClient = &http.Client{Timeout: 60 * time.Second}

// RehostMarkdownImages 把 Markdown 里的外链图片转存到七牛，返回改写后的 Markdown。
//
// 只转存非七牛域名的 http(s) 图片：已经是本站七牛的跳过，避免重复搬运。
// 单张失败不影响整体——保留原 URL 并记日志（至少 3 天内还能看），不因一张图让整篇解析失败。
// 七牛未配置时原样返回。
func RehostMarkdownImages(ctx context.Context, markdown, prefix string) string {
	if strings.TrimSpace(markdown) == "" {
		return markdown
	}
	q := global.GVA_CONFIG.Qiniu
	if q.AccessKey == "" || q.SecretKey == "" || q.Bucket == "" {
		return markdown // 七牛未配置，无法转存
	}

	// 先收集去重的待转存 URL，避免同一张图重复上传
	matches := mdImageRe.FindAllStringSubmatch(markdown, -1)
	if len(matches) == 0 {
		return markdown
	}
	toRehost := make(map[string]struct{})
	for _, m := range matches {
		url := m[1]
		if q.ImgPath != "" && strings.Contains(url, q.ImgPath) {
			continue // 已是本站七牛
		}
		toRehost[url] = struct{}{}
	}
	if len(toRehost) == 0 {
		return markdown
	}

	mac := qbox.NewMac(q.AccessKey, q.SecretKey)
	cfg := &storage.Config{UseHTTPS: q.UseHTTPS, UseCdnDomains: q.UseCdnDomains}
	uploader := storage.NewFormUploader(cfg)

	// 并发转存(限并发 5)，结果写入 map[oldURL]newURL
	replaced := make(map[string]string, len(toRehost))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 5)

	for url := range toRehost {
		wg.Add(1)
		go func(src string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			newURL, err := rehostOne(ctx, src, prefix, mac, uploader, q.Bucket, q.ImgPath)
			if err != nil {
				global.GVA_LOG.Warn("文档解析图片转存七牛失败，暂用原始预签名URL",
					zap.String("src", src), zap.Error(err))
				return
			}
			mu.Lock()
			replaced[src] = newURL
			mu.Unlock()
		}(url)
	}
	wg.Wait()

	if len(replaced) == 0 {
		return markdown
	}

	// 只替换 Markdown 图片语法中的 URL，避免误伤正文里恰好相同的文本
	return mdImageRe.ReplaceAllStringFunc(markdown, func(seg string) string {
		sub := mdImageRe.FindStringSubmatch(seg)
		if len(sub) < 2 {
			return seg
		}
		if newURL, ok := replaced[sub[1]]; ok {
			return strings.Replace(seg, sub[1], newURL, 1)
		}
		return seg
	})
}

// rehostOne 下载单张图片并上传七牛，返回七牛 URL
func rehostOne(ctx context.Context, src, prefix string, mac *qbox.Mac, uploader *storage.FormUploader, bucket, imgPath string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return "", err
	}
	resp, err := rehostHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载图片失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载图片状态码 %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 50<<20)) // 单图 50MB 上限
	if err != nil {
		return "", fmt.Errorf("读取图片失败: %v", err)
	}

	ext := ".jpg"
	if ct := resp.Header.Get("Content-Type"); strings.Contains(ct, "png") {
		ext = ".png"
	} else if strings.Contains(ct, "webp") {
		ext = ".webp"
	}
	if urlExt := path.Ext(strings.SplitN(src, "?", 2)[0]); urlExt != "" && len(urlExt) <= 5 {
		ext = urlExt
	}

	key := fmt.Sprintf("%s/%d%s", prefix, time.Now().UnixNano(), ext)
	putPolicy := storage.PutPolicy{Scope: bucket}
	upToken := putPolicy.UploadToken(mac)

	ret := storage.PutRet{}
	if err := uploader.Put(ctx, &ret, upToken, key, bytes.NewReader(data), int64(len(data)), nil); err != nil {
		return "", fmt.Errorf("上传七牛失败: %v", err)
	}
	return imgPath + "/" + ret.Key, nil
}
