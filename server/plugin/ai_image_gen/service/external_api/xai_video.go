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

// XaiVideoGenerator —— xAI 官方视频接口（Grok Imagine）的视频生成驱动。
//
// 直连 api.x.ai，或走声明「官方格式」的兼容网关（openlux 等），协议一致：
//
//	创建: POST {base}/v1/videos/generations
//	      {model, prompt, aspect_ratio, resolution, duration, image:{url}} -> { request_id }
//	轮询: GET  {base}/v1/videos/{request_id}
//	      未完成只回 {request_id}(无 status)；done 带 video_url/url/video.url；failed 带 error.message
//
// 与 new-api 系（NewApiVideoGenerator）的区别，三处都会导致 400，不能复用那一版：
//   - 路径是 videos 复数，且轮询 ID 由 request_id 给出；
//   - 参考图是 {"url": ...} 对象，平铺成字符串会报 xaiMediaRef 类型不匹配；
//   - aspect_ratio / resolution / duration 三个字段缺一不可，且比例枚举不含 21:9。
type XaiVideoGenerator struct {
	config      XaiVideoConfig
	modelName   string // 本地注册名(mm_model.name)
	remoteModel string // 网关侧模型名
	client      *http.Client
	logger      *zap.Logger
}

type XaiVideoConfig struct {
	Host string // 形如 https://api.x.ai 或 https://api.openlux.ai/v1(尾部 /v1 会被剥掉)
	Key  string
}

const (
	xaiVideoCreateTimeout = 2 * time.Minute
	// 实测 6s/480p 十几秒出片，但排队高峰会拖长，上限留宽一点。
	xaiVideoPollTimeout  = 20 * time.Minute
	xaiVideoPollInterval = 5 * time.Second

	// 官方支持 480p / 720p。默认取 720p 保画质；单价约为 480p 的 1.4~1.75 倍，
	// 实际扣费按 mm_model 的「元/秒」由管理员配置。
	xaiVideoResolution = "720p"

	xaiVideoDefaultDuration = 5
	xaiVideoMinDuration     = 1
	xaiVideoMaxDuration     = 15
)

// xaiVideoMirrorGrace 出片后等网关转存镜像地址的宽限期。
//
// 必须等：x.ai 原始地址 vidgen.x.ai 在国内被 DNS 污染成 Meta 的 IP(31.13.x / 2a03:2880:x)，
// 生产机 v4/v6 都连不上，只有网关同源转存的那份能下（实测 200）。而出片瞬间那一两次轮询
// 只回 video.url，镜像要十几秒后才补上——直接用原始地址就是必然失败。
// 变量而非常量，便于测试里调短。
var xaiVideoMirrorGrace = 60 * time.Second

func NewXaiVideoGenerator(cfg XaiVideoConfig, modelName, remoteModel string, logger *zap.Logger) *XaiVideoGenerator {
	if strings.TrimSpace(remoteModel) == "" {
		remoteModel = modelName
	}
	return &XaiVideoGenerator{
		config:      cfg,
		modelName:   modelName,
		remoteModel: remoteModel,
		client:      newDirectHTTPClient(xaiVideoPollTimeout),
		logger:      logger,
	}
}

func (g *XaiVideoGenerator) GetModelName() string { return g.modelName }

func (g *XaiVideoGenerator) Generate(req *VideoGenerateRequest) (*VideoGenerateResponse, error) {
	requestID, err := g.createTask(req)
	if err != nil {
		return nil, err
	}
	videoURL, durationSec, err := g.waitUntilCompleted(requestID)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("ai-gen/video-%d%s", time.Now().UnixNano(), fileExtFromURL(videoURL))
	uploadedURL, err := DownloadAndUploadAsset(g.client, videoURL, key)
	if err != nil {
		return nil, fmt.Errorf("上传视频结果失败: %w", err)
	}
	if durationSec <= 0 {
		durationSec = normalizeXaiDuration(req.DurationSec)
	}
	return &VideoGenerateResponse{
		TaskID:      requestID,
		Videos:      []string{uploadedURL},
		DurationSec: durationSec,
	}, nil
}

// base 归一网关根地址（去掉尾部 / 与 /v1，路径里统一自己拼 /v1/...）。
func (g *XaiVideoGenerator) base() string {
	h := strings.TrimRight(strings.TrimSpace(g.config.Host), "/")
	return strings.TrimSuffix(h, "/v1")
}

