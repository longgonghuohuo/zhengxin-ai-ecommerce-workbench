package response

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
)

type CustomerList struct {
	Items        []model.CustomerSummary `json:"items"`
	Total        int                     `json:"total"`
	Page         int                     `json:"page"`
	PageSize     int                     `json:"page_size"`
	DataAsOf     time.Time               `json:"data_as_of"`
	SourceStatus model.SourceStatus      `json:"source_status"`
	DataMode     model.DataMode          `json:"data_mode"`
	NextCursor   string                  `json:"next_cursor,omitempty"`
}

type SourceHealth struct {
	Items    []model.SourceHealth `json:"items"`
	DataMode model.DataMode       `json:"data_mode"`
}

type CleaningSummary struct {
	Runs           []model.CleaningRun        `json:"runs"`
	PendingReviews model.PendingReviewSummary `json:"pending_reviews"`
	Total          int                        `json:"total"`
	Page           int                        `json:"page"`
	PageSize       int                        `json:"page_size"`
	DataMode       model.DataMode             `json:"data_mode"`
}

type Timeline struct {
	Items        []model.TimelineEvent `json:"items"`
	NextCursor   string                `json:"next_cursor,omitempty"`
	DataAsOf     time.Time             `json:"data_as_of"`
	SourceStatus model.SourceStatus    `json:"source_status"`
	DataMode     model.DataMode        `json:"data_mode"`
}

type CleaningRunList struct {
	Items    []model.CleaningRun `json:"items"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	DataMode model.DataMode      `json:"data_mode"`
}

type ErrorDetail struct {
	Kind      string `json:"kind"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
	Retryable bool   `json:"retryable"`
	DataAsOf  string `json:"data_as_of,omitempty"`
}
