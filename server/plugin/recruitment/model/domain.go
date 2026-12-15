package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

type JobStatus string

const (
	JobStatusDraft      JobStatus = "draft"
	JobStatusRecruiting JobStatus = "recruiting"
	JobStatusPaused     JobStatus = "paused"
	JobStatusClosed     JobStatus = "closed"
)

type CriterionType string

const (
	CriterionRequired     CriterionType = "required"
	CriterionPreferred    CriterionType = "preferred"
	CriterionTrainable    CriterionType = "trainable"
	CriterionDisqualifier CriterionType = "disqualifier"
)

type EvidenceStatus string

const (
	EvidenceVerified EvidenceStatus = "verified"
	EvidenceUnknown  EvidenceStatus = "unknown"
	EvidenceMismatch EvidenceStatus = "mismatch"
)

type ApplicationStage string

const (
	StageResumeScreening   ApplicationStage = "resume_screening"
	StageHRInterview       ApplicationStage = "hr_interview"
	StageBusinessInterview ApplicationStage = "business_interview"
	StageFinalInterview    ApplicationStage = "final_interview"
	StageFinalDecision     ApplicationStage = "final_decision"
	StageEnded             ApplicationStage = "ended"
)

type DecisionType string

const (
	DecisionAdvance           DecisionType = "advance"
	DecisionHold              DecisionType = "hold"
	DecisionReject            DecisionType = "reject"
	DecisionNoShow            DecisionType = "no_show"
	DecisionCandidateWithdrew DecisionType = "candidate_withdrew"
	DecisionOfferIntent       DecisionType = "offer_intent"
	DecisionTerminate         DecisionType = "terminate"
)

type FinalOutcome string

const (
	OutcomeRejected          FinalOutcome = "rejected"
	OutcomeNoShow            FinalOutcome = "no_show"
	OutcomeCandidateWithdrew FinalOutcome = "candidate_withdrew"
	OutcomeOfferIntent       FinalOutcome = "offer_intent"
	OutcomeTerminated        FinalOutcome = "terminated"
)

type ContextAssetType string

const (
	AssetResume    ContextAssetType = "resume"
	AssetRecording ContextAssetType = "recording"
	AssetReplay    ContextAssetType = "replay"
	AssetOther     ContextAssetType = "other"
)

type JobOpening struct {
	global.GVA_MODEL
	OrgID             uint      `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_recruitment_job_org_code"`
	OwnerID           uint      `json:"ownerId" gorm:"column:owner_id;not null;index"`
	Code              string    `json:"code" gorm:"column:code;size:48;not null;uniqueIndex:idx_recruitment_job_org_code"`
	Title             string    `json:"title" gorm:"column:title;size:128;not null;index"`
	Department        string    `json:"department" gorm:"column:department;size:128"`
	RawJD             string    `json:"rawJd" gorm:"column:raw_jd;type:text;not null"`
	HiringManager     string    `json:"hiringManager" gorm:"column:hiring_manager;size:128"`
	RecruiterName     string    `json:"recruiterName" gorm:"column:recruiter_name;size:128"`
	TargetHeadcount   int       `json:"targetHeadcount" gorm:"column:target_headcount;not null;default:1"`
	Priority          string    `json:"priority" gorm:"column:priority;size:16;not null;default:normal"`
	Status            JobStatus `json:"status" gorm:"column:status;size:24;not null;index"`
	HasFinalInterview bool      `json:"hasFinalInterview" gorm:"column:has_final_interview;not null;default:false"`
	CurrentCriteriaID uint      `json:"currentCriteriaId" gorm:"column:current_criteria_id;index"`
}

func (JobOpening) TableName() string { return "recruitment_job_openings" }

type HiringCriteriaVersion struct {
	global.GVA_MODEL
	OrgID           uint              `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_recruitment_criteria_version"`
	JobID           uint              `json:"jobId" gorm:"column:job_id;not null;index;uniqueIndex:idx_recruitment_criteria_version"`
	Version         int               `json:"version" gorm:"column:version;not null;uniqueIndex:idx_recruitment_criteria_version"`
	PublishedBy     uint              `json:"publishedBy" gorm:"column:published_by;not null"`
	PublishedAt     time.Time         `json:"publishedAt" gorm:"column:published_at;not null"`
	Summary         string            `json:"summary" gorm:"column:summary;size:1000"`
	PromptVersionID *uint             `json:"promptVersionId" gorm:"column:prompt_version_id;index;comment:生成本标准时使用的提示词版本ID"`
	Criteria        []HiringCriterion `json:"criteria" gorm:"foreignKey:CriteriaVersionID"`
}

func (HiringCriteriaVersion) TableName() string { return "recruitment_hiring_criteria_versions" }

