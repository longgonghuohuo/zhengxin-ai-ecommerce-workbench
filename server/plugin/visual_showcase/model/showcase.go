package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// Showcase 是跨组织可见的「效果案例」：一张前图、一张后图，来源于某个场景插件的成功结果。
type Showcase struct {
	global.GVA_MODEL
	PluginKey     string `json:"pluginKey" gorm:"size:64;not null;index:idx_visual_showcase_plugin;comment:来源插件标识"`
	Title         string `json:"title" gorm:"size:120;not null;comment:标题"`
	Category      string `json:"category" gorm:"size:64;comment:品类或分组"`
	BeforeAssetID *uint  `json:"beforeAssetId" gorm:"not null;comment:前图素材ID"`
	AfterAssetID  *uint  `json:"afterAssetId" gorm:"not null;comment:后图素材ID"`
	AssetOrgID    *uint  `json:"assetOrgId" gorm:"not null;comment:素材所属组织(投递用)"`
	SourceTaskID  *uint  `json:"sourceTaskId" gorm:"comment:来源任务ID"`
	CreatedBy     *uint  `json:"createdBy" gorm:"not null;comment:创建人"`
	Sort          int    `json:"sort" gorm:"default:0;index:idx_visual_showcase_plugin;comment:排序,越大越靠前"`
	Visible       bool   `json:"visible" gorm:"default:true;comment:是否展示"`
}

func (Showcase) TableName() string { return "visual_showcases" }
