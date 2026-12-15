package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	capabilityResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/response"
	"gorm.io/gorm"
)

type CapabilityAssetService struct{}

// CreateCapabilityAsset creates one internal master asset.
func (s *CapabilityAssetService) CreateCapabilityAsset(req request.CreateCapabilityAssetRequest, userID uint) (*model.CapabilityAsset, error) {
	normalized, err := validateImportAssets(request.ImportCapabilityAssetsRequest{
		Schema: "nuwa-capability-library/v1", Assets: []request.CapabilityAssetInput{req.CapabilityAssetInput},
	})
	if err != nil {
		return nil, err
	}
	asset := model.CapabilityAsset{AssetUUID: uuid.New(), CreatedBy: userID, UpdatedBy: userID}
	applyCapabilityInput(&asset, normalized[0], false)
	if err := global.GVA_DB.Create(&asset).Error; err != nil {
		return nil, fmt.Errorf("创建能力资产失败: %w", err)
	}
	return &asset, nil
}

// UpdateCapabilityAsset updates the master while preserving its stable UUID and seed key.
func (s *CapabilityAssetService) UpdateCapabilityAsset(req request.UpdateCapabilityAssetRequest, userID uint) (*model.CapabilityAsset, error) {
	normalized, err := validateImportAssets(request.ImportCapabilityAssetsRequest{
		Schema: "nuwa-capability-library/v1", Assets: []request.CapabilityAssetInput{req.CapabilityAssetInput},
	})
	if err != nil {
		return nil, err
	}
	var asset model.CapabilityAsset
	if err := global.GVA_DB.First(&asset, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("能力资产不存在")
		}
		return nil, fmt.Errorf("查询能力资产失败: %w", err)
	}
	applyCapabilityInput(&asset, normalized[0], false)
	asset.UpdatedBy = userID
	if err := global.GVA_DB.Save(&asset).Error; err != nil {
		return nil, fmt.Errorf("更新能力资产失败: %w", err)
	}
	return &asset, nil
}

func (s *CapabilityAssetService) DeleteCapabilityAsset(id uint) error {
	result := global.GVA_DB.Delete(&model.CapabilityAsset{}, id)
	if result.Error != nil {
		return fmt.Errorf("删除能力资产失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("能力资产不存在")
	}
	return nil
}

func (s *CapabilityAssetService) FindCapabilityAsset(id uint) (*model.CapabilityAsset, error) {
	var asset model.CapabilityAsset
	if err := global.GVA_DB.First(&asset, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("能力资产不存在")
		}
		return nil, fmt.Errorf("查询能力资产失败: %w", err)
	}
	ensureAssetSlices(&asset)
	return &asset, nil
}

