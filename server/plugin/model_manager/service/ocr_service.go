package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	orgReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

// OcrService 图片识别(OCR)服务：把图片里的文字/版面转成文本或 Markdown。
//
// 走哪个模型由「模型管理 → 图片识别」的默认 OCR 模型决定（开箱按硅基流动 deepseek-ai/DeepSeek-OCR），
// 协议为 OpenAI 兼容 /chat/completions + image_url，所以任何 OpenAI 兼容的视觉模型都能顶上。
// 供其他插件直接调用：mmService.Service.OcrService.RecognizeURL(ctx, url, opts)。
//
// ⚠️ 能力边界：DeepSeek-OCR 的可信能力是「文字/版面转写」，不是通用识图问答。
// 它并非不会描述画面——给它「这是什么」它会答，但实测掺假严重：
// 同一张粉状冲调饮品照片，它说成「一杯冰淇淋」、凭空加出并不存在的鼠标、
// 还编出「表面有一些卡夫卡的果实」；换成单据图问「合计金额多少」则直接跑出一整段无关英文。
// 结论：转写可信，理解不可信。需要图片语义理解/打标/问答请用默认视觉模型(DefaultKeyVision)。
type OcrService struct{}

// OCR 识别模式
const (
	// OcrModeMarkdown 版面转 Markdown（默认）：保留标题/表格结构
	OcrModeMarkdown = "markdown"
	// OcrModeText 纯文本转写：只要文字，不要 Markdown 语法
	OcrModeText = "text"
	// OcrModeGrounding 带版面坐标：额外返回每个文本块的类型与归一化坐标(0-1000)
	OcrModeGrounding = "grounding"
)

// ocrModePrompts 各模式对应的提示词。
// 用 DeepSeek-OCR 官方约定的英文指令（模型即按此训练），对其它 OpenAI 兼容视觉模型同样可读。
// 注意：不拼 `<image>` 占位符——硅基流动侧会自行注入，手写反而会在部分模型上被当成字面量。
var ocrModePrompts = map[string]string{
	OcrModeMarkdown:  "Convert the document to markdown.",
	OcrModeText:      "Free OCR.",
	OcrModeGrounding: "<|grounding|>Convert the document to markdown.",
}

// ocrDefaultMaxTokens 单次识别的最大输出 token。
// ⚠️ 别调大：DeepSeek-OCR 的 max_seq_len 总共只有 8192（输入+输出共享），
// 单给 max_tokens=8192 会被直接拒："max_tokens (8192) have exceeded max_seq_len (8192) limit"。
// 图片本身要吃掉近千甚至数千 prompt token，4096 是留足余量的稳妥档；
// 真撞上限时 recognize() 会自动降档重试（见 ocrMinMaxTokens）。
const ocrDefaultMaxTokens = 4096

// ocrMinMaxTokens 降档重试的下限：撞 max_seq_len 时逐次折半，低于此值不再重试。
const ocrMinMaxTokens = 512

// ocrMaxImageBytes 单张图片原始字节上限(10MB)。base64 后约 13.3MB，再大上游普遍会拒。
const ocrMaxImageBytes = 10 << 20

// ocrHTTPTimeout 整页文档识别可能跑十几秒，给 120s。
const ocrHTTPTimeout = 120 * time.Second

// OcrOptions 一次识别的可选参数
type OcrOptions struct {
	// Mode 识别模式(markdown/text/grounding)，空=markdown
	Mode string
	// Prompt 自定义提示词；非空则覆盖 Mode 的内置提示词
	Prompt string
	// MaxTokens 最大输出 token，<=0 用默认 8192
	MaxTokens int
	// ModelID 指定用哪个 OCR 模型(mm_model.id)；0=用「默认 OCR 模型」
	ModelID uint
}

// OcrBlock grounding 模式下的一个版面块
type OcrBlock struct {
	// Label 块类型：title / text / table / figure ...（由模型给出）
	Label string `json:"label"`
	// Text 该块的文字内容
	Text string `json:"text"`
	// Box 归一化坐标 [x1,y1,x2,y2]，取值 0-1000（乘以图片实际宽高/1000 得像素坐标）
	Box []int `json:"box"`
}

