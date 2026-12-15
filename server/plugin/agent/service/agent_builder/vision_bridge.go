package agent_builder

import (
	"context"
	"regexp"
	"strings"
	"sync"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
)

// 视觉转述桥：主对话模型不支持识图(如 DeepSeek)时，把消息里的图片转成文字，
// 替换 image_url part → text part——保证纯文本模型的对话不因图片直接 400 断流，用户无感。
//
// 两段式(DeepSeek 官方 App 也是先 OCR 再喂对话模型这个路子，但顺序上我们必须先判后转)：
//
//  1. 视觉模型(默认视觉模型，如豆包/Gemini)描述画面，并同时给出「这张图是否文字密集」的判定。
//  2. 判定为文字密集时，才追加调 OCR(默认图片识别模型，如 DeepSeek-OCR)做**逐字转写**——
//     截图/单据/长图文案只靠视觉模型描述会把原文"转述"掉，数字和措辞全失真，OCR 才能保真。
//
// ⚠️ 为什么必须先判后转、不能无脑两路并行：
// 实测把一张无文字的纯色块图丢给 DeepSeek-OCR，它不会返回空，而是**编**——
// 一次编出 5000+ 字符的 "NorthNorthSouthSouth…" 复读，另一次编出一张
// "<table><tr><td>Category</td><td>Value</td>…" 的假表格(短、finish_reason=stop，看着完全正常)。
// 后者靠任何内容启发式都识别不了，所以门禁只能来自可信的视觉模型，不能来自 OCR 自己的输出。
//
// 没配视觉模型时不跑 OCR：宁可回落到占位提示，也不能把编造内容注入对话。

// visionBridgePrompt 转述提示词（后端写死；要点：客观、全量、含文字/数据/布局，供后续对话引用）。
// 首行强制输出 TEXT_RICH 标记，作为「是否值得再跑一次 OCR 逐字转写」的门禁——
// 这个判定必须由可信的视觉模型给出，不能交给 OCR 自己(它在无字图上会编)。
const visionBridgePrompt = "第一行只输出 `TEXT_RICH: yes` 或 `TEXT_RICH: no`：" +
	"图中含成段文字/表格/单据/界面文案等需要逐字保真的内容时输出 yes，纯照片、风景、人物、图形等无实质文字时输出 no。" +
	"从第二行开始，客观、完整地描述这张图片的全部关键信息：包括画面主体、场景、可见的文字内容(逐字转录)、" +
	"数据/表格/图表数值、界面布局或版式结构、颜色与风格特征。不要臆测图里没有的内容，不要给建议，" +
	"直接输出描述本身。这段描述将代替图片供一个无法看图的AI在对话中使用。"

// textRichMarkerRe 抓取并剥离首行的 TEXT_RICH 标记（模型可能加粗/加反引号，放宽匹配）。
var textRichMarkerRe = regexp.MustCompile("(?i)^[\\s`*_>-]*TEXT_RICH\\s*[:：]\\s*(yes|no)[\\s`*_]*\\r?\\n?")

// visionBridgeMaxRunes 单路转述文本上限：两路合并后最多约 2×，别把对话上下文顶爆。
const visionBridgeMaxRunes = 2000

// visionDescCache 图片URL → 转述文本(进程内缓存)：历史消息每轮都会带同一张图，避免重复调用视觉模型。
var visionDescCache sync.Map

// ModelSupportsVision 查询模型是否具备视觉能力(mm_model.vision)。查不到模型时按不支持处理(走桥最安全)。
func ModelSupportsVision(ctx context.Context, llmID uint) bool {
	if llmID == 0 {
		return false
	}
	var m mmModel.Model
	if err := global.GVA_DB.WithContext(ctx).Select("vision").First(&m, llmID).Error; err != nil {
		return false
	}
	return m.Vision != nil && *m.Vision
}

// BridgeVisionMessages 主模型不识图时，把 msgs(历史+当轮)里的图片替换为视觉模型的文字转述。
// 原地修改；主模型支持视觉或消息里没有图片时零开销直接返回。
func BridgeVisionMessages(ctx context.Context, mainLLMID uint, msgs []*schema.Message) {
	hasImage := false
	for _, m := range msgs {
		if m == nil {
			continue
		}
		for _, p := range m.MultiContent {
			if p.Type == schema.ChatMessagePartTypeImageURL {
				hasImage = true
				break
			}
		}
		if hasImage {
			break
		}
	}
	if !hasImage || ModelSupportsVision(ctx, mainLLMID) {
		return
	}

	for _, m := range msgs {
		if m == nil || len(m.MultiContent) == 0 {
			continue
		}
		changed := false
		next := make([]schema.ChatMessagePart, 0, len(m.MultiContent))
		for _, p := range m.MultiContent {
			if p.Type != schema.ChatMessagePartTypeImageURL || p.ImageURL == nil || p.ImageURL.URL == "" {
				next = append(next, p)
				continue
			}
			desc := describeImageCached(ctx, p.ImageURL.URL)
			next = append(next, schema.ChatMessagePart{
				Type: schema.ChatMessagePartTypeText,
				Text: "[用户发送的图片，以下是它的文字转写与画面描述]\n" + desc,
			})
			changed = true
		}
		if changed {
			m.MultiContent = next
		}
	}
}

