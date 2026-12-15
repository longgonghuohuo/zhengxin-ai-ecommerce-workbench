package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

type PromptScene string

const (
	PromptSceneClarificationPrefill PromptScene = "clarification_prefill"
	PromptSceneJobClarification     PromptScene = "job_clarification"
	PromptSceneJobCardGeneration    PromptScene = "job_card_generation"
	PromptSceneResumeScreening      PromptScene = "resume_screening"
	PromptSceneInterviewAssessment  PromptScene = "interview_assessment"
)

type ClarificationPhase string

const (
	ClarificationPhaseIntake   ClarificationPhase = "intake"
	ClarificationPhaseJD       ClarificationPhase = "jd"
	ClarificationPhaseCriteria ClarificationPhase = "criteria"
	ClarificationPhaseReady    ClarificationPhase = "ready"
)

type ResumeIntakeStatus string

const (
	ResumeIntakeUploaded   ResumeIntakeStatus = "uploaded"
	ResumeIntakeProcessing ResumeIntakeStatus = "processing"
	ResumeIntakeReady      ResumeIntakeStatus = "ready"
	ResumeIntakeFailed     ResumeIntakeStatus = "failed"
	ResumeIntakeConfirmed  ResumeIntakeStatus = "confirmed"
)

type AssessmentStatus string

const (
	AssessmentSubmitted AssessmentStatus = "submitted"
)

// RecruitmentPromptVersion 招聘 AI 提示词的不可变版本。
type RecruitmentPromptVersion struct {
	global.GVA_MODEL
	OrgID     uint        `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_recruitment_prompt_version;comment:公司组织ID，0为系统默认"`
	Scene     PromptScene `json:"scene" gorm:"column:scene;size:48;not null;index;uniqueIndex:idx_recruitment_prompt_version;comment:提示词场景"`
	Version   int         `json:"version" gorm:"column:version;not null;uniqueIndex:idx_recruitment_prompt_version;comment:版本号"`
	Content   string      `json:"content" gorm:"column:content;type:text;not null;comment:提示词正文"`
	CreatedBy uint        `json:"createdBy" gorm:"column:created_by;not null;index;comment:创建人"`
	Active    bool        `json:"active" gorm:"column:active;not null;default:false;index;comment:当前生效版本"`
}

func (RecruitmentPromptVersion) TableName() string { return "recruitment_prompt_versions" }

// JobClarificationSession 保存岗位澄清草稿及可回读的结构化产物。
type JobClarificationSession struct {
	global.GVA_MODEL
	OrgID           uint               `json:"orgId" gorm:"column:org_id;not null;index;comment:公司组织ID"`
	JobID           *uint              `json:"jobId" gorm:"column:job_id;index;comment:关联岗位ID"`
	CreatedBy       uint               `json:"createdBy" gorm:"column:created_by;not null;index;comment:创建人"`
	Phase           ClarificationPhase `json:"phase" gorm:"column:phase;size:24;not null;default:intake;index;comment:澄清阶段"`
	Title           string             `json:"title" gorm:"column:title;size:128;comment:岗位标题草稿"`
	Department      string             `json:"department" gorm:"column:department;size:128;comment:部门草稿"`
	RawJD           string             `json:"rawJd" gorm:"column:raw_jd;type:text;comment:JD草稿"`
	CriteriaDraft   datatypes.JSON     `json:"criteriaDraft" gorm:"column:criteria_draft;type:json;comment:标准草稿JSON"`
	PromptVersionID *uint              `json:"promptVersionId" gorm:"column:prompt_version_id;index;comment:最近使用的提示词版本"`
}

func (JobClarificationSession) TableName() string { return "recruitment_job_clarification_sessions" }

// JobClarificationTurn 保存一次用户或 AI 对话，原始消息追加写入不覆盖。
type JobClarificationTurn struct {
	global.GVA_MODEL
	OrgID           uint           `json:"orgId" gorm:"column:org_id;not null;index;comment:公司组织ID"`
	SessionID       uint           `json:"sessionId" gorm:"column:session_id;not null;index;comment:澄清会话ID"`
	Role            string         `json:"role" gorm:"column:role;size:16;not null;comment:user或assistant"`
	Content         string         `json:"content" gorm:"column:content;type:text;not null;comment:对话原文"`
	StructuredDraft datatypes.JSON `json:"structuredDraft" gorm:"column:structured_draft;type:json;comment:本轮结构化产物"`
	PromptVersionID *uint          `json:"promptVersionId" gorm:"column:prompt_version_id;index;comment:提示词版本"`
	ModelName       string         `json:"modelName" gorm:"column:model_name;size:160;comment:实际模型名"`
}

func (JobClarificationTurn) TableName() string { return "recruitment_job_clarification_turns" }

