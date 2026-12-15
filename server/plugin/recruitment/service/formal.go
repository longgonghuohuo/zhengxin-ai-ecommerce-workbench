package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var formalOwnerStages = []model.ApplicationStage{
	model.StageResumeScreening,
	model.StageHRInterview,
	model.StageBusinessInterview,
	model.StageFinalInterview,
	model.StageFinalDecision,
}

func (s *RecruitmentService) ListMemberOptions(ctx context.Context, tenantID uint) ([]pluginresponse.MemberOption, error) {
	if s == nil || tenantID == 0 {
		return nil, fmt.Errorf("%w: 企业身份无效", ErrInvalid)
	}
	if s.members == nil {
		s.members = organizationalMemberResolver{}
	}
	items, err := s.members.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = make([]pluginresponse.MemberOption, 0)
	}
	return items, nil
}

func normalizeFormalJobInput(input *request.SaveJobDraftRequest) error {
	input.Title = strings.TrimSpace(input.Title)
	input.Department = strings.TrimSpace(input.Department)
	input.RawJD = strings.TrimSpace(input.RawJD)
	input.CriteriaSummary = strings.TrimSpace(input.CriteriaSummary)
	if input.Title == "" && input.RawJD == "" {
		return fmt.Errorf("%w: 请先填写一句招聘需求或 JD", ErrInvalid)
	}
	if input.Title == "" {
		input.Title = "未命名岗位"
	}
	if len([]rune(input.Title)) > 128 || len([]rune(input.RawJD)) > 50000 {
		return fmt.Errorf("%w: 岗位名称或 JD 过长", ErrInvalid)
	}
	if input.TargetHeadcount <= 0 {
		input.TargetHeadcount = 1
	}
	if input.TargetHeadcount > 1000 {
		return fmt.Errorf("%w: 招聘人数不能超过 1000", ErrInvalid)
	}
	switch input.Priority {
	case "low", "normal", "high", "urgent":
	default:
		input.Priority = "normal"
	}
	if len(input.Criteria) > 50 {
		return fmt.Errorf("%w: 岗位标准不能超过 50 条", ErrInvalid)
	}
	for index := range input.Criteria {
		item := &input.Criteria[index]
		item.Label = strings.TrimSpace(item.Label)
		item.Description = strings.TrimSpace(item.Description)
		item.VerificationQuestion = strings.TrimSpace(item.VerificationQuestion)
		item.AnchorLow = strings.TrimSpace(item.AnchorLow)
		item.AnchorMedium = strings.TrimSpace(item.AnchorMedium)
		item.AnchorHigh = strings.TrimSpace(item.AnchorHigh)
		if item.Label == "" || !validCriterionType(item.Type) {
			return fmt.Errorf("%w: 第 %d 条岗位标准不完整", ErrInvalid, index+1)
		}
		if item.Weight < 0 || item.Weight > 100 {
			return fmt.Errorf("%w: 第 %d 条岗位标准权重无效", ErrInvalid, index+1)
		}
	}
	return nil
}

func validOwnerStage(stage model.ApplicationStage) bool {
	for _, allowed := range formalOwnerStages {
		if stage == allowed {
			return true
		}
	}
	return false
}

func (s *RecruitmentService) resolveStageOwners(ctx context.Context, tenantID uint, inputs []request.StageOwnerInput) ([]model.JobStageOwner, error) {
	if s.members == nil {
		s.members = organizationalMemberResolver{}
	}
	seen := make(map[model.ApplicationStage]struct{}, len(inputs))
	owners := make([]model.JobStageOwner, 0, len(inputs))
	for _, input := range inputs {
		if !validOwnerStage(input.Stage) {
			return nil, fmt.Errorf("%w: 不支持的负责人阶段 %s", ErrInvalid, input.Stage)
		}
		if _, duplicate := seen[input.Stage]; duplicate {
			return nil, fmt.Errorf("%w: 阶段 %s 重复配置负责人", ErrInvalid, input.Stage)
		}
		member, err := s.members.Resolve(ctx, tenantID, input.UserID)
		if err != nil {
			return nil, fmt.Errorf("校验阶段 %s 负责人失败: %w", input.Stage, err)
		}
		seen[input.Stage] = struct{}{}
		owners = append(owners, model.JobStageOwner{Stage: input.Stage, UserID: member.ID, UserName: member.Name})
	}
	return owners, nil
}

