package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	neturl "net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.uber.org/zap"
)

const (
	kieVideoCreateTimeout = 2 * time.Minute
	kieVideoPollTimeout   = 15 * time.Minute
	kieVideoPollInterval  = 5 * time.Second
)

type KieVideoConfig struct {
	Host        string
	Key         string
	CallbackURL string
}

type kieVideoEnvelope struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type kieURLCandidate struct {
	Path string
	URL  string
}

type KieVideoGenerator struct {
	config       KieVideoConfig
	logger       *zap.Logger
	client       *http.Client
	modelName    string
	createPath   string
	recordPath   string
	buildPayload func(*VideoGenerateRequest) map[string]interface{}
	resolveMeta  func(*VideoGenerateRequest) VideoGenerateResponse
}

func NewKieVeoVideoGenerator(cfg KieVideoConfig, modelName string, remoteModel string, logger *zap.Logger) *KieVideoGenerator {
	return newKieVideoGenerator(
		cfg,
		modelName,
		"/api/v1/veo/generate",
		"/api/v1/veo/record-info",
		logger,
		func(req *VideoGenerateRequest) map[string]interface{} {
			imageURLs := compactStrings(req.ImageUrls)
			aspectRatio := normalizeAspectRatio(req.AspectRatio, req.Orientation)
			payload := map[string]interface{}{
				"prompt":         strings.TrimSpace(req.Prompt),
				"model":          remoteModel,
				"aspect_ratio":   aspectRatio,
				"duration":       normalizeVeoDuration(req.DurationSec),
				"enableFallback": true,
			}

			if len(imageURLs) > 0 {
				generationType, err := resolveVeoGenerationType(remoteModel, imageURLs)
				if err != nil {
					payload["invalidReason"] = err.Error()
				} else if generationType != "" {
					payload["generationType"] = generationType
				}
				payload["imageUrls"] = imageURLs
			}
			if cfg.CallbackURL != "" {
				payload["callBackUrl"] = cfg.CallbackURL
			}
			return payload
		},
		func(req *VideoGenerateRequest) VideoGenerateResponse {
			return VideoGenerateResponse{DurationSec: normalizeVeoDuration(req.DurationSec)}
		},
	)
}

func NewKieStoryboardVideoGenerator(cfg KieVideoConfig, modelName string, remoteModel string, logger *zap.Logger) *KieVideoGenerator {
	return newKieVideoGenerator(
		cfg,
		modelName,
		"/api/v1/jobs/createTask",
		"/api/v1/jobs/recordInfo",
		logger,
		func(req *VideoGenerateRequest) map[string]interface{} {
			duration := normalizeStoryboardDuration(req.DurationSec)
			imageURLs := compactStrings(req.ImageUrls)

			input := map[string]interface{}{
				"prompt":       strings.TrimSpace(req.Prompt),
				"aspect_ratio": normalizeAspectRatio(req.AspectRatio, req.Orientation),
				"shots": []map[string]interface{}{
					{
						"Scene":    strings.TrimSpace(req.Prompt),
						"duration": duration,
					},
				},
			}

			if len(imageURLs) > 0 {
				input["image_urls"] = imageURLs
				input["n_frames"] = len(imageURLs)
				input["upload_method"] = "image_urls"
			}

			payload := map[string]interface{}{
				"workflowName": "sora_text_2_video_storyboard_api",
				"model":        remoteModel,
				"input":        input,
			}
			if cfg.CallbackURL != "" {
				payload["callBackUrl"] = cfg.CallbackURL
			}
			return payload
		},
		func(req *VideoGenerateRequest) VideoGenerateResponse {
			return VideoGenerateResponse{DurationSec: normalizeStoryboardDuration(req.DurationSec)}
		},
	)
}

func newKieVideoGenerator(
	cfg KieVideoConfig,
	modelName string,
	createPath string,
	recordPath string,
	logger *zap.Logger,
	buildPayload func(*VideoGenerateRequest) map[string]interface{},
	resolveMeta func(*VideoGenerateRequest) VideoGenerateResponse,
) *KieVideoGenerator {
	return &KieVideoGenerator{
		config:       cfg,
		logger:       logger,
		client:       &http.Client{Timeout: kieVideoCreateTimeout},
		modelName:    modelName,
		createPath:   createPath,
		recordPath:   recordPath,
		buildPayload: buildPayload,
		resolveMeta:  resolveMeta,
	}
}

