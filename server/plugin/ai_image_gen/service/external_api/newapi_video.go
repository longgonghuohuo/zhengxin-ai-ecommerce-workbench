package external_api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

// NewApiVideoGenerator —— new-api 系视频网关（maxforai 等）的视频生成驱动。
//
// 之所以单独写一版而不是复用 SeedanceVideoGenerator：这类网关**不是** ark 原生协议，
// 而是自己包了一层 OpenAI 风格的简化接口——
//
//	创建: POST {base}/v1/video/generations  {model, prompt, image, video, seconds}  -> { task_id, status }
//	轮询: GET  {base}/v1/videos/{task_id}   -> { status, progress, fail_reason, ...成片URL }
//
// 关键价值：`image` + `video` 两个参考素材字段是平铺的顶层字段，天然就是
// 「我的产品图 + 别家那几秒动作 → 同款动作换成我的产品」，无需 ark 那套 content/role 结构。
//
// 状态字面量在这层是混着大小写来的（queued / PROCESSING / SUCCESS / FAILURE），统一大写比较。
type NewApiVideoGenerator struct {
	config      NewApiVideoConfig
	modelName   string // 本地注册名(mm_model.name)
	remoteModel string // 网关侧模型名
	client      *http.Client
	logger      *zap.Logger
}

type NewApiVideoConfig struct {
	Host string // 形如 https://maxforai.top 或 https://maxforai.top/v1(尾部 /v1 会被剥掉)
	Key  string
}

const (
	newApiVideoCreateTimeout = 2 * time.Minute
	// 实测这类网关 480p/4s 一条要跑 ~18 分钟(排队 + 生成)，所以轮询上限不能按"几分钟"设。
	// 上界贴 ai_video 的 asynq Timeout(60min)，留 15 分钟给成片下载与转存。
	newApiVideoPollTimeout  = 45 * time.Minute
	newApiVideoPollInterval = 10 * time.Second
)

func NewNewApiVideoGenerator(cfg NewApiVideoConfig, modelName, remoteModel string, logger *zap.Logger) *NewApiVideoGenerator {
	if strings.TrimSpace(remoteModel) == "" {
		remoteModel = modelName
	}
	return &NewApiVideoGenerator{
		config:      cfg,
		modelName:   modelName,
		remoteModel: remoteModel,
		client:      newDirectHTTPClient(newApiVideoPollTimeout),
		logger:      logger,
	}
}

func (g *NewApiVideoGenerator) GetModelName() string { return g.modelName }

func (g *NewApiVideoGenerator) Generate(req *VideoGenerateRequest) (*VideoGenerateResponse, error) {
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
		return nil, fmt.Errorf("上传视频结果失败: %w", err)
	}
	return &VideoGenerateResponse{
		TaskID:      taskID,
		Videos:      []string{uploadedURL},
		DurationSec: g.normalizeDuration(req.DurationSec),
	}, nil
}

// base 归一网关根地址（去掉尾部 / 与 /v1，路径里统一自己拼 /v1/...）。
func (g *NewApiVideoGenerator) base() string {
	h := strings.TrimRight(strings.TrimSpace(g.config.Host), "/")
	return strings.TrimSuffix(h, "/v1")
}

// normalizeDuration 网关按 seconds 计费，落在 4~12 秒；越界会被判非法。
func (g *NewApiVideoGenerator) normalizeDuration(sec int) int {
	if sec <= 0 {
		return 4
	}
	if sec < 4 {
		return 4
	}
	if sec > 12 {
		return 12
	}
	return sec
}

