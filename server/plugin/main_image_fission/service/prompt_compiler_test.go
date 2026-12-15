package service

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
)

func TestCompileImagePromptWithoutSpokespersonSnapshot(t *testing.T) {
	pack := RulePack{NegativePrompt: "不要水印。\n  不要模糊。"}
	plan := PlanPayload{
		SceneDesc:   "深绿色石材台面，背景有渐变层次。",
		SubjectDesc: "两支商品前后错落，包装正面完整可见。",
		Composition: "商品偏右，视线从顶部标题落到包装。",
		Atmosphere:  "柔和侧光，清透商业摄影质感。",
		TextBlocks: []PlanTextBlock{
			{Role: "title", Content: "洗走油光", Zone: "顶部"},
			{Role: "subtitle", Content: "清爽不紧绷", Zone: "左上"},
			{Role: "footer", Content: "净含量 100g", Zone: "底部"},
		},
	}
	want := "【素材说明】第1张是用户产品，包装、Logo、颜色、比例保持一致，不重绘包装文字。第2张是参考图，学习它的构图、场景材质、光线和文字层级；不复制它的品牌、产品和人物。\n" +
		"【画面】深绿色石材台面，背景有渐变层次。 两支商品前后错落，包装正面完整可见。 商品偏右，视线从顶部标题落到包装。\n" +
		"【光线质感】柔和侧光，清透商业摄影质感。\n" +
		"【文字】按层级依次排布：标题「洗走油光」（顶部，大字两行以内）；辅助「清爽不紧绷」（左上，小字）；底栏「净含量 100g」（底部）。文字全部放在商品以外的留白区域，不压商品、不贴边、字形清晰。\n" +
		"【要求】1:1 正方形 1024x1024，商品数量与摆位按【画面】；无人物、无手、无签名；无水印、无边框、无 AI 标识；不新增未列出的文字。\n" +
		"【避免】错字乱码、空白文字框、英文占位字、拼图九宫格、模糊畸变、水印边框、参考图的原品牌原文案、改变产品包装与比例"
	got := compileImagePrompt(pack, plan, nil)
	if got != want {
		t.Fatalf("compileImagePrompt() snapshot mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
	assertCompiledPromptContract(t, got)
}

func TestCompileImagePromptWithSpokespersonSnapshot(t *testing.T) {
	pack := RulePack{NegativePrompt: strings.Repeat("不要模糊水印边框", 20)}
	plan := PlanPayload{
		SceneDesc: "绿色棚拍背景。", SubjectDesc: "单支商品居中。", Composition: "左侧保留背景。", Atmosphere: "柔和侧光。",
		TextBlocks: []PlanTextBlock{{Role: "title", Content: "清爽洁面", Zone: "顶部"}},
	}
	layout := decideEndorsementLayout(nil)
	got := compileImagePrompt(pack, plan, &layout)
	for _, want := range []string{
		"预留区",
		"42%",
		"60%",
		"连续背景",
		"【原始素材保护】输出1:1正方形完整主图。禁止生成任何人物、肖像、手、签名、姓名或虚构背书；仅在指定的代言组合区域保留与周围连续一致的场景背景供程序叠加，不改变其它产品、文字、场景和底栏关系。",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("spokesperson prompt missing %q: %s", want, got)
		}
	}
	if utf8.RuneCountInString(compressNegative(pack)) > 80 {
		t.Fatalf("compressNegative() length = %d, want <= 80", utf8.RuneCountInString(compressNegative(pack)))
	}
	assertCompiledPromptContract(t, got)
}

func TestReferencePreambleIsTwoShortSentences(t *testing.T) {
	got := referencePreamble(false)
	want := "第1张是用户产品，包装、Logo、颜色和比例不许改。第2张是参考图，只学习构图、场景材质、光线和文字层级。\n\n"
	if got != want {
		t.Fatalf("referencePreamble(false) = %q, want %q", got, want)
	}
}

func TestPromptVersionIsDirectV211(t *testing.T) {
	if model.PromptVersion != "main-image-fission@direct-v2.1.1" {
		t.Fatalf("PromptVersion = %q", model.PromptVersion)
	}
}

func TestPromptVersionRejectsDirectV210BeforeGeneration(t *testing.T) {
	task := model.Task{RulePack: "buv-xiaolvni", PromptVersion: "main-image-fission@direct-v2.1.0"}
	if err := requireCurrentReferencePlan(&task); err == nil {
		t.Fatal("v2.1.0 task was allowed to generate without re-expanding")
	}
}

func assertCompiledPromptContract(t *testing.T, prompt string) {
	t.Helper()
	length := utf8.RuneCountInString(prompt)
	if length < 250 || length > 600 {
		t.Fatalf("compiled prompt length = %d, want 250-600", length)
	}
	for _, forbidden := range []string{"px", "字号", "【已核算版式】", "【合规禁用】", "【文字避让与完整排版】"} {
		if forbidden != "" && strings.Contains(prompt, forbidden) {
			t.Fatalf("compiled prompt contains forbidden text %q", forbidden)
		}
	}
}
