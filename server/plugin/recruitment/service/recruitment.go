package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var (
	ErrInvalid  = errors.New("招聘请求无效")
	ErrNotFound = errors.New("招聘记录不存在")
	ErrConflict = errors.New("招聘任务已被其他操作更新")
)

type RecruitmentService struct {
	db          *gorm.DB
	store       contextFileStore
	members     tenantMemberResolver
	ai          recruitmentAI
	parser      resumeDocumentParser
	transcriber recordingTranscriber
}

func NewRecruitmentService(db *gorm.DB) *RecruitmentService {
	return &RecruitmentService{
		db: db, store: newPrivateContextStore(),
		members: organizationalMemberResolver{},
		ai:      newNuwaRecruitmentAI(), parser: modelManagerResumeParser{},
		transcriber: modelManagerRecordingTranscriber{},
	}
}

func (s *RecruitmentService) SetRecordingTranscriber(transcriber recordingTranscriber) {
	if s != nil && transcriber != nil {
		s.transcriber = transcriber
	}
}

type contextFileStore interface {
	UploadFile(file *multipart.FileHeader, pathPrefix ...string) (string, string, error)
	DeleteFile(key string) error
	OpenFile(key string) (*os.File, error)
}

func (s *RecruitmentService) SetFileStore(store contextFileStore) {
	if s != nil && store != nil {
		s.store = store
	}
}

func (s *RecruitmentService) SetMemberResolver(resolver tenantMemberResolver) {
	if s != nil && resolver != nil {
		s.members = resolver
	}
}

func (s *RecruitmentService) SetAI(ai recruitmentAI) {
	if s != nil && ai != nil {
		s.ai = ai
	}
}

func (s *RecruitmentService) SetResumeParser(parser resumeDocumentParser) {
	if s != nil && parser != nil {
		s.parser = parser
	}
}

func (s *RecruitmentService) database() (*gorm.DB, error) {
	if s == nil {
		return nil, fmt.Errorf("%w: 数据库未初始化", ErrInvalid)
	}
	if s.db == nil {
		s.db = global.GVA_DB
	}
	if s.db == nil {
		return nil, fmt.Errorf("%w: 数据库未初始化", ErrInvalid)
	}
	return s.db, nil
}

