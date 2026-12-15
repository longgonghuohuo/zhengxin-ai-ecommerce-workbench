package service

import (
	"testing"

	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
)

func TestPromptVersionContentEditableOnlyForDraft(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status string
		want   bool
	}{
		{status: annotationModel.PromptVersionStatusDraft, want: true},
		{status: annotationModel.PromptVersionStatusGray, want: false},
		{status: annotationModel.PromptVersionStatusStable, want: false},
		{status: annotationModel.PromptVersionStatusRetired, want: false},
	}

	for _, test := range tests {
		if got := PromptVersionContentEditable(test.status); got != test.want {
			t.Fatalf("PromptVersionContentEditable(%q) = %v, want %v", test.status, got, test.want)
		}
	}
}

func TestNextPromptVersionStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		current string
		action  string
		want    string
	}{
		{name: "draft starts gray", current: annotationModel.PromptVersionStatusDraft, action: annotationModel.PromptVersionActionStartGray, want: annotationModel.PromptVersionStatusGray},
		{name: "draft retires", current: annotationModel.PromptVersionStatusDraft, action: annotationModel.PromptVersionActionRetire, want: annotationModel.PromptVersionStatusRetired},
		{name: "gray publishes", current: annotationModel.PromptVersionStatusGray, action: annotationModel.PromptVersionActionPublish, want: annotationModel.PromptVersionStatusStable},
		{name: "gray stops", current: annotationModel.PromptVersionStatusGray, action: annotationModel.PromptVersionActionStopGray, want: annotationModel.PromptVersionStatusRetired},
		{name: "retired rolls back", current: annotationModel.PromptVersionStatusRetired, action: annotationModel.PromptVersionActionRollback, want: annotationModel.PromptVersionStatusStable},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := NextPromptVersionStatus(test.current, test.action)
			if err != nil {
				t.Fatalf("NextPromptVersionStatus() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("NextPromptVersionStatus() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNextPromptVersionStatusRejectsInvalidTransition(t *testing.T) {
	t.Parallel()

	if _, err := NextPromptVersionStatus(annotationModel.PromptVersionStatusStable, annotationModel.PromptVersionActionPublish); err == nil {
		t.Fatal("publishing an already stable version should fail")
	}
	if _, err := NextPromptVersionStatus(annotationModel.PromptVersionStatusGray, annotationModel.PromptVersionActionRollback); err == nil {
		t.Fatal("rolling back a gray version should fail")
	}
	if _, err := NextPromptVersionStatus(annotationModel.PromptVersionStatusStable, annotationModel.PromptVersionActionRetire); err == nil {
		t.Fatal("retiring the active stable version should fail")
	}
}