// OcrOutcome 一次识别的结果 + 留痕信息
type OcrOutcome struct {
	// Text 清洗后的正文（已剥离 grounding 标记）
	Text string `json:"text"`
	// Blocks 版面块，仅 grounding 模式非空
	Blocks []OcrBlock `json:"blocks"`
	// Raw 模型原始输出（grounding 模式下含 <|ref|>/<|det|> 标记），便于排查
	Raw string `json:"raw"`
	// ProviderName 实际使用的服务商，便于排查和留痕
	ProviderName string `json:"providerName"`
	ProviderType string `json:"providerType"`
	// ModelName 实际使用的模型
	ModelName        string `json:"modelName"`
	PromptTokens     int    `json:"promptTokens"`
	CompletionTokens int    `json:"completionTokens"`
	// FinishReason 上游结束原因(stop/length…)，length 常伴随退化复读
	FinishReason string `json:"finishReason"`
	// Degenerate 输出是否判定为「退化复读」——图里没字时 OCR 模型会疯狂复读同一片段
	// (实测纯图形图片吐出 5000+ 字符的 NorthNorthSouthSouth… 直到烧光 token)。
	// 调用方应把 Degenerate=true 的结果视为「本图无可识别文字」，不要拿去喂下游。
	Degenerate bool `json:"degenerate"`
	// ElapsedMs 上游耗时(毫秒)
	ElapsedMs int64 `json:"elapsedMs"`
}

// RecognizeURL 识别一个可公开访问的图片 URL。
func (s *OcrService) RecognizeURL(ctx context.Context, imageURL string, opts OcrOptions) (*OcrOutcome, error) {
	imageURL = strings.TrimSpace(imageURL)
	if imageURL == "" {
		return nil, fmt.Errorf("图片 URL 不能为空")
	}
	if !strings.HasPrefix(imageURL, "http://") && !strings.HasPrefix(imageURL, "https://") && !strings.HasPrefix(imageURL, "data:") {
		return nil, fmt.Errorf("图片 URL 必须是 http(s) 或 data URI")
	}
	return s.recognize(ctx, imageURL, opts)
}

// RecognizeBytes 识别一张本地图片字节（内部转 data URI 直传，无需先上传对象存储）。
// mimeType 如 image/png、image/jpeg；留空按 image/png。
func (s *OcrService) RecognizeBytes(ctx context.Context, data []byte, mimeType string, opts OcrOptions) (*OcrOutcome, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("图片数据不能为空")
	}
	if len(data) > ocrMaxImageBytes {
		return nil, fmt.Errorf("图片过大(%.1fMB)，请压缩到 %dMB 以内", float64(len(data))/(1<<20), ocrMaxImageBytes>>20)
	}
	mimeType = strings.TrimSpace(mimeType)
	if mimeType == "" {
		mimeType = "image/png"
	}
	dataURI := "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
	return s.recognize(ctx, dataURI, opts)
}

// OcrConfigured 是否已配置可用的默认 OCR 模型（供调用方在真正上传前做前置校验）。
func (s *OcrService) OcrConfigured(ctx context.Context) bool {
	mdl, err := (&DefaultService{}).GetDefault(ctx, model.DefaultKeyOCR)
	if err != nil {
		return false
	}
	return strings.TrimSpace(mdl.Provider.ApiKey) != ""
}

// resolveOcrModel 解析本次要用的 OCR 模型：优先指定 ID，否则取默认 OCR 模型。
func resolveOcrModel(ctx context.Context, modelID uint) (model.Model, error) {
	if modelID > 0 {
		var m model.Model
		if err := global.GVA_DB.WithContext(ctx).Preload("Provider").First(&m, modelID).Error; err != nil {
			return m, fmt.Errorf("指定的 OCR 模型不存在(id=%d)", modelID)
		}
		if m.Status == nil || !*m.Status {
			return m, fmt.Errorf("模型「%s」未启用", m.Name)
		}
		if err := model.RequireModel(&m, model.DefaultKeyOCR); err != nil {
			return m, err
		}
		return m, nil
	}
	mdl, err := (&DefaultService{}).GetDefault(ctx, model.DefaultKeyOCR)
	if err != nil {
		return mdl, fmt.Errorf("未配置默认图片识别模型，请在「模型管理 → 图片识别」中配置: %w", err)
	}
	return mdl, nil
}

