package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// SubmitStageAssessment 保存逐项评分、人工决定并在同一事务内推进当前招聘任务。
func (s *RecruitmentService) SubmitStageAssessment(ctx context.Context, orgID, tenantID, userID uint, input request.SubmitStageAssessmentRequest) (pluginresponse.CandidateDossier, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.CandidateDossier{}, err
	}
	input.OverallNote = strings.TrimSpace(input.OverallNote)
	if orgID == 0 || tenantID == 0 || userID == 0 || input.ApplicationID == 0 || input.ExpectedStage == "" || input.ExpectedVersion <= 0 {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 候选人、阶段、版本和当前身份不能为空", ErrInvalid)
	}
	if len([]rune(input.OverallNote)) > 4000 {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 本轮评价不能超过 4000 字", ErrInvalid)
	}
	if len(input.Scores) > 50 {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 评分项不能超过 50 项", ErrInvalid)
	}
	for index := range input.Scores {
		input.Scores[index].Note = strings.TrimSpace(input.Scores[index].Note)
		if input.Scores[index].CriterionID == 0 || input.Scores[index].Score < 1 || input.Scores[index].Score > 5 {
			return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 第 %d 条评分必须为 1 到 5 分", ErrInvalid, index+1)
		}
		if len([]rune(input.Scores[index].Note)) > 4000 {
			return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 第 %d 条评分说明过长", ErrInvalid, index+1)
		}
	}
	if s.members == nil {
		s.members = organizationalMemberResolver{}
	}

	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var application model.Application
		if err := tx.Where("id = ? AND org_id = ?", input.ApplicationID, orgID).First(&application).Error; err != nil {
			return recordLookupError("候选人任务", err)
		}
		if application.Stage != input.ExpectedStage || application.Version != input.ExpectedVersion {
			return fmt.Errorf("%w: 候选人任务已更新，请刷新后重新评分", ErrConflict)
		}
		if application.Stage == model.StageEnded {
			return fmt.Errorf("%w: 已结束的应聘不能提交评分", ErrConflict)
		}
		evaluatorName := strings.TrimSpace(application.OwnerName)
		if member, resolveErr := s.members.Resolve(ctx, tenantID, userID); resolveErr == nil {
			evaluatorName = strings.TrimSpace(member.Name)
		} else {
			if global.GVA_LOG != nil {
				global.GVA_LOG.Warn("解析面试评价人失败，使用当前责任人或成员ID快照", zap.Uint("userId", userID), zap.Uint("applicationId", application.ID), zap.Error(resolveErr))
			}
			if evaluatorName == "" {
				evaluatorName = fmt.Sprintf("成员 #%d", userID)
			}
		}
		var existing int64
		if err := tx.Model(&model.StageAssessment{}).Where("org_id = ? AND application_id = ? AND stage = ? AND application_version = ?", orgID, application.ID, application.Stage, application.Version).Count(&existing).Error; err != nil {
			return fmt.Errorf("检查已有阶段评价失败: %w", err)
		}
		if existing > 0 {
			return fmt.Errorf("%w: 当前阶段已经提交过正式评价", ErrConflict)
		}
		var job model.JobOpening
		if err := tx.Where("id = ? AND org_id = ?", application.JobID, orgID).First(&job).Error; err != nil {
			return recordLookupError("岗位", err)
		}
		nextStage, outcome, err := NextStage(application.Stage, input.Decision, job.HasFinalInterview)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		criteria := make([]model.HiringCriterion, 0)
		if err := tx.Where("org_id = ? AND criteria_version_id = ?", orgID, application.CriteriaVersionID).Order("sort ASC, id ASC").Find(&criteria).Error; err != nil {
			return fmt.Errorf("读取岗位标准失败: %w", err)
		}
		criterionByID := make(map[uint]model.HiringCriterion, len(criteria))
		for _, criterion := range criteria {
			criterionByID[criterion.ID] = criterion
		}
		scoreByCriterion := make(map[uint]request.CriterionScoreInput, len(input.Scores))
		for _, score := range input.Scores {
			criterion, ok := criterionByID[score.CriterionID]
			if !ok {
				return fmt.Errorf("%w: 评分项不属于候选人冻结的岗位标准", ErrInvalid)
			}
			if _, duplicate := scoreByCriterion[score.CriterionID]; duplicate {
				return fmt.Errorf("%w: 评分项“%s”重复提交", ErrInvalid, criterion.Label)
			}
			scoreByCriterion[score.CriterionID] = score
		}

		weightSum := 0
		weightedScore := 0.0
		plainScore := 0.0
		for criterionID, score := range scoreByCriterion {
			criterion := criterionByID[criterionID]
			plainScore += float64(score.Score)
			if criterion.Weight > 0 {
				weightSum += criterion.Weight
				weightedScore += float64(score.Score * criterion.Weight)
			}
		}
		totalScore := 0.0
		if weightSum > 0 {
			totalScore = weightedScore / float64(weightSum)
		} else if len(scoreByCriterion) > 0 {
			totalScore = plainScore / float64(len(scoreByCriterion))
		}
		totalScore = math.Round(totalScore*100) / 100

		nextOwnerID := application.OwnerID
		nextOwnerName := application.OwnerName
		nextDueAt := application.DueAt
		if nextStage == model.StageEnded {
			nextOwnerID = 0
			nextOwnerName = ""
			nextDueAt = nil
		} else if input.Decision == model.DecisionAdvance {
			ownerID := input.NextOwnerID
			if ownerID == 0 {
				var configured model.JobStageOwner
				if err := tx.Where("org_id = ? AND job_id = ? AND stage = ?", orgID, job.ID, nextStage).First(&configured).Error; err != nil {
					return fmt.Errorf("%w: 下一阶段尚未配置组织负责人", ErrConflict)
				}
				ownerID = configured.UserID
			}
			member, err := s.members.Resolve(ctx, tenantID, ownerID)
			if err != nil {
				return fmt.Errorf("%w: 下一负责人已不在当前企业，请重新选择", ErrConflict)
			}
			nextOwnerID = member.ID
			nextOwnerName = member.Name
			if input.NextDueAt != nil {
				nextDueAt = input.NextDueAt
			}
		}

		assessment := model.StageAssessment{
			OrgID: orgID, ApplicationID: application.ID, Stage: application.Stage,
			ApplicationVersion: application.Version,
			CriteriaVersionID:  application.CriteriaVersionID, EvaluatorID: userID, EvaluatorName: evaluatorName,
			OverallNote: input.OverallNote, TotalScore: totalScore, Decision: input.Decision, ToStage: nextStage,
			Status: model.AssessmentSubmitted, SubmittedAt: time.Now(),
		}
		if err := tx.Create(&assessment).Error; err != nil {
			return fmt.Errorf("保存阶段评价失败: %w", err)
		}
		for _, inputScore := range input.Scores {
			score := model.CriterionScore{
				OrgID: orgID, AssessmentID: assessment.ID, CriterionID: inputScore.CriterionID,
				Score: inputScore.Score, Note: inputScore.Note,
			}
			if err := tx.Create(&score).Error; err != nil {
				return fmt.Errorf("保存岗位分项评分失败: %w", err)
			}
		}
		result := tx.Model(&model.Application{}).
			Where("id = ? AND org_id = ? AND stage = ? AND version = ?", application.ID, orgID, input.ExpectedStage, input.ExpectedVersion).
			Updates(map[string]any{
				"stage": nextStage, "final_outcome": outcome,
				"owner_id": nextOwnerID, "owner_name": nextOwnerName,
				"due_at": nextDueAt, "version": gorm.Expr("version + 1"),
			})
		if result.Error != nil {
			return fmt.Errorf("推进候选人任务失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("%w: 候选人任务已更新，请刷新", ErrConflict)
		}
		decision := model.Decision{
			OrgID: orgID, ApplicationID: application.ID,
			FromStage: application.Stage, ToStage: nextStage, Type: input.Decision,
			Reason: input.OverallNote, DecidedBy: userID,
			NextOwnerID: nextOwnerID, NextOwnerName: nextOwnerName, NextDueAt: nextDueAt,
		}
		if err := tx.Create(&decision).Error; err != nil {
			return fmt.Errorf("保存招聘决定失败: %w", err)
		}
		return appendAuditEvent(tx, orgID, userID, &application.JobID, &application.ID, "stage_assessment_submitted", map[string]any{
			"assessmentId": assessment.ID, "totalScore": totalScore,
			"decisionId": decision.ID, "fromStage": application.Stage, "toStage": nextStage,
		})
	})
	if err != nil {
		return pluginresponse.CandidateDossier{}, err
	}
	return s.GetCandidateDossier(ctx, orgID, input.ApplicationID)
}
