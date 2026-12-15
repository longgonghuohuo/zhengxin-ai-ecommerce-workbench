package service

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

var AgentTag = new(AgentTagService)

type AgentTagService struct{}

// CreateAgentTag 创建标签
func (s *AgentTagService) CreateAgentTag(c *gin.Context, req *request.CreateAgentTag) (tag *model.AgentTag, err error) {
	// 检查标签名是否已存在
	var existTag model.AgentTag
	if err := global.GVA_DB.Where("name = ?", req.Name).First(&existTag).Error; err == nil {
		return nil, fmt.Errorf("标签名称已存在")
	}

	tag = &model.AgentTag{
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   sys_utils.GetUserID(c),
	}

	if err = global.GVA_DB.Create(tag).Error; err != nil {
		return nil, fmt.Errorf("创建标签失败: %v", err)
	}

	return tag, nil
}

// DeleteAgentTag 删除标签
func (s *AgentTagService) DeleteAgentTag(c *gin.Context, id uint) (err error) {
	var tag model.AgentTag
	if err = global.GVA_DB.Where("id = ?", id).First(&tag).Error; err != nil {
		return fmt.Errorf("标签不存在")
	}

	// 删除关联关系
	if err = global.GVA_DB.Where("tag_id = ?", id).Delete(&model.AgentTagRelation{}).Error; err != nil {
		return fmt.Errorf("删除标签关联失败: %v", err)
	}

	// 删除标签
	if err = global.GVA_DB.Delete(&tag).Error; err != nil {
		return fmt.Errorf("删除标签失败: %v", err)
	}

	return nil
}

// DeleteAgentTagByIds 批量删除标签
func (s *AgentTagService) DeleteAgentTagByIds(c *gin.Context, ids []uint) (err error) {
	if len(ids) == 0 {
		return errors.New("请选择要删除的标签")
	}

	// 删除关联关系
	if err = global.GVA_DB.Where("tag_id IN ?", ids).Delete(&model.AgentTagRelation{}).Error; err != nil {
		return fmt.Errorf("删除标签关联失败: %v", err)
	}

	// 批量删除标签
	if err = global.GVA_DB.Where("id IN ?", ids).Delete(&model.AgentTag{}).Error; err != nil {
		return fmt.Errorf("删除标签失败: %v", err)
	}

	return nil
}

// UpdateAgentTag 更新标签
func (s *AgentTagService) UpdateAgentTag(c *gin.Context, req *request.UpdateAgentTag) (err error) {
	var tag model.AgentTag
	if err = global.GVA_DB.Where("id = ?", req.ID).First(&tag).Error; err != nil {
		return fmt.Errorf("标签不存在")
	}

	// 检查新名称是否与其他标签冲突
	var existTag model.AgentTag
	if err := global.GVA_DB.Where("name = ? AND id != ?", req.Name, req.ID).First(&existTag).Error; err == nil {
		return fmt.Errorf("标签名称已存在")
	}

	// 更新标签
	updates := map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
	}

	if err = global.GVA_DB.Model(&tag).Updates(updates).Error; err != nil {
		return fmt.Errorf("更新标签失败: %v", err)
	}

	return nil
}

// GetAgentTag 获取单个标签
func (s *AgentTagService) GetAgentTag(c *gin.Context, id uint) (tag model.AgentTag, err error) {
	if err = global.GVA_DB.Where("id = ?", id).First(&tag).Error; err != nil {
		return tag, fmt.Errorf("标签不存在")
	}
	return tag, nil
}

// GetAgentTagList 获取标签列表
func (s *AgentTagService) GetAgentTagList(c *gin.Context, info request.AgentTagSearch) (list []model.AgentTag, total int64, err error) {
	list = make([]model.AgentTag, 0)
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	db := global.GVA_DB.Model(&model.AgentTag{})

	// 名称搜索
	if info.Name != "" {
		db = db.Where("name LIKE ?", "%"+info.Name+"%")
	}

	// 获取总数
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Order("created_at DESC").Find(&list).Error
	return list, total, err
}

// GetAllAgentTags 获取所有标签（不分页）
func (s *AgentTagService) GetAllAgentTags(c *gin.Context) (list []model.AgentTag, err error) {
	list = make([]model.AgentTag, 0)
	err = global.GVA_DB.Order("created_at DESC").Find(&list).Error
	return list, err
}
