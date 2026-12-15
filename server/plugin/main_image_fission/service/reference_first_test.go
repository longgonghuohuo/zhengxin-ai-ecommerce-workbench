package service

import (
	"strings"
	"testing"
)

func TestReferenceNaturalSceneReachesCompiledPrompt(t *testing.T) {
	pack, _ := getRulePack("buv-xiaolvni")
	plan := PlanPayload{
		SceneDesc:   "参考图的真实场景：植物、苔藓、木纹承托和柔和光斑，保持前后景纵深。",
		SubjectDesc: "三支商品高低错落。", Composition: "右侧三支商品，左上两行标题，底部无信息条。", Atmosphere: "柔和侧光。",
		TextBlocks: []PlanTextBlock{{Role: "title", Content: "控油净毛孔", Zone: "左上"}},
	}
	layout := decideEndorsementLayout(nil)
	prompt := compileImagePrompt(*pack, plan, &layout)
	for _, want := range []string{"植物、苔藓、木纹", "三支商品高低错落", "右侧三支商品", "左上两行标题", "底部无信息条", "控油净毛孔", "【原始素材保护】"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("compiled prompt discarded %q: %s", want, prompt)
		}
	}
}
