package skills

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"gorm.io/gorm"
)

var ErrSkillNotFound = errors.New("skill not found")

type SkillMeta struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type SkillDetail struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Content     string            `json:"content"`
	Files       []model.SkillFile `json:"files"`
}

// ListSkills 返回启用状态的技能清单。
func ListSkills(ctx context.Context) ([]SkillMeta, error) {
	var skills []model.AgentSkill
	err := global.GVA_DB.WithContext(ctx).
		Model(&model.AgentSkill{}).
		Where("status = ?", 1).
		Order("name ASC").
		Find(&skills).Error
	if err != nil {
		return nil, fmt.Errorf("查询技能列表失败: %w", err)
	}

	result := make([]SkillMeta, 0, len(skills))
	for _, item := range skills {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			continue
		}
		result = append(result, SkillMeta{
			Name:        name,
			Description: strings.TrimSpace(item.Description),
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
	})
	return result, nil
}

// GetSkill 根据技能名获取启用状态的完整技能内容。
func GetSkill(ctx context.Context, name string) (SkillDetail, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return SkillDetail{}, errors.New("技能名不能为空")
	}

	var skill model.AgentSkill
	err := global.GVA_DB.WithContext(ctx).
		Model(&model.AgentSkill{}).
		Where("status = ? AND LOWER(name) = LOWER(?)", 1, trimmedName).
		First(&skill).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return SkillDetail{}, fmt.Errorf("%w: %s", ErrSkillNotFound, trimmedName)
		}
		return SkillDetail{}, fmt.Errorf("查询技能失败: %w", err)
	}

	return SkillDetail{
		Name:        strings.TrimSpace(skill.Name),
		Description: strings.TrimSpace(skill.Description),
		Content:     skill.Content,
		Files:       skill.Files,
	}, nil
}
