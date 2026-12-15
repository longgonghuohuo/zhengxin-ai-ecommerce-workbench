package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreateAiVideoRequest 创建AI视频生成任务请求
type CreateAiVideoRequest struct {
	Model         string   `json:"model" binding:"required,max=128"`                                // 模型名称
	Action        string   `json:"action" binding:"required,oneof=generate edit"`                   // 操作类型(generate/edit)
	Prompt        string   `json:"prompt" binding:"required,max=20000"`                             // 提示词
	ImageUrls     []string `json:"imageUrls" binding:"max=9"`                                       // 参考图URL列表(veo/sora 等多图参考)
	FirstFrameUrl string   `json:"firstFrameUrl" binding:"max=4096"`                                // 首帧图(图生视频/首尾帧，Seedance/H3)
	LastFrameUrl  string   `json:"lastFrameUrl" binding:"max=4096"`                                 // 尾帧图(首尾帧，Seedance/H3)
	AspectRatio   string   `json:"aspectRatio" binding:"max=32"`                                    // 宽高比
	Orientation   string   `json:"orientation" binding:"omitempty,oneof=landscape portrait"`        // 方向
	DurationSec   int      `json:"durationSec" binding:"omitempty,min=1,max=300"`                   // 时长(秒)
	Resolution    string   `json:"resolution" binding:"omitempty,oneof=480p 720p 1080p 4K 768P 2K"` // 分辨率(Seedance/H3；空值由模型决定默认档)

	ReferenceImageUrls []string `json:"referenceImageUrls" binding:"max=9"` // 参考图：锁主体/元素/场景
	ReferenceVideoUrls []string `json:"referenceVideoUrls" binding:"max=3"` // 参考视频：抄镜头语言/运镜/动作
}

// AiVideoSearchRequest AI视频生成任务查询请求
type AiVideoSearchRequest struct {
	request.PageInfo
	Keyword string `json:"keyword" form:"keyword"` // 关键词(搜索提示词)
	Model   string `json:"model" form:"model"`     // 模型名称
	Action  string `json:"action" form:"action"`   // 操作类型
	Status  string `json:"status" form:"status"`   // 状态
}

// GetAiVideoRequest 获取单个任务请求
type GetAiVideoRequest struct {
	ID uint `json:"id" form:"id" binding:"required"` // 任务ID
}

// DeleteAiVideoRequest 删除任务请求
type DeleteAiVideoRequest struct {
	ID uint `json:"id" form:"id" binding:"required"` // 任务ID
}
