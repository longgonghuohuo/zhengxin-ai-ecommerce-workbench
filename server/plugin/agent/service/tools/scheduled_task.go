package tools

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// ScheduledTaskParams create_scheduled_task 入参。
type ScheduledTaskParams struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Prompt       string `json:"prompt"`
	ScheduleType string `json:"schedule_type"` // daily / weekly
	Hour         int    `json:"hour"`
	Minute       int    `json:"minute"`
	Weekday      int    `json:"weekday"`
}

// CreateScheduledTaskFunc 由 service 层注入：以当前用户身份落库定时任务，返回给模型的结果描述。
type CreateScheduledTaskFunc func(ctx context.Context, p ScheduledTaskParams) (string, error)

// ScheduledTaskTool 定时任务创建工具(类 Claude 的 Create with Claude)：
// 模型在对话里引导用户敲定 名称/指令/频率 后调用本工具一键创建。
type ScheduledTaskTool struct {
	create CreateScheduledTaskFunc
}

// Info 返回工具信息。
func (t *ScheduledTaskTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "create_scheduled_task",
		Desc: "创建一个定时任务(周期任务)：到点自动让智能体执行指令，结果进入任务专属对话。" +
			"当用户想要「每天/每周定时做某事」(如每日简报、竞品监控、每周复盘)时，先和用户确认好任务名称、执行指令与频率，再调用本工具。" +
			"注意 prompt 必须写成完整、独立、能单独看懂的指令(每次运行都是独立执行)。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"name":        {Type: "string", Desc: "任务名称(简短)", Required: true},
			"description": {Type: "string", Desc: "一句话描述任务用途(显示在详情页标题下)", Required: false},
			"prompt":      {Type: "string", Desc: "每次运行发送给智能体的完整指令", Required: true},
			"schedule_type": {
				Type: "string", Desc: "调度类型：daily=每天 / weekly=每周", Required: true,
				Enum: []string{"daily", "weekly"},
			},
			"hour":    {Type: "integer", Desc: "运行小时(0-23,东八区)", Required: true},
			"minute":  {Type: "integer", Desc: "运行分钟(0-59)", Required: false},
			"weekday": {Type: "integer", Desc: "每周几运行(0=周日..6=周六)，仅 weekly 需要", Required: false},
		}),
	}, nil
}

// InvokableRun 解析参数并创建任务。业务性失败以文本返回，让模型向用户解释/修正后重试。
func (t *ScheduledTaskTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	if t.create == nil {
		return "create_scheduled_task 暂不可用（未正确初始化）。", nil
	}
	var p ScheduledTaskParams
	if err := json.Unmarshal([]byte(params), &p); err != nil {
		return "参数不是合法 JSON，请按 schema 重新调用。", nil
	}
	if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Prompt) == "" {
		return "name 和 prompt 都不能为空。", nil
	}
	res, err := t.create(ctx, p)
	if err != nil {
		return "创建定时任务失败：" + err.Error(), nil
	}
	return res, nil
}

// CreateScheduledTaskTool 构造 create_scheduled_task 工具(创建逻辑由 service 注入)。
func CreateScheduledTaskTool(create CreateScheduledTaskFunc) tool.BaseTool {
	return &ScheduledTaskTool{create: create}
}
