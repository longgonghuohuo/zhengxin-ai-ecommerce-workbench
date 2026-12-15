package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model"
)

func validVisualPlanContent() string {
	return `{"summary":"逐张复刻参考销售逻辑","setStrategy":"先建立认知，再证明使用价值","productFacts":["产品图可见：蓝色商品"],"slots":[
{"slot":1,"referencePosition":1,"visualRole":"双主体对比","salesIntent":"建立商品认知","derivationReason":"直接复刻参考图1","shotType":"全景","cameraAngle":"平视","subjectPlacement":"左右双主体","subjectScale":"占画面七成","composition":"左右并列","scene":"室内木地板","lighting":"柔和自然光","colorPalette":"暖米色与商品蓝","sellingPoint":"商品外观呈现","sellingPointEvidence":"产品图可见：蓝色商品","textLayout":"标题左上，副标题其下","mandatoryElements":["双主体位置","顶部标题区"],"forbiddenElements":["参考商品","虚假价格"],"generationPrompt":"保持双主体构图并替换商品"},
{"slot":2,"referencePosition":2,"visualRole":"功能互动演示","salesIntent":"展示使用方式","derivationReason":"直接复刻参考图2","shotType":"中全景","cameraAngle":"轻微仰拍","subjectPlacement":"主体偏右","subjectScale":"占画面六成","composition":"左文右图","scene":"居家使用场景","lighting":"窗边自然光","colorPalette":"暖白与蓝色","sellingPoint":"商品外观呈现","sellingPointEvidence":"产品图可见：蓝色商品","textLayout":"卖点标题位于左侧","mandatoryElements":["左侧信息区","右侧主体"],"forbiddenElements":["无依据参数","参考品牌"],"generationPrompt":"复刻左文右图的信息层级"},
{"slot":3,"referencePosition":1,"visualRole":"结构对比延展","salesIntent":"强化外观差异","derivationReason":"从参考图1延展对比逻辑","shotType":"中景","cameraAngle":"平视","subjectPlacement":"主体居中","subjectScale":"占画面七成","composition":"中心聚焦","scene":"纯净室内","lighting":"柔光","colorPalette":"暖米色","sellingPoint":"商品外观呈现","sellingPointEvidence":"产品图可见：蓝色商品","textLayout":"顶部标题留白","mandatoryElements":["中心主体","顶部留白"],"forbiddenElements":["虚假材质","价格"],"generationPrompt":"延展参考图1的主体尺度"},
{"slot":4,"referencePosition":2,"visualRole":"使用场景延展","salesIntent":"补充使用体验","derivationReason":"从参考图2延展互动逻辑","shotType":"中景","cameraAngle":"侧前方","subjectPlacement":"主体偏右","subjectScale":"占画面六成","composition":"对角线动势","scene":"真实居家","lighting":"暖光","colorPalette":"暖木色","sellingPoint":"商品外观呈现","sellingPointEvidence":"产品图可见：蓝色商品","textLayout":"左上两级文字区","mandatoryElements":["互动方向","左上文字区"],"forbiddenElements":["不存在的功能","参考人物身份"],"generationPrompt":"延展互动方向与留白"},
{"slot":5,"referencePosition":1,"visualRole":"套图收束画面","salesIntent":"形成最终记忆点","derivationReason":"选择参考图1的强识别构图收束","shotType":"全景","cameraAngle":"俯拍","subjectPlacement":"主体沿对角线","subjectScale":"占画面八成","composition":"对角线构图","scene":"木地板","lighting":"日光","colorPalette":"暖木色与蓝色","sellingPoint":"商品外观呈现","sellingPointEvidence":"产品图可见：蓝色商品","textLayout":"不放无依据文字","mandatoryElements":["对角线主体","大面积场景"],"forbiddenElements":["虚假卖点","参考品牌"],"generationPrompt":"以强识别构图收束套图"}]}`
}

func TestParseVisualPlan(t *testing.T) {
	content := validVisualPlanContent()
	plan, err := parseVisualPlan(content, 2)
	if err != nil {
		t.Fatalf("parseVisualPlan() unexpected error: %v", err)
	}
	if len(plan.Slots) != 5 || plan.Slots[4].Slot != 5 {
		t.Fatalf("parseVisualPlan() slots = %#v", plan.Slots)
	}
}

func TestParseVisualPlanRejectsInvalidReferencePosition(t *testing.T) {
	content := strings.Replace(validVisualPlanContent(), `"slot":1,"referencePosition":1`, `"slot":1,"referencePosition":3`, 1)
	if _, err := parseVisualPlan(content, 2); err == nil {
		t.Fatal("parseVisualPlan() expected invalid reference position error")
	}
}

