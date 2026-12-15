package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"go.uber.org/zap"
)

// 火山方舟(ark) Seedance 视频生成：异步任务接口
//
//	创建: POST {ApiURL}/contents/generations/tasks  -> { id }
//	轮询: GET  {ApiURL}/contents/generations/tasks/{id} -> { status, content:{ video_url } }
//
// 与 KIE 视频不同——这里走火山 ark 协议，凭证来自 model_manager 的 volcengine provider。
const (
	seedanceCreateTimeout = 30 * time.Second
	seedancePollTimeout   = 15 * time.Minute
	seedancePollInterval  = 5 * time.Second
)

// SeedanceVideoGenerator 火山 Seedance 视频生成器
type SeedanceVideoGenerator struct {
	config      config.Config
	modelName   string // 注册名 = model_manager 模型名(=ark 远端模型 id)，如 doubao-seedance-1-0-pro-250528
	remoteModel string
	client      *http.Client
	logger      *zap.Logger
}

// NewSeedanceVideoGenerator 创建 Seedance 视频生成器
func NewSeedanceVideoGenerator(cfg config.Config, modelName string, logger *zap.Logger) *SeedanceVideoGenerator {
	return &SeedanceVideoGenerator{
		config:      cfg,
		modelName:   modelName,
		remoteModel: modelName,
		client:      newDirectHTTPClient(seedancePollTimeout),
		logger:      logger,
	}
}

func (g *SeedanceVideoGenerator) GetModelName() string {
	return g.modelName
}

func (g *SeedanceVideoGenerator) Generate(req *VideoGenerateRequest) (*VideoGenerateResponse, error) {
	taskID, err := g.createTask(req)
	if err != nil {
		return nil, err
	}

	videoURL, err := g.waitUntilCompleted(taskID)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("ai-gen/video-%d%s", time.Now().UnixNano(), fileExtFromURL(videoURL))
	uploadedURL, err := DownloadAndUploadAsset(g.client, videoURL, key)
	if err != nil {
		return nil, fmt.Errorf("上传 Seedance 视频结果失败: %w", err)
	}

	return &VideoGenerateResponse{
		TaskID:      taskID,
		Videos:      []string{uploadedURL},
		DurationSec: normalizeSeedanceDuration(g.remoteModel, req.DurationSec),
	}, nil
}