func (s *CapabilityAssetService) GetCapabilityAssetList(search request.CapabilityAssetSearch) ([]model.CapabilityAsset, int64, error) {
	db := global.GVA_DB.Model(&model.CapabilityAsset{})
	if value := strings.TrimSpace(search.AssetType); value != "" {
		db = db.Where("asset_type = ?", value)
	}
	if value := strings.TrimSpace(search.Tag); value != "" {
		pattern, err := capabilityJSONMemberPattern(value)
		if err != nil {
			return nil, 0, fmt.Errorf("编码标签筛选项失败: %w", err)
		}
		db = db.Where("CAST(COALESCE(tags, '') AS TEXT) LIKE ? ESCAPE '!'", pattern)
	}
	if search.Status != nil {
		db = db.Where("status = ?", *search.Status)
	}

	var err error
	db, err = applyLegacyCapabilityFilters(db, search)
	if err != nil {
		return nil, 0, err
	}
	if hasPrescriptionSignals(search) {
		candidates := make([]model.CapabilityAsset, 0)
		if err := db.Order("business_module ASC, scene ASC, id ASC").Find(&candidates).Error; err != nil {
			return nil, 0, fmt.Errorf("查询处方候选能力失败: %w", err)
		}
		ranked := rankCapabilityAssets(candidates, search)
		list := paginateRankedCapabilities(ranked, search.Page, search.PageSize)
		return list, int64(len(ranked)), nil
	}

	searchTerms := buildCapabilitySearchTerms(search.Keyword)
	if len(searchTerms) > 0 {
		termClauses := make([]string, 0, len(searchTerms))
		args := make([]interface{}, 0, len(searchTerms)*8)
		for _, term := range searchTerms {
			pattern := "%" + escapeCapabilityLike(term) + "%"
			termClauses = append(termClauses, "(name ILIKE ? ESCAPE '!' OR description ILIKE ? ESCAPE '!' OR problem ILIKE ? ESCAPE '!' OR input_content ILIKE ? ESCAPE '!' OR output_content ILIKE ? ESCAPE '!' OR master_content ILIKE ? ESCAPE '!' OR CAST(platforms AS TEXT) ILIKE ? ESCAPE '!' OR CAST(tags AS TEXT) ILIKE ? ESCAPE '!')")
			for range 8 {
				args = append(args, pattern)
			}
		}
		db = db.Where(strings.Join(termClauses, " OR "), args...)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计能力资产失败: %w", err)
	}
	list := make([]model.CapabilityAsset, 0)
	if err := db.Order("business_module ASC, scene ASC, id ASC").Scopes(search.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询能力资产列表失败: %w", err)
	}
	for index := range list {
		ensureAssetSlices(&list[index])
	}
	return list, total, nil
}

func applyLegacyCapabilityFilters(db *gorm.DB, search request.CapabilityAssetSearch) (*gorm.DB, error) {
	if value := strings.TrimSpace(search.BusinessModule); value != "" {
		db = db.Where("business_module = ?", value)
	}
	if value := strings.TrimSpace(search.Scene); value != "" {
		db = db.Where("scene = ?", value)
	}
	if value := strings.TrimSpace(search.PrimaryCategory); value != "" {
		db = db.Where("primary_category = ?", value)
	}
	if value := strings.TrimSpace(search.SecondaryCategory); value != "" {
		db = db.Where("secondary_category = ?", value)
	}
	if value := strings.TrimSpace(search.Platform); value != "" {
		pattern, err := capabilityJSONMemberPattern(value)
		if err != nil {
			return nil, fmt.Errorf("编码平台筛选项失败: %w", err)
		}
		db = db.Where("CAST(COALESCE(platforms, '') AS TEXT) LIKE ? ESCAPE '!'", pattern)
	}
	return db, nil
}

func paginateRankedCapabilities(ranked []model.CapabilityAsset, page, pageSize int) []model.CapabilityAsset {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}
	start := (page - 1) * pageSize
	if start >= len(ranked) {
		return make([]model.CapabilityAsset, 0)
	}
	end := min(start+pageSize, len(ranked))
	return append(make([]model.CapabilityAsset, 0, end-start), ranked[start:end]...)
}

func (s *CapabilityAssetService) GetCapabilityFilters() (*capabilityResponse.CapabilityFilterOptions, error) {
	assets := make([]model.CapabilityAsset, 0)
	if err := global.GVA_DB.Select("asset_type", "business_module", "scene", "primary_category", "secondary_category", "platforms", "tags").Where("status = ?", 1).Find(&assets).Error; err != nil {
		return nil, fmt.Errorf("查询能力筛选项失败: %w", err)
	}
	modules := make([]string, 0)
	scenes := make([]string, 0)
	platforms := make([]string, 0)
	tags := make([]string, 0)
	moduleCounts := make(map[string]int64)
	sceneCounts := make(map[string]map[string]int64)
	var agentCount int64
	var skillCount int64
	for _, asset := range assets {
		modules = append(modules, asset.BusinessModule)
		scenes = append(scenes, asset.Scene)
		platforms = append(platforms, asset.Platforms...)
		tags = append(tags, asset.Tags...)
		if module := strings.TrimSpace(asset.BusinessModule); module != "" {
			moduleCounts[module]++
			if scene := strings.TrimSpace(asset.Scene); scene != "" {
				if sceneCounts[module] == nil {
					sceneCounts[module] = make(map[string]int64)
				}
				sceneCounts[module][scene]++
			}
		}
		if asset.AssetType == model.AssetTypeSkill {
			skillCount++
		} else if asset.AssetType == model.AssetTypeAgent {
			agentCount++
		}
	}
	return &capabilityResponse.CapabilityFilterOptions{
		BusinessModules: normalizeStringList(modules),
		Scenes:          normalizeStringList(scenes),
		Platforms:       normalizeStringList(platforms),
		Tags:            normalizeStringList(tags),
		CategoryTree:    buildCategoryTree(assets),
		AgentCount:      agentCount,
		SkillCount:      skillCount,
		ModuleOptions:   buildCountedFilterOptions(moduleCounts),
		SceneGroups:     buildSceneGroups(sceneCounts),
	}, nil
}

