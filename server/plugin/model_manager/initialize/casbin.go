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

const superAdminAuthorityIDText = "888"

// adminAPIPaths 管理面接口：服务商/密钥、模型增删改测、默认配置写入、OCR。仅超管(888)。
var adminAPIPaths = []struct {
	Path   string
	Method string
}{
	// 服务商
	{"/MM/provider/create", "POST"},
	{"/MM/provider/update", "PUT"},
	{"/MM/provider/delete", "DELETE"},
	{"/MM/provider/check", "POST"},
	{"/MM/provider/find", "GET"},
	{"/MM/provider/list", "GET"},
	{"/MM/provider/balance", "GET"},
	// 模型
	{"/MM/model/create", "POST"},
	{"/MM/model/update", "PUT"},
	{"/MM/model/setTypeStatus", "PUT"},
	{"/MM/model/delete", "DELETE"},
	{"/MM/model/list", "GET"},
	{"/MM/model/test", "GET"},
	// 默认配置（写）
	{"/MM/default/set", "POST"},
	// 图片识别(OCR)
	{"/MM/ocr/recognizeImage", "POST"},
}

// consumerReadAPIPaths 消费面只读接口：业务页面（AI生成图/视频的模型选择器、对话页选模型）
// 靠这两条列出已启用模型和系统默认模型。缺任何一条，页面开屏即弹「权限不足」。
// 全部角色放开；模型的配置与增删改仍只在 adminAPIPaths，普通角色拿不到。
var consumerReadAPIPaths = []struct {
	Path   string
	Method string
}{
	{"/MM/model/all", "GET"},
	{"/MM/default/list", "GET"},
}

// Casbin 给超管(888)授权 model_manager 全部接口，并给系统内所有角色放开两条消费面只读接口。
//
// 此前只硬编码 8881/9527 放开 /MM/model/all，自定义角色以及所有角色的 /MM/default/list
// 都会 403——AI生成图页面开屏三连弹「权限不足」的其中两条就来自这里。
// RegisterApis 只写 sys_apis 不发 casbin 授权，新增接口必须在此手动补，否则 888 访问 403。
// 注意 enforcer 只在启动时加载策略，新种子需重启后生效。
func Casbin(_ context.Context) {
	authorityIDs, err := allAuthorityIDs()
	if err != nil {
		// 角色表读不到时退回内置角色，保证行为不劣于旧版（888 全量 + 8881/9527 只读）。
		global.GVA_LOG.Error("查询角色列表失败，model_manager 只读接口授权回退为内置角色", zap.Error(err))
		authorityIDs = []string{superAdminAuthorityIDText, "8881", "9527"}
	}
	RegisterCasbinRules(buildCasbinRules(authorityIDs)...)
}

// allAuthorityIDs 读取 sys_authorities 全部角色 ID（文本形式，casbin v0 用）。
func allAuthorityIDs() ([]string, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库尚未初始化")
	}
	var ids []uint
	if err := global.GVA_DB.Model(&system.SysAuthority{}).Pluck("authority_id", &ids).Error; err != nil {
		return nil, fmt.Errorf("查询角色列表失败: %w", err)
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		out = append(out, strconv.FormatUint(uint64(id), 10))
	}
	if len(out) == 0 {
		out = []string{superAdminAuthorityIDText}
	}
	return out, nil
}

// buildCasbinRules 派生规则：888 拿管理面全量，authorityIDs 内每个角色拿消费面只读。
func buildCasbinRules(authorityIDs []string) []adapter.CasbinRule {
	rules := make([]adapter.CasbinRule, 0, len(adminAPIPaths)+len(consumerReadAPIPaths)*len(authorityIDs))
	for _, p := range adminAPIPaths {
		rules = append(rules, adapter.CasbinRule{Ptype: "p", V0: superAdminAuthorityIDText, V1: p.Path, V2: p.Method})
	}
	for _, authorityID := range authorityIDs {
		for _, p := range consumerReadAPIPaths {
			rules = append(rules, adapter.CasbinRule{Ptype: "p", V0: authorityID, V1: p.Path, V2: p.Method})
		}
	}
	return rules
}

// RegisterCasbinRules 幂等注册 casbin 规则（按 ptype:v0:v1:v2 去重）。
func RegisterCasbinRules(rules ...adapter.CasbinRule) {
	if global.GVA_DB == nil {
		return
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
			// 查询失败时继续往下会把已有规则当成不存在、整批重插产生脏数据，必须中止并留痕。
			global.GVA_LOG.Error("查询现有 model_manager casbin 规则失败，跳过本次注册", zap.Error(err))
			return
		}
	}

	existingMap := make(map[string]bool)
	for _, r := range existingRules {
		existingMap[r.Ptype+":"+r.V0+":"+r.V1+":"+r.V2] = true
	}

	var needRegister []adapter.CasbinRule
	for _, r := range rules {
		if !existingMap[r.Ptype+":"+r.V0+":"+r.V1+":"+r.V2] {
			needRegister = append(needRegister, r)
		}
	}

	if len(needRegister) > 0 {
		if err := global.GVA_DB.Create(&needRegister).Error; err != nil {
			global.GVA_LOG.Error("写入 model_manager casbin 规则失败", zap.Int("count", len(needRegister)), zap.Error(err))
		} else {
			global.GVA_LOG.Info("✅ [Model Manager] casbin 规则注册完成", zap.Int("count", len(needRegister)))
		}
	}
}