func requiredOwnerStages(hasFinalInterview bool) []model.ApplicationStage {
	stages := []model.ApplicationStage{
		model.StageResumeScreening,
		model.StageHRInterview,
		model.StageBusinessInterview,
		model.StageFinalDecision,
	}
	if hasFinalInterview {
		stages = append(stages, model.StageFinalInterview)
	}
	return stages
}

func validateRequiredStageOwners(owners []model.JobStageOwner, hasFinalInterview bool) error {
	configured := make(map[model.ApplicationStage]bool, len(owners))
	for _, owner := range owners {
		configured[owner.Stage] = owner.UserID != 0
	}
	for _, stage := range requiredOwnerStages(hasFinalInterview) {
		if !configured[stage] {
			return fmt.Errorf("%w: 请先配置 %s 的负责人", ErrInvalid, stage)
		}
	}
	return nil
}

func saveStageOwnersTx(tx *gorm.DB, orgID, jobID uint, owners []model.JobStageOwner) error {
	// Stage owners are editable configuration, while historical owner snapshots live
	// on applications and decisions. Hard-delete the superseded configuration so the
	// (org, job, stage) unique key can be reused on every draft save.
	if err := tx.Unscoped().Where("org_id = ? AND job_id = ?", orgID, jobID).Delete(&model.JobStageOwner{}).Error; err != nil {
		return fmt.Errorf("清理旧阶段负责人失败: %w", err)
	}
	for index := range owners {
		owners[index].OrgID = orgID
		owners[index].JobID = jobID
		if err := tx.Create(&owners[index]).Error; err != nil {
			return fmt.Errorf("保存阶段 %s 负责人失败: %w", owners[index].Stage, err)
		}
	}
	return nil
}

func criteriaModelsFromInputs(orgID, versionID uint, inputs []request.CriterionInput) []model.HiringCriterion {
	criteria := make([]model.HiringCriterion, 0, len(inputs))
	for index, item := range inputs {
		mustScore := true
		if item.MustScore != nil {
			mustScore = *item.MustScore
		}
		criteria = append(criteria, model.HiringCriterion{
			OrgID: orgID, CriteriaVersionID: versionID, Type: item.Type,
			Label: item.Label, Description: item.Description, Weight: item.Weight,
			VerificationQuestion: item.VerificationQuestion,
			AnchorLow:            item.AnchorLow, AnchorMedium: item.AnchorMedium, AnchorHigh: item.AnchorHigh,
			MustScore: mustScore, Sort: index + 1,
		})
	}
	return criteria
}

