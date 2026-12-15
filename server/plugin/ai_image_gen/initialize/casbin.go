package initialize

import (
	"context"
	"fmt"
	"strconv"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
)

// Casbin 给系统内所有角色授权本插件全部接口。
//
// AI 生成是全员功能，不是超管专属；此前只发 888 会让其他角色菜单可见却接口 403。
// RegisterApis 只写 sys_apis 不发 casbin 授权；规则由同一份 apiEntities 自动派生，避免两边漂移。
// 注意 enforcer 只在启动时加载策略，新种子需重启后生效。
func Casbin(_ context.Context) {
	rules, err := buildRulesForAllAuthorities()
	if err != nil {
		// 角色表读不到时退回超管，保证插件仍可用，不因权限补齐失败而整体不可用。
		global.GVA_LOG.Error("查询角色列表失败，ai_image_gen 接口权限回退为仅超级管理员", zap.Error(err))
		rules = buildRulesForAuthorities([]string{superAdminAuthorityIDText})
	}
	if err := registerCasbinRules(rules...); err != nil {
		global.GVA_LOG.Error("注册 ai_image_gen casbin 规则失败", zap.Error(err))
	}
}

const superAdminAuthorityIDText = "888"

// buildRulesForAllAuthorities 读取 sys_authorities 全部角色并派生 casbin 规则。
func buildRulesForAllAuthorities() ([]adapter.CasbinRule, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库尚未初始化")
	}
	var authorityIDs []uint
	if err := global.GVA_DB.Model(&system.SysAuthority{}).Pluck("authority_id", &authorityIDs).Error; err != nil {
		return nil, fmt.Errorf("查询角色列表失败: %w", err)
	}
	ids := make([]string, 0, len(authorityIDs))
	for _, authorityID := range authorityIDs {
		if authorityID == 0 {
			continue
		}
		ids = append(ids, strconv.FormatUint(uint64(authorityID), 10))
	}
	if len(ids) == 0 {
		ids = []string{superAdminAuthorityIDText}
	}
	return buildRulesForAuthorities(ids), nil
}

func buildRulesForAuthorities(authorityIDs []string) []adapter.CasbinRule {
	entities := make([]adapter.CasbinRule, 0, len(apiEntities)*len(authorityIDs))
	for _, authorityID := range authorityIDs {
		for _, api := range apiEntities {
			entities = append(entities, adapter.CasbinRule{
				Ptype: "p",
				V0:    authorityID,
				V1:    api.Path,
				V2:    api.Method,
			})
		}
	}
	return entities
}

// registerCasbinRules 幂等注册 casbin 规则（按 ptype:v0:v1:v2 去重）。
func registerCasbinRules(rules ...adapter.CasbinRule) error {
	if global.GVA_DB == nil {
		return fmt.Errorf("数据库尚未初始化")
	}

	var existingRules []adapter.CasbinRule
	var conditions []string
	var values []interface{}

	for i := range rules {
		conditions = append(conditions, "(ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?)")
		values = append(values, rules[i].Ptype, rules[i].V0, rules[i].V1, rules[i].V2)
	}

	if len(conditions) > 0 {
		query := "(" + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " OR " + conditions[i]
		}
		query += ")"
		if err := global.GVA_DB.Where(query, values...).Find(&existingRules).Error; err != nil {
			return fmt.Errorf("查询现有 casbin 规则失败: %w", err)
		}
	}

	existingMap := make(map[string]bool)
	for _, r := range existingRules {
		existingMap[r.Ptype+":"+r.V0+":"+r.V1+":"+r.V2] = true
	}

	needRegister := make([]adapter.CasbinRule, 0)
	for _, r := range rules {
		if !existingMap[r.Ptype+":"+r.V0+":"+r.V1+":"+r.V2] {
			needRegister = append(needRegister, r)
		}
	}

	if len(needRegister) == 0 {
		return nil
	}
	if err := global.GVA_DB.Create(&needRegister).Error; err != nil {
		return fmt.Errorf("写入 casbin 规则失败: %w", err)
	}
	global.GVA_LOG.Info("✅ [AI Image Gen] casbin 规则注册完成", zap.Int("count", len(needRegister)))
	return nil
}