func (s *RecruitmentService) CreateJob(ctx context.Context, orgID, userID uint, input request.CreateJobRequest) (model.JobOpening, error) {
	db, err := s.database()
	if err != nil {
		return model.JobOpening{}, err
	}
	input.Title = strings.TrimSpace(input.Title)
	input.RawJD = strings.TrimSpace(input.RawJD)
	input.Department = strings.TrimSpace(input.Department)
	input.HiringManager = strings.TrimSpace(input.HiringManager)
	input.RecruiterName = strings.TrimSpace(input.RecruiterName)
	input.CriteriaSummary = strings.TrimSpace(input.CriteriaSummary)
	if orgID == 0 || userID == 0 || input.Title == "" || input.RawJD == "" {
		return model.JobOpening{}, fmt.Errorf("%w: 岗位名称、JD 和当前身份不能为空", ErrInvalid)
	}
	if len([]rune(input.Title)) > 128 || len(input.Criteria) == 0 || len(input.Criteria) > 50 {
		return model.JobOpening{}, fmt.Errorf("%w: 岗位名称或标准数量不符合要求", ErrInvalid)
	}
	if input.TargetHeadcount <= 0 {
		input.TargetHeadcount = 1
	}
	if input.TargetHeadcount > 1000 {
		return model.JobOpening{}, fmt.Errorf("%w: 招聘人数不能超过 1000", ErrInvalid)
	}
	switch input.Priority {
	case "low", "normal", "high", "urgent":
	default:
		input.Priority = "normal"
	}
	for i := range input.Criteria {
		input.Criteria[i].Label = strings.TrimSpace(input.Criteria[i].Label)
		input.Criteria[i].VerificationQuestion = strings.TrimSpace(input.Criteria[i].VerificationQuestion)
		if input.Criteria[i].Label == "" || !validCriterionType(input.Criteria[i].Type) {
			return model.JobOpening{}, fmt.Errorf("%w: 第 %d 条岗位标准不完整", ErrInvalid, i+1)
		}
	}

	job := model.JobOpening{
		OrgID: orgID, OwnerID: userID,
		Code:  "JOB-" + strings.ToUpper(strings.ReplaceAll(uuid.NewString()[:8], "-", "")),
		Title: input.Title, Department: input.Department, RawJD: input.RawJD,
		HiringManager: input.HiringManager, RecruiterName: input.RecruiterName,
		TargetHeadcount: input.TargetHeadcount, Priority: input.Priority,
		Status: model.JobStatusRecruiting, HasFinalInterview: input.HasFinalInterview,
	}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&job).Error; err != nil {
			return fmt.Errorf("创建岗位失败: %w", err)
		}
		version := model.HiringCriteriaVersion{
			OrgID: orgID, JobID: job.ID, Version: 1, PublishedBy: userID,
			PublishedAt: time.Now(), Summary: input.CriteriaSummary,
		}
		if err := tx.Create(&version).Error; err != nil {
			return fmt.Errorf("冻结岗位标准 v1 失败: %w", err)
		}
		criteria := make([]model.HiringCriterion, 0, len(input.Criteria))
		for i, item := range input.Criteria {
			mustScore := true
			if item.MustScore != nil {
				mustScore = *item.MustScore
			}
			criteria = append(criteria, model.HiringCriterion{
				OrgID: orgID, CriteriaVersionID: version.ID, Type: item.Type,
				Label: item.Label, Description: strings.TrimSpace(item.Description), Weight: item.Weight,
				VerificationQuestion: item.VerificationQuestion,
				AnchorLow:            strings.TrimSpace(item.AnchorLow), AnchorMedium: strings.TrimSpace(item.AnchorMedium),
				AnchorHigh: strings.TrimSpace(item.AnchorHigh), MustScore: mustScore, Sort: i + 1,
			})
		}
		for i := range criteria {
			if err := tx.Create(&criteria[i]).Error; err != nil {
				return fmt.Errorf("保存第 %d 条岗位标准失败: %w", i+1, err)
			}
		}
		if err := tx.Model(&job).Update("current_criteria_id", version.ID).Error; err != nil {
			return fmt.Errorf("激活岗位标准失败: %w", err)
		}
		job.CurrentCriteriaID = version.ID
		return appendAuditEvent(tx, orgID, userID, &job.ID, nil, "job_created", map[string]any{
			"title": job.Title, "criteriaVersion": 1,
		})
	})
	return job, err
}

func (s *RecruitmentService) CreateApplication(ctx context.Context, orgID, userID uint, input request.CreateApplicationRequest) (pluginresponse.CandidateTask, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.CandidateTask{}, err
	}
	input.CandidateName = strings.TrimSpace(input.CandidateName)
	input.CurrentCompany = strings.TrimSpace(input.CurrentCompany)
	input.CurrentTitle = strings.TrimSpace(input.CurrentTitle)
	input.OwnerName = strings.TrimSpace(input.OwnerName)
	input.Source = strings.TrimSpace(input.Source)
	if orgID == 0 || userID == 0 || input.JobID == 0 || input.CandidateName == "" {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 岗位、候选人和当前身份不能为空", ErrInvalid)
	}
	if len([]rune(input.CandidateName)) > 128 {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 候选人姓名过长", ErrInvalid)
	}
	if input.OwnerID == 0 {
		input.OwnerID = userID
	}

	var application model.Application
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var job model.JobOpening
		if err := tx.Where("id = ? AND org_id = ?", input.JobID, orgID).First(&job).Error; err != nil {
			return recordLookupError("岗位", err)
		}
		if job.Status != model.JobStatusRecruiting || job.CurrentCriteriaID == 0 {
			return fmt.Errorf("%w: 岗位未处于招聘中或没有有效标准", ErrConflict)
		}
		candidate := model.Candidate{
			OrgID: orgID, Name: input.CandidateName,
			PhoneMasked: strings.TrimSpace(input.PhoneMasked), EmailMasked: strings.TrimSpace(input.EmailMasked),
			CurrentCompany: input.CurrentCompany, CurrentTitle: input.CurrentTitle,
		}
		if err := tx.Create(&candidate).Error; err != nil {
			return fmt.Errorf("创建候选人失败: %w", err)
		}
		application = model.Application{
			OrgID: orgID, JobID: job.ID, CandidateID: candidate.ID,
			CriteriaVersionID: job.CurrentCriteriaID, Stage: model.StageResumeScreening,
			OwnerID: input.OwnerID, OwnerName: input.OwnerName, DueAt: input.DueAt,
			Source: input.Source, Version: 1,
		}
		if err := tx.Create(&application).Error; err != nil {
			return fmt.Errorf("创建候选人任务失败: %w", err)
		}
		return appendAuditEvent(tx, orgID, userID, &job.ID, &application.ID, "application_created", map[string]any{
			"candidateId": candidate.ID, "criteriaVersionId": application.CriteriaVersionID,
		})
	})
	if err != nil {
		return pluginresponse.CandidateTask{}, err
	}
	return s.GetCandidateTask(ctx, orgID, application.ID)
}