func (s *RecruitmentService) SaveJobDraft(ctx context.Context, orgID, tenantID, userID uint, input request.SaveJobDraftRequest) (pluginresponse.JobDraft, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.JobDraft{}, err
	}
	if orgID == 0 || tenantID == 0 || userID == 0 {
		return pluginresponse.JobDraft{}, fmt.Errorf("%w: 当前身份无效", ErrInvalid)
	}
	if err := normalizeFormalJobInput(&input); err != nil {
		return pluginresponse.JobDraft{}, err
	}
	owners, err := s.resolveStageOwners(ctx, tenantID, input.StageOwners)
	if err != nil {
		return pluginresponse.JobDraft{}, err
	}
	criteriaJSON, err := json.Marshal(input.Criteria)
	if err != nil {
		return pluginresponse.JobDraft{}, fmt.Errorf("编码岗位标准草稿失败: %w", err)
	}
	var job model.JobOpening
	var session model.JobClarificationSession
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if input.JobID != nil && *input.JobID != 0 {
			if err := tx.Where("id = ? AND org_id = ?", *input.JobID, orgID).First(&job).Error; err != nil {
				return recordLookupError("岗位", err)
			}
		} else {
			job = model.JobOpening{
				OrgID: orgID, OwnerID: userID,
				Code:   "JOB-" + strings.ToUpper(strings.ReplaceAll(uuid.NewString()[:8], "-", "")),
				Status: model.JobStatusDraft,
			}
			if err := tx.Create(&job).Error; err != nil {
				return fmt.Errorf("创建岗位草稿失败: %w", err)
			}
		}
		updates := map[string]any{
			"title": input.Title, "department": input.Department, "raw_jd": input.RawJD,
			"target_headcount": input.TargetHeadcount, "priority": input.Priority,
			"has_final_interview": input.HasFinalInterview,
		}
		if job.Status == model.JobStatusDraft {
			updates["status"] = model.JobStatusDraft
		}
		result := tx.Model(&model.JobOpening{}).Where("id = ? AND org_id = ?", job.ID, orgID).Updates(updates)
		if result.Error != nil {
			return fmt.Errorf("保存岗位草稿失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("%w: 岗位草稿不存在或无权操作", ErrNotFound)
		}
		if input.SessionID != nil && *input.SessionID != 0 {
			if err := tx.Where("id = ? AND org_id = ?", *input.SessionID, orgID).First(&session).Error; err != nil {
				return recordLookupError("岗位澄清会话", err)
			}
		} else {
			lookup := tx.Where("org_id = ? AND job_id = ?", orgID, job.ID).Order("id DESC").First(&session)
			if lookup.Error != nil && !errors.Is(lookup.Error, gorm.ErrRecordNotFound) {
				return fmt.Errorf("读取岗位澄清会话失败: %w", lookup.Error)
			}
		}
		if session.ID == 0 {
			session = model.JobClarificationSession{OrgID: orgID, JobID: &job.ID, CreatedBy: userID, Phase: model.ClarificationPhaseIntake}
		}
		session.Title = input.Title
		session.Department = input.Department
		session.RawJD = input.RawJD
		session.CriteriaDraft = datatypes.JSON(criteriaJSON)
		if len(input.Criteria) > 0 {
			session.Phase = model.ClarificationPhaseCriteria
		} else if input.RawJD != "" {
			session.Phase = model.ClarificationPhaseJD
		}
		if err := tx.Save(&session).Error; err != nil {
			return fmt.Errorf("保存岗位澄清会话失败: %w", err)
		}
		if err := saveStageOwnersTx(tx, orgID, job.ID, owners); err != nil {
			return err
		}
		return appendAuditEvent(tx, orgID, userID, &job.ID, nil, "job_draft_saved", map[string]any{
			"sessionId": session.ID, "criteriaCount": len(input.Criteria),
		})
	})
	if err != nil {
		return pluginresponse.JobDraft{}, err
	}
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", job.ID, orgID).First(&job).Error; err != nil {
		return pluginresponse.JobDraft{}, recordLookupError("岗位草稿", err)
	}
	draftCriteria := criteriaModelsFromInputs(orgID, 0, input.Criteria)
	return pluginresponse.JobDraft{
		Job: job, Session: session, Criteria: draftCriteria,
		StageOwners: ownerSummaries(owners),
	}, nil
}