// createTask 组装 ark 请求并发起生成任务。
//
// 两代 Seedance 的参数承载方式不同(已按官方文档分支)：
//   - 1.0(doubao-seedance-1-0-*)：ratio/dur 走文本命令行 --ratio/--dur 拼进 prompt。
//   - 2.0(doubao-seedance-2-0-*)：ratio/duration 为顶层 JSON 字段，prompt 保持纯文本。
//
// 首尾帧统一以 content 内 image_url 项的 role 标注(role 与 type 同级)：
// role=first_frame 定义起始画面、role=last_frame 锁定结尾画面。
func (g *SeedanceVideoGenerator) createTask(req *VideoGenerateRequest) (string, error) {
	isV2 := isSeedance2(g.remoteModel)
	ratio := normalizeSeedanceRatio(req.AspectRatio, req.Orientation)
	dur := normalizeSeedanceDuration(g.remoteModel, req.DurationSec)

	text := strings.TrimSpace(req.Prompt)
	if !isV2 {
		text = fmt.Sprintf("%s --ratio %s --dur %d", text, ratio, dur)
	}

	content := []map[string]interface{}{
		{"type": "text", "text": text},
	}
	// 首尾帧：显式 role 标注。未显式首帧时退回 ImageUrls 第一张作为首帧(向后兼容图生视频)。
	first, last := g.resolveFrames(req)
	if first != "" {
		content = append(content, imageContentWithRole(first, "first_frame"))
	}
	if last != "" {
		content = append(content, imageContentWithRole(last, "last_frame"))
	}
	// 参考图/参考视频：仅 2.0 支持(多模态参考)。1.0 传了会被 ark 400，宁可提前报错也别静默丢。
	refImgs := httpURLsCapped(req.ReferenceImageUrls, seedanceMaxRefImages)
	refVids := httpURLsCapped(req.ReferenceVideoUrls, seedanceMaxRefVideos)
	if len(refImgs) > 0 || len(refVids) > 0 {
		if !isV2 {
			return "", fmt.Errorf("模型 %s 不支持参考图/参考视频，请改用 Seedance 2.0", g.remoteModel)
		}
		for _, u := range refImgs {
			content = append(content, imageContentWithRole(u, "reference_image"))
		}
		for _, u := range refVids {
			content = append(content, videoContentWithRole(u, "reference_video"))
		}
	}

	payload := map[string]interface{}{
		"model":   g.remoteModel,
		"content": content,
	}
	resolution, err := NormalizeSeedanceResolution(g.remoteModel, req.Resolution)
	if err != nil {
		return "", err
	}
	if isV2 {
		// 2.x：比例/时长/分辨率为顶层字段。分辨率显式下发，确保实际生成档与任务计费档一致。
		payload["ratio"] = ratio
		payload["duration"] = dur
		payload["resolution"] = resolution
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化 Seedance 请求失败: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), seedanceCreateTimeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.tasksURL(), bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("创建 Seedance 请求失败: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+g.config.ApiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("Seedance 创建任务失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, readErr := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
	if readErr != nil {
		return "", fmt.Errorf("读取 Seedance 创建响应失败: %w", readErr)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("Seedance 创建任务失败(%d): %s", resp.StatusCode, ProviderResponseSnippet(respBody))
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("解析 Seedance 创建响应失败: %w", err)
	}
	if result.ID == "" {
		return "", fmt.Errorf("Seedance 创建响应缺少任务 id: %s", ProviderResponseSnippet(respBody))
	}
	return result.ID, nil
}

func (g *SeedanceVideoGenerator) waitUntilCompleted(taskID string) (string, error) {
	deadline := time.Now().Add(seedancePollTimeout)

	for time.Now().Before(deadline) {
		videoURL, status, errMessage, err := g.getTaskRecord(taskID)
		if err != nil {
			return "", err
		}

		switch strings.ToLower(strings.TrimSpace(status)) {
		case "succeeded", "success", "completed":
			if videoURL == "" {
				return "", fmt.Errorf("Seedance 任务已完成，但未返回视频地址")
			}
			return videoURL, nil
		case "failed", "cancelled", "canceled", "error":
			if errMessage == "" {
				errMessage = "Seedance 任务失败"
			}
			return "", fmt.Errorf("%s", errMessage)
		}

		time.Sleep(seedancePollInterval)
	}

	return "", fmt.Errorf("Seedance 视频生成超时")
}

func (g *SeedanceVideoGenerator) getTaskRecord(taskID string) (string, string, string, error) {
	httpReq, err := http.NewRequest(http.MethodGet, g.tasksURL()+"/"+strings.TrimSpace(taskID), nil)
	if err != nil {
		return "", "", "", fmt.Errorf("创建 Seedance 查询请求失败: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+g.config.ApiKey)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return "", "", "", fmt.Errorf("Seedance 查询任务详情失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, readErr := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
	if readErr != nil {
		return "", "", "", fmt.Errorf("读取 Seedance 查询响应失败: %w", readErr)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return "", "", "", fmt.Errorf("Seedance 查询任务详情失败(%d): %s", resp.StatusCode, ProviderResponseSnippet(respBody))
	}

	var result struct {
		Status string `json:"status"`
		Error  struct {
			Message string `json:"message"`
		} `json:"error"`
		Content struct {
			VideoURL string `json:"video_url"`
		} `json:"content"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", "", "", fmt.Errorf("解析 Seedance 查询响应失败: %w", err)
	}
	return result.Content.VideoURL, result.Status, result.Error.Message, nil
}

func (g *SeedanceVideoGenerator) tasksURL() string {
	return strings.TrimRight(strings.TrimSpace(g.config.ApiURL), "/") + "/contents/generations/tasks"
}

// normalizeSeedanceRatio ark 接受的比例枚举，缺省 16:9
func normalizeSeedanceRatio(aspectRatio string, orientation string) string {
	switch strings.TrimSpace(aspectRatio) {
	case "16:9", "9:16", "4:3", "3:4", "1:1", "21:9":
		return aspectRatio
	}
	if strings.EqualFold(strings.TrimSpace(orientation), "portrait") {
		return "9:16"
	}
	return "16:9"
}

// isSeedance2 判断是否 Seedance 2.x 系列(doubao-seedance-2-0/-2-0-fast/-2-0-mini/-2-5 等)，
// 该系列共用顶层 ratio/duration 字段协议。
func isSeedance2(model string) bool {
	n := strings.ToLower(strings.TrimSpace(model))
	return strings.Contains(n, "seedance-2") || strings.Contains(n, "seedance2")
}

// seedanceAllowedResolutions 按当前产品价签收口可售档位。
// Fast/Mini/2.5 只开放 480p/720p；2.0 Standard 开放四档；1.x 不支持顶层 resolution。
func seedanceAllowedResolutions(model string) []string {
	if !isSeedance2(model) {
		return nil
	}
	n := strings.ToLower(strings.TrimSpace(model))
	if strings.Contains(n, "-2-0-mini") || strings.Contains(n, "-2-0-fast") || strings.Contains(n, "seedance-2-5") {
		return []string{"480p", "720p"}
	}
	return []string{"480p", "720p", "1080p", "4K"}
}

// NormalizeSeedanceResolution 归一化并校验分辨率；空值默认 720p，非法档位不静默降级。
// 导出给任务 Service 使用，保证入库、Ark payload 与后续计费使用同一个档位。
func NormalizeSeedanceResolution(model string, resolution string) (string, error) {
	allowed := seedanceAllowedResolutions(model)
	r := strings.TrimSpace(resolution)
	if allowed == nil {
		if r != "" {
			return "", fmt.Errorf("模型 %s 不支持指定分辨率，请改用 Seedance 2.x", model)
		}
		return "", nil
	}
	if r == "" {
		return "720p", nil
	}
	if strings.EqualFold(r, "4k") {
		r = "4K"
	} else {
		r = strings.ToLower(r)
	}
	for _, candidate := range allowed {
		if candidate == r {
			return r, nil
		}
	}
	return "", fmt.Errorf("模型 %s 不支持分辨率 %s(可选: %s)", model, resolution, strings.Join(allowed, "/"))
}

// normalizeSeedanceDuration 按模型族裁剪时长(避免越界触发 ark 报错)：
//   - Seedance 2.x(含 2.5)：支持 4-15 整数秒，缺省 5；
//   - Seedance 1.0：仅 5/10s，缺省 5。
func normalizeSeedanceDuration(model string, durationSec int) int {
	if isSeedance2(model) {
		switch {
		case durationSec <= 0:
			return 5
		case durationSec < 4:
			return 4
		case durationSec > 15:
			return 15
		default:
			return durationSec
		}
	}
	if durationSec >= 10 {
		return 10
	}
	return 5
}

// resolveFrames 解出首/尾帧 URL。优先取显式 FirstFrameUrl/LastFrameUrl；
// 未显式首帧时退回 ImageUrls 第一张(向后兼容旧的「参考图=首帧」图生视频)。
func (g *SeedanceVideoGenerator) resolveFrames(req *VideoGenerateRequest) (first string, last string) {
	if u := strings.TrimSpace(req.FirstFrameUrl); isHTTPURL(u) {
		first = u
	}
	if u := strings.TrimSpace(req.LastFrameUrl); isHTTPURL(u) {
		last = u
	}
	if first == "" {
		for _, u := range compactStrings(req.ImageUrls) {
			if isHTTPURL(u) {
				first = u
				break
			}
		}
	}
	return first, last
}

// Seedance 2.0 多模态参考素材上限(超出部分 ark 会 400，先裁到合法区间)。
const (
	seedanceMaxRefImages = 9
	seedanceMaxRefVideos = 3
)

// httpURLsCapped 过滤出合法 http(s) URL 并截断到 max 个。
func httpURLsCapped(urls []string, max int) []string {
	out := make([]string, 0, len(urls))
	for _, u := range compactStrings(urls) {
		if !isHTTPURL(u) {
			continue
		}
		out = append(out, u)
		if len(out) >= max {
			break
		}
	}
	return out
}

// videoContentWithRole 组装带 role 的 video_url content 项(role 与 type 同级)。
// 只吃公网 URL——ark 侧自己去拉流，本地文件必须先传对象存储。
func videoContentWithRole(url string, role string) map[string]interface{} {
	return map[string]interface{}{
		"type":      "video_url",
		"video_url": map[string]string{"url": url},
		"role":      role,
	}
}

// imageContentWithRole 组装带 role 的 image_url content 项(role 与 type 同级)。
func imageContentWithRole(url string, role string) map[string]interface{} {
	return map[string]interface{}{
		"type":      "image_url",
		"image_url": map[string]string{"url": url},
		"role":      role,
	}
}
