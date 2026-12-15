package service

import (
	"context"
	"fmt"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
	vacRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/request"
)

type PublicationService struct{}

func (s *PublicationService) CreatePublication(ctx context.Context, req vacRequest.CreatePublicationRequest, actor Actor) (*vacModel.AssetPublication, error) {
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var version vacModel.AssetVersion
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", req.AssetVersionID, actor.CompanyID).First(&version).Error; err != nil {
		return nil, fmt.Errorf("素材版本不存在或无权记录投放: %w", err)
	}
	if !actor.CanEdit(version.OwnerID) {
		return nil, fmt.Errorf("只有素材创建者或公司管理员可以记录投放")
	}
	startedAt, err := time.Parse(time.RFC3339, req.StartedAt)
	if err != nil {
		return nil, fmt.Errorf("上线时间必须为 RFC3339 格式: %w", err)
	}
	var endedAt *time.Time
	if req.EndedAt != "" {
		value, err := time.Parse(time.RFC3339, req.EndedAt)
		if err != nil {
			return nil, fmt.Errorf("下线时间必须为 RFC3339 格式: %w", err)
		}
		if value.Before(startedAt) {
			return nil, fmt.Errorf("下线时间不能早于上线时间")
		}
		endedAt = &value
	}
	publication := vacModel.AssetPublication{
		OrgID: uintPointer(actor.CompanyID), AssetVersionID: version.ID, OwnerID: actor.UserID,
		Platform: trimText(req.Platform, 64), StoreName: trimText(req.StoreName, 128), ListingID: trimText(req.ListingID, 128),
		Placement: trimText(req.Placement, 128), StartedAt: startedAt, EndedAt: endedAt, Note: trimText(req.Note, 1000),
	}
	if publication.Platform == "" || publication.Placement == "" {
		return nil, fmt.Errorf("平台和投放位置不能为空")
	}
	if err := global.GVA_DB.WithContext(ctx).Create(&publication).Error; err != nil {
		return nil, fmt.Errorf("创建投放记录失败: %w", err)
	}
	return &publication, nil
}

func (s *PublicationService) GetPublicationList(ctx context.Context, productID uint, actor Actor) ([]vacModel.AssetPublication, error) {
	list := make([]vacModel.AssetPublication, 0)
	if err := validateActor(actor); err != nil {
		return list, err
	}
	err := global.GVA_DB.WithContext(ctx).Table(vacModel.AssetPublication{}.TableName()+" AS p").
		Select("p.*").Joins("JOIN "+vacModel.AssetVersion{}.TableName()+" AS v ON v.id = p.asset_version_id AND v.deleted_at IS NULL").
		Where("p.org_id = ? AND v.product_id = ? AND p.deleted_at IS NULL", actor.CompanyID, productID).
		Order("p.started_at DESC").Scan(&list).Error
	if err != nil {
		return list, fmt.Errorf("查询投放记录失败: %w", err)
	}
	return list, nil
}

func (s *PublicationService) DeletePublication(ctx context.Context, id uint, actor Actor) error {
	if !actor.CanDelete() {
		return fmt.Errorf("只有公司管理员可以删除投放记录")
	}
	result := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).Delete(&vacModel.AssetPublication{})
	if result.Error != nil {
		return fmt.Errorf("删除投放记录失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("投放记录不存在或无权删除: id=%d", id)
	}
	return nil
}
