package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	imageService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/request"
	styleResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/response"
	"gorm.io/gorm"
)

// StyleTableService 表格库：沉淀训练结果，供后续批量出图反复复用。
type StyleTableService struct{}

// scopeByOwner 组织级隔离；与 ai_image_gen 的归属口径保持一致。
func scopeByOwner(db *gorm.DB, orgID, userID uint) *gorm.DB {
	if orgID > 0 {
		return db.Where("org_id = ?", orgID)
	}
	return db.Where("org_id IS NULL AND created_by = ?", userID)
}

func (s *StyleTableService) Create(req *request.CreateStyleTableRequest, userID, orgID uint) (*model.StyleTable, error) {
	referenceURLs := (&request.AnalyzeReferenceRequest{ImageURLs: req.ReferenceImageURLs}).NormalizedImageURLs()
	if len(referenceURLs) != len(req.ReferenceImageURLs) || len(referenceURLs) < 3 || len(referenceURLs) > 8 {
		return nil, fmt.Errorf("正式风格母体必须包含 3-8 张参考图")
	}
	if len(req.PerImage) != len(referenceURLs) {
		return nil, fmt.Errorf("逐图证据数量与参考图数量不一致")
	}
	if len(req.ConsensusGenes) == 0 {
		return nil, fmt.Errorf("缺少跨图共识证据，无法保存正式风格母体")
	}
	if err := imageService.ValidateUserImageURLs(referenceURLs...); err != nil {
		return nil, err
	}
	if err := verifyAnalysisProof(
		req.AnalysisProof, userID, orgID, referenceURLs, req.Fields, req.PerImage, req.ConsensusGenes, req.StyleSummary, req.RegenPrompt,
	); err != nil {
		return nil, err
	}

	fields := sanitizeSavedFields(req.Fields)
	styleSummary := sanitizeModelText(req.StyleSummary, 512)
	regenPrompt := sanitizeModelText(req.RegenPrompt, 4000)
	stylePrompt := BuildConsensusStylePrompt(CanonicalAnalyzeFields(), req.ConsensusGenes)

	fieldsRaw, err := encodeJSON(fields, "拆解结果")
	if err != nil {
		return nil, err
	}
	referenceImagesRaw, err := encodeJSON(referenceURLs, "参考图列表")
	if err != nil {
		return nil, err
	}
	perImageRaw, err := encodeJSON(req.PerImage, "逐图证据")
	if err != nil {
		return nil, err
	}
	consensusRaw, err := encodeJSON(req.ConsensusGenes, "跨图共识")
	if err != nil {
		return nil, err
	}
	row := &model.StyleTable{
		Name:              strings.TrimSpace(req.Name),
		CoverURL:          referenceURLs[0],
		ReferenceImages:   referenceImagesRaw,
		Fields:            fieldsRaw,
		StyleSummary:      styleSummary,
		RegenPrompt:       regenPrompt,
		StylePrompt:       stylePrompt,
		PerImageAnalysis:  perImageRaw,
		ConsensusEvidence: consensusRaw,
		AnalysisVersion:   multiReferenceAnalysisVersion,
	}
	if orgID > 0 {
		row.OrgID = &orgID
	}
	if userID > 0 {
		row.CreatedBy = &userID
	}
	if err := global.GVA_DB.Create(row).Error; err != nil {
		return nil, fmt.Errorf("保存表格失败: %w", err)
	}
	row.FieldMap = fields
	row.ReferenceImageURLs = append([]string(nil), referenceURLs...)
	row.PerImage = append([]model.ReferenceImageAnalysis(nil), req.PerImage...)
	row.ConsensusGenes = append([]model.ConsensusGene(nil), req.ConsensusGenes...)
	return row, nil
}

func (s *StyleTableService) List(req *request.StyleTableSearchRequest, userID, orgID uint) ([]model.StyleTable, int64, error) {
	// 空列表必须是 make(...,0)：nil slice 会被序列化成 null，前端 .map 直接崩
	rows := make([]model.StyleTable, 0)
	var total int64

	db := scopeByOwner(global.GVA_DB.Model(&model.StyleTable{}), orgID, userID)
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		db = db.Where("name LIKE ?", "%"+kw+"%")
	}
	if err := db.Count(&total).Error; err != nil {
		return rows, 0, fmt.Errorf("统计表格数量失败: %w", err)
	}

	page, size := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	if err := db.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return rows, 0, fmt.Errorf("查询表格列表失败: %w", err)
	}
	for i := range rows {
		hydrateStyleTable(&rows[i])
	}
	return rows, total, nil
}