func (s *RecruitmentService) UpdateJobStatus(ctx context.Context, orgID, userID uint, input request.UpdateJobStatusRequest) (model.JobOpening, error) {
	db, err := s.database()
	if err != nil {
		return model.JobOpening{}, err
	}
	if orgID == 0 || userID == 0 || input.JobID == 0 {
		return model.JobOpening{}, fmt.Errorf("%w: 岗位或当前身份无效", ErrInvalid)
	}
	if input.ExpectedStatus == "" {
		return model.JobOpening{}, fmt.Errorf("%w: 缺少岗位当前状态", ErrInvalid)
	}
	allowed := (input.ExpectedStatus == model.JobStatusRecruiting && input.Status == model.JobStatusPaused) ||
		((input.ExpectedStatus == model.JobStatusPaused || input.ExpectedStatus == model.JobStatusClosed) && input.Status == model.JobStatusRecruiting)
	if !allowed {
		return model.JobOpening{}, fmt.Errorf("%w: 只支持暂停招聘或恢复招聘", ErrInvalid)
	}

	var job model.JobOpening
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND org_id = ?", input.JobID, orgID).First(&job).Error; err != nil {
			return recordLookupError("岗位", err)
		}
		if job.Status != input.ExpectedStatus {
			return fmt.Errorf("%w: 岗位状态已变化，请刷新后重试", ErrConflict)
		}
		result := tx.Model(&model.JobOpening{}).
			Where("id = ? AND org_id = ? AND status = ?", input.JobID, orgID, input.ExpectedStatus).
			Update("status", input.Status)
		if result.Error != nil {
			return fmt.Errorf("更新岗位状态失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("%w: 岗位状态已变化，请刷新后重试", ErrConflict)
		}
		if err := appendAuditEvent(tx, orgID, userID, &job.ID, nil, "job_status_changed", map[string]any{
			"from": input.ExpectedStatus,
			"to":   input.Status,
		}); err != nil {
			return err
		}
		job.Status = input.Status
		return nil
	})
	return job, err
}

