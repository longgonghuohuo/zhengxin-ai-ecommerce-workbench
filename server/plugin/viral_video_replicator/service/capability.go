package service

import (
	"fmt"
	"math"
	"sort"
	"strings"

	aiRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	aiService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
)

func describeVideoModel(name string, generator external_api.VideoGenerator) (model.ModelCapability, bool) {
	normalized := strings.ToLower(strings.TrimSpace(name))
	base := model.ModelCapability{
		Name: name, AllowedResolutions: []string{"auto"}, DefaultResolution: "auto",
		MinDuration: 4, MaxDuration: 15, OutputDurations: make([]int, 0), Notes: make([]string, 0),
	}
	switch generator.(type) {
	case *external_api.SeedanceVideoGenerator:
		base.Driver = "volcengine-ark"
		if isSeedance2Model(name) {
			base.Mode = model.GenerationModeReferenceVideo
			base.Fidelity = "high"
			base.NativeReferenceVideo = true
			base.MaxReferenceImages = 9
			base.MaxStoryboardFrames = 0
			base.AllowedResolutions = seedance2ResolutionOptions(normalized)
			base.DefaultResolution = "720p"
			base.OutputResolution = "selected"
			base.Notes = []string{"原生接收目标参考图与参考视频，最适合保留镜头动作和节奏"}
			return base, true
		}
		base.Mode = model.GenerationModeKeyframe
		base.Fidelity = "medium"
		base.MaxReferenceImages = 1
		base.MaxStoryboardFrames = 2
		base.MaxDuration = 10
		base.OutputDurations = []int{5, 10}
		base.Notes = []string{"Seedance 1.x 不接收参考视频；使用目标图首帧与来源尾帧近似迁移", "只能生成 5 秒或 10 秒"}
		return base, true
	case *external_api.NewApiVideoGenerator:
		base.Driver = "newapi-compatible"
		base.Mode = model.GenerationModeReferenceVideo
		base.Fidelity = "high"
		base.NativeReferenceVideo = true
		base.MaxReferenceImages = 1
		base.MaxDuration = 12
		base.Notes = []string{"网关协议支持一个目标参考图和一个参考视频", "远端模型是否接受 video 字段仍以供应商实际响应为准"}
		return base, true
	case *external_api.KieVideoGenerator:
		base.Driver = "kie"
		base.Mode = model.GenerationModeStoryboard
		base.Fidelity = "medium"
		base.MaxReferenceImages = 1
		if strings.Contains(normalized, "sora") {
			base.MaxStoryboardFrames = 9
			base.Notes = []string{"Sora Storyboard 接收目标参考图与来源关键帧组成的分镜序列", "不是原生参考视频复刻"}
			return base, true
		}
		base.MaxDuration = 8
		base.OutputDurations = []int{5, 8}
		if normalized == "veo3_fast" {
			base.MaxStoryboardFrames = 3
			base.Notes = []string{"Veo 3 Fast 最多接收三张图，使用目标图与来源首尾关键帧", "不是原生参考视频复刻"}
		} else {
			base.MaxStoryboardFrames = 2
			base.Notes = []string{"Veo 当前以目标图与一张来源关键帧近似迁移，目标一致性和原片结构不能同时强锁", "不是原生参考视频复刻"}
		}
		return base, true
	case *external_api.XaiVideoGenerator:
		base.Driver = "xai"
		base.Mode = model.GenerationModeKeyframe
		base.Fidelity = "limited"
		base.MaxReferenceImages = 1
		base.MaxStoryboardFrames = 1
		base.OutputResolution = "720p"
		base.Notes = []string{"Grok 只接收一张目标参考图；原视频结构仅通过提示词近似迁移", "不等同于参考视频复刻"}
		return base, true
	default:
		return model.ModelCapability{}, false
	}
}

func listReplicationCapabilities() []model.ModelCapability {
	names := aiService.ServiceGroupApp.AiVideoService.ListVideoModels()
	capabilities := make([]model.ModelCapability, 0, len(names))
	for _, name := range names {
		generator, ok := aiService.ServiceGroupApp.AiVideoService.GetVideoGenerator(name)
		if !ok {
			continue
		}
		capability, supported := describeVideoModel(name, generator)
		if supported {
			capabilities = append(capabilities, capability)
		}
	}
	sort.Slice(capabilities, func(i, j int) bool {
		left, right := capabilityRank(capabilities[i]), capabilityRank(capabilities[j])
		if left != right {
			return left < right
		}
		return capabilities[i].Name < capabilities[j].Name
	})
	return capabilities
}