func (g *KieVideoGenerator) GetModelName() string {
	return g.modelName
}

func (g *KieVideoGenerator) Generate(req *VideoGenerateRequest) (*VideoGenerateResponse, error) {
	payload := g.buildPayload(req)
	if invalidReason, ok := payload["invalidReason"].(string); ok && invalidReason != "" {
		return nil, fmt.Errorf("%s", invalidReason)
	}
	delete(payload, "invalidReason")

	taskID, err := g.createTask(payload)
	if err != nil {
		return nil, err
	}

	recordData, err := g.waitUntilCompleted(taskID)
	if err != nil {
		return nil, err
	}

	videoURLs := extractResultVideoURLs(recordData, compactStrings(req.ImageUrls))
	if len(videoURLs) == 0 {
		return nil, fmt.Errorf("KIE 任务已完成，但未返回视频地址")
	}

	uploadedURLs, err := g.uploadResultVideos(videoURLs)
	if err != nil {
		return nil, err
	}

	resp := g.resolveMeta(req)
	resp.TaskID = taskID
	resp.Videos = uploadedURLs
	return &resp, nil
}

func (g *KieVideoGenerator) createTask(payload map[string]interface{}) (string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化 KIE 请求失败: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), kieVideoCreateTimeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.config.Host+g.createPath, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("创建 KIE 请求失败: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+g.config.Key)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("KIE 创建任务失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
	if err != nil {
		return "", fmt.Errorf("读取 KIE 创建响应失败: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("KIE 创建任务失败(%d): %s", resp.StatusCode, ProviderResponseSnippet(respBody))
	}

	envelope, dataValue, err := parseKieEnvelope(respBody)
	if err != nil {
		return "", err
	}

	taskID := extractFirstStringByKeys(dataValue, "taskId", "jobId", "id")
	if taskID == "" {
		return "", fmt.Errorf("KIE 创建响应缺少 taskId: %s", strings.TrimSpace(string(envelope.Data)))
	}
	return taskID, nil
}

func (g *KieVideoGenerator) waitUntilCompleted(taskID string) (interface{}, error) {
	deadline := time.Now().Add(kieVideoPollTimeout)

	for time.Now().Before(deadline) {
		dataValue, status, errMessage, err := g.getTaskRecord(taskID)
		if err != nil {
			return nil, err
		}

		switch normalizeKieTaskStatus(status) {
		case "completed":
			return dataValue, nil
		case "failed":
			if errMessage == "" {
				errMessage = "KIE 任务失败"
			}
			return nil, fmt.Errorf("%s", errMessage)
		}

		time.Sleep(kieVideoPollInterval)
	}

	return nil, fmt.Errorf("KIE 视频生成超时")
}

func (g *KieVideoGenerator) getTaskRecord(taskID string) (interface{}, string, string, error) {
	queryURL := g.config.Host + g.recordPath + "?taskId=" + neturl.QueryEscape(strings.TrimSpace(taskID))
	httpReq, err := http.NewRequest(http.MethodGet, queryURL, nil)
	if err != nil {
		return nil, "", "", fmt.Errorf("创建 KIE 查询请求失败: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+g.config.Key)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return nil, "", "", fmt.Errorf("KIE 查询任务详情失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
	if err != nil {
		return nil, "", "", fmt.Errorf("读取 KIE 查询响应失败: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, "", "", fmt.Errorf("KIE 查询任务详情失败(%d): %s", resp.StatusCode, ProviderResponseSnippet(respBody))
	}

	_, dataValue, err := parseKieEnvelope(respBody)
	if err != nil {
		return nil, "", "", err
	}

	status := firstNonEmpty(
		extractFirstStringByKeys(dataValue, "status", "state"),
		statusFromSuccessFlag(extractFirstStringByKeys(dataValue, "successFlag")),
	)
	errMessage := firstNonEmpty(
		extractFirstStringByKeys(dataValue, "failMsg", "errorMessage", "errorMsg", "message"),
	)
	return dataValue, status, errMessage, nil
}

func (g *KieVideoGenerator) uploadResultVideos(videoURLs []string) ([]string, error) {
	uploadedURLs := make([]string, 0, len(videoURLs))
	failures := make([]string, 0)
	baseTS := time.Now().UnixNano()

	for index, videoURL := range videoURLs {
		key := fmt.Sprintf("ai-gen/video-%d-%d%s", baseTS, index+1, fileExtFromURL(videoURL))
		uploadedURL, err := DownloadAndUploadAsset(g.client, videoURL, key)
		if err != nil {
			g.logger.Warn("上传 KIE 视频结果失败", zap.String("source", videoURL), zap.Error(err))
			failures = append(failures, err.Error())
			continue
		}
		uploadedURLs = append(uploadedURLs, uploadedURL)
	}

	if len(uploadedURLs) == 0 {
		return nil, fmt.Errorf("上传 KIE 视频结果失败: %s", strings.Join(failures, "; "))
	}

	return uploadedURLs, nil
}

func parseKieEnvelope(respBody []byte) (*kieVideoEnvelope, interface{}, error) {
	var envelope kieVideoEnvelope
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return nil, nil, fmt.Errorf("解析 KIE 响应失败: %w", err)
	}

	if envelope.Code != 0 && envelope.Code != http.StatusOK {
		errMessage := firstNonEmpty(strings.TrimSpace(envelope.Msg), strings.TrimSpace(envelope.Message), ProviderResponseSnippet(respBody))
		return nil, nil, fmt.Errorf("KIE 接口返回错误: %s", errMessage)
	}

	var dataValue interface{}
	if len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		if err := json.Unmarshal(envelope.Data, &dataValue); err != nil {
			return nil, nil, fmt.Errorf("解析 KIE data 字段失败: %w", err)
		}
	}

	return &envelope, dataValue, nil
}

func extractResultVideoURLs(dataValue interface{}, sourceImageURLs []string) []string {
	candidates := make([]kieURLCandidate, 0)
	collectKieURLs(dataValue, "", &candidates)

	sourceSet := make(map[string]struct{}, len(sourceImageURLs))
	for _, source := range sourceImageURLs {
		sourceSet[source] = struct{}{}
	}

	videoMatches := make([]string, 0)
	resultMatches := make([]string, 0)
	fallbackMatches := make([]string, 0)

	for _, candidate := range candidates {
		if _, exists := sourceSet[candidate.URL]; exists {
			continue
		}

		path := strings.ToLower(candidate.Path)
		switch {
		case isVideoURL(candidate.URL):
			videoMatches = append(videoMatches, candidate.URL)
		case strings.Contains(path, "video") || strings.Contains(path, "result") || strings.Contains(path, "output"):
			resultMatches = append(resultMatches, candidate.URL)
		case !isImageURL(candidate.URL):
			fallbackMatches = append(fallbackMatches, candidate.URL)
		}
	}

	if urls := uniqueStrings(videoMatches); len(urls) > 0 {
		return urls
	}
	if urls := uniqueStrings(resultMatches); len(urls) > 0 {
		return urls
	}
	return uniqueStrings(fallbackMatches)
}

func collectKieURLs(value interface{}, path string, out *[]kieURLCandidate) {
	switch typed := value.(type) {
	case map[string]interface{}:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			nextPath := key
			if path != "" {
				nextPath = path + "." + key
			}
			collectKieURLs(typed[key], nextPath, out)
		}
	case []interface{}:
		for index, item := range typed {
			nextPath := fmt.Sprintf("%s[%d]", path, index)
			collectKieURLs(item, nextPath, out)
		}
	case string:
		raw := strings.TrimSpace(typed)
		if raw == "" {
			return
		}

		if parsedJSON, ok := tryParseJSONString(raw); ok {
			collectKieURLs(parsedJSON, path, out)
			return
		}

		if isHTTPURL(raw) {
			*out = append(*out, kieURLCandidate{Path: path, URL: raw})
		}
	}
}

func tryParseJSONString(raw string) (interface{}, bool) {
	if raw == "" {
		return nil, false
	}

	if !strings.HasPrefix(raw, "{") && !strings.HasPrefix(raw, "[") {
		return nil, false
	}

	var parsed interface{}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, false
	}
	return parsed, true
}

