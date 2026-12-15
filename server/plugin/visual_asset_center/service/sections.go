package service

import vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"

var presetSections = []struct {
	Key  string
	Name string
}{
	{Key: "hero", Name: "首屏"},
	{Key: "pain-point", Name: "用户痛点"},
	{Key: "selling-point", Name: "核心卖点"},
	{Key: "scene", Name: "使用场景"},
	{Key: "detail", Name: "产品细节"},
	{Key: "specification", Name: "规格参数"},
	{Key: "comparison", Name: "对比说明"},
	{Key: "trust", Name: "信任背书"},
	{Key: "after-sales", Name: "售后保障"},
}

func defaultDetailSections(orgID, productID, ownerID uint) []vacModel.DetailSection {
	sections := make([]vacModel.DetailSection, 0, len(presetSections))
	for index, preset := range presetSections {
		companyID := orgID
		sections = append(sections, vacModel.DetailSection{
			OrgID: &companyID, ProductID: productID, OwnerID: ownerID,
			SectionKey: preset.Key, Name: preset.Name, Kind: vacModel.SectionKindPreset, SortOrder: (index + 1) * 10,
		})
	}
	return sections
}