// JobStageOwner 是岗位每个招聘阶段的组织负责人配置。
type JobStageOwner struct {
	global.GVA_MODEL
	OrgID    uint             `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_recruitment_job_stage_owner;comment:公司组织ID"`
	JobID    uint             `json:"jobId" gorm:"column:job_id;not null;index;uniqueIndex:idx_recruitment_job_stage_owner;comment:岗位ID"`
	Stage    ApplicationStage `json:"stage" gorm:"column:stage;size:32;not null;uniqueIndex:idx_recruitment_job_stage_owner;comment:招聘阶段"`
	UserID   uint             `json:"userId" gorm:"column:user_id;not null;index;comment:组织用户ID"`
	UserName string           `json:"userName" gorm:"column:user_name;size:128;not null;comment:当时姓名快照"`
}

func (JobStageOwner) TableName() string { return "recruitment_job_stage_owners" }

// StageAssessment 保存候选人某阶段一次正式评价。
type StageAssessment struct {
	global.GVA_MODEL
	OrgID              uint             `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_recruitment_stage_assessment;comment:公司组织ID"`
	ApplicationID      uint             `json:"applicationId" gorm:"column:application_id;not null;index;uniqueIndex:idx_recruitment_stage_assessment;comment:应聘ID"`
	Stage              ApplicationStage `json:"stage" gorm:"column:stage;size:32;not null;uniqueIndex:idx_recruitment_stage_assessment;comment:评价阶段"`
	ApplicationVersion int              `json:"applicationVersion" gorm:"column:application_version;not null;uniqueIndex:idx_recruitment_stage_assessment;comment:提交时应聘任务版本"`
	CriteriaVersionID  uint             `json:"criteriaVersionId" gorm:"column:criteria_version_id;not null;index;comment:岗位标准版本"`
	EvaluatorID        uint             `json:"evaluatorId" gorm:"column:evaluator_id;not null;index;comment:评价人"`
	EvaluatorName      string           `json:"evaluatorName" gorm:"column:evaluator_name;size:128;not null;default:'';comment:评价人姓名快照"`
	OverallNote        string           `json:"overallNote" gorm:"column:overall_note;type:text;not null;comment:本轮综合评价"`
	TotalScore         float64          `json:"totalScore" gorm:"column:total_score;type:numeric(5,2);not null;comment:按权重计算的总分"`
	Decision           DecisionType     `json:"decision" gorm:"column:decision;size:32;not null;default:'';comment:本轮人工决定"`
	ToStage            ApplicationStage `json:"toStage" gorm:"column:to_stage;size:32;not null;default:'';comment:本轮决定后阶段"`
	Status             AssessmentStatus `json:"status" gorm:"column:status;size:24;not null;index;comment:评价状态"`
	SubmittedAt        time.Time        `json:"submittedAt" gorm:"column:submitted_at;not null;comment:提交时间"`
	Scores             []CriterionScore `json:"scores" gorm:"foreignKey:AssessmentID"`
	ScoreCount         int              `json:"scoreCount" gorm:"-"`
}

func (StageAssessment) TableName() string { return "recruitment_stage_assessments" }

// CriterionScore 保存逐项分数与人工说明。
type CriterionScore struct {
	global.GVA_MODEL
	OrgID        uint   `json:"orgId" gorm:"column:org_id;not null;index;comment:公司组织ID"`
	AssessmentID uint   `json:"assessmentId" gorm:"column:assessment_id;not null;index;uniqueIndex:idx_recruitment_criterion_score;comment:阶段评价ID"`
	CriterionID  uint   `json:"criterionId" gorm:"column:criterion_id;not null;index;uniqueIndex:idx_recruitment_criterion_score;comment:评分标准ID"`
	Score        int    `json:"score" gorm:"column:score;not null;comment:1到5分"`
	Note         string `json:"note" gorm:"column:note;type:text;not null;comment:评分说明"`
}

func (CriterionScore) TableName() string { return "recruitment_criterion_scores" }

