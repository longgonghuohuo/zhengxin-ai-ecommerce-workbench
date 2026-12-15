package service

import (
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"gorm.io/gorm"
)

const (
	maxSourceImageBytes = 10 * 1024 * 1024
	maxTaskInputBytes   = 40 * 1024 * 1024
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

func lockCompany(tx *gorm.DB, companyID uint) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	const namespace int64 = 447253
	if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", namespace*1_000_000_000+int64(companyID)).Error; err != nil {
		return fmt.Errorf("锁定企业主图复刻任务失败: %w", err)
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
		return fmt.Errorf("检查在途主图复刻任务失败: %w", err)
	}
	if count >= model.MaxInFlightTasks {
		return fmt.Errorf("当前企业已有 %d 个主图复刻任务在处理中，请稍后再试", count)
	}
	return nil
}