func capabilityRank(capability model.ModelCapability) int {
	switch capability.Fidelity {
	case "high":
		return 0
	case "medium":
		return 1
	default:
		return 2
	}
}

func seedance2ResolutionOptions(normalized string) []string {
	if strings.Contains(normalized, "-2-0-mini") || strings.Contains(normalized, "-2-0-fast") || strings.Contains(normalized, "seedance-2-5") {
		return []string{"480p", "720p"}
	}
	return []string{"480p", "720p", "1080p", "4K"}
}

func normalizeResolutionSelection(capability model.ModelCapability, requested string) (string, error) {
	value := strings.TrimSpace(requested)
	if value == "" || strings.EqualFold(value, "auto") {
		value = capability.DefaultResolution
	}
	if strings.EqualFold(value, "4k") {
		value = "4K"
	} else {
		value = strings.ToLower(value)
	}
	for _, allowed := range capability.AllowedResolutions {
		if allowed == value {
			return value, nil
		}
	}
	return "", fmt.Errorf("模型 %s 不支持分辨率 %s，可选: %s", capability.Name, requested, strings.Join(capability.AllowedResolutions, "/"))
}

func normalizedTargetDuration(capability model.ModelCapability, sourceDuration float64) int {
	target := int(math.Round(sourceDuration))
	if target < capability.MinDuration {
		target = capability.MinDuration
	}
	if target > capability.MaxDuration {
		target = capability.MaxDuration
	}
	if len(capability.OutputDurations) == 0 {
		return target
	}
	best := capability.OutputDurations[0]
	bestDistance := absInt(target - best)
	for _, candidate := range capability.OutputDurations[1:] {
		distance := absInt(target - candidate)
		if distance < bestDistance || distance == bestDistance && candidate > best {
			best = candidate
			bestDistance = distance
		}
	}
	return best
}

func buildChildVideoRequest(task *model.Task, prompt string, refs, storyboard []string, capability model.ModelCapability) *aiRequest.CreateAiVideoRequest {
	ratio, orientation := videoRatio(task.SourceWidth, task.SourceHeight)
	request := &aiRequest.CreateAiVideoRequest{
		Model: task.Model, Action: "generate", Prompt: strings.TrimSpace(prompt),
		AspectRatio: ratio, Orientation: orientation, DurationSec: task.TargetDuration,
	}
	if task.Resolution != "auto" {
		request.Resolution = task.Resolution
	}
	switch capability.Mode {
	case model.GenerationModeReferenceVideo:
		request.ReferenceImageUrls = cappedUnique(refs, capability.MaxReferenceImages)
		request.ReferenceVideoUrls = []string{task.SourceVideoURL}
	case model.GenerationModeStoryboard:
		request.ImageUrls = storyboardInputs(refs, storyboard, capability.MaxStoryboardFrames)
	case model.GenerationModeKeyframe:
		if capability.Driver == "volcengine-ark" {
			if len(refs) > 0 {
				request.FirstFrameUrl = refs[0]
			}
			if len(storyboard) > 0 {
				request.LastFrameUrl = storyboard[len(storyboard)-1]
			}
		} else {
			request.ReferenceImageUrls = cappedUnique(refs, 1)
		}
	}
	return request
}

func storyboardInputs(refs, frames []string, limit int) []string {
	if limit <= 0 {
		return make([]string, 0)
	}
	result := make([]string, 0, limit)
	if len(refs) > 0 {
		result = append(result, refs[0])
	}
	remaining := limit - len(result)
	if remaining > 0 {
		result = append(result, sampleFrames(frames, remaining)...)
	}
	remaining = limit - len(result)
	if remaining > 0 && len(refs) > 1 {
		result = append(result, cappedUnique(refs[1:], remaining)...)
	}
	return cappedUnique(result, limit)
}

func sampleFrames(frames []string, limit int) []string {
	values := cappedUnique(frames, len(frames))
	if limit <= 0 || len(values) == 0 {
		return make([]string, 0)
	}
	if len(values) <= limit {
		return values
	}
	result := make([]string, 0, limit)
	if limit == 1 {
		return append(result, values[len(values)/2])
	}
	for index := 0; index < limit; index++ {
		position := int(math.Round(float64(index) * float64(len(values)-1) / float64(limit-1)))
		result = append(result, values[position])
	}
	return result
}

func cappedUnique(values []string, limit int) []string {
	result := make([]string, 0)
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
