package request

import (
	"net/url"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	stylemodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model"
)

// AnalyzeField 一个待拆解的维度。正式框架由服务端持有；该结构也用于内部规范化。
type AnalyzeField struct {
	Key  string `json:"key" binding:"required,max=64"`
	Name string `json:"name" binding:"required,max=64"`
	Hint string `json:"hint" binding:"max=256"`
	// Cls A=版式随机组合 / B=风格调性锁定 / C=信息照用户输入。
	// 提炼「视觉基因」时只取 B 类：A 类每版都要变，C 类是用户自己的产品信息，都不该进风格锚点。
	Cls string `json:"cls" binding:"omitempty,oneof=A B C"`
}

// AnalyzeReferenceRequest 多张对标图联合拆解入参。
// ImageURL 仅用于识别滚动发布期间的旧前端请求，正式训练仍要求 ImageURLs 至少 3 张。
type AnalyzeReferenceRequest struct {
	ImageURLs []string `json:"imageUrls" binding:"omitempty,max=8,dive,required,max=2048"`
	ImageURL  string   `json:"imageUrl" binding:"omitempty,max=2048"`
	// Fields 仅兼容滚动发布期间的旧前端，服务端不会使用其中的名称、分类或提示。
	Fields []AnalyzeField `json:"fields" binding:"omitempty,max=120"`
}

// AnalyzeProductRequest 识别用户产品的品类、使用关系与主体事实。
type AnalyzeProductRequest struct {
	ImageURLs   []string `json:"imageUrls" binding:"required,min=1,max=5,dive,required,max=2048"`
	ProductInfo string   `json:"productInfo" binding:"max=2000"`
}

// NormalizedImageURLs 返回去空、去重后的产品事实图 URL。
func (r *AnalyzeProductRequest) NormalizedImageURLs() []string {
	out := make([]string, 0, len(r.ImageURLs))
	seen := make(map[string]struct{}, len(r.ImageURLs))
	for _, raw := range r.ImageURLs {
		normalized := normalizeImageURL(raw)
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	return out
}

// NormalizedImageURLs 返回去空、去重后的对标图 URL，并兼容旧请求的 imageUrl 字段。
func (r *AnalyzeReferenceRequest) NormalizedImageURLs() []string {
	urls := r.ImageURLs
	if len(urls) == 0 && strings.TrimSpace(r.ImageURL) != "" {
		urls = []string{r.ImageURL}
	}
	out := make([]string, 0, len(urls))
	seen := make(map[string]struct{}, len(urls))
	for _, raw := range urls {
		normalized := normalizeImageURL(raw)
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	return out
}

func normalizeImageURL(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return value
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Fragment = ""
	return parsed.String()
}

// CreateStyleTableRequest 保存一份训练结果到表格库
type CreateStyleTableRequest struct {
	Name               string                              `json:"name" binding:"required,max=128"`
	CoverURL           string                              `json:"coverUrl" binding:"max=2048"`
	ReferenceImageURLs []string                            `json:"referenceImageUrls" binding:"required,min=3,max=8,dive,required,max=2048"`
	Fields             map[string]string                   `json:"fields" binding:"required"`
	PerImage           []stylemodel.ReferenceImageAnalysis `json:"perImage" binding:"required,min=3,max=8"`
	ConsensusGenes     []stylemodel.ConsensusGene          `json:"consensusGenes" binding:"required,min=1"`
	StyleSummary       string                              `json:"styleSummary" binding:"max=512"`
	RegenPrompt        string                              `json:"regenPrompt" binding:"max=8000"`
	StylePrompt        string                              `json:"stylePrompt" binding:"max=8000"`
	AnalysisVersion    string                              `json:"analysisVersion" binding:"omitempty,max=64"`
	AnalysisProof      string                              `json:"analysisProof" binding:"required,max=2048"`
}

// StyleTableSearchRequest 表格库查询
type StyleTableSearchRequest struct {
	request.PageInfo
	Keyword string `json:"keyword" form:"keyword"`
}

// BatchGenerateRequest 批量出图入参
type BatchGenerateRequest struct {
	ModelID uint   `json:"modelId"`
	Model   string `json:"model" binding:"required,max=128"`
	// 官方预设按 key/version 解析，与 StyleTableID 互斥；两者都未提供时使用 StylePrompt。
	StylePresetKey     string `json:"stylePresetKey" binding:"max=64"`
	StylePresetVersion string `json:"stylePresetVersion" binding:"max=64"`
	StyleTableID       uint   `json:"styleTableId"`
	StylePrompt        string `json:"stylePrompt" binding:"max=8000"`
	// ProductImageUrls 用户自己的产品图，走图像编辑保住产品真实外观
	ProductImageUrls []string `json:"productImageUrls" binding:"required,min=1,max=5"`
	ProductInfo      string   `json:"productInfo" binding:"max=2000"`
	// ProductAnalysis 必须来自 analyzeProduct，并由 ProductAnalysisProof 绑定当前产品图与产品信息。
	ProductAnalysis      *stylemodel.ProductSemanticAnalysis `json:"productAnalysis" binding:"required"`
	ProductAnalysisProof string                              `json:"productAnalysisProof" binding:"required,max=2048"`
	// DisplayMode auto=按品类推荐；其余值是用户显式覆盖。
	DisplayMode string `json:"displayMode" binding:"omitempty,oneof=auto model_worn human_interaction product_only no_people_scene"`
	AspectRatio string `json:"aspectRatio" binding:"required,max=32"`
	// Count 出几版，每版换一套构图，其余风格锚定不变
	Count int `json:"count" binding:"required,min=1,max=8"`
	// TextMode none=纯图无文案 / withText=画面带文案
	TextMode string `json:"textMode" binding:"omitempty,oneof=none withText"`
}

// TaskStatusRequest 查询本次下发的出图任务进度。
// 出图是异步的（单张 15~90 秒），页面需要轮询才能把图显示出来。
type TaskStatusRequest struct {
	TaskIDs []uint `json:"taskIds" binding:"required,min=1,max=8"`
}
