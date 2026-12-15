package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	"gorm.io/gorm"
)

func newRecruitmentTestService(t *testing.T) (*RecruitmentService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	var nextID uint64
	if err := db.Callback().Create().Before("gorm:create").Register("recruitment-test:assign-id", func(tx *gorm.DB) {
		field := tx.Statement.Schema.LookUpField("ID")
		if field == nil {
			return
		}
		_, zero := field.ValueOf(tx.Statement.Context, tx.Statement.ReflectValue)
		if !zero {
			return
		}
		tx.Statement.SetColumn("ID", uint(atomic.AddUint64(&nextID, 1)))
	}); err != nil {
		t.Fatalf("register test ID callback: %v", err)
	}
	if err := db.AutoMigrate(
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
		t.Fatalf("migrate: %v", err)
	}
	return NewRecruitmentService(db), db
}

func TestCreateJobAndApplicationFreezeCriteriaVersion(t *testing.T) {
	svc, db := newRecruitmentTestService(t)
	ctx := context.Background()

	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "产品经理", RawJD: "负责招聘产品规划", HiringManager: "吴总",
		TargetHeadcount: 1,
		Criteria: []request.CriterionInput{
			{Type: model.CriterionRequired, Label: "有复杂项目经验", VerificationQuestion: "请讲一个端到端项目"},
			{Type: model.CriterionPreferred, Label: "有 AI 产品经验"},
		},
	})
	if err != nil {
		t.Fatalf("CreateJob() error: %v", err)
	}
	if job.CurrentCriteriaID == 0 {
		t.Fatal("CreateJob() did not freeze criteria v1")
	}

	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{
		JobID: job.ID, CandidateName: "张三", CurrentTitle: "高级产品经理",
		OwnerID: 101, OwnerName: "招聘 HR",
	})
	if err != nil {
		t.Fatalf("CreateApplication() error: %v", err)
	}
	if task.Application.CriteriaVersionID != job.CurrentCriteriaID {
		t.Fatalf("application criteria = %d, want %d", task.Application.CriteriaVersionID, job.CurrentCriteriaID)
	}
	if len(task.Criteria) != 2 {
		t.Fatalf("task criteria count = %d, want 2", len(task.Criteria))
	}
	for _, criterion := range task.Criteria {
		if criterion.Status != model.EvidenceUnknown {
			t.Fatalf("new criterion status = %q, want unknown", criterion.Status)
		}
	}

	var eventCount int64
	if err := db.Model(&model.AuditEvent{}).Where("application_id = ?", task.Application.ID).Count(&eventCount).Error; err != nil {
		t.Fatalf("count audit events: %v", err)
	}
	if eventCount != 1 {
		t.Fatalf("application audit event count = %d, want 1", eventCount)
	}
}

func TestGetCandidateTaskIsTenantScoped(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "招聘 HR", RawJD: "负责招聘", Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "招聘经验"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{JobID: job.ID, CandidateName: "李四", OwnerID: 101})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.GetCandidateTask(ctx, 11, task.Application.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant GetCandidateTask() error = %v, want ErrNotFound", err)
	}
}

func TestSubmitDecisionIsAtomicAndRejectsStaleStage(t *testing.T) {
	svc, db := newRecruitmentTestService(t)
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "运营", RawJD: "负责业务运营", Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "数据分析"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{JobID: job.ID, CandidateName: "王五", OwnerID: 101})
	if err != nil {
		t.Fatal(err)
	}

	nextDue := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	updated, err := svc.SubmitDecision(ctx, 10, 101, request.SubmitDecisionRequest{
		ApplicationID: task.Application.ID,
		ExpectedStage: model.StageResumeScreening,
		Decision:      model.DecisionAdvance,
		Reason:        "简历证据满足必须项，进入 HR 一面",
		NextOwnerID:   102,
		NextOwnerName: "HRBP",
		NextDueAt:     &nextDue,
	})
	if err != nil {
		t.Fatalf("SubmitDecision() error: %v", err)
	}
	if updated.Application.Stage != model.StageHRInterview || updated.Application.OwnerID != 102 {
		t.Fatalf("updated application = stage %q owner %d", updated.Application.Stage, updated.Application.OwnerID)
	}

	_, err = svc.SubmitDecision(ctx, 10, 101, request.SubmitDecisionRequest{
		ApplicationID: task.Application.ID,
		ExpectedStage: model.StageResumeScreening,
		Decision:      model.DecisionAdvance,
		Reason:        "重复提交旧页面",
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("stale SubmitDecision() error = %v, want ErrConflict", err)
	}

	var decisionCount int64
	if err := db.Model(&model.Decision{}).Where("application_id = ?", task.Application.ID).Count(&decisionCount).Error; err != nil {
		t.Fatal(err)
	}
	if decisionCount != 1 {
		t.Fatalf("decision count = %d, want 1", decisionCount)
	}
}

func TestSaveCriterionEvidenceUpdatesOnlyBoundCriteria(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "产品经理", RawJD: "JD", Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "复杂项目"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{JobID: job.ID, CandidateName: "赵六"})
	if err != nil {
		t.Fatal(err)
	}
	criterionID := task.Criteria[0].Criterion.ID
	updated, err := svc.SaveCriterionEvidence(ctx, 10, 101, request.SaveCriterionEvidenceRequest{
		ApplicationID: task.Application.ID,
		CriterionID:   criterionID,
		Status:        model.EvidenceVerified,
		EvidenceText:  "独立负责过从 0 到 1 项目",
		SourceLabel:   "HR 一面记录",
	})
	if err != nil {
		t.Fatalf("SaveCriterionEvidence() error: %v", err)
	}
	if updated.Criteria[0].Evidence == nil || updated.Criteria[0].Evidence.GeneratedByAI {
		t.Fatalf("manual evidence not saved correctly: %#v", updated.Criteria[0])
	}

	if _, err := svc.SaveCriterionEvidence(ctx, 11, 201, request.SaveCriterionEvidenceRequest{
		ApplicationID: task.Application.ID,
		CriterionID:   criterionID,
		Status:        model.EvidenceMismatch,
		EvidenceText:  "cross tenant overwrite",
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant SaveCriterionEvidence() error = %v, want ErrNotFound", err)
	}
}
