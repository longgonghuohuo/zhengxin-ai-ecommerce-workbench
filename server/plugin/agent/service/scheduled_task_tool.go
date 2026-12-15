package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
)

// buildScheduledTaskTool 构造会话感知的 create_scheduled_task 工具：
// 以当前登录用户为任务创建者，执行 agent 默认绑定当前会话的 agent
// (AI 引导式创建的入口是默认助手对话，因此新任务默认由默认助手执行)。
func buildScheduledTaskTool(uid, tenantID, orgID uint, agentUUID string) tool.BaseTool {
	return tools.CreateScheduledTaskTool(func(ctx context.Context, p tools.ScheduledTaskParams) (string, error) {
		au, err := uuid.Parse(strings.TrimSpace(agentUUID))
		if err != nil {
			return "", errors.New("当前会话未绑定智能体，无法创建定时任务")
		}
		task, err := Service.ScheduledTask.CreateForUser(
			ctx, uid, tenantID, orgID, au,
			p.Name, p.Description, p.Prompt,
			p.ScheduleType, p.Hour, p.Minute, p.Weekday,
		)
		if err != nil {
			return "", err
		}
		when := fmt.Sprintf("每天 %02d:%02d", task.Hour, task.Minute)
		if task.ScheduleType == "weekly" {
			weekdays := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
			when = fmt.Sprintf("每%s %02d:%02d", weekdays[task.Weekday], task.Hour, task.Minute)
		}
		return fmt.Sprintf(
			"定时任务「%s」创建成功(ID=%d)，%s自动运行，产出会保存到工作文件夹 %s。"+
				"告诉用户：可在侧栏「定时任务」页查看详情、立即运行或修改。",
			task.Name, task.ID, when, task.WorkDir), nil
	})
}
