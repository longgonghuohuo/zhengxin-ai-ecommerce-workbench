package service

import (
	"sort"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
)

var capabilityProfileTerms = map[string][]string{
	"shelf-ecommerce": {"货架电商", "淘宝", "天猫", "京东", "拼多多"},
	"short-video":     {"短视频", "抖音", "视频号", "素材投流"},
	"live-commerce":   {"直播", "直播间", "主播", "快手"},
	"xiaohongshu":     {"小红书", "笔记", "种草"},
	"cross-border":    {"跨境", "亚马逊", "amazon", "独立站", "tiktok"},
	"knowledge-ip":    {"知识付费", "课程", "社群", "个人品牌", "IP"},
	"b2b-sales":       {"B2B", "ToB", "销售", "线索", "跟单"},
	"private-domain":  {"私域", "社群", "会员", "复购"},
	"product-driven":  {"产品开发", "新品", "研发", "卖点"},
}

type capabilityMatch struct {
	score           int
	reasons         []string
	primaryMatched  bool
	categoryMatched bool
	channelMatched  bool
}

func rankCapabilityAssets(assets []model.CapabilityAsset, search request.CapabilityAssetSearch) []model.CapabilityAsset {
	ranked := make([]model.CapabilityAsset, 0, len(assets))
	for _, asset := range assets {
		match := scoreCapabilityAsset(asset, search)
		if match.score <= 0 {
			continue
		}
		ensureAssetSlices(&asset)
		asset.MatchScore = match.score
		asset.MatchReasons = match.reasons
		switch {
		case match.primaryMatched:
			asset.MatchGroup = model.MatchGroupPrimaryScene
		case match.categoryMatched:
			asset.MatchGroup = model.MatchGroupCategoryProduct
		case match.channelMatched:
			asset.MatchGroup = model.MatchGroupChannel
		default:
			asset.MatchGroup = model.MatchGroupGeneral
		}
		ranked = append(ranked, asset)
	}
	sort.SliceStable(ranked, func(left, right int) bool {
		leftGroup := matchGroupOrder(ranked[left].MatchGroup)
		rightGroup := matchGroupOrder(ranked[right].MatchGroup)
		if leftGroup != rightGroup {
			return leftGroup < rightGroup
		}
		if ranked[left].MatchScore != ranked[right].MatchScore {
			return ranked[left].MatchScore > ranked[right].MatchScore
		}
		if ranked[left].AssetType != ranked[right].AssetType {
			return ranked[left].AssetType == model.AssetTypeAgent
		}
		if ranked[left].BusinessModule != ranked[right].BusinessModule {
			return ranked[left].BusinessModule < ranked[right].BusinessModule
		}
		if ranked[left].Scene != ranked[right].Scene {
			return ranked[left].Scene < ranked[right].Scene
		}
		return ranked[left].ID < ranked[right].ID
	})
	return ranked
}

func scoreCapabilityAsset(asset model.CapabilityAsset, search request.CapabilityAssetSearch) capabilityMatch {
	match := capabilityMatch{reasons: make([]string, 0, 6)}
	primaryScene := strings.TrimSpace(search.PrimaryScene)
	if primaryScene != "" && capabilityHighSignalMatches(asset, primaryScene) {
		// S-level ownership must not be overtaken by stacking secondary dimensions.
		match.score += 300
		match.primaryMatched = true
		match.addReason("直达 S 级首战：" + primaryScene)
	}

	for _, scene := range normalizeStringList(search.Scenes) {
		if scene == primaryScene && match.primaryMatched {
			continue
		}
		if capabilityHighSignalMatches(asset, scene) {
			match.score += 75
			match.addReason("匹配细分场景：" + scene)
			break
		}
	}
	for _, module := range normalizeStringList(search.BusinessModules) {
		if equalFoldTrimmed(asset.BusinessModule, module) {
			match.score += 50
			match.addReason("匹配问题模块：" + module)
			break
		}
	}

	for _, platform := range normalizeStringList(search.Platforms) {
		if stringListOverlaps(asset.Platforms, platform) || capabilityMediumSignalMatches(asset, platform) {
			match.score += 40
			match.channelMatched = true
			match.addReason("适配渠道：" + platform)
			break
		}
	}
	for _, profile := range normalizeStringList(search.CustomerProfiles) {
		for _, term := range capabilityProfileTerms[profile] {
			if capabilityMediumSignalMatches(asset, term) {
				match.score += 28
				match.channelMatched = true
				match.addReason("适配客户经营类型：" + profileLabel(profile))
				break
			}
		}
		if match.channelMatched {
			break
		}
	}

	for _, category := range normalizeStringList(search.SecondaryCategories) {
		if textOverlaps(asset.SecondaryCategory, category) || capabilityMediumSignalMatches(asset, category) {
			match.score += 42
			match.categoryMatched = true
			match.addReason("适配细分品类：" + category)
			break
		}
	}
	for _, product := range normalizeStringList(search.Products) {
		if capabilityMediumSignalMatches(asset, product) || textOverlaps(asset.SecondaryCategory, product) {
			match.score += 34
			match.categoryMatched = true
			match.addReason("适配产品对象：" + product)
			break
		}
	}
	for _, category := range normalizeStringList(search.PrimaryCategories) {
		if textOverlaps(asset.PrimaryCategory, category) || capabilityMediumSignalMatches(asset, category) {
			match.score += 24
			match.categoryMatched = true
			match.addReason("适配一级品类：" + category)
			break
		}
	}
	categorySignalsSelected := len(search.PrimaryCategories)+len(search.SecondaryCategories)+len(search.Products) > 0
	if categorySignalsSelected && isGenericCapability(asset) && (match.score > 0 || !hasNonCategoryPrescriptionSignals(search)) {
		match.score += 5
		match.addReason("跨品类通用能力，可用于当前业务")
	}

	for _, term := range buildCapabilitySearchTerms(search.Keyword) {
		if points := capabilityKeywordScore(asset, term); points > 0 {
			match.score += points
			match.addReason("命中问题关键词：" + term)
		}
	}
	return match
}

