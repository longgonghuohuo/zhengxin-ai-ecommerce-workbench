package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		&model.JobOpening{},
		&model.HiringCriteriaVersion{},
		&model.HiringCriterion{},
		&model.Candidate{},
		&model.Application{},
		&model.CriterionEvidence{},
		&model.ContextAsset{},
		&model.Decision{},
		&model.AuditEvent{},
		&model.RecruitmentPromptVersion{},
		&model.JobClarificationSession{},
		&model.JobClarificationTurn{},
		&model.JobStageOwner{},
		&model.StageAssessment{},
		&model.CriterionScore{},
		&model.AIStageAssessment{},
		&model.ResumeIntake{},
	); err != nil {
		global.GVA_LOG.Error("招聘工作台数据表注册失败", zap.Error(err))
	}
}