func (s *StyleTableService) Get(id, userID, orgID uint) (*model.StyleTable, error) {
	var row model.StyleTable
	err := scopeByOwner(global.GVA_DB.Model(&model.StyleTable{}), orgID, userID).Where("id = ?", id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("表格不存在或无权访问")
	}
	if err != nil {
		return nil, fmt.Errorf("查询表格失败: %w", err)
	}
	hydrateStyleTable(&row)
	return &row, nil
}

func encodeJSON(value any, label string) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("序列化%s失败: %w", label, err)
	}
	return string(raw), nil
}

func hydrateStyleTable(row *model.StyleTable) {
	row.FieldMap = decodeFields(row.Fields)
	row.ReferenceImageURLs = decodeJSONSlice[string](row.ReferenceImages, "参考图列表")
	row.PerImage = decodeJSONSlice[model.ReferenceImageAnalysis](row.PerImageAnalysis, "逐图证据")
	row.ConsensusGenes = decodeJSONSlice[model.ConsensusGene](row.ConsensusEvidence, "跨图共识")

	// 旧记录只有 cover_url。保留可见和可复用状态，但明确标为单图草稿，不能冒充跨图训练结果。
	if len(row.ReferenceImageURLs) == 0 && strings.TrimSpace(row.CoverURL) != "" {
		row.ReferenceImageURLs = []string{row.CoverURL}
	}
	if strings.TrimSpace(row.AnalysisVersion) == "" {
		row.AnalysisVersion = "single-reference-v0"
	}

	// 多图记录每次读取都重新执行当前证据约束，并从共识重建正式提示词。
	// 这样旧版本中曾混入 styleSummary/regenPrompt 的自由文本也不会继续进入出图链路。
	if strings.HasPrefix(row.AnalysisVersion, "multi-reference-") {
		out := &styleResponse.AnalyzeReferenceResponse{
			Fields:         row.FieldMap,
			PerImage:       row.PerImage,
			ConsensusGenes: row.ConsensusGenes,
		}
		if err := normalizeAnalyzeOutput(out, CanonicalAnalyzeFields(), row.ReferenceImageURLs); err != nil {
			global.GVA_LOG.Warn("风格表格跨图证据校验失败，禁止作为正式提示词使用: " + err.Error())
			row.ConsensusGenes = make([]model.ConsensusGene, 0)
			row.StylePrompt = ""
			return
		}
		row.FieldMap = out.Fields
		row.PerImage = out.PerImage
		row.ConsensusGenes = out.ConsensusGenes
		row.StylePrompt = BuildConsensusStylePrompt(CanonicalAnalyzeFields(), out.ConsensusGenes)
	}
}

func sanitizeSavedFields(values map[string]string) map[string]string {
	out := make(map[string]string, len(canonicalAnalyzeFields))
	for _, field := range canonicalAnalyzeFields {
		if field.Cls == "C" {
			out[field.Key] = "按用户产品事实锁定，不从参考图迁移"
			continue
		}
		value := sanitizeModelText(values[field.Key], 512)
		if value == "" {
			value = "样本间未形成稳定共识"
		}
		out[field.Key] = value
	}
	return out
}

func decodeJSONSlice[T any](raw, label string) []T {
	out := make([]T, 0)
	if strings.TrimSpace(raw) == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		global.GVA_LOG.Warn("解析风格表格" + label + "失败，按空列表返回: " + err.Error())
		return make([]T, 0)
	}
	return out
}

func (s *StyleTableService) Delete(id, userID, orgID uint) error {
	res := scopeByOwner(global.GVA_DB.Model(&model.StyleTable{}), orgID, userID).Where("id = ?", id).Delete(&model.StyleTable{})
	if res.Error != nil {
		return fmt.Errorf("删除表格失败: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("表格不存在或无权删除")
	}
	return nil
}

// decodeFields 坏 JSON 不让整行不可用：解析失败就退化成空表，字段内容丢失但列表仍可打开。
func decodeFields(raw string) map[string]string {
	out := make(map[string]string)
	if strings.TrimSpace(raw) == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		global.GVA_LOG.Warn("解析风格表格字段失败，按空表返回: " + err.Error())
		return make(map[string]string)
	}
	return out
}
