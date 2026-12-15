package service

import (
	_ "embed"
	"encoding/json"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"go.uber.org/zap"
)

//go:embed prompt_template_seed.json
var promptTemplateSeedJSON []byte

type seedTemplate struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Category    string `json:"category"`
	Sort        int    `json:"sort"`
}

// SeedSystemPromptTemplates 导入内置「系统预设」提示词模板。
// 系统预设的 created_by 为 NULL：所有登录用户都能读到并套用，但只有本人创建的模板才能改删。
//
// 按 title upsert：缺的插入，已存在的按当前内置内容覆盖。
// 覆盖是有意为之——系统预设在 UI 上不可编辑（只能「复制一份到我的」），
// 它的唯一真相就是这份 seed 文件；不覆盖会导致改了预设却不生效。
func (s *PromptTemplateService) SeedSystemPromptTemplates() {
	var seeds []seedTemplate
	if err := json.Unmarshal(promptTemplateSeedJSON, &seeds); err != nil {
		global.GVA_LOG.Error("解析内置提示词模板失败", zap.Error(err))
		return
	}

	var existing []model.PromptTemplate
	if err := global.GVA_DB.Where("created_by IS NULL").Find(&existing).Error; err != nil {
		global.GVA_LOG.Warn("读取系统预设提示词失败，跳过初始化", zap.Error(err))
		return
	}
	byTitle := make(map[string]model.PromptTemplate, len(existing))
	for _, item := range existing {
		byTitle[item.Title] = item
	}

	inserted, updated := 0, 0
	for _, seed := range seeds {
		if seed.Title == "" || seed.Content == "" {
			continue
		}
		current, ok := byTitle[seed.Title]
		if !ok {
			row := model.PromptTemplate{
				Title:       seed.Title,
				Description: seed.Description,
				Content:     seed.Content,
				Category:    seed.Category,
				Sort:        seed.Sort,
			}
			if err := global.GVA_DB.Create(&row).Error; err != nil {
				global.GVA_LOG.Error("写入系统预设提示词失败", zap.String("title", seed.Title), zap.Error(err))
				continue
			}
			inserted++
			continue
		}
		if current.Content == seed.Content &&
			current.Description == seed.Description &&
			current.Category == seed.Category &&
			current.Sort == seed.Sort {
			continue
		}
		if err := global.GVA_DB.Model(&model.PromptTemplate{}).Where("id = ?", current.ID).
			Updates(map[string]any{
				"description": seed.Description,
				"content":     seed.Content,
				"category":    seed.Category,
				"sort":        seed.Sort,
			}).Error; err != nil {
			global.GVA_LOG.Error("更新系统预设提示词失败", zap.String("title", seed.Title), zap.Error(err))
			continue
		}
		updated++
	}

	if inserted > 0 || updated > 0 {
		global.GVA_LOG.Info("系统预设提示词已同步",
			zap.Int("inserted", inserted), zap.Int("updated", updated))
	}
}
