package initialize

import (
	"context"
	"fmt"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// Casbin 给超级管理员角色(888)授权 task_monitor 全部接口。
//
// RegisterApis 只写 sys_apis 不发 casbin 授权，必须在此手动补，否则 888 访问 403。
func Casbin(_ context.Context) {
	paths := []struct {
		Path   string
		Method string
	}{
		{"/taskMonitor/getQueueOverview", "GET"},
		{"/taskMonitor/listTasks", "GET"},
		{"/taskMonitor/getTaskDetail", "GET"},
		{"/taskMonitor/listTaskTypes", "GET"},
		{"/taskMonitor/listServers", "GET"},
		{"/taskMonitor/runTask", "POST"},
		{"/taskMonitor/deleteTask", "POST"},
		{"/taskMonitor/archiveTask", "POST"},
		{"/taskMonitor/cancelTask", "POST"},
		{"/taskMonitor/batchTaskAction", "POST"},
		{"/taskMonitor/pauseQueue", "POST"},
		{"/taskMonitor/unpauseQueue", "POST"},
		{"/taskMonitor/enqueueNow", "POST"},
		{"/taskMonitor/listScheduledTasks", "GET"},
		{"/taskMonitor/listSchedulerEntries", "GET"},
		{"/taskMonitor/createScheduledTask", "POST"},
		{"/taskMonitor/updateScheduledTask", "POST"},
		{"/taskMonitor/deleteScheduledTask", "POST"},
		{"/taskMonitor/toggleScheduledTask", "POST"},
		{"/taskMonitor/clearTaskError", "POST"},
		{"/taskMonitor/getAlertConfig", "GET"},
		{"/taskMonitor/listNotificationChannels", "GET"},
		{"/taskMonitor/updateAlertConfig", "POST"},
	}

	entities := make([]adapter.CasbinRule, 0, len(paths))
	for _, p := range paths {
		entities = append(entities, adapter.CasbinRule{Ptype: "p", V0: "888", V1: p.Path, V2: p.Method})
	}
	RegisterCasbinRules(entities...)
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
		global.GVA_DB.Where(query, values...).Find(&existingRules)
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
			fmt.Printf("Error registering task_monitor Casbin rules: %v\n", err)
		} else {
			fmt.Printf("Successfully registered %d task_monitor Casbin rules\n", len(needRegister))
		}
	}
}