// describeImageCached 带缓存的单图转文字；两路都不可用时返回可读的占位说明(不断流)。
func describeImageCached(ctx context.Context, url string) string {
	if v, ok := visionDescCache.Load(url); ok {
		return v.(string)
	}
	desc := transcribeAndDescribeImage(ctx, url)
	if desc == "" {
		// 失败不缓存(下轮可重试)，返回占位让对话继续
		return "（当前对话模型不支持识图，且视觉转述暂不可用：请在「模型管理→默认模型」配置「默认图片识别模型」或具备视觉能力的「默认视觉模型」，或更换支持识图的对话模型）"
	}
	visionDescCache.Store(url, desc)
	return desc
}

// transcribeAndDescribeImage 视觉模型描述 →（判定为文字密集时）追加 OCR 逐字转写，合并成一段供纯文本模型引用。
// 视觉模型没配或失败则直接返回空（由上层给占位）；OCR 这一路是纯增强，失败不影响主流程。
func transcribeAndDescribeImage(ctx context.Context, url string) string {
	descText, textRich := describeImage(ctx, url)
	if descText == "" {
		return "" // 视觉模型不可用：不退而求其次去跑 OCR，避免把编造内容当成图片内容注入
	}
	if !textRich {
		return "【画面描述】\n" + descText
	}

	ocrText := transcribeImage(ctx, url)
	if ocrText == "" {
		return "【画面描述】\n" + descText // OCR 没配/失败：降级为仅描述，对话照常
	}
	// OCR 放前面：文字密集图里纯文本模型最需要的是原文保真，画面描述是补充语境
	return "【图中文字(逐字转写)】\n" + ocrText + "\n\n【画面描述】\n" + descText
}

// transcribeImage 调「默认图片识别模型」(OCR)逐字转写图中文字；未配置则静默跳过(返回空)。
// 只做转写不做理解——OCR 模型被问画面语义会掺假，语义交给 describeImage。
func transcribeImage(ctx context.Context, url string) string {
	if !mmservice.Service.OcrService.OcrConfigured(ctx) {
		return "" // 未配默认 OCR 模型：这一路直接跳过，不算失败
	}
	out, err := mmservice.Service.OcrService.RecognizeURL(ctx, url, mmservice.OcrOptions{
		Mode: mmservice.OcrModeMarkdown,
	})
	if err != nil {
		// best-effort，但必须留痕：静默跳过会让"图里的字模型没看见"完全无从排查
		global.GVA_LOG.Warn("视觉转述桥 OCR 转写失败(降级为仅画面描述)", zap.Error(err), zap.String("url", url))
		return ""
	}
	if out.Degenerate {
		// 图里没字时 OCR 会复读几千字垃圾，喂进对话就是纯污染——直接丢弃，让画面描述那一路兜底
		return ""
	}
	text := strings.TrimSpace(out.Text)
	if r := []rune(text); len(r) > visionBridgeMaxRunes {
		text = string(r[:visionBridgeMaxRunes]) + "…"
	}
	return text
}

// describeImage 调「默认视觉模型」对单张图生成语义描述。
// 返回 (描述, 是否文字密集)；未配置或失败返回 ("", false)。
// textRich 取自模型按提示词输出的首行 TEXT_RICH 标记，该标记会从描述里剥掉，不进对话上下文。
func describeImage(ctx context.Context, url string) (string, bool) {
	vm, err := mmservice.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil || vm.ID == 0 {
		return "", false
	}
	cm := NewChatModelWithConfig(ctx, vm.ID, agentModel.AgentModelConfig{}, ReasoningModeOff)
	if cm == nil {
		return "", false
	}
	out, err := cm.Generate(ctx, []*schema.Message{
		{
			Role: schema.User,
			MultiContent: []schema.ChatMessagePart{
				{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: url}},
				{Type: schema.ChatMessagePartTypeText, Text: visionBridgePrompt},
			},
		},
	})
	if err != nil || out == nil {
		global.GVA_LOG.Warn("视觉转述桥调用失败", zap.Error(err), zap.String("url", url))
		return "", false
	}
	desc, textRich := splitTextRichMarker(strings.TrimSpace(out.Content))
	if r := []rune(desc); len(r) > visionBridgeMaxRunes {
		desc = string(r[:visionBridgeMaxRunes]) + "…"
	}
	return desc, textRich
}

// splitTextRichMarker 剥离首行 TEXT_RICH 标记并返回其取值。
// 模型没按格式输出时按 false 处理——宁可少跑一次 OCR，也不要在无字图上冒编造的风险。
func splitTextRichMarker(s string) (string, bool) {
	m := textRichMarkerRe.FindStringSubmatch(s)
	if m == nil {
		return s, false
	}
	return strings.TrimSpace(textRichMarkerRe.ReplaceAllString(s, "")), strings.EqualFold(m[1], "yes")
}
