package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
)

// 角色决定顺序：无论调用方按什么顺序传槽，imageUrls 与【图片角色】编号都必须按 canonicalRoleOrder 排列。
func TestAssembleMaterialsOrdersByRoleNotInputOrder(t *testing.T) {
	svc := &PromptTemplateService{}
	block, urls, err := svc.AssembleMaterials([]request.MaterialSlot{
		{Role: "logo", Urls: []string{"https://x/logo.png"}},
		{Role: "product", Urls: []string{"https://x/p1.png", "https://x/p2.png"}},
		{Role: "reference", Urls: []string{"https://x/ref.png"}},
	}, 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"https://x/p1.png", "https://x/p2.png", "https://x/ref.png", "https://x/logo.png"}
	if len(urls) != len(want) {
		t.Fatalf("urls length = %d, want %d (%v)", len(urls), len(want), urls)
	}
	for i := range want {
		if urls[i] != want[i] {
			t.Errorf("urls[%d] = %s, want %s", i, urls[i], want[i])
		}
	}

	// 编号必须与 urls 下标一一对应
	if !strings.Contains(block, "图1：商品素材图") {
		t.Errorf("图1 应为商品素材，实际角色块:\n%s", block)
	}
	if !strings.Contains(block, "图3：参考版式图") {
		t.Errorf("图3 应为参考版式图，实际角色块:\n%s", block)
	}
	if !strings.Contains(block, "图4：品牌 logo 图") {
		t.Errorf("图4 应为品牌 logo，实际角色块:\n%s", block)
	}
}

func TestAssembleMaterialsRejectsUnknownRole(t *testing.T) {
	svc := &PromptTemplateService{}
	if _, _, err := svc.AssembleMaterials([]request.MaterialSlot{
		{Role: "背景图", Urls: []string{"https://x/a.png"}},
	}, 0, 0); err == nil {
		t.Fatal("未知角色应当报错，避免静默丢素材")
	}
}

func TestAssembleMaterialsEmptyReturnsNoBlock(t *testing.T) {
	svc := &PromptTemplateService{}
	block, urls, err := svc.AssembleMaterials(nil, 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if block != "" || len(urls) != 0 {
		t.Fatalf("无素材时不应产出角色块，got block=%q urls=%v", block, urls)
	}
}

func TestFillPlaceholdersReplacesAndDropsEmptyDirectives(t *testing.T) {
	content := strings.Join([]string{
		"产品信息：{{产品信息}}",
		"目标人群或平台：{{目标人群或平台}}",
		"画面比例：{{画面比例}}",
	}, "\n")

	got := FillPlaceholders(content, map[string]string{
		"产品信息": "便携榨汁杯 300ml",
		"画面比例": "3:4",
	})

	if !strings.Contains(got, "产品信息：便携榨汁杯 300ml") {
		t.Errorf("占位符未替换: %q", got)
	}
	if !strings.Contains(got, "画面比例：3:4") {
		t.Errorf("占位符未替换: %q", got)
	}
	// 没给值的那行会退化成半截指令「目标人群或平台：」，必须丢掉而不是喂给模型
	if strings.Contains(got, "目标人群或平台") {
		t.Errorf("空占位行应被丢弃: %q", got)
	}
}

func TestFillPlaceholdersToleratesSpacingInsideBraces(t *testing.T) {
	got := FillPlaceholders("语言：{{ 文案语言 }}", map[string]string{"文案语言": "英文"})
	if got != "语言：英文" {
		t.Errorf("got %q, want %q", got, "语言：英文")
	}
}

// 策划结果解析必须显式失败，绝不静默降级成占位文案 —— 否则用户会拿到一屏「通用结构」还以为成功了。
func TestParsePlanningItemsFailsLoudlyOnTruncatedJSON(t *testing.T) {
	if _, err := parsePlanningItems(`[{"title":"方案一","content":"产品居中`); err == nil {
		t.Fatal("截断的 JSON 必须报错，不能静默返回空方案")
	}
}

func TestParsePlanningItemsStripsCodeFenceAndFillsTitle(t *testing.T) {
	items, err := parsePlanningItems("```json\n[{\"title\":\"\",\"content\":\"产品居中特写\"}]\n```")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].Title != "方案 1" {
		t.Errorf("空标题应补默认值，got %q", items[0].Title)
	}
	if items[0].Content != "产品居中特写" {
		t.Errorf("content = %q", items[0].Content)
	}
}

func TestParsePlanningItemsDropsItemsWithoutContent(t *testing.T) {
	if _, err := parsePlanningItems(`[{"title":"只有标题","content":"  "}]`); err == nil {
		t.Fatal("没有可执行正文时必须报错")
	}
}
