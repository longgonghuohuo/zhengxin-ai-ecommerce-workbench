package knowledge_base

import (
	"context"
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/response"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

type KnowledgeBaseService struct{}

var KnowledgeBaseServiceApp = new(KnowledgeBaseService)

const (
	StatusDisabled = 0 // 禁用
	StatusEnabled  = 1 // 启用
)

// CreateKnowledgeBase 创建知识库
func (s *KnowledgeBaseService) CreateKnowledgeBase(c *gin.Context, req request.CreateKnowledgeBase) error {
	orgID := sys_utils.GetOrgId(c)
	userID := sys_utils.GetUserID(c)
	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}

	knowledgeBase := model.KnowledgeBase{
		Name:            req.Name,
		OrgID:           &orgID,
		Description:     req.Description,
		CreatedBy:       userID,
		Tags:            req.Tags,
		Status:          status,
		ContentType:     normalizeKnowledgeBaseContentType(req.ContentType),
		VisibilityScope: normalizeKnowledgeVisibility(req.VisibilityScope),
	}

	if err := global.GVA_DB.Create(&knowledgeBase).Error; err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBase.ID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceKnowledgeBase,
		ResourceID:      knowledgeBase.ID,
		Action:          model.ActivityActionKnowledgeBaseCreated,
		Message:         fmt.Sprintf("创建知识库「%s」", knowledgeBase.Name),
		Detail:          knowledgeBase.Description,
		OperatorID:      uintPtr(userID),
	})

	return nil
}

// UpdateKnowledgeBase 更新知识库
func (s *KnowledgeBaseService) UpdateKnowledgeBase(c *gin.Context, req request.UpdateKnowledgeBase) error {
	var knowledgeBase model.KnowledgeBase
	userID := sys_utils.GetUserID(c)

	if err := global.GVA_DB.First(&knowledgeBase, req.ID).Error; err != nil {
		return fmt.Errorf("查询知识库失败: %v", err)
	}

	if !orgService.Service.Organizational.CanManageOwnedResource(c, knowledgeBase.OrgID, knowledgeBase.CreatedBy) {
		return errors.New("无操作权限")
	}

	beforeName := knowledgeBase.Name
	beforeDescription := knowledgeBase.Description
	beforeTags := knowledgeBase.Tags

	updates := map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
		"updated_by":  userID,
		"tags":        req.Tags,
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.ContentType != nil {
		updates["content_type"] = normalizeKnowledgeBaseContentType(*req.ContentType)
	}
	if req.VisibilityScope != nil {
		updates["visibility_scope"] = normalizeKnowledgeVisibility(*req.VisibilityScope)
	}
	if err := global.GVA_DB.Model(&knowledgeBase).Updates(updates).Error; err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBase.ID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceKnowledgeBase,
		ResourceID:      knowledgeBase.ID,
		Action:          model.ActivityActionKnowledgeBaseUpdated,
		Message:         fmt.Sprintf("更新知识库「%s」", req.Name),
		Detail: fmt.Sprintf("名称：%s -> %s\n描述：%s -> %s\n标签：%s -> %s",
			beforeName, req.Name, beforeDescription, req.Description, beforeTags, req.Tags),
		OperatorID: uintPtr(userID),
	})

	return nil
}

// DeleteKnowledgeBase 删除知识库
func (s *KnowledgeBaseService) DeleteKnowledgeBase(c *gin.Context, id uint) error {
	var knowledgeBase model.KnowledgeBase
	userID := sys_utils.GetUserID(c)

	if err := global.GVA_DB.First(&knowledgeBase, id).Error; err != nil {
		return fmt.Errorf("查询知识库失败: %v", err)
	}

	if !orgService.Service.Organizational.CanManageOwnedResource(c, knowledgeBase.OrgID, knowledgeBase.CreatedBy) {
		return errors.New("无操作权限")
	}

	var documentCount int64
	if err := global.GVA_DB.Model(&model.Document{}).Where("knowledge_base_id = ?", id).Count(&documentCount).Error; err != nil {
		return err
	}

	var chunkCount int64
	if err := global.GVA_DB.Model(&model.Chunk{}).Where("knowledge_base_id = ?", id).Count(&chunkCount).Error; err != nil {
		return err
	}

	if err := global.GVA_DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("knowledge_base_id = ?", id).Delete(&model.Chunk{}).Error; err != nil {
			return err
		}
		if err := tx.Where("knowledge_base_id = ?", id).Delete(&model.Document{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&knowledgeBase).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: id,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceKnowledgeBase,
		ResourceID:      id,
		Action:          model.ActivityActionKnowledgeBaseDeleted,
		Message:         fmt.Sprintf("删除知识库「%s」", knowledgeBase.Name),
		Detail:          fmt.Sprintf("共删除文档 %d 个，分块 %d 个", documentCount, chunkCount),
		OperatorID:      uintPtr(userID),
		DocumentDelta:   -documentCount,
		ChunkDelta:      -chunkCount,
	})

	return nil
}