func (s *RecruitmentService) PublishJob(ctx context.Context, orgID, tenantID, userID uint, input request.PublishJobRequest) (pluginresponse.JobDraft, error) {
	if err := normalizeFormalJobInput(&input.SaveJobDraftRequest); err != nil {
		return pluginresponse.JobDraft{}, err
	}
	if input.JobID == nil || *input.JobID == 0 {
		return pluginresponse.JobDraft{}, fmt.Errorf("%w: 请先保存岗位草稿", ErrInvalid)
	}
	if strings.TrimSpace(input.RawJD) == "" || len(input.Criteria) == 0 {
		return pluginresponse.JobDraft{}, fmt.Errorf("%w: 正式创建前必须确认 JD 和评判标准", ErrInvalid)
	}
	weightTotal := 0
	for _, item := range input.Criteria {
		weightTotal += item.Weight
		if item.AnchorLow == "" || item.AnchorMedium == "" || item.AnchorHigh == "" {
			return pluginresponse.JobDraft{}, fmt.Errorf("%w: 标准“%s”缺少 1/3/5 分锚点", ErrInvalid, item.Label)
		}
	}
	if weightTotal != 100 {
		return pluginresponse.JobDraft{}, fmt.Errorf("%w: 岗位标准权重合计必须为 100%%，当前为 %d%%", ErrInvalid, weightTotal)
	}
	owners, err := s.resolveStageOwners(ctx, tenantID, input.StageOwners)
	if err != nil {
		return pluginresponse.JobDraft{}, err
	}
	if err := validateRequiredStageOwners(owners, input.HasFinalInterview); err != nil {
		return pluginresponse.JobDraft{}, err
	}
	db, err := s.database()
	if err != nil {
		return pluginresponse.JobDraft{}, err
	}
	var job model.JobOpening
	var session model.JobClarificationSession
	criteria := make([]model.HiringCriterion, 0, len(input.Criteria))
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND org_id = ?", *input.JobID, orgID).First(&job).Error; err != nil {
			return recordLookupError("岗位草稿", err)
		}
		var latest int
		if err := tx.Model(&model.HiringCriteriaVersion{}).Where("org_id = ? AND job_id = ?", orgID, job.ID).Select("COALESCE(MAX(version), 0)").Scan(&latest).Error; err != nil {
			return fmt.Errorf("读取岗位标准版本失败: %w", err)
		}
		version := model.HiringCriteriaVersion{
			OrgID: orgID, JobID: job.ID, Version: latest + 1, PublishedBy: userID,
			PublishedAt: time.Now(), Summary: input.CriteriaSummary,
		}
		if input.SessionID != nil && *input.SessionID != 0 {
			if err := tx.Where("id = ? AND org_id = ? AND job_id = ?", *input.SessionID, orgID, job.ID).First(&session).Error; err != nil {
				return recordLookupError("岗位澄清会话", err)
			}
			version.PromptVersionID = session.PromptVersionID
		}
		if err := tx.Create(&version).Error; err != nil {
			return fmt.Errorf("创建岗位标准版本失败: %w", err)
		}
		criteria = criteriaModelsFromInputs(orgID, version.ID, input.Criteria)
		for index := range criteria {
			if err := tx.Create(&criteria[index]).Error; err != nil {
				return fmt.Errorf("保存第 %d 条岗位标准失败: %w", index+1, err)
			}
		}
		result := tx.Model(&model.JobOpening{}).Where("id = ? AND org_id = ?", job.ID, orgID).Updates(map[string]any{
			"title": input.Title, "department": input.Department, "raw_jd": input.RawJD,
			"target_headcount": input.TargetHeadcount, "priority": input.Priority,
			"has_final_interview": input.HasFinalInterview,
			"status":              model.JobStatusRecruiting, "current_criteria_id": version.ID,
		})
		if result.Error != nil {
			return fmt.Errorf("发布岗位失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("%w: 岗位不存在或无权操作", ErrNotFound)
		}
		if err := saveStageOwnersTx(tx, orgID, job.ID, owners); err != nil {
			return err
		}
		if session.ID != 0 {
			if err := tx.Model(&model.JobClarificationSession{}).Where("id = ? AND org_id = ?", session.ID, orgID).Update("phase", model.ClarificationPhaseReady).Error; err != nil {
				return fmt.Errorf("更新岗位澄清状态失败: %w", err)
			}
		}
		job.Status = model.JobStatusRecruiting
		job.CurrentCriteriaID = version.ID
		job.Title = input.Title
		job.Department = input.Department
		job.RawJD = input.RawJD
		return appendAuditEvent(tx, orgID, userID, &job.ID, nil, "job_published", map[string]any{
			"criteriaVersion": version.Version, "criteriaCount": len(criteria),
		})
	})
	if err != nil {
		return pluginresponse.JobDraft{}, err
	}
	return pluginresponse.JobDraft{Job: job, Session: session, Criteria: criteria, StageOwners: ownerSummaries(owners)}, nil
}

func ownerSummaries(owners []model.JobStageOwner) []pluginresponse.StageOwnerSummary {
	result := make([]pluginresponse.StageOwnerSummary, 0, len(owners))
	for _, owner := range owners {
		result = append(result, pluginresponse.StageOwnerSummary{Stage: owner.Stage, UserID: owner.UserID, UserName: owner.UserName})
	}
	return result
}

