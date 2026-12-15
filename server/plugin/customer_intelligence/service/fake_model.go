package service

import (
	"context"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
)

type CustomerModel interface {
	Generate(context.Context, CustomerAIContext, string) (model.AIAnswer, error)
}

// CustomerAIContext is assembled on the server so the browser cannot replace a
// customer or meeting context with arbitrary content.
type CustomerAIContext struct {
	Detail     model.CustomerDetail     `json:"customer"`
	Management model.CustomerManagement `json:"management"`
	Weekly     []model.WeeklyFollowUp   `json:"weekly_follow_ups"`
	Evidence   []model.Evidence         `json:"evidence"`
	Scope      string                   `json:"scope"`
	EventID    string                   `json:"event_id,omitempty"`
}

type ContextPreviewModel struct{}

func NewContextPreviewModel() *ContextPreviewModel { return &ContextPreviewModel{} }

func (*ContextPreviewModel) Generate(_ context.Context, customerContext CustomerAIContext, prompt string) (model.AIAnswer, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return model.AIAnswer{}, &ContractError{Kind: ErrorInvalidRequest, Message: "问题不能为空"}
	}

	detail := customerContext.Detail
	citations := citationsFromEvidence(customerContext.Evidence)
	modeNotice := "未配置正式 AI；以下仅是当前客户飞书资料的检索上下文预览。"
	if detail.DataMode == model.DataModeFixture {
		modeNotice = "未调用模型；以下是合成 fixture 飞书资料的检索上下文预览，不对应真实客户。"
	}
	return model.AIAnswer{
		CustomerUID:   detail.Customer.CustomerUID,
		Facts:         "已检索当前绑定客户的微信聊天与飞书会议证据；请逐条查看引用。",
		Inferences:    "未调用模型，未生成推断。",
		Suggestions:   "配置经授权的正式 AI 适配器后，才可基于同一批引用生成回答。",
		Citations:     citations,
		DataAsOf:      detail.Customer.DataAsOf,
		ModelMode:     "context_preview",
		ModelCalled:   false,
		ContextNotice: modeNotice,
	}, nil
}

func citationsFromEvidence(evidence []model.Evidence) []model.Citation {
	citations := make([]model.Citation, 0, len(evidence))
	for _, item := range evidence {
		occurredAt := item.CapturedAt
		if item.OccurredAt != nil {
			occurredAt = *item.OccurredAt
		}
		status := sourceStatusFromFreshness(item.SourceFreshness)
		citations = append(citations, model.Citation{
			EvidenceID: item.EventID, OccurredAt: occurredAt, SourceType: item.SourceType,
			SourceSystem: item.SourceSystem, Title: item.ExternalObjectType,
			Excerpt: previewExcerpt(item.Content, 120), DataAsOf: item.DataAsOf, SourceStatus: status,
		})
	}
	return citations
}

func previewExcerpt(value string, limit int) string {
	chars := []rune(strings.TrimSpace(value))
	if len(chars) <= limit {
		return string(chars)
	}
	return string(chars[:limit]) + "…"
}

func sourceStatusFromFreshness(value string) model.SourceStatus {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "fresh", "healthy":
		return model.SourceStatusHealthy
	case "stale":
		return model.SourceStatusStale
	case "missing":
		return model.SourceStatusMissing
	case "error":
		return model.SourceStatusError
	default:
		return model.SourceStatusUnknown
	}
}