func (s *RecruitmentService) ListWorkspace(ctx context.Context, orgID uint, query request.WorkspaceQuery) (pluginresponse.Workspace, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.Workspace{}, err
	}
	if orgID == 0 {
		return pluginresponse.Workspace{}, fmt.Errorf("%w: 组织身份无效", ErrInvalid)
	}
	var jobs []model.JobOpening
	jobQuery := db.WithContext(ctx).Where("org_id = ?", orgID).Order("updated_at DESC")
	if query.JobID != 0 {
		jobQuery = jobQuery.Where("id = ?", query.JobID)
	}
	if err := jobQuery.Find(&jobs).Error; err != nil {
		return pluginresponse.Workspace{}, fmt.Errorf("读取岗位失败: %w", err)
	}
	result := pluginresponse.Workspace{
		Jobs:         make([]pluginresponse.JobSummary, 0, len(jobs)),
		Applications: make([]pluginresponse.ApplicationSummary, 0),
	}
	type funnelRow struct {
		JobID          uint
		Resumes        int64
		Pending        int64
		HRScheduled    int64
		HRPassed       int64
		BusinessPassed int64
		FinalEntered   int64
		Hired          int64
	}
	funnelRows := make([]funnelRow, 0)
	if err := db.WithContext(ctx).Table(model.Application{}.TableName()+" AS a").
		Select(`a.job_id,
			COUNT(DISTINCT a.id) AS resumes,
			COUNT(DISTINCT CASE WHEN a.stage <> ? THEN a.id END) AS pending,
			COUNT(DISTINCT CASE WHEN d.from_stage = ? AND d.type = ? THEN a.id END) AS hr_scheduled,
			COUNT(DISTINCT CASE WHEN d.from_stage = ? AND d.type = ? THEN a.id END) AS hr_passed,
			COUNT(DISTINCT CASE WHEN d.from_stage = ? AND d.type = ? THEN a.id END) AS business_passed,
			COUNT(DISTINCT CASE WHEN d.to_stage = ? AND d.type = ? THEN a.id END) AS final_entered,
			COUNT(DISTINCT CASE WHEN a.final_outcome = ? THEN a.id END) AS hired`,
			model.StageEnded,
			model.StageResumeScreening, model.DecisionAdvance,
			model.StageHRInterview, model.DecisionAdvance,
			model.StageBusinessInterview, model.DecisionAdvance,
			model.StageFinalInterview, model.DecisionAdvance,
			model.OutcomeOfferIntent,
		).
		Joins("LEFT JOIN "+model.Decision{}.TableName()+" d ON d.application_id = a.id AND d.org_id = a.org_id AND d.deleted_at IS NULL").
		Where("a.org_id = ? AND a.deleted_at IS NULL", orgID).
		Group("a.job_id").
		Scan(&funnelRows).Error; err != nil {
		return pluginresponse.Workspace{}, fmt.Errorf("统计岗位招聘漏斗失败: %w", err)
	}
	funnelByJob := make(map[uint]funnelRow, len(funnelRows))
	for _, row := range funnelRows {
		funnelByJob[row.JobID] = row
	}
	stageOwners := make([]model.JobStageOwner, 0)
	if err := db.WithContext(ctx).Where("org_id = ?", orgID).Order("job_id ASC, stage ASC").Find(&stageOwners).Error; err != nil {
		return pluginresponse.Workspace{}, fmt.Errorf("读取岗位阶段负责人失败: %w", err)
	}
	stageOwnersByJob := make(map[uint][]pluginresponse.StageOwnerSummary)
	for _, owner := range stageOwners {
		stageOwnersByJob[owner.JobID] = append(stageOwnersByJob[owner.JobID], pluginresponse.StageOwnerSummary{
			Stage: owner.Stage, UserID: owner.UserID, UserName: owner.UserName,
		})
	}
	for _, job := range jobs {
		funnel := funnelByJob[job.ID]
		owners := stageOwnersByJob[job.ID]
		if owners == nil {
			owners = make([]pluginresponse.StageOwnerSummary, 0)
		}
		var finalEntered *int64
		if job.HasFinalInterview {
			value := funnel.FinalEntered
			finalEntered = &value
		}
		result.Jobs = append(result.Jobs, pluginresponse.JobSummary{
			ID: job.ID, Code: job.Code, Title: job.Title, Department: job.Department,
			HiringManager: job.HiringManager, RecruiterName: job.RecruiterName,
			TargetHeadcount: job.TargetHeadcount, Status: job.Status,
			ApplicationCount: funnel.Resumes, PendingTaskCount: funnel.Pending,
			Funnel: pluginresponse.FunnelSummary{
				Resumes: funnel.Resumes, HRScheduled: funnel.HRScheduled,
				HRPassed: funnel.HRPassed, BusinessEntered: funnel.HRPassed,
				BusinessPassed: funnel.BusinessPassed, FinalEntered: finalEntered,
				Hired: funnel.Hired,
			},
			StageOwners: owners,
		})
	}

	type applicationRow struct {
		ID            uint
		JobID         uint
		JobTitle      string
		CandidateID   uint
		CandidateName string
		CurrentTitle  string
		Stage         model.ApplicationStage
		FinalOutcome  model.FinalOutcome
		OwnerName     string
		DueAt         *time.Time
		UpdatedAt     time.Time
	}
	var rows []applicationRow
	appQuery := db.WithContext(ctx).Table(model.Application{}.TableName()+" AS a").
		Select("a.id, a.job_id, j.title AS job_title, a.candidate_id, c.name AS candidate_name, c.current_title, a.stage, a.final_outcome, a.owner_name, a.due_at, a.updated_at").
		Joins("JOIN "+model.JobOpening{}.TableName()+" j ON j.id = a.job_id AND j.org_id = a.org_id").
		Joins("JOIN "+model.Candidate{}.TableName()+" c ON c.id = a.candidate_id AND c.org_id = a.org_id").
		Where("a.org_id = ? AND a.stage <> ?", orgID, model.StageEnded)
	if query.JobID != 0 {
		appQuery = appQuery.Where("a.job_id = ?", query.JobID)
	}
	if err := appQuery.Order("CASE WHEN a.due_at IS NULL THEN 1 ELSE 0 END, a.due_at ASC, a.updated_at DESC").Scan(&rows).Error; err != nil {
		return pluginresponse.Workspace{}, fmt.Errorf("读取候选人任务失败: %w", err)
	}
	for _, row := range rows {
		result.Applications = append(result.Applications, pluginresponse.ApplicationSummary{
			ID: row.ID, JobID: row.JobID, JobTitle: row.JobTitle,
			CandidateID: row.CandidateID, CandidateName: row.CandidateName,
			CurrentTitle: row.CurrentTitle, Stage: row.Stage, FinalOutcome: row.FinalOutcome,
			OwnerName: row.OwnerName, DueAt: row.DueAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return result, nil
}

func (s *RecruitmentService) GetCandidateTask(ctx context.Context, orgID, applicationID uint) (pluginresponse.CandidateTask, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.CandidateTask{}, err
	}
	if orgID == 0 || applicationID == 0 {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 应聘记录或组织身份无效", ErrInvalid)
	}
	var application model.Application
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", applicationID, orgID).First(&application).Error; err != nil {
		return pluginresponse.CandidateTask{}, recordLookupError("候选人任务", err)
	}
	var candidate model.Candidate
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", application.CandidateID, orgID).First(&candidate).Error; err != nil {
		return pluginresponse.CandidateTask{}, recordLookupError("候选人", err)
	}
	var job model.JobOpening
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", application.JobID, orgID).First(&job).Error; err != nil {
		return pluginresponse.CandidateTask{}, recordLookupError("岗位", err)
	}
	var criteria []model.HiringCriterion
	if err := db.WithContext(ctx).Where("org_id = ? AND criteria_version_id = ?", orgID, application.CriteriaVersionID).Order("sort ASC, id ASC").Find(&criteria).Error; err != nil {
		return pluginresponse.CandidateTask{}, fmt.Errorf("读取岗位标准失败: %w", err)
	}
	var evidence []model.CriterionEvidence
	if err := db.WithContext(ctx).Where("org_id = ? AND application_id = ?", orgID, applicationID).Find(&evidence).Error; err != nil {
		return pluginresponse.CandidateTask{}, fmt.Errorf("读取判断证据失败: %w", err)
	}
	evidenceByCriterion := make(map[uint]model.CriterionEvidence, len(evidence))
	for _, item := range evidence {
		evidenceByCriterion[item.CriterionID] = item
	}
	assessments := make([]pluginresponse.CriterionAssessment, 0, len(criteria))
	for _, criterion := range criteria {
		assessment := pluginresponse.CriterionAssessment{Criterion: criterion, Status: model.EvidenceUnknown}
		if item, ok := evidenceByCriterion[criterion.ID]; ok {
			copy := item
			assessment.Evidence = &copy
			assessment.Status = item.Status
		}
		assessments = append(assessments, assessment)
	}
	var assets []model.ContextAsset
	if err := db.WithContext(ctx).Where("org_id = ? AND application_id = ?", orgID, applicationID).Order("created_at DESC").Find(&assets).Error; err != nil {
		return pluginresponse.CandidateTask{}, fmt.Errorf("读取支持材料失败: %w", err)
	}
	var decisions []model.Decision
	if err := db.WithContext(ctx).Where("org_id = ? AND application_id = ?", orgID, applicationID).Order("created_at DESC").Find(&decisions).Error; err != nil {
		return pluginresponse.CandidateTask{}, fmt.Errorf("读取招聘决定失败: %w", err)
	}
	var events []model.AuditEvent
	if err := db.WithContext(ctx).Where("org_id = ? AND application_id = ?", orgID, applicationID).Order("created_at DESC").Find(&events).Error; err != nil {
		return pluginresponse.CandidateTask{}, fmt.Errorf("读取过程记录失败: %w", err)
	}
	return pluginresponse.CandidateTask{
		Application: application, Candidate: candidate, Job: job,
		Criteria: assessments, Assets: assets, Decisions: decisions, Events: events,
		Question: TaskQuestion(application.Stage, job.HasFinalInterview),
	}, nil
}