func (match *capabilityMatch) addReason(reason string) {
	for _, existing := range match.reasons {
		if existing == reason {
			return
		}
	}
	if len(match.reasons) < 6 {
		match.reasons = append(match.reasons, reason)
	}
}

func capabilityKeywordScore(asset model.CapabilityAsset, term string) int {
	switch {
	case containsFold(asset.Name, term):
		return 35
	case containsFold(asset.Scene, term) || containsFold(asset.Problem, term) || stringListOverlaps(asset.Tags, term):
		return 28
	case containsFold(asset.BusinessModule, term) || containsFold(asset.Description, term) || stringListOverlaps(asset.Platforms, term):
		return 20
	case containsFold(asset.Input, term) || containsFold(asset.Output, term):
		return 12
	case containsFold(asset.MasterContent, term):
		return 4
	default:
		return 0
	}
}

func capabilityHighSignalMatches(asset model.CapabilityAsset, value string) bool {
	return containsFold(asset.Scene, value) || containsFold(asset.Name, value) || containsFold(asset.Problem, value) || stringListContains(asset.Tags, value)
}

func capabilityMediumSignalMatches(asset model.CapabilityAsset, value string) bool {
	return capabilityHighSignalMatches(asset, value) || containsFold(asset.Description, value) || containsFold(asset.BusinessModule, value) || textOverlaps(asset.PrimaryCategory, value) || textOverlaps(asset.SecondaryCategory, value) || stringListOverlaps(asset.Platforms, value) || containsFold(asset.Input, value) || containsFold(asset.Output, value)
}

func stringListOverlaps(values []string, target string) bool {
	for _, value := range values {
		if textOverlaps(value, target) {
			return true
		}
	}
	return false
}

func stringListContains(values []string, target string) bool {
	for _, value := range values {
		if containsFold(value, target) {
			return true
		}
	}
	return false
}

func textOverlaps(left, right string) bool {
	left = strings.ToLower(strings.TrimSpace(left))
	right = strings.ToLower(strings.TrimSpace(right))
	return left != "" && right != "" && (strings.Contains(left, right) || strings.Contains(right, left))
}

func containsFold(value, target string) bool {
	if strings.EqualFold(strings.TrimSpace(target), "IP") {
		return containsCapabilityConcept(strings.ToLower(value), "IP")
	}
	return strings.Contains(strings.ToLower(value), strings.ToLower(strings.TrimSpace(target))) && strings.TrimSpace(target) != ""
}

func matchGroupOrder(group string) int {
	switch group {
	case model.MatchGroupPrimaryScene:
		return 0
	case model.MatchGroupCategoryProduct:
		return 1
	case model.MatchGroupChannel:
		return 2
	default:
		return 3
	}
}

func equalFoldTrimmed(left, right string) bool {
	return strings.EqualFold(strings.TrimSpace(left), strings.TrimSpace(right))
}

func isGenericCapability(asset model.CapabilityAsset) bool {
	return containsFold(asset.PrimaryCategory, "通用") || containsFold(asset.SecondaryCategory, "通用") || asset.PrimaryCategory == ""
}

func profileLabel(profile string) string {
	labels := map[string]string{
		"shelf-ecommerce": "货架电商", "short-video": "短视频电商", "live-commerce": "直播电商",
		"xiaohongshu": "小红书内容电商", "cross-border": "跨境电商", "knowledge-ip": "IP / 知识付费",
		"b2b-sales": "ToB 专业销售", "private-domain": "私域经营", "product-driven": "产品研发驱动",
	}
	if label := labels[profile]; label != "" {
		return label
	}
	return profile
}

func hasPrescriptionSignals(search request.CapabilityAssetSearch) bool {
	return strings.EqualFold(strings.TrimSpace(search.MatchMode), "prescription") && (strings.TrimSpace(search.Keyword) != "" || strings.TrimSpace(search.PrimaryScene) != "" ||
		len(search.CustomerProfiles)+len(search.BusinessModules)+len(search.Scenes)+len(search.Platforms)+
			len(search.PrimaryCategories)+len(search.SecondaryCategories)+len(search.Products) > 0)
}

func hasNonCategoryPrescriptionSignals(search request.CapabilityAssetSearch) bool {
	return strings.TrimSpace(search.Keyword) != "" || strings.TrimSpace(search.PrimaryScene) != "" ||
		len(search.CustomerProfiles)+len(search.BusinessModules)+len(search.Scenes)+len(search.Platforms) > 0
}