func (s *RecruitmentService) GetJobBoard(ctx context.Context, orgID, jobID uint) (pluginresponse.JobBoard, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.JobBoard{}, err
	}
	if orgID == 0 || jobID == 0 {
		return pluginresponse.JobBoard{}, fmt.Errorf("%w: 岗位或组织身份无效", ErrInvalid)
	}
	workspace, err := s.ListWorkspace(ctx, orgID, request.WorkspaceQuery{JobID: jobID})
	if err != nil {
		return pluginresponse.JobBoard{}, err
	}
	if len(workspace.Jobs) == 0 {
		return pluginresponse.JobBoard{}, fmt.Errorf("%w: 岗位不存在或无权访问", ErrNotFound)
	}
	var job model.JobOpening
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", jobID, orgID).First(&job).Error; err != nil {
		return pluginresponse.JobBoard{}, recordLookupError("岗位", err)
	}
	criteria := make([]model.HiringCriterion, 0)
	if job.CurrentCriteriaID != 0 {
		if err := db.WithContext(ctx).Where("org_id = ? AND criteria_version_id = ?", orgID, job.CurrentCriteriaID).Order("sort ASC, id ASC").Find(&criteria).Error; err != nil {
			return pluginresponse.JobBoard{}, fmt.Errorf("读取岗位标准失败: %w", err)
		}
	}
	var clarificationSession *model.JobClarificationSession
	var latestSession model.JobClarificationSession
	lookup := db.WithContext(ctx).Where("org_id = ? AND job_id = ?", orgID, jobID).Order("id DESC").First(&latestSession)
	if lookup.Error == nil {
		clarificationSession = &latestSession
	} else if !errors.Is(lookup.Error, gorm.ErrRecordNotFound) {
		return pluginresponse.JobBoard{}, fmt.Errorf("读取岗位澄清草稿失败: %w", lookup.Error)
	}
	type candidateRow struct {
		ApplicationID      uint
		ApplicationVersion int
		CandidateID        uint
		CandidateName      string
		CurrentCompany     string
		CurrentTitle       string
		Source             string
		Stage              model.ApplicationStage
		FinalOutcome       model.FinalOutcome
		OwnerID            uint
		OwnerName          string
		DueAt              *time.Time
	}
	rows := make([]candidateRow, 0)
	if err := db.WithContext(ctx).Table(model.Application{}.TableName()+" AS a").
		Select("a.id AS application_id, a.version AS application_version, a.candidate_id, c.name AS candidate_name, c.current_company, c.current_title, a.source, a.stage, a.final_outcome, a.owner_id, a.owner_name, a.due_at").
		Joins("JOIN "+model.Candidate{}.TableName()+" c ON c.id = a.candidate_id AND c.org_id = a.org_id AND c.deleted_at IS NULL").
		Where("a.org_id = ? AND a.job_id = ? AND a.deleted_at IS NULL", orgID, jobID).
		Order("a.updated_at DESC").Scan(&rows).Error; err != nil {
		return pluginresponse.JobBoard{}, fmt.Errorf("读取岗位候选人看板失败: %w", err)
	}
	analysisByApplication := make(map[uint]model.ResumeIntake)
	intakes := make([]model.ResumeIntake, 0)
	if err := db.WithContext(ctx).Where("org_id = ? AND job_id = ? AND confirmed_application_id IS NOT NULL", orgID, jobID).Order("updated_at DESC").Find(&intakes).Error; err != nil {
		return pluginresponse.JobBoard{}, fmt.Errorf("读取简历初筛结果失败: %w", err)
	}
	for _, intake := range intakes {
		if intake.ConfirmedApplicationID != nil {
			if _, exists := analysisByApplication[*intake.ConfirmedApplicationID]; !exists {
				analysisByApplication[*intake.ConfirmedApplicationID] = intake
			}
		}
	}
	candidates := make([]pluginresponse.CandidateBoardItem, 0, len(rows))
	for _, row := range rows {
		item := pluginresponse.CandidateBoardItem{
			ApplicationID: row.ApplicationID, ApplicationVersion: row.ApplicationVersion,
			CandidateID: row.CandidateID, CandidateName: row.CandidateName,
			CurrentCompany: row.CurrentCompany, CurrentTitle: row.CurrentTitle,
			Source: row.Source, Stage: row.Stage, FinalOutcome: row.FinalOutcome,
			OwnerID: row.OwnerID, OwnerName: row.OwnerName, DueAt: row.DueAt,
		}
		if analysis, ok := analysisByApplication[row.ApplicationID]; ok {
			item.AIScore = analysis.AIOverallScore
			item.AIStatus = analysis.Status
		}
		candidates = append(candidates, item)
	}
	return pluginresponse.JobBoard{
		Job: job, Summary: workspace.Jobs[0], Criteria: criteria, ClarificationSession: clarificationSession,
		StageOwners: workspace.Jobs[0].StageOwners, Candidates: candidates,
	}, nil
}

