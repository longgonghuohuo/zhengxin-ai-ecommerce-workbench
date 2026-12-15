package service

import (
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
)

// ValidateImageURL 校验外部图片 URL，防 SSRF：仅允许 http/https，且解析出的所有 IP 均非内网地址。
// 用于：ProxyImage 代理取图，以及图生图/编辑/蒙版/首尾帧等需服务端抓取用户传入 URL 的入口。
func ValidateImageURL(rawURL string) error {
	return external_api.ValidateRemoteAssetURL(rawURL)
}

// ValidateUserImageURLs 批量校验用户传入、服务端将抓取的图片 URL（空串跳过）；任一非法即整体拒绝。
func ValidateUserImageURLs(urls ...string) error {
	for _, u := range urls {
		if u == "" {
			continue
		}
		if err := ValidateImageURL(u); err != nil {
			return fmt.Errorf("图片地址不可用: %w", err)
		}
	}
	return nil
}
