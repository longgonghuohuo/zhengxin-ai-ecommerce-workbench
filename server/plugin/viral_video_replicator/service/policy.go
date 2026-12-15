package service

import (
	"fmt"

	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	"gorm.io/gorm"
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

func lockVideoCompany(tx *gorm.DB, companyID uint) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	const namespace int64 = 447254
	if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", namespace*1_000_000_000+int64(companyID)).Error; err != nil {
		return fmt.Errorf("锁定企业视频复刻任务失败: %w", err)
	}
	return nil
}

func ensureVideoTaskCapacity(tx *gorm.DB, companyID uint) error {
	var count int64
	if err := tx.Model(&model.Task{}).Where("org_id = ? AND status IN ?", companyID,
		[]string{model.TaskStatusGenerating, model.TaskStatusFinalizing}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查企业在途视频任务失败: %w", err)
	}
	if count >= model.MaxInFlightTasks {
		return fmt.Errorf("当前企业已有 %d 个视频复刻任务在生成，请稍后再确认", count)
	}
	return nil
}
