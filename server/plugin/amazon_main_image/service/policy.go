package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"regexp"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	_ "golang.org/x/image/webp"
	"gorm.io/gorm"
)

const (
	maxSourceImageBytes = 10 * 1024 * 1024
	maxTaskInputBytes   = 40 * 1024 * 1024
	maxImageDimension   = 10_000
	maxImagePixels      = 25_000_000
)

type Actor struct {
	UserID      uint
	SourceOrgID uint
	CompanyID   uint
	SuperAdmin  bool
}

func ResolveActor(userID, sourceOrgID, authorityID uint) (Actor, error) {
	actor := Actor{UserID: userID, SourceOrgID: sourceOrgID, SuperAdmin: authorityID == 888}
	if userID == 0 || sourceOrgID == 0 {
		return Actor{}, fmt.Errorf("用户或组织身份无效")
	}
	companyID, err := orgService.Service.Organizational.ResolveCompanyID(sourceOrgID)
	if err != nil {
		return Actor{}, err
	}
	actor.CompanyID = companyID
	if !actor.SuperAdmin && !orgService.Service.Organizational.IsNodeMember(sourceOrgID, userID) {
		return Actor{}, fmt.Errorf("当前用户不是登录组织成员")
	}
	return actor, nil
}

func validateActor(actor Actor) error {
	if actor.UserID == 0 || actor.SourceOrgID == 0 || actor.CompanyID == 0 {
		return fmt.Errorf("用户或公司租户身份无效")
	}
	return nil
}

func validateSourceAsset(asset *mediaModel.MediaAsset) error {
	if asset == nil {
		return fmt.Errorf("素材不存在")
	}
	if asset.MIMEType != "image/jpeg" && asset.MIMEType != "image/png" && asset.MIMEType != "image/webp" {
		return fmt.Errorf("仅支持 JPEG、PNG、WebP 图片: %s", asset.MIMEType)
	}
	if asset.FileSize <= 0 || asset.FileSize > maxSourceImageBytes {
		return fmt.Errorf("图片为空或超过 10MB")
	}
	if asset.ProcessingStatus != mediaModel.ProcessingStatusReady {
		return fmt.Errorf("图片尚未处理完成: status=%s", asset.ProcessingStatus)
	}
	return nil
}

func validateTaskInputBytes(total int64) error {
	if total <= 0 || total > maxTaskInputBytes {
		return fmt.Errorf("任务图片总大小必须在 40MB 内")
	}
	return nil
}

func validateImageBytes(content []byte, declaredMIME string, maxBytes int64) error {
	if len(content) == 0 || int64(len(content)) > maxBytes {
		return fmt.Errorf("图片为空或超过大小限制")
	}
	if !isSupportedImageMIME(declaredMIME) {
		return fmt.Errorf("图片声明类型不受支持: %s", declaredMIME)
	}
	detectedMIME := http.DetectContentType(content)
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

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(?:sk|pk|key)-[A-Za-z0-9_\-]{8,}`),
	regexp.MustCompile(`(?i)\b(?:api[_-]?key|authorization|token)["':=\s]+(?:bearer\s+)?[A-Za-z0-9._\-]{8,}`),
	regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._\-]{8,}`),
	regexp.MustCompile(`://[^/\s:@]+:[^/\s@]+@`),
}

func redactSensitiveText(value string) string {
	value = strings.ToValidUTF8(value, "?")
	for _, pattern := range secretPatterns {
		value = pattern.ReplaceAllString(value, "[REDACTED]")
	}
	return value
}

func redactKnownSecret(value, secret string) string {
	if strings.TrimSpace(secret) == "" {
		return value
	}
	return strings.ReplaceAll(value, secret, "[REDACTED]")
}

func redactModelError(err error, secrets ...string) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	for _, secret := range secrets {
		message = redactKnownSecret(message, secret)
	}
	return errors.New(trimText(redactSensitiveText(message), 900))
}

func loadPinnedModel(ctx context.Context, id *uint, label string) (mmModel.Model, error) {
	if id == nil || *id == 0 {
		return mmModel.Model{}, fmt.Errorf("任务缺少固定%s模型ID", label)
	}
	value, err := mmService.Service.ModelService.GetModel(ctx, *id)
	if err != nil {
		return mmModel.Model{}, fmt.Errorf("读取任务固定%s模型失败: id=%d: %w", label, *id, err)
	}
	return value, nil
}

func lockCompany(tx *gorm.DB, companyID uint) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	const namespace int64 = 447253
	if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", namespace*1_000_000_000+int64(companyID)).Error; err != nil {
		return fmt.Errorf("锁定企业亚马逊作图任务失败: %w", err)
	}
	return nil
}

func ensureTaskCapacity(tx *gorm.DB, companyID uint, excludeTaskID uint) error {
	inFlight := []string{model.TaskStatusQueued, model.TaskStatusPlanning, model.TaskStatusGenerating}
	db := tx.Model(&model.Task{}).Where("org_id = ? AND status IN ?", companyID, inFlight)
	if excludeTaskID != 0 {
		db = db.Where("id <> ?", excludeTaskID)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return fmt.Errorf("检查在途亚马逊作图任务失败: %w", err)
	}
	if count >= model.MaxInFlightTasks {
		return fmt.Errorf("当前企业已有 %d 个亚马逊作图任务在处理中，请稍后再试", count)
	}
	return nil
}
