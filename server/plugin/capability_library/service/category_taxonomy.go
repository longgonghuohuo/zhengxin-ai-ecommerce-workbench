package service

import (
	"sort"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	capabilityResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/response"
)

var defaultCategoryTree = []capabilityResponse.CapabilityCategoryOption{
	{PrimaryCategory: "通用", SecondaryCategories: []string{"跨品类通用"}},
	{PrimaryCategory: "服饰鞋包", SecondaryCategories: []string{"女装", "内衣", "男装", "家居服", "运动服饰", "童装童鞋", "鞋包皮具", "假发发饰", "服装定制"}},
	{PrimaryCategory: "家居生活", SecondaryCategories: []string{"家具", "家纺", "家居百货", "小家电", "厨具杯壶", "节庆装饰"}},
	{PrimaryCategory: "汽摩出行", SecondaryCategories: []string{"汽车配件", "摩托车配件", "车载数码", "骑行用品", "汽修服务"}},
	{PrimaryCategory: "食品饮料", SecondaryCategories: []string{"休闲零食", "烘焙食品", "酒水饮料", "冲调复合", "农产品"}},
	{PrimaryCategory: "教育与知识服务", SecondaryCategories: []string{"图书教辅", "知识付费", "职业培训", "企业培训"}},
	{PrimaryCategory: "珠宝饰品", SecondaryCategories: []string{"珠宝首饰", "贵金属", "腕表", "时尚饰品", "文玩"}},
	{PrimaryCategory: "工业制造", SecondaryCategories: []string{"机械设备", "五金工具", "工业耗材", "工厂自动化"}},
	{PrimaryCategory: "美妆个护", SecondaryCategories: []string{"护肤彩妆", "洗护美发", "美容仪器", "医美服务"}},
	{PrimaryCategory: "母婴玩具", SecondaryCategories: []string{"母婴用品", "儿童玩具", "潮玩", "益智硬件"}},
	{PrimaryCategory: "3C数码", SecondaryCategories: []string{"消费电子", "电脑办公", "音频设备", "车载电子"}},
	{PrimaryCategory: "图书文具", SecondaryCategories: []string{"图书出版", "教辅", "办公文具", "礼品文具"}},
	{PrimaryCategory: "大健康", SecondaryCategories: []string{"保健食品", "健康管理", "抗衰养生"}},
	{PrimaryCategory: "宠物用品", SecondaryCategories: []string{"宠物食品", "宠物用品", "宠物洗护"}},
	{PrimaryCategory: "本地生活与企业服务", SecondaryCategories: []string{"本地生活", "装修服务", "内容电商服务", "企业服务"}},
}

func buildCategoryTree(assets []model.CapabilityAsset) []capabilityResponse.CapabilityCategoryOption {
	secondaryByPrimary := make(map[string]map[string]struct{}, len(defaultCategoryTree))
	secondaryOrder := make(map[string][]string, len(defaultCategoryTree))
	primaryOrder := make([]string, 0, len(defaultCategoryTree))
	for _, option := range defaultCategoryTree {
		primaryOrder = append(primaryOrder, option.PrimaryCategory)
		secondaryByPrimary[option.PrimaryCategory] = make(map[string]struct{}, len(option.SecondaryCategories))
		for _, secondary := range option.SecondaryCategories {
			secondaryByPrimary[option.PrimaryCategory][secondary] = struct{}{}
			secondaryOrder[option.PrimaryCategory] = append(secondaryOrder[option.PrimaryCategory], secondary)
		}
	}

	dynamicPrimarySet := make(map[string]struct{})
	dynamicSecondary := make(map[string]map[string]struct{})
	for _, asset := range assets {
		primary := strings.TrimSpace(asset.PrimaryCategory)
		secondary := strings.TrimSpace(asset.SecondaryCategory)
		if primary == "" {
			continue
		}
		if _, exists := secondaryByPrimary[primary]; !exists {
			secondaryByPrimary[primary] = make(map[string]struct{})
			dynamicPrimarySet[primary] = struct{}{}
		}
		if secondary != "" {
			if _, exists := secondaryByPrimary[primary][secondary]; !exists {
				if dynamicSecondary[primary] == nil {
					dynamicSecondary[primary] = make(map[string]struct{})
				}
				dynamicSecondary[primary][secondary] = struct{}{}
			}
		}
	}

	dynamicPrimary := make([]string, 0, len(dynamicPrimarySet))
	for primary := range dynamicPrimarySet {
		dynamicPrimary = append(dynamicPrimary, primary)
	}
	sort.Strings(dynamicPrimary)
	primaryOrder = append(primaryOrder, dynamicPrimary...)
	result := make([]capabilityResponse.CapabilityCategoryOption, 0, len(primaryOrder))
	for _, primary := range primaryOrder {
		secondaries := append([]string(nil), secondaryOrder[primary]...)
		extras := make([]string, 0, len(dynamicSecondary[primary]))
		for secondary := range dynamicSecondary[primary] {
			extras = append(extras, secondary)
		}
		sort.Strings(extras)
		secondaries = append(secondaries, extras...)
		result = append(result, capabilityResponse.CapabilityCategoryOption{
			PrimaryCategory: primary, SecondaryCategories: secondaries,
		})
	}
	return result
}