func (s *RecruitmentService) SubmitDecision(ctx context.Context, orgID, userID uint, input request.SubmitDecisionRequest) (pluginresponse.CandidateTask, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.CandidateTask{}, err
	}
	input.Reason = strings.TrimSpace(input.Reason)
	input.NextOwnerName = strings.TrimSpace(input.NextOwnerName)
	if orgID == 0 || userID == 0 || input.ApplicationID == 0 || input.ExpectedStage == "" || input.Reason == "" {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 决定、理由和当前阶段不能为空", ErrInvalid)
	}
	if len([]rune(input.Reason)) > 4000 {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 决定理由不能超过 4000 字", ErrInvalid)
	}

	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var application model.Application
		if err := tx.Where("id = ? AND org_id = ?", input.ApplicationID, orgID).First(&application).Error; err != nil {
			return recordLookupError("候选人任务", err)
		}
		if application.Stage != input.ExpectedStage {
			return fmt.Errorf("%w: 当前阶段已从 %s 变为 %s，请刷新后再决定", ErrConflict, input.ExpectedStage, application.Stage)
		}
		var job model.JobOpening
		if err := tx.Where("id = ? AND org_id = ?", application.JobID, orgID).First(&job).Error; err != nil {
			return recordLookupError("岗位", err)
		}
		nextStage, outcome, err := NextStage(application.Stage, input.Decision, job.HasFinalInterview)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		nextOwnerID := application.OwnerID
		nextOwnerName := application.OwnerName
		nextDueAt := application.DueAt
		if input.NextOwnerID != 0 {
			nextOwnerID = input.NextOwnerID
		}
		if input.NextOwnerName != "" {
			nextOwnerName = input.NextOwnerName
		}
		if input.NextDueAt != nil {
			nextDueAt = input.NextDueAt
		}
		if nextStage == model.StageEnded {
			nextDueAt = nil
		}
		result := tx.Model(&model.Application{}).
			Where("id = ? AND org_id = ? AND stage = ? AND version = ?", application.ID, orgID, input.ExpectedStage, application.Version).
			Updates(map[string]any{
				"stage": nextStage, "final_outcome": outcome,
				"owner_id": nextOwnerID, "owner_name": nextOwnerName,
				"due_at": nextDueAt, "version": gorm.Expr("version + 1"),
			})
		if result.Error != nil {
			return fmt.Errorf("更新候选人任务失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("%w: 候选人任务已更新，请刷新", ErrConflict)
		}
		decision := model.Decision{
			OrgID: orgID, ApplicationID: application.ID,
			FromStage: application.Stage, ToStage: nextStage, Type: input.Decision,
			Reason: input.Reason, DecidedBy: userID, NextOwnerID: nextOwnerID,
			NextOwnerName: nextOwnerName, NextDueAt: nextDueAt,
		}
		if err := tx.Create(&decision).Error; err != nil {
			return fmt.Errorf("保存招聘决定失败: %w", err)
		}
		return appendAuditEvent(tx, orgID, userID, &application.JobID, &application.ID, "decision_submitted", map[string]any{
			"decision": input.Decision, "fromStage": application.Stage, "toStage": nextStage,
			"decisionId": decision.ID,
		})
	})
	if err != nil {
		return pluginresponse.CandidateTask{}, err
	}
	return s.GetCandidateTask(ctx, orgID, input.ApplicationID)
}