// AIStageAssessment 保存一次独立的 AI 面试评价。它与人工 StageAssessment 分表存储，
// 避免 AI 分数、理由或结论覆盖面试官的正式记录。
type AIStageAssessment struct {
	global.GVA_MODEL
	OrgID              uint             `json:"orgId" gorm:"column:org_id;not null;index;comment:公司组织ID"`
	ApplicationID      uint             `json:"applicationId" gorm:"column:application_id;not null;index;comment:应聘ID"`
	Stage              ApplicationStage `json:"stage" gorm:"column:stage;size:32;not null;index;comment:评价阶段"`
	ApplicationVersion int              `json:"applicationVersion" gorm:"column:application_version;not null;index;comment:生成时应聘任务版本"`
	CriteriaVersionID  uint             `json:"criteriaVersionId" gorm:"column:criteria_version_id;not null;index;comment:岗位标准版本"`
	GeneratedBy        uint             `json:"generatedBy" gorm:"column:generated_by;not null;index;comment:发起AI评价的用户"`
	ModelID            uint             `json:"modelId" gorm:"column:model_id;not null;index;comment:模型ID"`
	ModelName          string           `json:"modelName" gorm:"column:model_name;size:160;not null;comment:模型名快照"`
	PromptVersionID    uint             `json:"promptVersionId" gorm:"column:prompt_version_id;not null;index;comment:提示词版本ID"`
	PromptVersion      int              `json:"promptVersion" gorm:"column:prompt_version;not null;comment:提示词版本号快照"`
	Summary            string           `json:"summary" gorm:"column:summary;type:text;not null;comment:AI综合评价"`
	TotalScore         float64          `json:"totalScore" gorm:"column:total_score;type:numeric(5,2);not null;comment:AI建议总分"`
	SuggestedDecision  DecisionType     `json:"suggestedDecision" gorm:"column:suggested_decision;size:32;not null;comment:AI建议结论"`
	CriterionScores    datatypes.JSON   `json:"criterionScores" gorm:"column:criterion_scores;type:json;not null;comment:AI分项评分JSON"`
	FollowUpQuestions  datatypes.JSON   `json:"followUpQuestions" gorm:"column:follow_up_questions;type:json;not null;comment:AI建议追问JSON"`
	GeneratedAt        time.Time        `json:"generatedAt" gorm:"column:generated_at;not null;index;comment:生成时间"`
}

func (AIStageAssessment) TableName() string { return "recruitment_ai_stage_assessments" }

// ResumeIntake 在候选人正式创建前保存简历原件、解析与 AI 建议。
type ResumeIntake struct {
	global.GVA_MODEL
	OrgID                  uint               `json:"orgId" gorm:"column:org_id;not null;index;comment:公司组织ID"`
	JobID                  uint               `json:"jobId" gorm:"column:job_id;not null;index;comment:岗位ID"`
	UploadedBy             uint               `json:"uploadedBy" gorm:"column:uploaded_by;not null;index;comment:上传人"`
	Name                   string             `json:"name" gorm:"column:name;size:255;not null;comment:原文件名"`
	MIMEType               string             `json:"mimeType" gorm:"column:mime_type;size:128;not null;comment:MIME类型"`
	FileSize               int64              `json:"fileSize" gorm:"column:file_size;not null;comment:文件字节数"`
	StorageKey             string             `json:"-" gorm:"column:storage_key;size:1000;not null;comment:私有存储键"`
	Authorized             bool               `json:"authorized" gorm:"column:authorized;not null;default:false;comment:招聘使用授权"`
	ParseAuthorized        bool               `json:"parseAuthorized" gorm:"column:parse_authorized;not null;default:false;comment:文档解析授权"`
	ParseAuthorizedAt      *time.Time         `json:"parseAuthorizedAt" gorm:"column:parse_authorized_at;comment:文档解析授权时间"`
	Status                 ResumeIntakeStatus `json:"status" gorm:"column:status;size:24;not null;index;comment:导入处理状态"`
	CandidateName          string             `json:"candidateName" gorm:"column:candidate_name;size:128;comment:识别或人工确认姓名"`
	CurrentCompany         string             `json:"currentCompany" gorm:"column:current_company;size:160;comment:当前公司"`
	CurrentTitle           string             `json:"currentTitle" gorm:"column:current_title;size:160;comment:当前职位"`
	ParsedText             string             `json:"parsedText" gorm:"column:parsed_text;type:text;comment:解析文字"`
	AISummary              string             `json:"aiSummary" gorm:"column:ai_summary;type:text;comment:AI初筛摘要"`
	AIOverallScore         *float64           `json:"aiOverallScore" gorm:"column:ai_overall_score;type:numeric(5,2);comment:AI建议总分"`
	AICriterionScores      datatypes.JSON     `json:"aiCriterionScores" gorm:"column:ai_criterion_scores;type:json;comment:AI分项建议JSON"`
	Greeting               string             `json:"greeting" gorm:"column:greeting;type:text;comment:招呼话术草稿"`
	ProviderType           string             `json:"providerType" gorm:"column:provider_type;size:64;comment:文档解析服务类型"`
	ModelName              string             `json:"modelName" gorm:"column:model_name;size:160;comment:AI模型名"`
	AIModelID              *uint              `json:"aiModelId" gorm:"column:ai_model_id;index;comment:用于简历初筛的模型ID"`
	PromptVersionID        *uint              `json:"promptVersionId" gorm:"column:prompt_version_id;index;comment:提示词版本"`
	ErrorMessage           string             `json:"errorMessage" gorm:"column:error_message;size:1000;comment:可展示失败摘要"`
	ConfirmedApplicationID *uint              `json:"confirmedApplicationId" gorm:"column:confirmed_application_id;index;comment:确认后应聘ID"`
}

func (ResumeIntake) TableName() string { return "recruitment_resume_intakes" }
