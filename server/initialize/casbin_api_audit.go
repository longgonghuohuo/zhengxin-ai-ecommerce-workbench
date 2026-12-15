package initialize

import (
	"strings"

	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	systemReq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"go.uber.org/zap"
)

// warnUnregisteredCasbinAPIs 自检「路由确实在跑 + casbin 已授权 + sys_apis 却没登记」的接口。
//
// 这类接口在「角色权限」页看不见，管理员保存一次角色权限就会被 UpdateCasbin 的清空重建抹掉，
// 事后表现为某功能突然对部分角色 403（2026-08-18 聊天附件上传、组织工具开关都是这么挂的）。
// 只告警不改数据：修法是去对应插件的 initialize/api.go 补一行登记。
//
// 必须在全部路由注册完（global.GVA_ROUTERS 已赋值）之后调用。
func warnUnregisteredCasbinAPIs() {
	if global.GVA_DB == nil || len(global.GVA_ROUTERS) == 0 {
		return
	}

	// 只有真实注册过的路由才值得告警，避免把历史遗留的僵尸规则也报出来
	prefix := strings.TrimSuffix(global.GVA_CONFIG.System.RouterPrefix, "/")
	live := make(map[string]struct{}, len(global.GVA_ROUTERS))
	for _, r := range global.GVA_ROUTERS {
		live[r.Method+" "+strings.TrimPrefix(r.Path, prefix)] = struct{}{}
	}

	// DefaultCasbin 里的基础接口（含走公开路由组的 /base/login）本就不全在 sys_apis 里，跳过
	skip := make(map[string]struct{})
	for _, v := range systemReq.DefaultCasbin() {
		skip[v.Method+" "+v.Path] = struct{}{}
	}

	var apis []system.SysApi
	if err := global.GVA_DB.Find(&apis).Error; err != nil {
		zap.L().Warn("接口登记自检失败：读取 sys_apis 出错", zap.Error(err))
		return
	}
	for _, a := range apis {
		skip[a.Method+" "+a.Path] = struct{}{}
	}

	var rules []gormadapter.CasbinRule
	if err := global.GVA_DB.Model(&gormadapter.CasbinRule{}).Where("ptype = ?", "p").Find(&rules).Error; err != nil {
		zap.L().Warn("接口登记自检失败：读取 casbin 规则出错", zap.Error(err))
		return
	}

	missing := make([]string, 0)
	for _, r := range rules {
		key := r.V2 + " " + r.V1
		if _, ok := skip[key]; ok {
			continue
		}
		if _, ok := live[key]; !ok {
			continue
		}
		skip[key] = struct{}{} // 顺带去重
		missing = append(missing, key)
	}
	if len(missing) > 0 {
		zap.L().Warn("以下接口有 casbin 授权但未登记进 sys_apis，管理员保存角色权限后会丢失授权，请在对应插件的 initialize/api.go 补登记",
			zap.Strings("apis", missing))
	}
}
