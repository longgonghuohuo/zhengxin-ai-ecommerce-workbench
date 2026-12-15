package service

import (
	"errors"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
)

const privateImageFailureMessage = "私密图片任务执行失败，请使用原请求编号查询状态"

func isPrivateImageRequest(req *request.CreateAiImageRequest) bool {
	// PrivateContent is deliberately excluded from JSON/form binding and is set only by a
	// trusted in-process caller. BizRef is client-controlled metadata and must never grant
	// the private/audit-redaction capability.
	return req != nil && req.PrivateContent
}

func imageNotificationContent(aiImage *model.AiImage, ok bool, rawError string) string {
	if aiImage != nil && aiImage.PrivateContent {
		if ok {
			return "私密图片任务已完成，可返回原工作台查看结果"
		}
		return "私密图片任务失败，请使用原请求编号查询状态"
	}
	if !ok {
		return rawError
	}
	if aiImage == nil {
		return ""
	}
	prompt := aiImage.Prompt
	if len([]rune(prompt)) > 40 {
		prompt = string([]rune(prompt)[:40]) + "…"
	}
	return prompt
}

func imageBillingRemarks(aiImage *model.AiImage) string {
	if aiImage == nil {
		return ""
	}
	if aiImage.PrivateContent {
		return "私密图片生成任务"
	}
	return aiImage.Prompt
}

// privateImageStoredError prevents provider bodies, prompts, credentials, and internal URLs from
// reaching the task table or API response for trusted server-side private tasks.
func privateImageStoredError(aiImage *model.AiImage, raw string) string {
	if aiImage != nil && aiImage.PrivateContent && raw != "" {
		return privateImageFailureMessage
	}
	return raw
}

type privateImageError struct{ cause error }

func (e *privateImageError) Error() string { return privateImageFailureMessage }
func (e *privateImageError) Unwrap() error { return e.cause }

func privateImageOperationalError(aiImage *model.AiImage, err error) error {
	if err == nil || aiImage == nil || !aiImage.PrivateContent {
		return err
	}
	return &privateImageError{cause: err}
}

func isPrivateImageOperationalError(err error) bool {
	var target *privateImageError
	return errors.As(err, &target)
}

func containsPrivateImageRawText(value string, forbidden ...string) bool {
	for _, item := range forbidden {
		if item != "" && strings.Contains(value, item) {
			return true
		}
	}
	return false
}