func (s *RecruitmentService) SaveCriterionEvidence(ctx context.Context, orgID, userID uint, input request.SaveCriterionEvidenceRequest) (pluginresponse.CandidateTask, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.CandidateTask{}, err
	}
	input.EvidenceText = strings.TrimSpace(input.EvidenceText)
	input.SourceLabel = strings.TrimSpace(input.SourceLabel)
	if orgID == 0 || userID == 0 || input.ApplicationID == 0 || input.CriterionID == 0 {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 候选人任务、标准和当前身份不能为空", ErrInvalid)
	}
	if input.Status != model.EvidenceVerified && input.Status != model.EvidenceUnknown && input.Status != model.EvidenceMismatch {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 证据结论无效", ErrInvalid)
	}
	if input.Status != model.EvidenceUnknown && input.EvidenceText == "" {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 已验证或不符合时必须填写事实证据", ErrInvalid)
	}
	if len([]rune(input.EvidenceText)) > 10000 || len([]rune(input.SourceLabel)) > 255 {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 证据或来源说明过长", ErrInvalid)
	}
	if (input.TimecodeStart != nil && *input.TimecodeStart < 0) ||
		(input.TimecodeEnd != nil && *input.TimecodeEnd < 0) {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 时间码不能为负数", ErrInvalid)
	}
	if input.TimecodeStart != nil && input.TimecodeEnd != nil && *input.TimecodeEnd < *input.TimecodeStart {
		return pluginresponse.CandidateTask{}, fmt.Errorf("%w: 结束时间码不能早于开始时间码", ErrInvalid)
	}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var application model.Application
		if err := tx.Where("id = ? AND org_id = ?", input.ApplicationID, orgID).First(&application).Error; err != nil {
			return recordLookupError("候选人任务", err)
		}
		if application.Stage == model.StageEnded {
			return fmt.Errorf("%w: 已结束的应聘不能修改判断证据", ErrConflict)
		}
		var criterion model.HiringCriterion
		if err := tx.Where("id = ? AND org_id = ? AND criteria_version_id = ?", input.CriterionID, orgID, application.CriteriaVersionID).First(&criterion).Error; err != nil {
			return recordLookupError("岗位标准", err)
		}
		var evidence model.CriterionEvidence
		lookup := tx.Where("org_id = ? AND application_id = ? AND criterion_id = ?", orgID, application.ID, criterion.ID).First(&evidence)
		if lookup.Error != nil && !errors.Is(lookup.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("读取已有证据失败: %w", lookup.Error)
		}
		if errors.Is(lookup.Error, gorm.ErrRecordNotFound) {
			evidence = model.CriterionEvidence{OrgID: orgID, ApplicationID: application.ID, CriterionID: criterion.ID}
		}
		evidence.Status = input.Status
		evidence.EvidenceText = input.EvidenceText
		evidence.SourceLabel = input.SourceLabel
		evidence.TimecodeStart = input.TimecodeStart
		evidence.TimecodeEnd = input.TimecodeEnd
		evidence.GeneratedByAI = false
		if err := tx.Save(&evidence).Error; err != nil {
			return fmt.Errorf("保存岗位标准证据失败: %w", err)
		}
		return appendAuditEvent(tx, orgID, userID, &application.JobID, &application.ID, "criterion_evidence_saved", map[string]any{
			"criterionId": criterion.ID, "status": input.Status, "evidenceId": evidence.ID,
		})
	})
	if err != nil {
		return pluginresponse.CandidateTask{}, err
	}
	return s.GetCandidateTask(ctx, orgID, input.ApplicationID)
}