// createTask 提交生成任务，返回 request_id。
func (g *XaiVideoGenerator) createTask(req *VideoGenerateRequest) (string, error) {
	payload := map[string]any{
		"model":        g.remoteModel,
		"prompt":       strings.TrimSpace(req.Prompt),
		"aspect_ratio": normalizeXaiRatio(req.AspectRatio, req.Orientation),
		"resolution":   xaiVideoResolution,
		"duration":     normalizeXaiDuration(req.DurationSec),
	}
	// 参考图/首帧：xAI 只吃单张，且必须是 {"url": ...} 对象。
	// grok-imagine-video-1.5-preview 只做图生视频，没图会被网关直接拒绝。
	if img := g.pickImage(req); img != "" {
		payload["image"] = map[string]string{"url": img}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化视频生成请求失败: %w", err)
	}
	raw, err := g.do(http.MethodPost, g.base()+"/v1/videos/generations", body, xaiVideoCreateTimeout)
	if err != nil {
		return "", err
	}
	var resp struct {
		RequestID string `json:"request_id"`
		ID        string `json:"id"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("解析视频生成响应失败: %w (body=%s)", err, truncateForLog(raw))
	}
	requestID := firstNonEmpty(resp.RequestID, resp.ID)
	if requestID == "" {
		return "", fmt.Errorf("视频生成未返回任务ID: %s", truncateForLog(raw))
	}
	return requestID, nil
}

// pickImage 选一张图当参考图：优先 ReferenceImageUrls，其次首帧，最后 ImageUrls 第一张。
func (g *XaiVideoGenerator) pickImage(req *VideoGenerateRequest) string {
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

// waitUntilCompleted 轮询直到出片/失败/超时，返回成片地址与实际时长。
func (g *XaiVideoGenerator) waitUntilCompleted(requestID string) (string, int, error) {
	deadline := time.Now().Add(xaiVideoPollTimeout)
	url := g.base() + "/v1/videos/" + requestID
	var mirrorDeadline time.Time // 首次看到 done 但只有原始地址时才开始计时
	for {
		if time.Now().After(deadline) {
			return "", 0, fmt.Errorf("视频生成超时未完成(任务 %s)", requestID)
		}
		time.Sleep(xaiVideoPollInterval)

		raw, err := g.do(http.MethodGet, url, nil, 60*time.Second)
		if err != nil {
			// 轮询期的偶发网络错不该直接判死，等下一轮
			if g.logger != nil {
				g.logger.Warn("[xAI视频] 轮询失败,稍后重试", zap.String("requestId", requestID), zap.Error(err))
			}
			continue
		}
		var st struct {
			Status   string `json:"status"`
			VideoURL string `json:"video_url"`
			URL      string `json:"url"`
			Video    struct {
				URL      string `json:"url"`
				Duration int    `json:"duration"`
			} `json:"video"`
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(raw, &st); err != nil {
			if g.logger != nil {
				g.logger.Warn("[xAI视频] 轮询响应解析失败,稍后重试",
					zap.String("requestId", requestID), zap.Error(err), zap.String("body", truncateForLog(raw)))
			}
			continue
		}
		switch strings.ToUpper(strings.TrimSpace(st.Status)) {
		case "DONE", "SUCCESS", "SUCCEEDED", "COMPLETED":
			// video_url / url 是网关侧的转存镜像，优先用它（见 xaiVideoMirrorGrace 的说明）。
			if u := firstNonEmpty(st.VideoURL, st.URL); u != "" {
				return u, st.Video.Duration, nil
			}
			origin := strings.TrimSpace(st.Video.URL)
			if origin == "" {
				return "", 0, fmt.Errorf("视频任务已完成但未找到成片地址: %s", truncateForLog(raw))
			}
			if mirrorDeadline.IsZero() {
				mirrorDeadline = time.Now().Add(xaiVideoMirrorGrace)
			}
			if time.Now().Before(mirrorDeadline) {
				continue // 镜像还没转存好，再等一轮
			}
			// 宽限期内网关始终没给镜像：退回原始地址（境外部署能下，国内会在下载环节报错）。
			if g.logger != nil {
				g.logger.Warn("[xAI视频] 网关未在宽限期内给出转存地址,回退 x.ai 原始地址",
					zap.String("requestId", requestID), zap.String("url", origin))
			}
			return origin, st.Video.Duration, nil
		case "FAILED", "FAILURE", "ERROR":
			msg := strings.TrimSpace(st.Error.Message)
			if msg == "" {
				msg = truncateForLog(raw)
			}
			return "", 0, fmt.Errorf("视频生成失败: %s", msg)
		}
	}
}

// do 发一次请求并返回响应体（非 2xx 直接带 body 报错，便于定位网关侧参数问题）。
func (g *XaiVideoGenerator) do(method, url string, body []byte, timeout time.Duration) ([]byte, error) {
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
		return nil, fmt.Errorf("请求 xAI 视频网关失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
	if err != nil {
		return nil, fmt.Errorf("读取 xAI 视频网关响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("xAI 视频网关返回 %d: %s", resp.StatusCode, truncateForLog(raw))
	}
	return raw, nil
}

// normalizeXaiRatio xAI 接受的比例枚举（不含 21:9），越界会被反序列化直接拒掉，缺省 16:9。
func normalizeXaiRatio(aspectRatio string, orientation string) string {
	switch strings.TrimSpace(aspectRatio) {
	case "1:1", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3":
		return strings.TrimSpace(aspectRatio)
	}
	if strings.EqualFold(strings.TrimSpace(orientation), "portrait") {
		return "9:16"
	}
	return "16:9"
}

// normalizeXaiDuration 网关限定 [1,15] 秒，越界报 400。
func normalizeXaiDuration(sec int) int {
	if sec <= 0 {
		return xaiVideoDefaultDuration
	}
	if sec < xaiVideoMinDuration {
		return xaiVideoMinDuration
	}
	if sec > xaiVideoMaxDuration {
		return xaiVideoMaxDuration
	}
	return sec
}
