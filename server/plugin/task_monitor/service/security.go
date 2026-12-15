package service

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/constant"

const redactedTaskDiagnostic = "[REDACTED: non-replayable task]"

// genericTaskActionAllowed is fail-closed. Only handlers explicitly registered as safe for
// scheduling may be manually enqueued or replayed by the generic task-monitor surface.
// Paid/media handlers must use their owning service's idempotency and billing ledger instead.
func genericTaskActionAllowed(taskType string) bool {
	meta, ok := constant.TaskTypeRegistry[taskType]
	return ok && meta.Schedulable
}

func taskDiagnostic(value, taskType string) string {
	if !genericTaskActionAllowed(taskType) && value != "" {
		return redactedTaskDiagnostic
	}
	return value
}
