package system

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

// MenuAPILinkService 菜单→接口权限联动（只加不删）。
//
// 设计约束：任何路径都不得删除既有 casbin 规则；派生集必须 ⊆ sys_apis 登记。
type MenuAPILinkService struct{}

var MenuAPILinkServiceApp = new(MenuAPILinkService)

// menuAPILinkEnsure 是 AddMenuAuthority 调用联动的接缝：真实实现依赖运行中的 casbin enforcer，
// 单测环境没有 enforcer，由测试 setup 替换为空实现（见 sensitive_permission_guard_test.go）。
var menuAPILinkEnsure = func(authorityID uint) error {
	return MenuAPILinkServiceApp.EnsureGrants(authorityID)
}

// DeriveGrants 计算某角色按「已勾菜单」应拥有的接口授权（不含判重，可重复调用）。
func (s *MenuAPILinkService) DeriveGrants(authorityID uint) ([]request.CasbinInfo, error) {
	apis, err := loadAllApis()
	if err != nil {
		return nil, err
	}
	return s.deriveGrantsWithApis(authorityID, apis)
}

func (s *MenuAPILinkService) deriveGrantsWithApis(authorityID uint, apis []system.SysApi) ([]request.CasbinInfo, error) {
	components, err := s.authorityMenuComponents(authorityID)
	if err != nil {
		return nil, fmt.Errorf("查询角色菜单失败: %w", err)
	}
	pluginNames := derivePluginNames(components)
	if len(pluginNames) == 0 {
		return nil, nil
	}
	return resolveGrants(pluginNames, apis), nil
}

func loadAllApis() ([]system.SysApi, error) {
	var apis []system.SysApi
	if err := global.GVA_DB.Find(&apis).Error; err != nil {
		return nil, fmt.Errorf("查询 sys_apis 失败: %w", err)
	}
	return apis, nil
}

// EnsureGrants 把派生授权中缺失的部分经运行中的 enforcer 补齐，立即生效。幂等，只加不删。
func (s *MenuAPILinkService) EnsureGrants(authorityID uint) error {
	apis, err := loadAllApis()
	if err != nil {
		return err
	}
	return s.ensureGrantsWithApis(authorityID, apis)
}

func (s *MenuAPILinkService) ensureGrantsWithApis(authorityID uint, apis []system.SysApi) error {
	grants, err := s.deriveGrantsWithApis(authorityID, apis)
	if err != nil {
		return err
	}
	if len(grants) == 0 {
		return nil
	}

	authorityKey := strconv.FormatUint(uint64(authorityID), 10)
	e := utils.GetCasbin()
	existing, err := e.GetFilteredPolicy(0, authorityKey)
	if err != nil {
		return fmt.Errorf("读取角色现有授权失败: %w", err)
	}
	missing := missingPolicies(authorityKey, grants, existing)
	if len(missing) == 0 {
		return nil
	}
	if err := addPoliciesResilient(e, missing); err != nil {
		return fmt.Errorf("写入联动授权失败(缺 %d 条): %w", len(missing), err)
	}
	global.GVA_LOG.Info("菜单联动补齐接口授权",
		zap.Uint("authorityId", authorityID), zap.Int("added", len(missing)))
	return nil
}

// missingPolicies 求差集：派生授权中 enforcer 尚不存在的部分。「只加不删」的核心计算，纯函数便于单测。
func missingPolicies(authorityKey string, grants []request.CasbinInfo, existing [][]string) [][]string {
	existingSet := make(map[string]struct{}, len(existing))
	for _, rule := range existing {
		if len(rule) >= 3 {
			existingSet[rule[1]+"\x00"+rule[2]] = struct{}{}
		}
	}
	missing := make([][]string, 0)
	for _, g := range grants {
		if _, ok := existingSet[g.Path+"\x00"+g.Method]; !ok {
			missing = append(missing, []string{authorityKey, g.Path, g.Method})
		}
	}
	return missing
}

