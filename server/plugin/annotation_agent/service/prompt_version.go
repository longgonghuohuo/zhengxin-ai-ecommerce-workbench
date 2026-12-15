package service

import "fmt"

import annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"

// PromptVersionContentEditable reports whether a prompt version can still be edited.
func PromptVersionContentEditable(status string) bool {
	return status == annotationModel.PromptVersionStatusDraft
}

// NextPromptVersionStatus validates a version action and returns the next status.
func NextPromptVersionStatus(currentStatus, action string) (string, error) {
	transitions := map[string]map[string]string{
		annotationModel.PromptVersionStatusDraft: {
			annotationModel.PromptVersionActionStartGray: annotationModel.PromptVersionStatusGray,
			annotationModel.PromptVersionActionRetire:    annotationModel.PromptVersionStatusRetired,
		},
		annotationModel.PromptVersionStatusGray: {
			annotationModel.PromptVersionActionPublish:  annotationModel.PromptVersionStatusStable,
			annotationModel.PromptVersionActionStopGray: annotationModel.PromptVersionStatusRetired,
		},
		annotationModel.PromptVersionStatusRetired: {
			annotationModel.PromptVersionActionRollback: annotationModel.PromptVersionStatusStable,
		},
	}

	actions, ok := transitions[currentStatus]
	if !ok {
		return "", fmt.Errorf("未知提示词版本状态: %s", currentStatus)
	}
	next, ok := actions[action]
	if !ok {
		return "", fmt.Errorf("提示词版本不能从 %s 执行 %s", currentStatus, action)
	}
	return next, nil
}
