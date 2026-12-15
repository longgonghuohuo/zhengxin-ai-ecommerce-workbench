package request

import (
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

// CreateMeetingMinutesRequest 创建会议纪要记录。
// sourceType=paste 必带非空 transcript；file/recording 必带 sourceFileUrl（条件校验在 Service 层）。
type CreateMeetingMinutesRequest struct {
	Title            string `json:"title" form:"title" binding:"max=255"`
	SourceType       string `json:"sourceType" form:"sourceType" binding:"required,oneof=paste file recording"`
	Transcript       string `json:"transcript" form:"transcript"`
	SourceFileURL    string `json:"sourceFileUrl" form:"sourceFileUrl" binding:"max=1024"`
	AudioDurationSec int    `json:"audioDurationSec" form:"audioDurationSec" binding:"min=0"`
}

// MeetingMinutesSearch 会议纪要分页查询（keyword 按标题模糊）。
type MeetingMinutesSearch struct {
	commonRequest.PageInfo // page / pageSize / keyword
}

// UpdateMeetingMinutesRequest 编辑标题/转写稿/纪要，指针字段区分「未传」与「传空」，只更新非 nil 字段。
type UpdateMeetingMinutesRequest struct {
	ID         uint    `json:"id" form:"id" binding:"required,gt=0"`
	Title      *string `json:"title" form:"title"`
	Transcript *string `json:"transcript" form:"transcript"`
	MinutesMD  *string `json:"minutesMd" form:"minutesMd"`
}

// IDRequest 按主键操作（详情/删除/生成/重试）。
type IDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

// MarkImportedRequest 知识库导入完成后的回写。
type MarkImportedRequest struct {
	ID              uint   `json:"id" form:"id" binding:"required,gt=0"`
	KnowledgeBaseID uint   `json:"knowledgeBaseID" form:"knowledgeBaseID" binding:"required,gt=0"`
	DocumentTitle   string `json:"documentTitle" form:"documentTitle" binding:"required,max=255"`
}