// createTask 提交生成任务。
//
// 参考素材取「首选参考图/参考视频，退回首帧/ImageUrls」——调用方若还在用老的图生视频字段也能跑，
// 但只有显式的 ReferenceVideoUrls 才会走参考视频生视频。
func (g *NewApiVideoGenerator) createTask(req *VideoGenerateRequest) (string, error) {
	payload := map[string]any{
		"model":   g.remoteModel,
		"prompt":  strings.TrimSpace(req.Prompt),
		"seconds": g.normalizeDuration(req.DurationSec),
	}
	if r := normalizeSeedanceRatio(req.AspectRatio, req.Orientation); r != "" {
		payload["ratio"] = r
	}
	if img := g.pickImage(req); img != "" {
		payload["image"] = img
	}
	if vids := httpURLsCapped(req.ReferenceVideoUrls, seedanceMaxRefVideos); len(vids) > 0 {
		// 网关只吃单个 video 字段，多段参考取第一段
		payload["video"] = vids[0]
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化视频生成请求失败: %w", err)
	}
	raw, err := g.do(http.MethodPost, g.base()+"/v1/video/generations", body, newApiVideoCreateTimeout)
	if err != nil {
		return "", err
	}
	var resp struct {
		TaskID  string `json:"task_id"`
		ID      string `json:"id"`
		Status  string `json:"status"`
		Message string `json:"message"`
		Code    string `json:"code"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("解析视频生成响应失败: %w (body=%s)", err, truncateForLog(raw))
	}
	taskID := firstNonEmpty(resp.TaskID, resp.ID)
	if taskID == "" {
		return "", fmt.Errorf("视频生成未返回任务ID: %s", truncateForLog(raw))
	}
	return taskID, nil
}

// pickImage 选一张图当参考图：优先 ReferenceImageUrls，其次首帧，最后 ImageUrls 第一张。
func (g *NewApiVideoGenerator) pickImage(req *VideoGenerateRequest) string {
	if imgs := httpURLsCapped(req.ReferenceImageUrls, 1); len(imgs) > 0 {
		return imgs[0]
	}
	if u := strings.TrimSpace(req.FirstFrameUrl); isHTTPURL(u) {
		return u
	}
	if imgs := httpURLsCapped(req.ImageUrls, 1); len(imgs) > 0 {
		return imgs[0]
	}
	return ""
}

// waitUntilCompleted 轮询直到出片/失败/超时。
func (g *NewApiVideoGenerator) waitUntilCompleted(taskID string) (string, error) {
	deadline := time.Now().Add(newApiVideoPollTimeout)
	url := g.base() + "/v1/videos/" + taskID
	for {
		if time.Now().After(deadline) {
			return "", fmt.Errorf("视频生成超时未完成(任务 %s)", taskID)
		}
		time.Sleep(newApiVideoPollInterval)

		raw, err := g.do(http.MethodGet, url, nil, 60*time.Second)
		if err != nil {
			// 轮询期的偶发网络错不该直接判死，等下一轮
			if g.logger != nil {
				g.logger.Warn("[视频网关] 轮询失败,稍后重试", zap.String("taskId", taskID), zap.Error(err))
			}
			continue
		}
		var st struct {
			Status     string `json:"status"`
			Progress   int    `json:"progress"`
			FailReason string `json:"fail_reason"`
		}
		if err := json.Unmarshal(raw, &st); err != nil {
			continue
		}
		switch strings.ToUpper(strings.TrimSpace(st.Status)) {
		case "SUCCESS", "SUCCEEDED", "COMPLETED":
			if u := extractVideoURL(raw); u != "" {
				return u, nil
			}
			return "", fmt.Errorf("视频任务已完成但未找到成片地址: %s", truncateForLog(raw))
		case "FAILURE", "FAILED", "ERROR":
			msg := strings.TrimSpace(st.FailReason)
			if msg == "" {
				msg = truncateForLog(raw)
			}
			return "", fmt.Errorf("视频生成失败: %s", msg)
		}
	}
}

// do 发一次请求并返回响应体（非 2xx 直接带 body 报错，便于定位网关侧参数问题）。
func (g *NewApiVideoGenerator) do(method, url string, body []byte, timeout time.Duration) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(g.config.Key))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := *g.client
	client.Timeout = timeout
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求视频网关失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
	if err != nil {
		return nil, fmt.Errorf("读取视频网关响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("视频网关返回 %d: %s", resp.StatusCode, truncateForLog(raw))
	}
	return raw, nil
}

// extractVideoURL 从任务详情里捞成片地址。
// 网关不同版本把地址放在不同键上（video_url / url / data.video_url / results[0].url…），
// 与其穷举字段名，不如递归扫一遍 JSON 找第一个像视频的 URL——字段改名也不会失联。
func extractVideoURL(raw []byte) string {
	var any0 any
	if err := json.Unmarshal(raw, &any0); err != nil {
		return ""
	}
	var found string
	var walk func(v any)
	walk = func(v any) {
		if found != "" {
			return
		}
		switch t := v.(type) {
		case string:
			if looksLikeVideoURL(t) {
				found = t
			}
		case []any:
			for _, it := range t {
				walk(it)
			}
		case map[string]any:
			// 先看常见键，命中就不必扫整棵树
			for _, k := range []string{"video_url", "videoUrl", "url", "output", "result"} {
				if s, ok := t[k].(string); ok && looksLikeVideoURL(s) {
					found = s
					return
				}
			}
			for _, it := range t {
				walk(it)
			}
		}
	}
	walk(any0)
	return found
}

func looksLikeVideoURL(s string) bool {
	s = strings.TrimSpace(s)
	if !isHTTPURL(s) {
		return false
	}
	low := strings.ToLower(s)
	// 去掉查询串再看扩展名（带签名的 URL 后面常挂一长串参数）
	if i := strings.IndexByte(low, '?'); i >= 0 {
		low = low[:i]
	}
	for _, ext := range []string{".mp4", ".mov", ".webm", ".m4v"} {
		if strings.HasSuffix(low, ext) {
			return true
		}
	}
	return false
}

func truncateForLog(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	if len(s) > 400 {
		return s[:400] + "…"
	}
	return s
}
