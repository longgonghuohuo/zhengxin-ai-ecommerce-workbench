package service

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// SubjectService 主体库：生成原料(产品/人物/IP形象)的管理与解析。
type SubjectService struct{}

// scopeSubjectByOwner 组织级隔离：有组织按 org_id 共享；无组织时按创建人隔离个人数据。
// 所有 by-ID 读写必须经此收口，防跨组织越权。
func scopeSubjectByOwner(db *gorm.DB, orgID, userID uint) *gorm.DB {
	if orgID > 0 {
		return db.Where("org_id = ?", orgID)
	}
	return db.Where("org_id IS NULL AND created_by = ?", userID)
}

// fillImageList 把 Images JSON 解析到 ImageList(前端消费字段)，空值回落为空数组防前端 .map 崩。
func fillImageList(s *model.AigSubject) {
	s.ImageList = make([]string, 0)
	if s.Images == "" {
		return
	}
	if err := json.Unmarshal([]byte(s.Images), &s.ImageList); err != nil {
		global.GVA_LOG.Warn("解析主体参照图列表失败", zap.Uint("id", s.ID), zap.Error(err))
		s.ImageList = make([]string, 0)
	}
}

// marshalImages 序列化参照图列表；主图不在列表时自动补进首位，保证解析方拿到完整参照集。
func marshalImages(coverURL string, images []string) (string, error) {
	list := make([]string, 0, len(images)+1)
	if coverURL != "" {
		list = append(list, coverURL)
	}
	for _, u := range images {
		if u == "" || u == coverURL {
			continue
		}
		list = append(list, u)
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "", fmt.Errorf("序列化参照图列表失败: %v", err)
	}
	return string(b), nil
}

// CreateSubject 创建主体
func (s *SubjectService) CreateSubject(req *request.CreateSubjectRequest, userID, orgID uint) (*model.AigSubject, error) {
	images, err := marshalImages(req.CoverURL, req.Images)
	if err != nil {
		return nil, err
	}
	subject := &model.AigSubject{
		Name:      req.Name,
		CoverURL:  req.CoverURL,
		Images:    images,
		Notes:     req.Notes,
		GenPrompt: req.GenPrompt,
		Status:    model.SubjectStatusActive,
		OrgID:     orgPtr(orgID),
		CreatedBy: &userID,
	}
	if err := global.GVA_DB.Create(subject).Error; err != nil {
		return nil, fmt.Errorf("创建主体失败: %v", err)
	}
	fillImageList(subject)
	return subject, nil
}

// UpdateSubject 更新主体(组织内)；RowsAffected=0 视为越权或不存在。
func (s *SubjectService) UpdateSubject(req *request.UpdateSubjectRequest, userID, orgID uint) (*model.AigSubject, error) {
	images, err := marshalImages(req.CoverURL, req.Images)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{
		"name":       req.Name,
		"cover_url":  req.CoverURL,
		"images":     images,
		"notes":      req.Notes,
		"gen_prompt": req.GenPrompt,
	}
	if req.Status == model.SubjectStatusActive || req.Status == model.SubjectStatusArchived {
		updates["status"] = req.Status
	}
	res := scopeSubjectByOwner(global.GVA_DB.Model(&model.AigSubject{}).Where("id = ?", req.ID), orgID, userID).
		Updates(updates)
	if res.Error != nil {
		return nil, fmt.Errorf("更新主体失败: %v", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, errors.New("主体不存在或无权限")
	}
	return s.FindSubject(req.ID, userID, orgID)
}

// DeleteSubject 删除主体(软删,组织内)
func (s *SubjectService) DeleteSubject(id, userID, orgID uint) error {
	res := scopeSubjectByOwner(global.GVA_DB.Where("id = ?", id), orgID, userID).Delete(&model.AigSubject{})
	if res.Error != nil {
		return fmt.Errorf("删除主体失败: %v", res.Error)
	}
	if res.RowsAffected == 0 {
		return errors.New("主体不存在或无权限")
	}
	return nil
}

// FindSubject 获取单个主体(组织内)
func (s *SubjectService) FindSubject(id, userID, orgID uint) (*model.AigSubject, error) {
	var subject model.AigSubject
	err := scopeSubjectByOwner(global.GVA_DB.Where("id = ?", id), orgID, userID).First(&subject).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("主体不存在或无权限")
		}
		return nil, fmt.Errorf("查询主体失败: %v", err)
	}
	fillImageList(&subject)
	return &subject, nil
}

// ListSubject 主体分页列表(组织内)
func (s *SubjectService) ListSubject(req *request.SubjectSearchRequest, userID, orgID uint) ([]model.AigSubject, int64, error) {
	db := scopeSubjectByOwner(global.GVA_DB.Model(&model.AigSubject{}), orgID, userID)
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		db = db.Where("name ILIKE ? OR notes ILIKE ?", kw, kw)
	}
	if req.Status > 0 {
		db = db.Where("status = ?", req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计主体数量失败: %v", err)
	}

	list := make([]model.AigSubject, 0)
	offset := (req.Page - 1) * req.PageSize
	if err := db.Order("updated_at DESC").Offset(offset).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询主体列表失败: %v", err)
	}
	for i := range list {
		fillImageList(&list[i])
	}
	return list, total, nil
}

// ResolveSubjects 按 ID 批量解析主体(组织内,归档不出)，供 agent 生图工具跨插件调用：
// 把 @主体 落成垫图参照与还原要求。越权/不存在的 ID 静默剔除，不报错(模型传参可能有噪声)。
func (s *SubjectService) ResolveSubjects(ids []uint, userID, orgID uint) ([]model.AigSubject, error) {
	list := make([]model.AigSubject, 0)
	if len(ids) == 0 {
		return list, nil
	}
	err := scopeSubjectByOwner(global.GVA_DB.Where("id IN ? AND status = ?", ids, model.SubjectStatusActive), orgID, userID).
		Find(&list).Error
	if err != nil {
		return nil, fmt.Errorf("解析主体失败: %v", err)
	}
	for i := range list {
		fillImageList(&list[i])
	}
	return list, nil
}

// IncrSubjectUsage 主体被引用生成一次，usage_count+1(best-effort，失败只记日志)。
func (s *SubjectService) IncrSubjectUsage(ids []uint, userID, orgID uint) {
	if len(ids) == 0 {
		return
	}
	if err := scopeSubjectByOwner(global.GVA_DB.Model(&model.AigSubject{}).Where("id IN ?", ids), orgID, userID).
		UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error; err != nil {
		global.GVA_LOG.Warn("累计主体使用次数失败", zap.Any("ids", ids), zap.Error(err))
	}
}