func extractFirstStringByKeys(value interface{}, keys ...string) string {
	keySet := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		keySet[strings.ToLower(strings.TrimSpace(key))] = struct{}{}
	}
	return walkForFirstString(value, keySet)
}

func walkForFirstString(value interface{}, keys map[string]struct{}) string {
	switch typed := value.(type) {
	case map[string]interface{}:
		for key, item := range typed {
			if _, ok := keys[strings.ToLower(strings.TrimSpace(key))]; ok {
				if asString := stringifyValue(item); asString != "" {
					return asString
				}
			}
		}

		mapKeys := make([]string, 0, len(typed))
		for key := range typed {
			mapKeys = append(mapKeys, key)
		}
		sort.Strings(mapKeys)
		for _, key := range mapKeys {
			if found := walkForFirstString(typed[key], keys); found != "" {
				return found
			}
		}
	case []interface{}:
		for _, item := range typed {
			if found := walkForFirstString(item, keys); found != "" {
				return found
			}
		}
	}

	return ""
}

func stringifyValue(value interface{}) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case float64:
		return strings.TrimSpace(fmt.Sprintf("%.0f", typed))
	case json.Number:
		return strings.TrimSpace(typed.String())
	case bool:
		if typed {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}

func statusFromSuccessFlag(successFlag string) string {
	switch strings.TrimSpace(successFlag) {
	case "1", "true":
		return "completed"
	case "2", "3":
		return "failed"
	case "0", "false":
		return "processing"
	default:
		return ""
	}
}