func (s *RecruitmentService) GetCandidateDossier(ctx context.Context, orgID, applicationID uint) (pluginresponse.CandidateDossier, error) {
	task, err := s.GetCandidateTask(ctx, orgID, applicationID)
	if err != nil {
		return pluginresponse.CandidateDossier{}, err
	}
	db, err := s.database()
	if err != nil {
		return pluginresponse.CandidateDossier{}, err
	}
	assessments := make([]model.StageAssessment, 0)
	if err := db.WithContext(ctx).Preload("Scores", func(query *gorm.DB) *gorm.DB { return query.Order("criterion_id ASC") }).
		Where("org_id = ? AND application_id = ?", orgID, applicationID).
		Order("submitted_at DESC, id DESC").Find(&assessments).Error; err != nil {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("读取候选人阶段评价失败: %w", err)
	}
	for index := range assessments {
		assessments[index].ScoreCount = len(assessments[index].Scores)
	}
	aiAssessments := make([]model.AIStageAssessment, 0)
	if err := db.WithContext(ctx).Where("org_id = ? AND application_id = ?", orgID, applicationID).
		Order("generated_at DESC, id DESC").Find(&aiAssessments).Error; err != nil {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("读取候选人 AI 面试评价失败: %w", err)
	}
	var resumeAnalysis *pluginresponse.ResumeIntake
	var intake model.ResumeIntake
	lookup := db.WithContext(ctx).Where("org_id = ? AND confirmed_application_id = ?", orgID, applicationID).Order("updated_at DESC").First(&intake)
	if lookup.Error != nil && !errors.Is(lookup.Error, gorm.ErrRecordNotFound) {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("读取候选人简历分析失败: %w", lookup.Error)
	}
	if lookup.Error == nil {
		converted := resumeIntakeResponse(intake)
		resumeAnalysis = &converted
	}
	return pluginresponse.CandidateDossier{
		CandidateTask: task, Assessments: assessments, AIAssessments: aiAssessments, ResumeAnalysis: resumeAnalysis,
	}, nil
}

func resumeIntakeResponse(intake model.ResumeIntake) pluginresponse.ResumeIntake {
	scores := json.RawMessage("[]")
	if len(intake.AICriterionScores) > 0 {
		scores = json.RawMessage(append([]byte(nil), intake.AICriterionScores...))
	}
	return pluginresponse.ResumeIntake{
		ID: intake.ID, JobID: intake.JobID, Name: intake.Name, MIMEType: intake.MIMEType,
		FileSize: intake.FileSize, Authorized: intake.Authorized, ParseAuthorized: intake.ParseAuthorized,
		Status: intake.Status, CandidateName: intake.CandidateName,
		CurrentCompany: intake.CurrentCompany, CurrentTitle: intake.CurrentTitle,
		ParsedText: intake.ParsedText, AISummary: intake.AISummary, AIOverallScore: intake.AIOverallScore,
		AICriterionScores: scores, Greeting: intake.Greeting, ProviderType: intake.ProviderType,
		ModelName: intake.ModelName, AIModelID: intake.AIModelID, PromptVersionID: intake.PromptVersionID,
		ErrorMessage: intake.ErrorMessage, ConfirmedApplicationID: intake.ConfirmedApplicationID,
		CreatedAt: intake.CreatedAt, UpdatedAt: intake.UpdatedAt,
	}
}
