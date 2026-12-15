package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

// SetOrgToolBans 全量设置某组织节点的工具禁用清单（集合语义：传入即全部禁用项，缺席即恢复可用）。
// 仅超管可操作（工具开通/停用是平台级决策）；upsert 用 Unscoped 复活软删行防撞唯一索引。
func (s *org) SetOrgToolBans(c *gin.Context, orgID uint, toolKeys []string) error {
	if !s.IsSuperAdmin(c) {
		return errors.New("仅超级管理员可设置组织工具开关")
	}

	var orgCnt int64
	if err := global.GVA_DB.Model(&model.Organizational{}).Where("id = ?", orgID).Count(&orgCnt).Error; err != nil {
		return err
	}
	if orgCnt == 0 {
		return errors.New("组织节点不存在")
	}

	keys := uniqueToolKeys(toolKeys)
	operatorID := sys_utils.GetUserID(c)
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		del := tx.Where("org_id = ?", orgID)
		if len(keys) > 0 {
			del = del.Where("tool_key NOT IN ?", keys)
		}
		if err := del.Delete(&model.OrgToolBan{}).Error; err != nil {
			return fmt.Errorf("恢复工具可用失败: %v", err)
		}

		for _, key := range keys {
			var existing model.OrgToolBan
			e := tx.Unscoped().Where("org_id = ? AND tool_key = ?", orgID, key).First(&existing).Error
			if e == nil {
				if existing.DeletedAt.Valid {
					if err := tx.Unscoped().Model(&existing).
						Updates(map[string]interface{}{"deleted_at": nil, "created_by": operatorID}).Error; err != nil {
						return fmt.Errorf("恢复禁用记录失败: %v", err)
					}
				}
				continue
			}
			if !errors.Is(e, gorm.ErrRecordNotFound) {
				return e
			}
			if err := tx.Create(&model.OrgToolBan{OrgID: orgID, ToolKey: key, CreatedBy: operatorID}).Error; err != nil {
				return fmt.Errorf("创建禁用记录失败: %v", err)
			}
		}
		return nil
	})
}

// GetOrgToolBans 某组织节点当前直接设置的禁用工具 key 清单（不含祖先级联，管理面板回显用）。
func (s *org) GetOrgToolBans(c *gin.Context, orgID uint) ([]string, error) {
	if !s.CanViewMemberPoints(c, orgID) {
		return nil, errors.New("无权查看该组织的工具开关")
	}
	keys := make([]string, 0)
	err := global.GVA_DB.Model(&model.OrgToolBan{}).
		Where("org_id = ?", orgID).
		Pluck("tool_key", &keys).Error
	if err != nil {
		return nil, err
	}
	return keys, nil
}

// GetMyToolBans 当前登录组织被禁用的工具 key 集合（级联：命中祖先链任一节点即禁用）。
// 登录即可查（jwtOnly 路由组），工作台前端用它过滤工具卡片。
func (s *org) GetMyToolBans(c *gin.Context) ([]string, error) {
	ancestorIDs := s.GetOrgAncestorAndSelfIDs(c)
	keys := make([]string, 0)
	if len(ancestorIDs) == 0 {
		return keys, nil
	}
	err := global.GVA_DB.Model(&model.OrgToolBan{}).
		Where("org_id IN ?", ancestorIDs).
		Distinct().
		Pluck("tool_key", &keys).Error
	if err != nil {
		return nil, err
	}
	return keys, nil
}

func uniqueToolKeys(keys []string) []string {
	seen := make(map[string]struct{}, len(keys))
	result := make([]string, 0, len(keys))
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		result = append(result, k)
	}
	return result
}