// recognize 核心：按 OpenAI 兼容 /chat/completions + image_url 协议发一次识别请求。
func (s *OcrService) recognize(ctx context.Context, imageRef string, opts OcrOptions) (*OcrOutcome, error) {
	mdl, err := resolveOcrModel(ctx, opts.ModelID)
	if err != nil {
		return nil, err
	}
	provider := mdl.Provider
	base := strings.TrimRight(strings.TrimSpace(provider.BaseUrl), "/")
	if base == "" {
		return nil, fmt.Errorf("服务商「%s」未配置 API 地址", provider.Name)
	}
	if strings.TrimSpace(provider.ApiKey) == "" {
		return nil, fmt.Errorf("服务商「%s」未配置 API Key", provider.Name)
	}

	mode := strings.ToLower(strings.TrimSpace(opts.Mode))
	prompt := strings.TrimSpace(opts.Prompt)
	if prompt == "" {
		p, ok := ocrModePrompts[mode]
		if !ok {
			mode = OcrModeMarkdown
			p = ocrModePrompts[OcrModeMarkdown]
		}
		prompt = p
	}
	maxTokens := opts.MaxTokens
	if maxTokens <= 0 {
		maxTokens = ocrDefaultMaxTokens
	}

	// 撞 max_seq_len 时逐次折半重试：OCR 模型的输入(图片)+输出共享同一序列预算，
	// 图片越密 prompt 越大，能留给输出的额度就越小，静态默认值挡不住所有图。
	var (
		raw     []byte
		elapsed int64
	)
	for {
		raw, elapsed, err = postOcrChatCompletion(ctx, base, provider.ApiKey, mdl.Name, imageRef, prompt, maxTokens)
		if err == nil {
			break
		}
		if !isMaxSeqLenError(err) || maxTokens/2 < ocrMinMaxTokens {
			return nil, fmt.Errorf("%s 识别失败(%s): %w", provider.Name, mdl.Name, err)
		}
		maxTokens /= 2
		global.GVA_LOG.Warn("[OCR] 撞上游序列上限，降档重试",
			zap.String("model", mdl.Name), zap.Int("maxTokens", maxTokens), zap.Error(err))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("解析 %s 识别响应失败: %w (原文: %s)", provider.Name, err, truncateForLog(string(raw), 300))
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("%s 识别返回空结果(模型 %s)", provider.Name, mdl.Name)
	}

	content := parsed.Choices[0].Message.Content
	out := &OcrOutcome{
		Raw:              content,
		Text:             stripGroundingMarkers(content),
		ProviderName:     provider.Name,
		ProviderType:     provider.Type,
		ModelName:        mdl.Name,
		PromptTokens:     parsed.Usage.PromptTokens,
		CompletionTokens: parsed.Usage.CompletionTokens,
		FinishReason:     parsed.Choices[0].FinishReason,
		ElapsedMs:        elapsed,
	}
	out.Degenerate = looksDegenerate(out.Text)
	if out.Degenerate {
		global.GVA_LOG.Warn("[OCR] 输出判定为退化复读(该图多半没有可识别文字)",
			zap.String("model", mdl.Name), zap.String("finishReason", out.FinishReason),
			zap.Int("completionTokens", out.CompletionTokens))
	}
	out.Blocks = make([]OcrBlock, 0)
	if mode == OcrModeGrounding || strings.Contains(content, "<|ref|>") {
		out.Blocks = parseGroundingBlocks(content)
	}

	// 集中扣款：识别成功后按 token 自动扣组织积分(计费身份由 ctx 经 WithOCRBilling 带入)。
	billOCRForUsage(ctx, mdl, out.PromptTokens, out.CompletionTokens)
	return out, nil
}