func normalizeKieTaskStatus(status string) string {
	normalized := strings.ToLower(strings.TrimSpace(status))
	switch {
	case normalized == "":
		return "processing"
	case strings.Contains(normalized, "success"),
		strings.Contains(normalized, "succeed"),
		strings.Contains(normalized, "complete"),
		strings.Contains(normalized, "finish"),
		strings.Contains(normalized, "done"):
		return "completed"
	case strings.Contains(normalized, "fail"),
		strings.Contains(normalized, "error"),
		strings.Contains(normalized, "cancel"):
		return "failed"
	case strings.Contains(normalized, "pending"),
		strings.Contains(normalized, "queue"),
		strings.Contains(normalized, "process"),
		strings.Contains(normalized, "run"),
		strings.Contains(normalized, "submit"),
		strings.Contains(normalized, "wait"):
		return "processing"
	default:
		return normalized
	}
}

func normalizeAspectRatio(aspectRatio string, orientation string) string {
	trimmed := strings.TrimSpace(aspectRatio)
	if trimmed != "" {
		return trimmed
	}

	switch strings.ToLower(strings.TrimSpace(orientation)) {
	case "portrait":
		return "9:16"
	case "square":
		return "1:1"
	default:
		return "16:9"
	}
}

func normalizeVeoDuration(durationSec int) int {
	switch {
	case durationSec <= 0:
		return 5
	case durationSec <= 6:
		return 5
	default:
		return 8
	}
}

func resolveVeoGenerationType(model string, imageURLs []string) (string, error) {
	switch len(imageURLs) {
	case 0:
		return "", nil
	case 1, 2:
		return "FIRST_AND_LAST_FRAMES_2_VIDEO", nil
	case 3:
		if model != "veo3_fast" {
			return "", fmt.Errorf("KIE 文档当前仅 veo3_fast 支持 3 张参考图生成")
		}
		return "REFERENCE_2_VIDEO", nil
	default:
		return "", fmt.Errorf("KIE Veo 当前最多支持 3 张参考图")
	}
}

func normalizeStoryboardDuration(durationSec int) int {
	if durationSec <= 0 {
		return 5
	}
	return durationSec
}

func compactStrings(values []string) []string {
	result := make([]string, 0, len(values))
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
	}
	return result
}

func uniqueStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func isHTTPURL(value string) bool {
	parsed, err := neturl.Parse(value)
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

func isVideoURL(value string) bool {
	ext := strings.ToLower(fileExtFromURL(value))
	switch ext {
	case ".mp4", ".mov", ".webm", ".m4v", ".avi", ".mkv":
		return true
	default:
		return false
	}
}

func isImageURL(value string) bool {
	ext := strings.ToLower(fileExtFromURL(value))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp", ".svg":
		return true
	default:
		return false
	}
}

func fileExtFromURL(rawURL string) string {
	parsed, err := neturl.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ".mp4"
	}

	ext := strings.ToLower(filepath.Ext(parsed.Path))
	if ext == "" {
		return ".mp4"
	}
	return ext
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
