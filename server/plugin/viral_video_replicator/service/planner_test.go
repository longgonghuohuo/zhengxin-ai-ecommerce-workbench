package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model/request"
)

func TestBuildPlanSceneReplacementForCourseSample(t *testing.T) {
	plan := buildPlan(modelRequest.CreateTaskRequest{
		ReplacementType: model.ReplacementScene,
		SourceDuration:  15.12,
		SourceWidth:     720,
		SourceHeight:    1280,
		ReferenceImageURLs: []string{
			"https://example.com/snow-scene.png",
		},
		Resolution: "720p",
		Brief:      "场景换成雪山地毯与滑雪板，保留原镜头动作",
	})

	if plan.GoNoGo != "go" || plan.Output.Duration != 15 {
		t.Fatalf("unexpected plan gate/output: %#v", plan)
	}
	if plan.Output.Ratio != "9:16" || plan.Output.Orientation != "portrait" {
		t.Fatalf("unexpected output geometry: %#v", plan.Output)
	}
	if plan.Score != 92 {
		t.Fatalf("15.12 second normalization should produce score 92, got %d", plan.Score)
	}
	if !strings.Contains(plan.Prompt, "唯一主替换") || !strings.Contains(plan.Prompt, "环境与背景场景") {
		t.Fatalf("scene prompt did not preserve one-replacement rule: %s", plan.Prompt)
	}
	if len(plan.Stages) != 7 || plan.Stages[3].Status != "waiting" {
		t.Fatalf("unexpected visual stages: %#v", plan.Stages)
	}
}

func TestBuildPromptKeepsReplacementTypesExclusive(t *testing.T) {
	tests := []struct {
		kind string
		want string
	}{
		{model.ReplacementProduct, "商品"},
		{model.ReplacementSubject, "人物或动物主体"},
		{model.ReplacementScene, "环境与背景场景"},
	}
	for _, test := range tests {
		t.Run(test.kind, func(t *testing.T) {
			prompt := buildPrompt(test.kind, "保持节奏")
			if !strings.Contains(prompt, test.want) || !strings.Contains(prompt, "补充要求：保持节奏") {
				t.Fatalf("unexpected prompt: %s", prompt)
			}
		})
	}
}
