package service

import (
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"gorm.io/gorm"
)

const (
	maxSourceImageBytes = 10 * 1024 * 1024
	maxTaskInputBytes   = 40 * 1024 * 1024
)

// Actor 是从 gin.Context 解析好、传进 Service 层的调用者身份。
// Service 层不碰 gin.Context，身份一律由 API 层解析后传入。
type Actor struct {
	UserID       uint
	SourceOrgID  uint
	CompanyID    uint
	CompanyAdmin bool
	SuperAdmin   bool
}

func (a Actor) CanManage(ownerID uint) bool {
	return a.SuperAdmin || a.CompanyAdmin || (a.UserID != 0 && a.UserID == ownerID)
}

// ResolveActor 把登录态换算成公司租户身份，并校验成员资格。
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
	actor.CompanyAdmin = orgService.Service.Organizational.IsNodeAdminUser(userID, companyID)
	return actor, nil
}

func validateActor(actor Actor) error {
	if actor.UserID == 0 || actor.SourceOrgID == 0 || actor.CompanyID == 0 {
		return fmt.Errorf("用户或公司租户身份无效")
	}
	return nil
}

// validateSourceAsset 校验输入素材可用。素材归属由调用方通过 FindAsset(assetID, orgID) 保证。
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

// lockCompany 用事务级 advisory lock 串行化同一企业的建任务动作，
// 让 ensureTaskCapacity 的计数不会被并发提交绕过。
func lockCompany(tx *gorm.DB, companyID uint) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	const namespace int64 = 447311
	if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", namespace*1_000_000_000+int64(companyID)).Error; err != nil {
		return fmt.Errorf("锁定企业服饰生图任务失败: %w", err)
	}
	return nil
}

func ensureTaskCapacity(tx *gorm.DB, companyID uint, excludeTaskID uint) error {
	inFlight := []string{model.TaskStatusQueued, model.TaskStatusGenerating}
	db := tx.Model(&model.Task{}).Where("org_id = ? AND status IN ?", companyID, inFlight)
	if excludeTaskID != 0 {
		db = db.Where("id <> ?", excludeTaskID)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return fmt.Errorf("检查在途服饰生图任务失败: %w", err)
	}
	if count >= model.MaxInFlightTasks {
		return fmt.Errorf("当前企业已有 %d 个服饰生图任务在处理中，请稍后再试", count)
	}
	return nil
}