var capabilitySearchConcepts = []string{
	"主图", "点击率", "详情页", "复刻", "短视频", "直播", "脚本", "选题", "文案", "IP",
	"选品", "竞品", "销售", "客服", "话术", "招聘", "面试", "绩效", "组织", "经营", "老板",
	"财务", "利润", "成本", "投放", "跨境", "亚马逊", "Amazon", "运营", "增长", "产品", "培训",
	"SOP", "服装", "饰品", "图片", "视频", "复购", "转化", "获客",
}

func buildCapabilitySearchTerms(keyword string) []string {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return make([]string, 0)
	}

	candidates := make([]string, 0, 8)
	lowerKeyword := strings.ToLower(keyword)
	for _, concept := range capabilitySearchConcepts {
		if containsCapabilityConcept(lowerKeyword, concept) {
			shadowed := false
			for _, candidate := range candidates {
				if strings.Contains(strings.ToLower(candidate), strings.ToLower(concept)) {
					shadowed = true
					break
				}
			}
			if shadowed {
				continue
			}
			candidates = append(candidates, concept)
		}
	}
	if len(candidates) == 0 {
		parts := strings.FieldsFunc(keyword, func(value rune) bool {
			return unicode.IsSpace(value) || strings.ContainsRune(",，。；;、/|：:！？!?()（）[]【】", value)
		})
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part != keyword && utf8.RuneCountInString(part) >= 2 && utf8.RuneCountInString(part) <= 24 {
				candidates = append(candidates, part)
			}
		}
	}
	if len(candidates) == 0 {
		candidates = append(candidates, keyword)
	}

	result := make([]string, 0, min(len(candidates), 8))
	seen := make(map[string]struct{}, len(candidates))
	for _, candidate := range candidates {
		key := strings.ToLower(candidate)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, candidate)
		if len(result) == 8 {
			break
		}
	}
	return result
}

func escapeCapabilityLike(value string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(value)
}

func capabilityJSONMemberPattern(value string) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return "%" + escapeCapabilityLike(string(encoded)) + "%", nil
}

func containsCapabilityConcept(lowerKeyword, concept string) bool {
	lowerConcept := strings.ToLower(concept)
	if concept != "IP" {
		return strings.Contains(lowerKeyword, lowerConcept)
	}
	for offset := 0; offset < len(lowerKeyword); {
		index := strings.Index(lowerKeyword[offset:], lowerConcept)
		if index < 0 {
			return false
		}
		index += offset
		beforeASCII := index > 0 && isASCIIAlphaNumeric(lowerKeyword[index-1])
		afterIndex := index + len(lowerConcept)
		afterASCII := afterIndex < len(lowerKeyword) && isASCIIAlphaNumeric(lowerKeyword[afterIndex])
		if !beforeASCII && !afterASCII {
			return true
		}
		offset = index + 1
	}
	return false
}

func isASCIIAlphaNumeric(value byte) bool {
	return value >= 'a' && value <= 'z' || value >= '0' && value <= '9'
}