// postOcrChatCompletion 发一次 OpenAI 兼容 chat/completions(带图) 请求，返回响应体与耗时(ms)。
// 非 200 一律作为 error 返回（错误信息取上游 error.message），由调用方决定是否降档重试。
func postOcrChatCompletion(ctx context.Context, base, apiKey, modelName, imageRef, prompt string, maxTokens int) ([]byte, int64, error) {
	payload, err := json.Marshal(map[string]any{
		"model":      modelName,
		"max_tokens": maxTokens,
		"messages": []map[string]any{{
			"role": "user",
			"content": []map[string]any{
				{"type": "image_url", "image_url": map[string]any{"url": imageRef}},
				{"type": "text", "text": prompt},
			},
		}},
	})
	if err != nil {
		return nil, 0, fmt.Errorf("构造识别请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, 0, fmt.Errorf("构造识别请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	start := time.Now()
	resp, err := (&http.Client{Timeout: ocrHTTPTimeout}).Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("请求识别接口失败: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	elapsed := time.Since(start).Milliseconds()

	if resp.StatusCode != http.StatusOK {
		msg := extractAPIError(raw)
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, truncateForLog(string(raw), 300))
		}
		return nil, elapsed, fmt.Errorf("%s", msg)
	}
	return raw, elapsed, nil
}

// isMaxSeqLenError 上游是否因「输出额度超过总序列上限」而拒绝
// （如 "max_tokens (8192) have exceeded max_seq_len (8192) limit"）。
func isMaxSeqLenError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "max_seq_len") ||
		(strings.Contains(msg, "max_tokens") && strings.Contains(msg, "exceed"))
}

// ===================== grounding 输出解析 =====================
//
// DeepSeek-OCR 在 grounding 模式下输出形如：
//
//	<|ref|>title<|/ref|><|det|>[[44, 90, 790, 168]]<|/det|>
//	# 出库单 No. HT-001
//
// 坐标是 0-1000 归一化的 [x1,y1,x2,y2]（已实测：乘 实际宽高/1000 即得像素框）。

var (
	groundingRefRe = regexp.MustCompile(`<\|ref\|>(.*?)<\|/ref\|>\s*<\|det\|>(.*?)<\|/det\|>`)
	groundingIntRe = regexp.MustCompile(`-?\d+`)
	// 剥离所有 grounding 标记（含只出现半边的残缺标记），用于拿干净正文
	groundingStripRe = regexp.MustCompile(`<\|ref\|>.*?<\|/ref\|>|<\|det\|>.*?<\|/det\|>|<\|[a-zA-Z_/]*\|>`)
)

// stripGroundingMarkers 剥离 grounding 标记，返回干净正文。
func stripGroundingMarkers(s string) string {
	if !strings.Contains(s, "<|") {
		return strings.TrimSpace(s)
	}
	cleaned := groundingStripRe.ReplaceAllString(s, "")
	// 标记剥掉后会留下成片空行，压成最多一个空行
	lines := strings.Split(cleaned, "\n")
	kept := make([]string, 0, len(lines))
	blank := 0
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			blank++
			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}
		kept = append(kept, strings.TrimRight(ln, " \t"))
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

// parseGroundingBlocks 把 grounding 输出切成「类型 + 坐标 + 文字」的版面块。
// 每个块的文字 = 该 ref/det 标记之后、下一个标记之前的内容。
func parseGroundingBlocks(s string) []OcrBlock {
	blocks := make([]OcrBlock, 0)
	matches := groundingRefRe.FindAllStringSubmatchIndex(s, -1)
	for i, m := range matches {
		label := strings.TrimSpace(s[m[2]:m[3]])
		boxStr := s[m[4]:m[5]]
		textEnd := len(s)
		if i+1 < len(matches) {
			textEnd = matches[i+1][0]
		}
		text := stripGroundingMarkers(s[m[1]:textEnd])

		nums := groundingIntRe.FindAllString(boxStr, -1)
		box := make([]int, 0, 4)
		for _, n := range nums {
			v, err := strconv.Atoi(n)
			if err != nil {
				continue // 坐标里混进非数字：跳过该值，不影响其余块
			}
			box = append(box, v)
			if len(box) == 4 {
				break // 一个 det 里可能有多个框，只取第一个作为该块外接框
			}
		}
		blocks = append(blocks, OcrBlock{Label: label, Text: text, Box: box})
	}
	return blocks
}

// ===================== 退化复读检测 =====================

