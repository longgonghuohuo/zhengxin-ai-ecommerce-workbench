package service

import (
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/response"
	"gorm.io/gorm"
)

type PromptTemplateService struct{}

// ownTemplateQuery 只命中本人创建的模板，用于改 / 删这类写操作。
func (s *PromptTemplateService) ownTemplateQuery(userID uint) *gorm.DB {
	return global.GVA_DB.Model(&model.PromptTemplate{}).Where("created_by = ?", userID)
}

// readableTemplateQuery 读取范围 = 本人模板 + 系统预设(created_by IS NULL)。
// 系统预设由 SeedSystemPromptTemplates 写入，所有登录用户都能看到并套用，但改删仍受 ownTemplateQuery 限制。
func (s *PromptTemplateService) readableTemplateQuery(userID uint) *gorm.DB {
	return global.GVA_DB.Model(&model.PromptTemplate{}).
		Where("created_by = ? OR created_by IS NULL", userID)
}

func (s *PromptTemplateService) Create(req *request.CreatePromptTemplateRequest, userID *uint) (*model.PromptTemplate, error) {
	template := &model.PromptTemplate{
		Title:       req.Title,
		Description: req.Description,
		Content:     req.Content,
		Category:    req.Category,
		Sort:        req.Sort,
		CreatedBy:   userID,
	}

	if err := global.GVA_DB.Create(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (s *PromptTemplateService) Update(req *request.UpdatePromptTemplateRequest, userID uint) error {
	updates := map[string]interface{}{
		"title":       req.Title,
		"description": req.Description,
		"content":     req.Content,
		"category":    req.Category,
		"sort":        req.Sort,
	}
	result := s.ownTemplateQuery(userID).Where("id = ?", req.ID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("模板不存在或无权限修改")
	}
	return nil
}

func (s *PromptTemplateService) Delete(id uint, userID uint) error {
	result := s.ownTemplateQuery(userID).Where("id = ?", id).Delete(&model.PromptTemplate{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("模板不存在或无权限删除")
	}
	return nil
}

func (s *PromptTemplateService) GetByID(id uint, userID uint) (*model.PromptTemplate, error) {
	var template model.PromptTemplate
	if err := s.readableTemplateQuery(userID).Where("id = ?", id).First(&template).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("模板不存在或无权限访问")
		}
		return nil, err
	}
	return &template, nil
}

func (s *PromptTemplateService) GetList(req *request.PromptTemplateSearch, userID uint) (*response.PromptTemplateListResponse, error) {
	var list []model.PromptTemplate
	var total int64

	db := s.readableTemplateQuery(userID)

	if req.Keyword != "" {
		db = db.Where("title LIKE ? OR description LIKE ? OR content LIKE ?",
			"%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Category != "" {
		db = db.Where("category = ?", req.Category)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	db = db.Order("sort DESC, created_at DESC")

	if req.Page > 0 && req.PageSize > 0 {
		offset := (req.Page - 1) * req.PageSize
		db = db.Offset(offset).Limit(req.PageSize)
	}

	if err := db.Find(&list).Error; err != nil {
		return nil, err
	}

	return &response.PromptTemplateListResponse{
		List:  list,
		Total: total,
	}, nil
}

func (s *PromptTemplateService) GetAll(userID uint) ([]model.PromptTemplate, error) {
	var list []model.PromptTemplate
	if err := s.readableTemplateQuery(userID).Order("sort DESC, created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