func buildCountedFilterOptions(counts map[string]int64) []capabilityResponse.CapabilityFilterOption {
	options := make([]capabilityResponse.CapabilityFilterOption, 0, len(counts))
	for value, count := range counts {
		options = append(options, capabilityResponse.CapabilityFilterOption{Value: value, Count: count})
	}
	sort.Slice(options, func(left, right int) bool {
		if options[left].Count == options[right].Count {
			return options[left].Value < options[right].Value
		}
		return options[left].Count > options[right].Count
	})
	return options
}

func buildSceneGroups(counts map[string]map[string]int64) map[string][]capabilityResponse.CapabilityFilterOption {
	groups := make(map[string][]capabilityResponse.CapabilityFilterOption, len(counts))
	for module, sceneCounts := range counts {
		groups[module] = buildCountedFilterOptions(sceneCounts)
	}
	return groups
}

// ImportCapabilityAssets validates the complete payload before opening a transaction.
func (s *CapabilityAssetService) ImportCapabilityAssets(req request.ImportCapabilityAssetsRequest, userID uint) (*capabilityResponse.ImportResult, error) {
	assets, err := validateImportAssets(req)
	if err != nil {
		return nil, err
	}
	result := &capabilityResponse.ImportResult{}
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for index, input := range assets {
			if input.AssetUUID != nil {
				var existing model.CapabilityAsset
				err := tx.Where("asset_uuid = ?", *input.AssetUUID).First(&existing).Error
				if err == nil {
					applyCapabilityInput(&existing, input, true)
					existing.UpdatedBy = userID
					if err := tx.Save(&existing).Error; err != nil {
						return fmt.Errorf("更新第 %d 条导入资产失败: %w", index+1, err)
					}
					result.Updated++
					continue
				}
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("查询第 %d 条导入资产失败: %w", index+1, err)
				}
			}

			asset := model.CapabilityAsset{AssetUUID: uuid.New(), CreatedBy: userID, UpdatedBy: userID}
			applyCapabilityInput(&asset, input, true)
			if input.AssetUUID != nil {
				asset.AssetUUID = *input.AssetUUID
			}
			if err := tx.Create(&asset).Error; err != nil {
				return fmt.Errorf("创建第 %d 条导入资产失败: %w", index+1, err)
			}
			result.Created++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	result.Total = result.Created + result.Updated
	return result, nil
}

func applyCapabilityInput(asset *model.CapabilityAsset, input request.CapabilityAssetInput, allowUUID bool) {
	if allowUUID && input.AssetUUID != nil {
		asset.AssetUUID = *input.AssetUUID
	}
	asset.Name = input.Name
	asset.AssetType = input.AssetType
	asset.BusinessModule = input.BusinessModule
	asset.Scene = input.Scene
	asset.PrimaryCategory = input.PrimaryCategory
	asset.SecondaryCategory = input.SecondaryCategory
	asset.Description = input.Description
	asset.Problem = input.Problem
	asset.Input = input.Input
	asset.Output = input.Output
	asset.Platforms = append([]string(nil), input.Platforms...)
	asset.Tags = append([]string(nil), input.Tags...)
	asset.MasterContent = input.MasterContent
	asset.Files = append([]model.CapabilityFile(nil), input.Files...)
	asset.InternalNote = input.InternalNote
	asset.SourceAgentUUID = input.SourceAgentUUID
	asset.SourceSkillID = input.SourceSkillID
	if input.Status != nil {
		asset.Status = *input.Status
	}
}

func ensureAssetSlices(asset *model.CapabilityAsset) {
	if asset.Platforms == nil {
		asset.Platforms = make([]string, 0)
	}
	if asset.Tags == nil {
		asset.Tags = make([]string, 0)
	}
	if asset.Files == nil {
		asset.Files = make([]model.CapabilityFile, 0)
	}
	if asset.MatchReasons == nil {
		asset.MatchReasons = make([]string, 0)
	}
}