type HiringCriterion struct {
	global.GVA_MODEL
	OrgID                uint          `json:"orgId" gorm:"column:org_id;not null;index"`
	CriteriaVersionID    uint          `json:"criteriaVersionId" gorm:"column:criteria_version_id;not null;index"`
	Type                 CriterionType `json:"type" gorm:"column:type;size:24;not null"`
	Label                string        `json:"label" gorm:"column:label;size:256;not null"`
	VerificationQuestion string        `json:"verificationQuestion" gorm:"column:verification_question;size:1000"`
	Description          string        `json:"description" gorm:"column:description;type:text;comment:评分项说明"`
	Weight               int           `json:"weight" gorm:"column:weight;not null;default:0;comment:评分权重百分比"`
	AnchorLow            string        `json:"anchorLow" gorm:"column:anchor_low;type:text;comment:1分评分锚点"`
	AnchorMedium         string        `json:"anchorMedium" gorm:"column:anchor_medium;type:text;comment:3分评分锚点"`
	AnchorHigh           string        `json:"anchorHigh" gorm:"column:anchor_high;type:text;comment:5分评分锚点"`
	MustScore            bool          `json:"mustScore" gorm:"column:must_score;not null;comment:本轮是否必须评分"`
	Sort                 int           `json:"sort" gorm:"column:sort;not null;default:0"`
}

func (HiringCriterion) TableName() string { return "recruitment_hiring_criteria" }

type Candidate struct {
	global.GVA_MODEL
	OrgID          uint   `json:"orgId" gorm:"column:org_id;not null;index"`
	Name           string `json:"name" gorm:"column:name;size:128;not null;index"`
	PhoneMasked    string `json:"phoneMasked" gorm:"column:phone_masked;size:32"`
	EmailMasked    string `json:"emailMasked" gorm:"column:email_masked;size:160"`
	CurrentCompany string `json:"currentCompany" gorm:"column:current_company;size:160"`
	CurrentTitle   string `json:"currentTitle" gorm:"column:current_title;size:160"`
}

func (Candidate) TableName() string { return "recruitment_candidates" }

type Application struct {
	global.GVA_MODEL
	OrgID             uint             `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_recruitment_application"`
	JobID             uint             `json:"jobId" gorm:"column:job_id;not null;index;uniqueIndex:idx_recruitment_application"`
	CandidateID       uint             `json:"candidateId" gorm:"column:candidate_id;not null;index;uniqueIndex:idx_recruitment_application"`
	CriteriaVersionID uint             `json:"criteriaVersionId" gorm:"column:criteria_version_id;not null;index"`
	Stage             ApplicationStage `json:"stage" gorm:"column:stage;size:32;not null;index"`
	FinalOutcome      FinalOutcome     `json:"finalOutcome" gorm:"column:final_outcome;size:32;index"`
	OwnerID           uint             `json:"ownerId" gorm:"column:owner_id;not null;index"`
	OwnerName         string           `json:"ownerName" gorm:"column:owner_name;size:128"`
	DueAt             *time.Time       `json:"dueAt" gorm:"column:due_at;index"`
	Source            string           `json:"source" gorm:"column:source;size:64"`
	Version           int              `json:"version" gorm:"column:version;not null;default:1"`
}

func (Application) TableName() string { return "recruitment_applications" }

type CriterionEvidence struct {
	global.GVA_MODEL
	OrgID         uint           `json:"orgId" gorm:"column:org_id;not null;index"`
	ApplicationID uint           `json:"applicationId" gorm:"column:application_id;not null;index;uniqueIndex:idx_recruitment_evidence"`
	CriterionID   uint           `json:"criterionId" gorm:"column:criterion_id;not null;index;uniqueIndex:idx_recruitment_evidence"`
	Status        EvidenceStatus `json:"status" gorm:"column:status;size:24;not null;index"`
	EvidenceText  string         `json:"evidenceText" gorm:"column:evidence_text;type:text"`
	SourceAssetID *uint          `json:"sourceAssetId" gorm:"column:source_asset_id;index"`
	SourceLabel   string         `json:"sourceLabel" gorm:"column:source_label;size:255"`
	TimecodeStart *int           `json:"timecodeStart" gorm:"column:timecode_start"`
	TimecodeEnd   *int           `json:"timecodeEnd" gorm:"column:timecode_end"`
	GeneratedByAI bool           `json:"generatedByAi" gorm:"column:generated_by_ai;not null;default:false"`
}

func (CriterionEvidence) TableName() string { return "recruitment_criterion_evidence" }