// addPoliciesResilient 批量写入 casbin 规则并保证「返回 nil = 规则确实已在 enforcer 里」。
//
// casbin v2 的 AddPolicies 在批内任一规则已存在时返回 (false, nil)——整批拒绝且不报 error。
// 并发写同一角色（如管理员保存菜单的同时另一处也在写）会触发这种静默整批失败，
// 表现为提示成功但规则没进去。这里对 (false, nil) 降级为逐条 AddPolicy 补齐：
// 已存在的条目跳过（AddPolicy 同样返回 false,nil），真实错误照常上抛。
func addPoliciesResilient(e *casbin.SyncedCachedEnforcer, rules [][]string) error {
	if len(rules) == 0 {
		return nil
	}
	ok, err := e.AddPolicies(rules)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	for _, rule := range rules {
		params := make([]interface{}, len(rule))
		for i, v := range rule {
			params[i] = v
		}
		if _, err := e.AddPolicy(params...); err != nil {
			return fmt.Errorf("逐条补齐规则 %v 失败: %w", rule, err)
		}
	}
	return nil
}

// EnsureAllOnBoot 启动对齐：按各角色已有菜单补齐派生授权（只加不删），自愈存量角色。
// 单角色失败不中断其余角色；失败走日志+告警，不阻断启动。
func (s *MenuAPILinkService) EnsureAllOnBoot() {
	if global.GVA_DB == nil {
		return
	}
	warnUnmappedPluginMenus()

	var authorityIDs []uint
	if err := global.GVA_DB.Model(&system.SysAuthority{}).Pluck("authority_id", &authorityIDs).Error; err != nil {
		global.GVA_LOG.Error("菜单联动启动对齐失败：查询角色列表失败", zap.Error(err))
		go notify.Send(notify.SendInput{
			Title: "菜单联动启动对齐失败", Content: "查询角色列表失败: " + err.Error(),
			Level: notify.LevelError, DedupKey: "menu-api-link:boot", DedupWindowSec: 600,
		})
		return
	}
	apis, err := loadAllApis()
	if err != nil {
		global.GVA_LOG.Error("菜单联动启动对齐失败：查询 sys_apis 失败", zap.Error(err))
		go notify.Send(notify.SendInput{
			Title: "菜单联动启动对齐失败", Content: "查询 sys_apis 失败: " + err.Error(),
			Level: notify.LevelError, DedupKey: "menu-api-link:boot", DedupWindowSec: 600,
		})
		return
	}

	var failed []string
	for _, authorityID := range authorityIDs {
		if authorityID == 0 {
			continue
		}
		if err := s.ensureGrantsWithApis(authorityID, apis); err != nil {
			global.GVA_LOG.Error("菜单联动启动对齐失败(单角色)",
				zap.Uint("authorityId", authorityID), zap.Error(err))
			failed = append(failed, strconv.FormatUint(uint64(authorityID), 10))
		}
	}
	if len(failed) > 0 {
		go notify.Send(notify.SendInput{
			Title:   "菜单联动启动对齐部分失败",
			Content: fmt.Sprintf("失败角色: %s，详见服务日志", strings.Join(failed, ",")),
			Level:   notify.LevelError, DedupKey: "menu-api-link:boot", DedupWindowSec: 600,
		})
	}
}

// authorityMenuComponents 查询角色已勾菜单的 component 路径（含软删过滤）。
func (s *MenuAPILinkService) authorityMenuComponents(authorityID uint) ([]string, error) {
	components := make([]string, 0)
	err := global.GVA_DB.Model(&system.SysBaseMenu{}).
		Joins("JOIN sys_authority_menus sam ON sam.sys_base_menu_id = sys_base_menus.id").
		Where("sam.sys_authority_authority_id = ?", strconv.FormatUint(uint64(authorityID), 10)).
		Pluck("sys_base_menus.component", &components).Error
	return components, err
}

