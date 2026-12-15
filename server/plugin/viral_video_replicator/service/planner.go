package service

import (
	"fmt"
	"math"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model/request"
)

func buildPlan(req modelRequest.CreateTaskRequest) model.WorkflowPlan {
	capability := model.ModelCapability{
		Name: req.Model, Driver: "volcengine-ark", Mode: model.GenerationModeReferenceVideo,
		Fidelity: "high", NativeReferenceVideo: true, MaxReferenceImages: model.MaxReferenceImages,
		AllowedResolutions: []string{"480p", "720p", "1080p", "4K"}, DefaultResolution: "720p",
		OutputResolution: "selected", MinDuration: 4, MaxDuration: 15,
		OutputDurations: make([]int, 0), Notes: []string{"原生参考视频"},
	}
	return buildPlanForCapability(req, capability, normalizedTargetDuration(capability, req.SourceDuration), req.Resolution, 0)
}

func buildPlanForCapability(req modelRequest.CreateTaskRequest, capability model.ModelCapability, targetDuration int, outputResolution string, estimatedPoints int) model.WorkflowPlan {
	ratio, orientation := videoRatio(req.SourceWidth, req.SourceHeight)
	score := 100
	risks := []string{
		"生成模型会重绘替换区域及其邻近遮挡，不能保证像素级无损",
		"原声封装依赖服务端 FFmpeg 与原视频音轨可读取",
	}
	if targetDuration != int(math.Round(req.SourceDuration)) || req.SourceDuration > float64(targetDuration)+0.01 {
		score -= 8
		risks = append(risks, fmt.Sprintf("该模型会把 %.2f 秒来源归一为 %d 秒输出", req.SourceDuration, targetDuration))
	}
	if !capability.NativeReferenceVideo {
		score -= 12
		risks = append(risks, "当前模型不原生接收参考视频，镜头结构通过关键帧或分镜近似迁移")
	}
	if capability.MaxReferenceImages > 0 && len(req.ReferenceImageURLs) > capability.MaxReferenceImages {
		risks = append(risks, fmt.Sprintf("当前模型最多消费前 %d 张目标参考图；其余图片保留在任务证据中但不会提交给模型", capability.MaxReferenceImages))
	}
	if capability.MaxStoryboardFrames > 0 && len(req.StoryboardFrameURLs)+1 > capability.MaxStoryboardFrames && capability.Mode == model.GenerationModeStoryboard {
		risks = append(risks, fmt.Sprintf("当前模型最多消费 %d 个图像输入，系统会对来源关键帧等距采样", capability.MaxStoryboardFrames))
	}
	if capability.Fidelity == "limited" {
		score -= 10
	}
	replacementLabel := map[string]string{
		model.ReplacementProduct: "商品",
		model.ReplacementSubject: "主体",
		model.ReplacementScene:   "场景",
	}[req.ReplacementType]
	prompt := buildPromptForCapability(req.ReplacementType, req.Brief, capability)
	generationNote := map[string]string{
		model.GenerationModeReferenceVideo: "目标参考图 + 来源参考视频原生强约束",
		model.GenerationModeStoryboard:     "目标参考图 + 来源关键帧组成故事板序列",
		model.GenerationModeKeyframe:       "单图或首尾帧 + 提示词近似迁移",
	}[capability.Mode]
	return model.WorkflowPlan{
		Summary:     fmt.Sprintf("保留原片结构约束，只替换%s；使用 %s 路由", replacementLabel, capability.Mode),
		GoNoGo:      "go",
		Score:       score,
		Evidence:    model.Evidence{Duration: req.SourceDuration, Width: req.SourceWidth, Height: req.SourceHeight, Ratio: ratio, Images: len(req.ReferenceImageURLs)},
		Invariants:  []string{"镜头顺序、构图、景别和运镜", "人物动作、商品交互与时间节奏", "画面比例与主体占位", "不添加字幕、水印、品牌标识或新镜头"},
		Replacement: []string{fmt.Sprintf("只替换原片中的%s", replacementLabel), "目标外观严格参考上传图片", "遮挡关系、透视、光线和接触阴影必须符合原镜头"},
		Risks:       risks,
		Prompt:      prompt,
		Stages: []model.PlanStage{
			{Key: "evidence", Name: "输入证据", Status: "completed", Note: "视频元数据与参考图已校验"},
			{Key: "analysis", Name: "结构约束", Status: "completed", Note: "已读取视频元数据与来源关键帧；未宣称完成内容级语义拆解"},
			{Key: "mapping", Name: "替换映射", Status: "completed", Note: fmt.Sprintf("只替换%s，其余锁定", replacementLabel)},
			{Key: "confirmation", Name: "付费确认", Status: "waiting", Note: "确认后才创建真实模型任务"},
			{Key: "generation", Name: "模型生成", Status: "pending", Note: generationNote},
			{Key: "finalize", Name: "原声封装", Status: "pending", Note: "FFmpeg 封回原片音轨"},
			{Key: "qa", Name: "技术验收", Status: "pending", Note: "解码、视频流、音轨与时长"},
		},
		Output: model.OutputSpec{Duration: targetDuration, Ratio: ratio, Orientation: orientation, Resolution: outputResolution},
		Model:  capability, EstimatedPoints: estimatedPoints, PricingKnown: estimatedPoints > 0,
	}
}

func buildPromptForCapability(replacementType, brief string, capability model.ModelCapability) string {
	base := buildPrompt(replacementType, brief)
	switch capability.Mode {
	case model.GenerationModeReferenceVideo:
		return base + "\n输入说明：目标参考图定义替换对象外观，参考视频只定义镜头语言、动作和节奏。"
	case model.GenerationModeStoryboard:
		return base + "\n输入说明：第一组图定义目标外观，其余图是来源视频的时间顺序关键帧；按关键帧结构重建，不要把多张参考图画成拼贴画。"
	default:
		return base + "\n输入说明：该模型没有参考视频能力，只能依据目标图与文字近似原片结构；优先保证目标外观一致。"
	}
}

func buildPrompt(replacementType, brief string) string {
	target := map[string]string{
		model.ReplacementProduct: "商品",
		model.ReplacementSubject: "人物或动物主体",
		model.ReplacementScene:   "环境与背景场景",
	}[replacementType]
	parts := []string{
		"严格复刻参考视频的镜头顺序、机位、景别、构图、运镜、动作时间轴和剪辑节奏。",
		fmt.Sprintf("唯一主替换：把原片中的%s替换为参考图片中的目标%s。", target, target),
		"除该替换对象外，保留其他人物、商品交互、道具、遮挡关系、画面比例和视觉节奏。",
		"目标必须在每一帧保持身份、材质、颜色、比例一致，并符合原镜头的透视、光线、接触阴影和运动模糊。",
		"不要增加新角色、新商品、新镜头、特写、转场、字幕、文字、Logo、水印或可见 AI 标记。",
	}
	if text := strings.TrimSpace(brief); text != "" {
		parts = append(parts, "补充要求："+text)
	}
	return strings.Join(parts, "\n")
}

func videoRatio(width, height int) (string, string) {
	if width > height {
		return "16:9", "landscape"
	}
	return "9:16", "portrait"
}