const (
	// degenerateMinRunes 低于此长度不判退化：短输出本来就没有统计意义，
	// 而正常单据/截图转写往往就几十上百字，误杀代价高。
	degenerateMinRunes = 300
	// degenerateNGram 用几字窗口统计重复
	degenerateNGram = 5
	// degenerateUniqueRatio 去重 n-gram 占比低于此值判为复读。
	// 实测参考：纯图形无文字图的复读输出约 0.003；正常中文文档接近 1；正常英文长文约 0.3~0.6。
	degenerateUniqueRatio = 0.15
)

// looksDegenerate 判断 OCR 输出是否是「退化复读」。
//
// 图里没有可识别文字时，OCR 模型不会老实返回空，而是复读同一片段直到烧光 max_tokens
// (实测纯色块图片吐出 5000+ 字符的 "NorthNorthNorthSouthSouth…")。
// 这种内容一旦喂进对话上下文就是纯污染，必须在源头拦掉。
//
// 判据：去重 5-gram 占全部 5-gram 的比例。复读文本的 n-gram 高度重复，比例会低到 0.01 以下。
func looksDegenerate(s string) bool {
	// 归一化空白，避免换行/空格排布影响窗口切分
	r := []rune(strings.Join(strings.Fields(s), " "))
	total := len(r) - degenerateNGram + 1
	if len(r) < degenerateMinRunes || total <= 0 {
		return false
	}
	seen := make(map[string]struct{}, total)
	for i := 0; i < total; i++ {
		seen[string(r[i:i+degenerateNGram])] = struct{}{}
	}
	return float64(len(seen))/float64(total) < degenerateUniqueRatio
}

// truncateForLog 截断超长响应体，避免日志/错误信息爆炸。
func truncateForLog(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// ===================== OCR 计费 =====================
//
// 设计同 ASR：扣款只此一处——任何经由 OcrService 的识别成功后都会按 token 自动扣组织积分，
// 调用方只需通过 WithOCRBilling 把「谁来付费」随 ctx 带进来。

const (
	PointSourceOCR = "ocr_recognize" // OCR 识图积分来源
	PointTxnOCR    = "图片识别"         // 交易类型展示名
)

type ocrBillingKey struct{}

type ocrBillingCtx struct {
	OrgID   uint
	UserID  uint
	Remarks string
}

// WithOCRBilling 把 OCR 计费身份注入 ctx。之后经由 OcrService 的识别成功即自动扣组织积分。
// orgID=0 视为无组织(系统内部调用)，不扣款。
func WithOCRBilling(ctx context.Context, orgID, userID uint, remarks string) context.Context {
	return context.WithValue(ctx, ocrBillingKey{}, ocrBillingCtx{OrgID: orgID, UserID: userID, Remarks: remarks})
}

// billOCRForUsage 识别成功后自动结算：按输入/输出 token × 模型单价 × 服务商倍率扣分。
// best-effort：无计费身份/未配价则跳过；失败仅记日志，不推翻已完成的识别结果。
func billOCRForUsage(ctx context.Context, mdl model.Model, promptTokens, completionTokens int) {
	info, ok := ctx.Value(ocrBillingKey{}).(ocrBillingCtx)
	if !ok || info.OrgID == 0 {
		return // 未带计费身份(系统内部/未指定付费组织)则不扣
	}
	cents, modelName := LLMCostForModel(mdl, promptTokens, completionTokens, 0)
	if cents <= 0 {
		return // 未配价/免费模型(如硅基流动 DeepSeek-OCR)不扣
	}
	remarks := info.Remarks
	if remarks == "" {
		remarks = fmt.Sprintf("图片识别(%s)", modelName)
	}
	if err := orgService.Service.Organizational.DeductPoints(orgReqModel.PointsRequest{
		OrgNodeId:       info.OrgID,
		Points:          cents,
		TransactionType: PointTxnOCR,
		OperatorID:      info.UserID,
		OperatorType:    "user",
		Source:          PointSourceOCR,
		Remarks:         remarks,
	}); err != nil {
		global.GVA_LOG.Warn("[OCR计费] 扣除积分失败(best-effort)",
			zap.Uint("org", info.OrgID), zap.Int("points", cents),
			zap.String("model", modelName), zap.Error(err))
	}
}
