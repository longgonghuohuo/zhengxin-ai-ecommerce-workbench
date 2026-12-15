package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/response"
	"gorm.io/gorm"
)

type PromptDictWordService struct{}

var validSubTypes = map[string]bool{
	"normal":  true,
	"style":   true,
	"quality": true,
	"command": true,
}

func normalizeSubType(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if !validSubTypes[s] {
		return "normal"
	}
	return s
}

func (s *PromptDictWordService) Create(req *request.CreatePromptDictWordRequest, userID *uint) (*model.PromptDictWord, error) {
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	word := &model.PromptDictWord{
		Text:      strings.TrimSpace(req.Text),
		LangZh:    strings.TrimSpace(req.LangZh),
		SubType:   normalizeSubType(req.SubType),
		Dir:       strings.TrimSpace(req.Dir),
		Alias:     strings.TrimSpace(req.Alias),
		Desc:      req.Desc,
		Sort:      req.Sort,
		Enabled:   enabled,
		CreatedBy: userID,
	}
	if err := global.GVA_DB.Create(word).Error; err != nil {
		return nil, err
	}
	return word, nil
}

func (s *PromptDictWordService) Update(req *request.UpdatePromptDictWordRequest) error {
	updates := map[string]interface{}{
		"text":        strings.TrimSpace(req.Text),
		"lang_zh":     strings.TrimSpace(req.LangZh),
		"sub_type":    normalizeSubType(req.SubType),
		"dir":         strings.TrimSpace(req.Dir),
		"alias":       strings.TrimSpace(req.Alias),
		"description": req.Desc,
		"sort":        req.Sort,
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}
	result := global.GVA_DB.Model(&model.PromptDictWord{}).Where("id = ?", req.ID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("词条不存在")
	}
	return nil
}

func (s *PromptDictWordService) Delete(id uint) error {
	result := global.GVA_DB.Where("id = ?", id).Delete(&model.PromptDictWord{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("词条不存在")
	}
	return nil
}

func (s *PromptDictWordService) GetByID(id uint) (*model.PromptDictWord, error) {
	var word model.PromptDictWord
	if err := global.GVA_DB.Where("id = ?", id).First(&word).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("词条不存在")
		}
		return nil, err
	}
	return &word, nil
}

func (s *PromptDictWordService) GetList(req *request.PromptDictWordSearch) (*response.PromptDictWordListResponse, error) {
	var list []model.PromptDictWord
	var total int64

	db := global.GVA_DB.Model(&model.PromptDictWord{})

	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		db = db.Where("text LIKE ? OR lang_zh LIKE ? OR alias LIKE ? OR description LIKE ?", kw, kw, kw, kw)
	}
	if req.SubType != "" {
		db = db.Where("sub_type = ?", req.SubType)
	}
	if req.Dir != "" {
		// 前缀匹配：选择某个分类时把其子分类也带出来
		db = db.Where("dir = ? OR dir LIKE ?", req.Dir, req.Dir+"/%")
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	db = db.Order("sort DESC, id ASC")
	if req.Page > 0 && req.PageSize > 0 {
		db = db.Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize)
	}
	if err := db.Find(&list).Error; err != nil {
		return nil, err
	}

	return &response.PromptDictWordListResponse{List: list, Total: total}, nil
}

// GetAll 返回全部启用的词条（供可视化编辑器查词、翻译）
func (s *PromptDictWordService) GetAll() ([]model.PromptDictWord, error) {
	var list []model.PromptDictWord
	if err := global.GVA_DB.Where("enabled = ?", true).Order("sort DESC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// GetTree 把启用的词条按 dir 路径组织成分类树（供编辑器左侧词典面板浏览）
func (s *PromptDictWordService) GetTree() ([]*response.PromptDictTreeNode, error) {
	words, err := s.GetAll()
	if err != nil {
		return nil, err
	}

	roots := make([]*response.PromptDictTreeNode, 0)
	index := map[string]*response.PromptDictTreeNode{}

	// ensurePath 逐级创建路径节点并返回最末级节点
	var ensurePath func(path string) *response.PromptDictTreeNode
	ensurePath = func(path string) *response.PromptDictTreeNode {
		if node, ok := index[path]; ok {
			return node
		}
		parts := strings.Split(path, "/")
		name := parts[len(parts)-1]
		node := &response.PromptDictTreeNode{Name: name, FullPath: path, Children: []*response.PromptDictTreeNode{}, Words: []model.PromptDictWord{}}
		index[path] = node
		if len(parts) == 1 {
			roots = append(roots, node)
		} else {
			parent := ensurePath(strings.Join(parts[:len(parts)-1], "/"))
			parent.Children = append(parent.Children, node)
		}
		return node
	}

	// 未分类桶
	const uncategorized = "未分类"
	for i := range words {
		w := words[i]
		dir := strings.Trim(strings.TrimSpace(w.Dir), "/")
		if dir == "" {
			dir = uncategorized
		}
		node := ensurePath(dir)
		node.Words = append(node.Words, w)
	}

	return roots, nil
}

// GetCategories 返回去重后的顶级分类（dir 第一段）
func (s *PromptDictWordService) GetCategories() ([]string, error) {
	var dirs []string
	if err := global.GVA_DB.Model(&model.PromptDictWord{}).Where("dir <> ''").Distinct("dir").Pluck("dir", &dirs).Error; err != nil {
		return nil, err
	}
	set := map[string]bool{}
	result := make([]string, 0)
	for _, d := range dirs {
		top := strings.Split(strings.Trim(d, "/"), "/")[0]
		if top != "" && !set[top] {
			set[top] = true
			result = append(result, top)
		}
	}
	return result, nil
}

// BatchImport 批量导入词条；Overwrite 为 true 时同名(text 忽略大小写)更新，否则跳过
func (s *PromptDictWordService) BatchImport(req *request.BatchImportPromptDictRequest, userID *uint) (*response.BatchImportPromptDictResponse, error) {
	res := &response.BatchImportPromptDictResponse{}

	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range req.Items {
			text := strings.TrimSpace(item.Text)
			if text == "" {
				res.Skipped++
				continue
			}
			var existing model.PromptDictWord
			err := tx.Where("LOWER(text) = ?", strings.ToLower(text)).First(&existing).Error
			if err == nil {
				if req.Overwrite {
					updates := map[string]interface{}{
						"lang_zh":     strings.TrimSpace(item.LangZh),
						"sub_type":    normalizeSubType(item.SubType),
						"dir":         strings.TrimSpace(item.Dir),
						"alias":       strings.TrimSpace(item.Alias),
						"description": item.Desc,
					}
					if err := tx.Model(&model.PromptDictWord{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
						return err
					}
					res.Updated++
				} else {
					res.Skipped++
				}
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			word := &model.PromptDictWord{
				Text:      text,
				LangZh:    strings.TrimSpace(item.LangZh),
				SubType:   normalizeSubType(item.SubType),
				Dir:       strings.TrimSpace(item.Dir),
				Alias:     strings.TrimSpace(item.Alias),
				Desc:      item.Desc,
				Enabled:   true,
				CreatedBy: userID,
			}
			if err := tx.Create(word).Error; err != nil {
				return err
			}
			res.Created++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// Count 当前词典词条数量（用于判断是否需要 seed）
func (s *PromptDictWordService) Count() (int64, error) {
	var total int64
	if err := global.GVA_DB.Model(&model.PromptDictWord{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}