// derivePluginNames 从菜单 component 路径提取参与联动的前端插件名（去重、跳过排除项与未知项）。
func derivePluginNames(components []string) []string {
	seen := make(map[string]struct{})
	names := make([]string, 0)
	for _, c := range components {
		name, ok := pluginNameFromComponent(c)
		if !ok {
			continue
		}
		link, mapped := pluginAPILinks[name]
		if !mapped || link.Excluded {
			continue
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names
}

// pluginNameFromComponent "plugins/ai-image-gen/pages/x.tsx" → ("ai-image-gen", true)。
func pluginNameFromComponent(component string) (string, bool) {
	parts := strings.Split(strings.TrimPrefix(component, "/"), "/")
	if len(parts) < 2 || parts[0] != "plugins" || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

// resolveGrants 把插件映射（前缀+精确条目）按 sys_apis 实例化成去重后的授权清单。
// 只会产出 sys_apis 里登记过的接口——未登记的前缀不产生规则，精确条目也要求已登记。
func resolveGrants(pluginNames []string, apis []system.SysApi) []request.CasbinInfo {
	prefixes := make([]string, 0)
	refs := make([]menuAPIRef, 0)
	for _, name := range pluginNames {
		link := pluginAPILinks[name]
		if link.Excluded {
			continue
		}
		prefixes = append(prefixes, link.Prefixes...)
		prefixes = append(prefixes, link.ExtraPrefixes...)
		refs = append(refs, link.ExtraRefs...)
	}

	refSet := make(map[string]struct{}, len(refs))
	for _, r := range refs {
		refSet[r.Path+"\x00"+r.Method] = struct{}{}
	}

	grants := make([]request.CasbinInfo, 0)
	added := make(map[string]struct{})
	for _, api := range apis {
		key := api.Path + "\x00" + api.Method
		if _, dup := added[key]; dup {
			continue
		}
		if _, banned := linkExcludedRefs[api.Method+" "+api.Path]; banned {
			continue
		}
		matched := false
		if _, ok := refSet[key]; ok {
			matched = true
		} else {
			for _, p := range prefixes {
				if strings.HasPrefix(api.Path, p) {
					matched = true
					break
				}
			}
		}
		if matched {
			added[key] = struct{}{}
			grants = append(grants, request.CasbinInfo{Path: api.Path, Method: api.Method})
		}
	}
	return grants
}

// warnUnmappedPluginMenus 启动时提醒：有业务插件菜单（component 归属 plugins/<name>/）
// 却没有联动映射条目——该菜单开给角色后接口不会自动开通。
func warnUnmappedPluginMenus() {
	// 不过滤 hidden：派生逻辑对隐藏菜单同样生效，自检口径必须与派生口径一致。
	var components []string
	if err := global.GVA_DB.Model(&system.SysBaseMenu{}).
		Pluck("component", &components).Error; err != nil {
		global.GVA_LOG.Error("菜单联动映射自检失败：查询菜单失败", zap.Error(err))
		return
	}
	warned := make(map[string]struct{})
	for _, c := range components {
		name, ok := pluginNameFromComponent(c)
		if !ok {
			// 解析不出插件名但疑似插件路径（如手工录入写成反斜杠）：必须提醒，否则永久静默漏发。
			if strings.Contains(c, "plugins") {
				if _, dup := warned[c]; !dup {
					warned[c] = struct{}{}
					global.GVA_LOG.Warn("菜单 component 疑似插件路径但无法解析，联动会跳过它",
						zap.String("component", c))
				}
			}
			continue
		}
		if _, mapped := pluginAPILinks[name]; mapped {
			continue
		}
		if _, dup := warned[name]; dup {
			continue
		}
		warned[name] = struct{}{}
		global.GVA_LOG.Warn("插件菜单缺少菜单→接口联动映射，开菜单不会自动开通接口",
			zap.String("plugin", name), zap.String("component", c))
		// 映射漂移属于无人值守链路：只写启动日志没人看（product-analysis 曾因此漏网），必须告警。
		go notify.Send(notify.SendInput{
			Title:   "插件缺少菜单→接口联动映射",
			Content: fmt.Sprintf("插件 %s（菜单 component: %s）未在 menu_api_link_map.go 声明，开菜单不会自动开通接口", name, c),
			Level:   notify.LevelWarning, DedupKey: "menu-api-link:unmapped:" + name, DedupWindowSec: 86400,
		})
	}
}