const maxContextAssetSize int64 = 200 * 1024 * 1024

var contextAssetExtensions = map[model.ContextAssetType]map[string]struct{}{
	model.AssetResume:    {".pdf": {}, ".doc": {}, ".docx": {}},
	model.AssetRecording: {".mp3": {}, ".mp4": {}, ".mpeg": {}, ".mpga": {}, ".m4a": {}, ".wav": {}, ".webm": {}},
	model.AssetReplay:    {".mp4": {}, ".mov": {}, ".webm": {}},
	model.AssetOther: {
		".pdf": {}, ".doc": {}, ".docx": {}, ".mp3": {}, ".m4a": {}, ".wav": {},
		".mp4": {}, ".mov": {}, ".webm": {},
	},
}

func (s *RecruitmentService) UploadContextAsset(ctx context.Context, orgID, userID uint, input request.UploadContextRequest, file *multipart.FileHeader) (model.ContextAsset, error) {
	db, err := s.database()
	if err != nil {
		return model.ContextAsset{}, err
	}
	if orgID == 0 || userID == 0 || input.ApplicationID == 0 || file == nil {
		return model.ContextAsset{}, fmt.Errorf("%w: 应聘记录、文件和当前身份不能为空", ErrInvalid)
	}
	if !input.Authorized {
		return model.ContextAsset{}, fmt.Errorf("%w: 必须确认已获得招聘使用授权", ErrInvalid)
	}
	if file.Size <= 0 || file.Size > maxContextAssetSize {
		return model.ContextAsset{}, fmt.Errorf("%w: 文件为空或超过 200MB", ErrInvalid)
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed, ok := contextAssetExtensions[input.Type]
	if !ok {
		return model.ContextAsset{}, fmt.Errorf("%w: 材料类型无效", ErrInvalid)
	}
	if _, ok := allowed[ext]; !ok {
		return model.ContextAsset{}, fmt.Errorf("%w: 当前材料类型不支持 %s 文件", ErrInvalid, ext)
	}
	mimeType := strings.ToLower(strings.TrimSpace(file.Header.Get("Content-Type")))
	if !validContextMIME(input.Type, mimeType) {
		return model.ContextAsset{}, fmt.Errorf("%w: 文件 MIME 类型 %s 与材料类型不匹配", ErrInvalid, mimeType)
	}
	var application model.Application
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", input.ApplicationID, orgID).First(&application).Error; err != nil {
		return model.ContextAsset{}, recordLookupError("候选人任务", err)
	}
	if application.Stage == model.StageEnded {
		return model.ContextAsset{}, fmt.Errorf("%w: 已结束的应聘不能再新增材料", ErrConflict)
	}
	if s.store == nil {
		s.store = newPrivateContextStore()
	}
	fileURL, storageKey, err := s.store.UploadFile(file, fmt.Sprintf("recruitment/%d/%d", orgID, input.ApplicationID))
	if err != nil {
		return model.ContextAsset{}, fmt.Errorf("上传招聘材料失败: %w", err)
	}
	asset := model.ContextAsset{
		OrgID: orgID, ApplicationID: input.ApplicationID, UploadedBy: userID,
		Type: input.Type, Name: strings.TrimSpace(filepath.Base(file.Filename)),
		MIMEType: mimeType, FileSize: file.Size, FileURL: fileURL, StorageKey: storageKey,
		Round: strings.TrimSpace(input.Round), Stage: application.Stage,
		Authorized: true, ProcessingStatus: "original_ready",
	}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&asset).Error; err != nil {
			return fmt.Errorf("登记招聘材料失败: %w", err)
		}
		return appendAuditEvent(tx, orgID, userID, &application.JobID, &application.ID, "context_asset_uploaded", map[string]any{
			"assetId": asset.ID, "type": asset.Type, "round": asset.Round,
		})
	})
	if err != nil {
		if cleanupErr := s.store.DeleteFile(storageKey); cleanupErr != nil {
			return model.ContextAsset{}, fmt.Errorf("%w；同时清理已上传文件失败: %v", err, cleanupErr)
		}
		return model.ContextAsset{}, err
	}
	return asset, nil
}

