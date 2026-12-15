package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	media "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/model"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/model/request"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ShowcaseService 是对外门面：场景插件在结果成功后调 Create 登记案例；页面读 List / GetAsset。
type ShowcaseService struct{}

// CreateInput 由场景插件构造。AssetOrgID 是素材所属组织，投递时按它去素材库取图，
// 因此案例可以被任何组织查看而不需要给所有人素材库权限。
type CreateInput struct {
	PluginKey     string
	Title         string
	Category      string
	BeforeAssetID uint
	AfterAssetID  uint
	AssetOrgID    uint
	SourceTaskID  uint
	CreatedBy     uint
	Sort          int
}

// AssetContent 与素材库投递结构同形，避免调用方依赖 media_library。
type AssetContent struct {
	Content  []byte
	MIMEType string
	Filename string
}

func ready() error {
	if global.GVA_DB == nil {
		return fmt.Errorf("数据库未初始化")
	}
	return nil
}

func (s *ShowcaseService) Create(ctx context.Context, in CreateInput) (*model.Showcase, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	in.PluginKey = strings.TrimSpace(in.PluginKey)
	in.Title = strings.TrimSpace(in.Title)
	in.Category = strings.TrimSpace(in.Category)
	if in.PluginKey == "" || len(in.PluginKey) > 64 {
		return nil, fmt.Errorf("案例来源插件标识无效")
	}
	if in.Title == "" || len([]rune(in.Title)) > 120 {
		return nil, fmt.Errorf("案例标题必填且不超过 120 字")
	}
	if len([]rune(in.Category)) > 64 {
		return nil, fmt.Errorf("案例分组不超过 64 字")
	}
	if in.BeforeAssetID == 0 || in.AfterAssetID == 0 || in.AssetOrgID == 0 || in.CreatedBy == 0 {
		return nil, fmt.Errorf("案例素材、组织或创建人缺失")
	}
	// 两张素材必须真实属于该组织，否则投递时会失败，案例变成坏卡片。
	for _, id := range []uint{in.BeforeAssetID, in.AfterAssetID} {
		if _, err := media.Service.Asset.FindAsset(id, in.AssetOrgID); err != nil {
			return nil, fmt.Errorf("案例素材 %d 不存在或不属于组织 %d: %w", id, in.AssetOrgID, err)
		}
	}
	item := model.Showcase{
		PluginKey: in.PluginKey, Title: in.Title, Category: in.Category,
		BeforeAssetID: &in.BeforeAssetID, AfterAssetID: &in.AfterAssetID, AssetOrgID: &in.AssetOrgID,
		CreatedBy: &in.CreatedBy, Sort: in.Sort, Visible: true,
	}
	if in.SourceTaskID != 0 {
		item.SourceTaskID = &in.SourceTaskID
	}
	if err := global.GVA_DB.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, fmt.Errorf("保存效果案例失败: %w", err)
	}
	return &item, nil
}

// Get 读取一条案例（含隐藏项），供来源插件校验回写的 showcase_id 是否仍然存在。
func (s *ShowcaseService) Get(ctx context.Context, id uint) (*model.Showcase, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	var item model.Showcase
	if err := global.GVA_DB.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, fmt.Errorf("案例 %d 不存在: %w", id, err)
	}
	return &item, nil
}

// List 返回某插件的案例，默认只含可见项；管理场景可 includeHidden。
func (s *ShowcaseService) List(ctx context.Context, r req.ListRequest) ([]model.Showcase, error) {
	out := make([]model.Showcase, 0)
	if err := ready(); err != nil {
		return out, err
	}
	key := strings.TrimSpace(r.PluginKey)
	if key == "" {
		return out, fmt.Errorf("缺少插件标识")
	}
	db := global.GVA_DB.WithContext(ctx).Where("plugin_key = ?", key)
	if !r.IncludeHidden {
		db = db.Where("visible = ?", true)
	}
	if err := db.Order("sort DESC, id DESC").Limit(60).Find(&out).Error; err != nil {
		return out, fmt.Errorf("读取效果案例失败: %w", err)
	}
	return out, nil
}

// GetAsset 只投递可见案例的前图 / 后图。跨组织读取是有意为之：案例就是给所有人看的。
func (s *ShowcaseService) GetAsset(ctx context.Context, id uint, side string) (AssetContent, error) {
	if err := ready(); err != nil {
		return AssetContent{}, err
	}
	var item model.Showcase
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND visible = ?", id, true).First(&item).Error; err != nil {
		return AssetContent{}, fmt.Errorf("案例不存在或未展示: %w", err)
	}
	assetID := item.BeforeAssetID
	if side == "after" {
		assetID = item.AfterAssetID
	} else if side != "before" {
		return AssetContent{}, fmt.Errorf("side 仅支持 before / after")
	}
	if assetID == nil || item.AssetOrgID == nil {
		return AssetContent{}, fmt.Errorf("案例 %d 素材记录不完整", id)
	}
	d, err := media.Service.Asset.GetAssetDelivery(ctx, *assetID, *item.AssetOrgID)
	if err != nil {
		global.GVA_LOG.Warn("效果案例素材投递失败", zap.Error(err), zap.Uint("showcaseId", id), zap.Uint("assetId", *assetID), zap.String("side", side))
		return AssetContent{}, fmt.Errorf("案例素材不可用: %w", err)
	}
	return AssetContent{Content: d.Content, MIMEType: d.MIMEType, Filename: d.Filename}, nil
}

func (s *ShowcaseService) Update(ctx context.Context, r req.UpdateShowcaseRequest) (*model.Showcase, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	updates := map[string]any{}
	if r.Title != nil {
		t := strings.TrimSpace(*r.Title)
		if t == "" || len([]rune(t)) > 120 {
			return nil, fmt.Errorf("案例标题必填且不超过 120 字")
		}
		updates["title"] = t
	}
	if r.Category != nil {
		updates["category"] = strings.TrimSpace(*r.Category)
	}
	if r.Sort != nil {
		updates["sort"] = *r.Sort
	}
	if r.Visible != nil {
		updates["visible"] = *r.Visible
	}
	if len(updates) == 0 {
		return nil, fmt.Errorf("没有需要更新的字段")
	}
	result := global.GVA_DB.WithContext(ctx).Model(&model.Showcase{}).Where("id = ?", r.ID).Updates(updates)
	if result.Error != nil {
		return nil, fmt.Errorf("更新效果案例失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("案例不存在")
	}
	var item model.Showcase
	if err := global.GVA_DB.WithContext(ctx).First(&item, r.ID).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *ShowcaseService) Delete(ctx context.Context, id uint) error {
	if err := ready(); err != nil {
		return err
	}
	result := global.GVA_DB.WithContext(ctx).Where("id = ?", id).Delete(&model.Showcase{})
	if result.Error != nil {
		return fmt.Errorf("删除效果案例失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.Join(gorm.ErrRecordNotFound, fmt.Errorf("案例不存在"))
	}
	return nil
}
