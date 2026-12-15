package service

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	_ "golang.org/x/image/webp"
)

const (
	maxSourceImageBytes = 20 * 1024 * 1024
	maxImageDimension   = 10_000
	maxImagePixels      = 25_000_000
)

func canQueuePlan(status string) bool {
	return status == "draft" || status == "failed" || status == "succeeded"
}

func batchGenerationCandidates(plans []model.Plan) []model.Plan {
	candidates := make([]model.Plan, 0, len(plans))
	for _, plan := range plans {
		if !canQueuePlan(plan.Status) || (plan.Status == model.PlanStatusSucceeded && !plan.PromptDirty) {
			continue
		}
		candidates = append(candidates, plan)
	}
	return candidates
}

func validateGenerationCapacity(active int64, requested int) error {
	if requested <= 0 {
		return fmt.Errorf("图片生成数量必须大于 0")
	}
	if active+int64(requested) > model.MaxActiveGenerationsPerOrg {
		return fmt.Errorf("当前企业已有 %d 个生图方案在途，本次 %d 个将超过上限 %d", active, requested, model.MaxActiveGenerationsPerOrg)
	}
	return nil
}

func validateSourceAsset(mimeType string, size int64) error {
	if !isSupportedImageMIME(mimeType) {
		return fmt.Errorf("仅支持 JPEG、PNG、WebP 图片: %s", mimeType)
	}
	if size <= 0 || size > maxSourceImageBytes {
		return fmt.Errorf("图片为空或超过 20MB")
	}
	return nil
}

func validateImageBytes(content []byte, declaredMIME string) error {
	if err := validateSourceAsset(declaredMIME, int64(len(content))); err != nil {
		return err
	}
	detectedMIME := http.DetectContentType(content)
	if !isSupportedImageMIME(detectedMIME) {
		return fmt.Errorf("图片真实类型不受支持: %s", detectedMIME)
	}
	if detectedMIME != declaredMIME {
		return fmt.Errorf("图片声明类型 %s 与真实类型 %s 不一致", declaredMIME, detectedMIME)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("图片内容损坏或无法解码: %w", err)
	}
	formatMIME := map[string]string{"jpeg": "image/jpeg", "png": "image/png", "webp": "image/webp"}[format]
	if formatMIME == "" || formatMIME != detectedMIME {
		return fmt.Errorf("图片解码格式 %s 与真实类型 %s 不一致", format, detectedMIME)
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxImageDimension || config.Height > maxImageDimension || int64(config.Width)*int64(config.Height) > maxImagePixels {
		return fmt.Errorf("图片尺寸 %dx%d 超过限制", config.Width, config.Height)
	}
	return nil
}

func isSupportedImageMIME(value string) bool {
	return value == "image/jpeg" || value == "image/png" || value == "image/webp"
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(?:sk|pk|key)-[A-Za-z0-9_\-]{8,}`),
	regexp.MustCompile(`(?i)\b(?:api[_-]?key|authorization|token)["':=\s]+(?:bearer\s+)?[A-Za-z0-9._\-]{8,}`),
	regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._\-]{8,}`),
	regexp.MustCompile(`://[^/\s:@]+:[^/\s@]+@`),
}

func safeError(err error) string {
	if err == nil {
		return ""
	}
	message := strings.ToValidUTF8(err.Error(), "�")
	for _, pattern := range secretPatterns {
		message = pattern.ReplaceAllString(message, "[REDACTED]")
	}
	return truncateRunes(message, 900)
}

func redactKnownSecret(value, secret string) string {
	if strings.TrimSpace(secret) == "" {
		return value
	}
	return strings.ReplaceAll(value, secret, "[REDACTED]")
}

func truncateRunes(value string, max int) string {
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	runes := []rune(value)
	return string(runes[:max])
}