type ContextAsset struct {
	global.GVA_MODEL
	OrgID                uint             `json:"orgId" gorm:"column:org_id;not null;index"`
	ApplicationID        uint             `json:"applicationId" gorm:"column:application_id;not null;index"`
	UploadedBy           uint             `json:"uploadedBy" gorm:"column:uploaded_by;not null;index"`
	Type                 ContextAssetType `json:"type" gorm:"column:type;size:24;not null;index"`
	Name                 string           `json:"name" gorm:"column:name;size:255;not null"`
	MIMEType             string           `json:"mimeType" gorm:"column:mime_type;size:128;not null"`
	FileSize             int64            `json:"fileSize" gorm:"column:file_size;not null"`
	FileURL              string           `json:"-" gorm:"column:file_url;size:1000;not null"`
	StorageKey           string           `json:"-" gorm:"column:storage_key;size:1000;not null"`
	Round                string           `json:"round" gorm:"column:round;size:64"`
	Stage                ApplicationStage `json:"stage" gorm:"column:stage;size:32;index;comment:材料所属招聘阶段"`
	Authorized           bool             `json:"authorized" gorm:"column:authorized;not null;default:false"`
	ParseAuthorized      bool             `json:"parseAuthorized" gorm:"column:parse_authorized;not null;default:false;comment:是否允许第三方文档解析"`
	ParseAuthorizedAt    *time.Time       `json:"parseAuthorizedAt" gorm:"column:parse_authorized_at;comment:文档解析授权时间"`
	ParseProvider        string           `json:"parseProvider" gorm:"column:parse_provider;size:64;comment:实际文档解析服务"`
	ProcessingStatus     string           `json:"processingStatus" gorm:"column:processing_status;size:24;not null;default:original_ready"`
	Transcript           string           `json:"transcript" gorm:"column:transcript;type:text;comment:录音转写文字"`
	TranscriptSegments   datatypes.JSON   `json:"transcriptSegments" gorm:"column:transcript_segments;type:json;comment:含发言人与时间码的转写分段"`
	TranscriptionModelID uint             `json:"transcriptionModelId" gorm:"column:transcription_model_id;not null;default:0;index;comment:实际语音识别模型ID"`
	TranscriptionModel   string           `json:"transcriptionModel" gorm:"column:transcription_model;size:160;comment:实际语音识别模型"`
	TranscribedAt        *time.Time       `json:"transcribedAt" gorm:"column:transcribed_at;comment:转写完成时间"`
	TranscriptionError   string           `json:"transcriptionError" gorm:"column:transcription_error;size:1000;comment:可展示转写失败摘要"`
}

func (ContextAsset) TableName() string { return "recruitment_context_assets" }

// TranscriptSegment 是语音识别返回的发言人分段。SpeakerID 为 nil 表示模型没有提供说话人区分，
// 不可在业务层猜测或交替补齐。
type TranscriptSegment struct {
	SpeakerID *int   `json:"speakerId,omitempty"`
	StartMS   int    `json:"startMs"`
	EndMS     int    `json:"endMs"`
	Text      string `json:"text"`
}

type Decision struct {
	global.GVA_MODEL
	OrgID         uint             `json:"orgId" gorm:"column:org_id;not null;index"`
	ApplicationID uint             `json:"applicationId" gorm:"column:application_id;not null;index"`
	FromStage     ApplicationStage `json:"fromStage" gorm:"column:from_stage;size:32;not null"`
	ToStage       ApplicationStage `json:"toStage" gorm:"column:to_stage;size:32;not null"`
	Type          DecisionType     `json:"type" gorm:"column:type;size:32;not null"`
	Reason        string           `json:"reason" gorm:"column:reason;type:text;not null"`
	DecidedBy     uint             `json:"decidedBy" gorm:"column:decided_by;not null;index"`
	NextOwnerID   uint             `json:"nextOwnerId" gorm:"column:next_owner_id;not null;default:0"`
	NextOwnerName string           `json:"nextOwnerName" gorm:"column:next_owner_name;size:128"`
	NextDueAt     *time.Time       `json:"nextDueAt" gorm:"column:next_due_at"`
}

func (Decision) TableName() string { return "recruitment_decisions" }

type AuditEvent struct {
	global.GVA_MODEL
	OrgID         uint           `json:"orgId" gorm:"column:org_id;not null;index"`
	ApplicationID *uint          `json:"applicationId" gorm:"column:application_id;index"`
	JobID         *uint          `json:"jobId" gorm:"column:job_id;index"`
	ActorID       uint           `json:"actorId" gorm:"column:actor_id;not null;index"`
	EventType     string         `json:"eventType" gorm:"column:event_type;size:64;not null;index"`
	Payload       datatypes.JSON `json:"payload" gorm:"column:payload;type:json;not null"`
}

func (AuditEvent) TableName() string { return "recruitment_audit_events" }
