package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/catalog"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const sceneCategoryVersion = "2026-09-15-home-scene-categories-v1"

type sceneCategoryChange struct {
	Table  string `json:"table"`
	ID     uint   `json:"id"`
	Before *uint  `json:"before"`
	After  *uint  `json:"after"`
}

type sceneCategorySnapshot struct {
	Categories []model.AgentCategory `json:"categoriesBefore"`
	Changes    []sceneCategoryChange `json:"changes"`
	Pending    int                   `json:"pending"`
}

// MigrateSceneCategories runs once, atomically, retaining the previous assignments.
// Private entries and custom categories are excluded. Subsequent starts never
// override a person's category edits. A failed transaction is safe to retry.
func MigrateSceneCategories(ctx context.Context, db *gorm.DB) error {
	manifest, err := catalog.Load()
	if err != nil {
		return fmt.Errorf("读取场景分类清单失败: %w", err)
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		marker := model.CategoryMigration{Version: sceneCategoryVersion, Snapshot: "{}"}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&marker)
		if result.Error != nil {
			return fmt.Errorf("锁定场景分类迁移失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return nil
		}

		categories := make([]model.AgentCategory, 0)
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Find(&categories).Error; err != nil {
			return fmt.Errorf("读取迁移分类失败: %w", err)
		}
		snapshot := sceneCategorySnapshot{Categories: categories, Changes: make([]sceneCategoryChange, 0)}
		byID := make(map[uint]model.AgentCategory, len(categories))
		byKey := make(map[string]model.AgentCategory, len(categories))
		for _, category := range categories {
			byID[category.ID], byKey[category.Key] = category, category
		}
		for _, def := range manifest.Categories {
			category, exists := byKey[def.Key]
			if !exists || category.Status != 1 {
				continue
			}
			if _, legacy := manifest.Legacy[category.Name]; !legacy && category.Name != def.Name {
				continue
			}
			if err := tx.Model(&model.AgentCategory{}).Where("id = ?", category.ID).Updates(map[string]interface{}{
				"name": def.Name, "description": def.Description, "sort_order": def.SortOrder,
			}).Error; err != nil {
				return fmt.Errorf("更新分类 %s 失败: %w", def.Key, err)
			}
		}

		// Read only the fields needed to classify; do not load private content.
		for _, table := range []string{"agents", "agent_skills"} {
			rows := make([]struct {
				ID         uint
				Name       string
				CategoryID *uint
			}, 0)
			if err := tx.Table(table).Clauses(clause.Locking{Strength: "UPDATE"}).
				Select("id", "name", "category_id").
				Where("deleted_at IS NULL AND visibility_scope IN ?", []string{"organization", "platform"}).
				Find(&rows).Error; err != nil {
				return fmt.Errorf("读取 %s 分类迁移条目失败: %w", table, err)
			}
			for _, row := range rows {
				var old model.AgentCategory
				if row.CategoryID != nil && *row.CategoryID != 0 {
					var exists bool
					old, exists = byID[*row.CategoryID]
					if !exists || old.Status != 1 {
						continue
					}
					if _, legacy := manifest.Legacy[old.Name]; !legacy {
						continue
					}
				}
				key := manifest.Classify(row.Name)
				if key == "" {
					key = manifest.Legacy[old.Name]
				}
				var target *uint
				if key != "" {
					category, exists := byKey[key]
					if !exists || category.Status != 1 {
						continue
					}
					id := category.ID
					target = &id
				} else {
					snapshot.Pending++
				}
				if equalCategoryID(row.CategoryID, target) {
					continue
				}
				if err := tx.Table(table).Where("id = ?", row.ID).Update("category_id", target).Error; err != nil {
					return fmt.Errorf("归类 %s/%d 失败: %w", table, row.ID, err)
				}
				snapshot.Changes = append(snapshot.Changes, sceneCategoryChange{Table: table, ID: row.ID, Before: row.CategoryID, After: target})
			}
		}
		// Retire empty legacy categories so new entries cannot fall back into them.
		// Keep any category still referenced by private/deferred entries untouched.
		canonical := make(map[string]bool, len(manifest.Categories))
		for _, def := range manifest.Categories {
			canonical[def.Key] = true
		}
		for _, category := range categories {
			if canonical[category.Key] || category.Status != 1 {
				continue
			}
			if _, legacy := manifest.Legacy[category.Name]; !legacy {
				continue
			}
			var references int64
			for _, table := range []string{"agents", "agent_skills"} {
				var count int64
				if err := tx.Table(table).Where("category_id = ? AND deleted_at IS NULL", category.ID).Count(&count).Error; err != nil {
					return fmt.Errorf("检查旧分类 %d 引用失败: %w", category.ID, err)
				}
				references += count
			}
			if references == 0 {
				if err := tx.Model(&model.AgentCategory{}).Where("id = ?", category.ID).Update("status", 0).Error; err != nil {
					return fmt.Errorf("停用空旧分类 %d 失败: %w", category.ID, err)
				}
			}
		}
		encoded, err := json.Marshal(snapshot)
		if err != nil {
			return fmt.Errorf("序列化分类迁移快照失败: %w", err)
		}
		if err := tx.Model(&model.CategoryMigration{}).Where("version = ?", sceneCategoryVersion).
			Update("snapshot", string(encoded)).Error; err != nil {
			return fmt.Errorf("保存分类迁移快照失败: %w", err)
		}
		return nil
	})
}

func equalCategoryID(a, b *uint) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// Manual category permissions stay unchanged. The server may supply a reviewed
// default for shared capabilities; untrusted requested IDs never bypass the gate.
func resolveAgentCreateCategory(ctx context.Context, name, visibility string, requested *uint, canManage bool) (*uint, error) {
	if canManage && requested != nil {
		if *requested == 0 {
			return nil, nil
		}
		return requested, nil
	}
	if visibility != "organization" && visibility != "platform" {
		return nil, nil
	}
	return ResolveSceneCategory(ctx, name)
}

// ResolveSceneCategory assigns newly installed known capabilities to the same shelf.
// Unknown or disabled categories remain unassigned; database failures are returned.
func ResolveSceneCategory(ctx context.Context, name string) (*uint, error) {
	manifest, err := catalog.Load()
	if err != nil {
		return nil, fmt.Errorf("读取场景分类清单失败: %w", err)
	}
	key := manifest.Classify(name)
	if key == "" {
		return nil, nil
	}
	var category model.AgentCategory
	result := global.GVA_DB.WithContext(ctx).Where("key = ? AND status = ?", key, 1).Limit(1).Find(&category)
	if result.Error != nil {
		return nil, fmt.Errorf("查询场景分类 %s 失败: %w", key, result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &category.ID, nil
}