func TestParseVisualPlanPreservesPlannerReferenceChoiceForDerivedSlots(t *testing.T) {
	content := strings.Replace(validVisualPlanContent(), `"slot":5,"referencePosition":1`, `"slot":5,"referencePosition":2`, 1)
	plan, err := parseVisualPlan(content, 2)
	if err != nil {
		t.Fatalf("parseVisualPlan() unexpected error: %v", err)
	}
	if plan.Slots[4].ReferencePosition != 2 {
		t.Fatalf("slot 5 referencePosition = %d, want planner-selected 2", plan.Slots[4].ReferencePosition)
	}
}

func TestBuildPlanningPromptUsesBenchmarkLogicInsteadOfFixedSceneTemplate(t *testing.T) {
	prompt := buildPlanningPrompt(&model.Task{ProductCount: 1, ReferenceCount: 4}, referenceSpec{
		Position: 1, Width: 800, Height: 800, OutputWidth: 1024, OutputHeight: 1024,
		AspectRatio: "1:1", Orientation: "square",
	})
	for _, forbidden := range []string{
		"核心展示、场景卖点、材质细节、功能互动、生活方式",
		"按上传顺序循环",
		"输出尺寸固定 1024x1536",
	} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("buildPlanningPrompt() still contains fixed template %q", forbidden)
		}
	}
	for _, required := range []string{"销售意图", "拍摄角度", "主体占位", "卖点证据"} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("buildPlanningPrompt() missing benchmark field %q", required)
		}
	}
	if !strings.Contains(prompt, "800x800") || !strings.Contains(prompt, "目标输出 1024x1024") {
		t.Fatalf("buildPlanningPrompt() missing reference dimensions: %s", prompt)
	}
}

func TestApplyReferenceSpecsLocksSlotDimensionsToSelectedBenchmark(t *testing.T) {
	plan, err := parseVisualPlan(validVisualPlanContent(), 2)
	if err != nil {
		t.Fatalf("parseVisualPlan() unexpected error: %v", err)
	}
	plan, err = applyReferenceSpecs(plan, []referenceSpec{
		{Position: 1, Width: 800, Height: 800, OutputWidth: 1024, OutputHeight: 1024, AspectRatio: "1:1", Orientation: "square"},
		{Position: 2, Width: 800, Height: 1200, OutputWidth: 1024, OutputHeight: 1536, AspectRatio: "2:3", Orientation: "portrait"},
	})
	if err != nil {
		t.Fatalf("applyReferenceSpecs() unexpected error: %v", err)
	}
	if plan.Slots[1].OutputWidth != 1024 || plan.Slots[1].OutputHeight != 1536 {
		t.Fatalf("slot 2 output = %dx%d, want 1024x1536", plan.Slots[1].OutputWidth, plan.Slots[1].OutputHeight)
	}
	if plan.Slots[4].ReferencePosition != 1 || plan.Slots[4].ReferenceAspectRatio != "1:1" {
		t.Fatalf("slot 5 benchmark mapping changed: %#v", plan.Slots[4])
	}
}

func TestBuildGenerationPromptLocksRatioAndEvidence(t *testing.T) {
	plan, err := parseVisualPlan(validVisualPlanContent(), 2)
	if err != nil {
		t.Fatalf("parseVisualPlan() unexpected error: %v", err)
	}
	plan, err = applyReferenceSpecs(plan, []referenceSpec{
		{Position: 1, Width: 800, Height: 800, OutputWidth: 1024, OutputHeight: 1024, AspectRatio: "1:1", Orientation: "square"},
		{Position: 2, Width: 800, Height: 1200, OutputWidth: 1024, OutputHeight: 1536, AspectRatio: "2:3", Orientation: "portrait"},
	})
	if err != nil {
		t.Fatalf("applyReferenceSpecs() unexpected error: %v", err)
	}
	prompt := buildGenerationPrompt(model.Task{ProductCount: 1}, plan.Slots[0])
	for _, required := range []string{"参考图原始 800x800", "比例 1:1", "目标输出 1024x1024", "画布锁定", "卖点证据", "不得虚构价格"} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("buildGenerationPrompt() missing %q", required)
		}
	}
}

func TestValidateVisualPlanEvidenceRejectsUnsupportedClaims(t *testing.T) {
	plan, err := parseVisualPlan(validVisualPlanContent(), 2)
	if err != nil {
		t.Fatalf("parseVisualPlan() unexpected error: %v", err)
	}
	if err := validateVisualPlanEvidence(&model.Task{}, plan); err != nil {
		t.Fatalf("validateVisualPlanEvidence() rejected image-visible evidence: %v", err)
	}

	plan.Slots[0].SellingPointEvidence = "用户提供：活动价 299 元"
	if err := validateVisualPlanEvidence(&model.Task{}, plan); err == nil {
		t.Fatal("validateVisualPlanEvidence() accepted user evidence with empty product description")
	}

	plan.Slots[0].SellingPointEvidence = "产品图可见：蓝色商品"
	plan.Slots[0].SellingPoint = "活动价 299 元"
	if err := validateVisualPlanEvidence(&model.Task{}, plan); err == nil {
		t.Fatal("validateVisualPlanEvidence() accepted unsupported commercial claim")
	}
}