// GetKnowledgeBaseByID 根据ID获取知识库 不需要鉴权
func (s *KnowledgeBaseService) GetKnowledgeBaseByID(id uint) (model.KnowledgeBase, error) {
	var knowledgeBase model.KnowledgeBase
	err := global.GVA_DB.First(&knowledgeBase, id).Error
	return knowledgeBase, err
}

// GetKnowledgeBase 获取知识库详情
func (s *KnowledgeBaseService) GetKnowledgeBase(c *gin.Context, id uint) (model.KnowledgeBase, error) {
	var knowledgeBase model.KnowledgeBase

	if err := global.GVA_DB.First(&knowledgeBase, id).Error; err != nil {
		return knowledgeBase, err
	}

	if !orgService.Service.Organizational.CanViewOwnedResource(c, knowledgeBase.OrgID, knowledgeBase.CreatedBy, knowledgeBase.VisibilityScope) {
		return model.KnowledgeBase{}, errors.New("无操作权限")
	}

	var docCount int64
	if err := global.GVA_DB.Model(&model.Document{}).Where("knowledge_base_id = ?", id).Count(&docCount).Error; err == nil {
		knowledgeBase.DocumentCount = docCount
	}

	var chunkCount int64
	if err := global.GVA_DB.Model(&model.Chunk{}).Where("knowledge_base_id = ?", id).Count(&chunkCount).Error; err == nil {
		knowledgeBase.ChunkCount = chunkCount
	}
	return knowledgeBase, nil
}

// GetKnowledgeBaseList 获取知识库列表
func (s *KnowledgeBaseService) GetKnowledgeBaseList(c *gin.Context, info request.KnowledgeBaseSearch) (list []model.KnowledgeBase, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	db := global.GVA_DB.Model(&model.KnowledgeBase{})
	db = orgService.Service.Organizational.ApplyOwnedResourceFilter(db, c, "org_id", "created_by", "visibility_scope")

	if info.Name != "" {
		db = db.Where("name LIKE ?", "%"+info.Name+"%")
	}

	if info.Tags != "" {
		db = db.Where("tags LIKE ?", "%"+info.Tags+"%")
	}
	if info.ContentType != "" {
		db = db.Where("content_type = ?", normalizeKnowledgeBaseContentType(info.ContentType))
	}

	err = db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range list {
		var docCount int64
		if err := global.GVA_DB.Model(&model.Document{}).Where("knowledge_base_id = ?", list[i].ID).Count(&docCount).Error; err != nil {
			continue
		}
		list[i].DocumentCount = docCount

		var chunkCount int64
		if err := global.GVA_DB.Model(&model.Chunk{}).Where("knowledge_base_id = ?", list[i].ID).Count(&chunkCount).Error; err != nil {
			continue
		}
		list[i].ChunkCount = chunkCount
	}

	return list, total, err
}

func normalizeKnowledgeVisibility(scope string) string {
	switch scope {
	case orgService.ResourceVisibilityPrivate:
		return orgService.ResourceVisibilityPrivate
	case orgService.ResourceVisibilityOrganization:
		return orgService.ResourceVisibilityOrganization
	default:
		return orgService.ResourceVisibilityOrganization
	}
}

func normalizeKnowledgeBaseContentType(contentType string) string {
	switch contentType {
	case model.KnowledgeBaseContentTypeQA:
		return model.KnowledgeBaseContentTypeQA
	default:
		return model.KnowledgeBaseContentTypeDocument
	}
}

func (s *KnowledgeBaseService) GetKnowledgeBaseListByIDs(ctx context.Context, ids []uint) (kbs []model.KnowledgeBase, err error) {
	err = global.GVA_DB.Where("id IN ?", ids).Find(&kbs).Error
	return kbs, err
}

// Retrieve 搜索
func (s *KnowledgeBaseService) Retrieve(c *gin.Context, req *request.RetrieveRequest) (res []*response.RetrieveKBResponse, err error) {
	if req.Query == "" {
		return nil, fmt.Errorf("查询内容不能为空")
	}
	normalizeRetrieveRequest(req)

	// 检查知识库权限
	var kbs []model.KnowledgeBase
	if err := global.GVA_DB.Where("id IN ?", req.KnowledgeBaseIDs).Find(&kbs).Error; err != nil {
		return nil, fmt.Errorf("获取知识库信息失败: %v", err)
	}

	for _, kb := range kbs {
		if !orgService.Service.Organizational.CheckResourcePermission(c, kb.OrgID, false) {
			return nil, errors.New("无操作权限")
		}
	}

	execution, err := s.executeRetrieve(c.Request.Context(), kbs, req)
	if err != nil {
		return nil, err
	}

	s.deductRetrievePoints(sys_utils.GetOrgId(c), sys_utils.GetUserID(c), req, execution.RawResultCount)

	return execution.Results, nil
}