func (s *RecruitmentService) OpenContextAsset(ctx context.Context, orgID, assetID uint) (model.ContextAsset, *os.File, error) {
	db, err := s.database()
	if err != nil {
		return model.ContextAsset{}, nil, err
	}
	if orgID == 0 || assetID == 0 {
		return model.ContextAsset{}, nil, fmt.Errorf("%w: 材料或组织身份无效", ErrInvalid)
	}
	var asset model.ContextAsset
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", assetID, orgID).First(&asset).Error; err != nil {
		return model.ContextAsset{}, nil, recordLookupError("候选人材料", err)
	}
	if s.store == nil {
		s.store = newPrivateContextStore()
	}
	file, err := s.store.OpenFile(asset.StorageKey)
	if err != nil {
		return model.ContextAsset{}, nil, fmt.Errorf("读取招聘材料失败: %w", err)
	}
	return asset, file, nil
}

func validContextMIME(assetType model.ContextAssetType, mimeType string) bool {
	if mimeType == "" || mimeType == "application/octet-stream" {
		return true
	}
	switch assetType {
	case model.AssetResume:
		return mimeType == "application/pdf" || mimeType == "application/msword" ||
			mimeType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case model.AssetRecording:
		return strings.HasPrefix(mimeType, "audio/") || strings.HasPrefix(mimeType, "video/")
	case model.AssetReplay:
		return strings.HasPrefix(mimeType, "video/")
	case model.AssetOther:
		return strings.HasPrefix(mimeType, "audio/") || strings.HasPrefix(mimeType, "video/") ||
			strings.HasPrefix(mimeType, "application/")
	default:
		return false
	}
}

func validCriterionType(value model.CriterionType) bool {
	switch value {
	case model.CriterionRequired, model.CriterionPreferred, model.CriterionTrainable, model.CriterionDisqualifier:
		return true
	default:
		return false
	}
}

func recordLookupError(label string, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: %s不存在或无权访问", ErrNotFound, label)
	}
	return fmt.Errorf("读取%s失败: %w", label, err)
}

func appendAuditEvent(tx *gorm.DB, orgID, actorID uint, jobID, applicationID *uint, eventType string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化审计事件失败: %w", err)
	}
	event := model.AuditEvent{
		OrgID: orgID, ApplicationID: applicationID, JobID: jobID,
		ActorID: actorID, EventType: eventType, Payload: datatypes.JSON(raw),
	}
	if err := tx.Create(&event).Error; err != nil {
		return fmt.Errorf("写入审计事件失败: %w", err)
	}
	return nil
}
