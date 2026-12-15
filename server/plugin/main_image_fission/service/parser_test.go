package service

import (
	"strings"
	"testing"
)

func TestParseAnalysisPayloadAcceptsJSONFence(t *testing.T) {
	raw := "```json\n" + validAnalysisJSON() + "\n```"
	result, err := parseAnalysisPayload(raw)
	if err != nil {
		t.Fatalf("parseAnalysisPayload() error = %v", err)
	}
	if result.Formula != "场景×人群×需求" || result.PainPoint != "鼻头冒油" {
		t.Fatalf("unexpected analysis: %#v", result)
	}
}

func TestParseAnalysisPayloadRejectsUnknownFieldAndMultipleObjects(t *testing.T) {
	unknown := strings.TrimSuffix(validAnalysisJSON(), "}") + `,"secret":"x"}`
	if _, err := parseAnalysisPayload(unknown); err == nil {
		t.Fatal("expected unknown field error")
	}
	if _, err := parseAnalysisPayload(validAnalysisJSON() + validAnalysisJSON()); err == nil {
		t.Fatal("expected multiple object error")
	}
}

func TestParsePlansPayloadRequiresRequestedCountAndPositions(t *testing.T) {
	raw := `[{"index":1,"new_formula":"新场景×人群×需求","title":"户外补水","inherited":"居中构图","changed":"露营场景","targets_weakness":"缺少使用想象","scene_desc":"露营地的木质桌面","subject_desc":"红色杯子居中摆放","atmosphere":"清透日光","composition":"视线落在杯身","text_blocks":[{"role":"title","content":"随时补水","zone":"顶部"}]}]`
	if _, err := parsePlansPayload(raw, 2); err == nil {
		t.Fatal("expected count mismatch")
	}
	plans, err := parsePlansPayload(raw, 1)
	if err != nil {
		t.Fatalf("parsePlansPayload() error = %v", err)
	}
	if plans[0].Index != 1 || len(plans[0].TextBlocks) != 1 || plans[0].TextBlocks[0].Content != "随时补水" {
		t.Fatalf("unexpected plans: %#v", plans)
	}
}

func TestParsePlansPayloadValidatesTextBlocks(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "unknown role", body: `[{"index":1,"new_formula":"S1×P1×N1","title":"x","scene_desc":"x","subject_desc":"x","atmosphere":"x","composition":"x","text_blocks":[{"role":"price","content":"九块九","zone":"底部"}]}]`},
		{name: "missing title", body: `[{"index":1,"new_formula":"S1×P1×N1","title":"x","scene_desc":"x","subject_desc":"x","atmosphere":"x","composition":"x","text_blocks":[{"role":"benefit","content":"清爽不紧绷","zone":"底部"}]}]`},
		{name: "empty content", body: `[{"index":1,"new_formula":"S1×P1×N1","title":"x","scene_desc":"x","subject_desc":"x","atmosphere":"x","composition":"x","text_blocks":[{"role":"title","content":"  ","zone":"顶部"}]}]`},
		{name: "empty zone", body: `[{"index":1,"new_formula":"S1×P1×N1","title":"x","scene_desc":"x","subject_desc":"x","atmosphere":"x","composition":"x","text_blocks":[{"role":"title","content":"清爽洁面","zone":"  "}]}]`},
		{name: "newline content", body: `[{"index":1,"new_formula":"S1×P1×N1","title":"x","scene_desc":"x","subject_desc":"x","atmosphere":"x","composition":"x","text_blocks":[{"role":"title","content":"清爽\n不紧绷","zone":"顶部"}]}]`},
		{name: "quoted content", body: `[{"index":1,"new_formula":"S1×P1×N1","title":"x","scene_desc":"x","subject_desc":"x","atmosphere":"x","composition":"x","text_blocks":[{"role":"title","content":"「清爽」","zone":"顶部"}]}]`},
		{name: "too many blocks", body: `[{"index":1,"new_formula":"S1×P1×N1","title":"x","scene_desc":"x","subject_desc":"x","atmosphere":"x","composition":"x","text_blocks":[{"role":"title","content":"1","zone":"顶部"},{"role":"brand","content":"2","zone":"顶部"},{"role":"subtitle","content":"3","zone":"顶部"},{"role":"benefit","content":"4","zone":"顶部"},{"role":"badge","content":"5","zone":"顶部"},{"role":"benefit","content":"6","zone":"顶部"},{"role":"subtitle","content":"7","zone":"顶部"},{"role":"brand","content":"8","zone":"顶部"},{"role":"footer","content":"9","zone":"底部"}]}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parsePlansPayload(tt.body, 1); err == nil {
				t.Fatal("parsePlansPayload() expected error")
			}
		})
	}
}

func TestTextOverlayFromBlocksUsesReadableRoleLabels(t *testing.T) {
	blocks := []PlanTextBlock{
		{Role: "brand", Content: "小绿瓶", Zone: "左上"},
		{Role: "title", Content: "洗走油光", Zone: "顶部"},
		{Role: "subtitle", Content: "清爽不紧绷", Zone: "中部"},
		{Role: "benefit", Content: "净澈毛孔", Zone: "底部左"},
		{Role: "footer", Content: "净含量 100g", Zone: "底部"},
		{Role: "badge", Content: "每日洁面", Zone: "右上"},
	}
	want := "品牌：小绿瓶 | 标题：洗走油光 | 辅助：清爽不紧绷 | 卖点：净澈毛孔 | 底栏：净含量 100g | 标签：每日洁面"
	if got := textOverlayFromBlocks(blocks); got != want {
		t.Fatalf("textOverlayFromBlocks() = %q, want %q", got, want)
	}
}

func validAnalysisJSON() string {
	return `{"overall":"信息清楚","framework_type":"单品居中","layout":"杯子居中","audience":"办公人群","pain_point":"鼻头冒油","text_blocks":[{"position":"顶部","content":"控油","role":"钩注意","style":"大字"}],"selling_point_style":"痛点先行","scene":{"form_code":"S1","form_name":"使用场景","form_detail":"桌面","method_code":"ST1","method_name":"色调","method_detail":"暖色","evidence":"木桌","why_works":"生活化"},"people":{"form_code":"P3","form_name":"人群缺席","form_detail":"办公人群","method_code":"PT4","method_name":"道具","method_detail":"电脑","evidence":"办公元素","why_works":"明确"},"need":{"form_code":"N5","form_name":"场景暗示","form_detail":"补水","method_code":"NT7","method_name":"信息分层","method_detail":"杯子居中","evidence":"杯子","why_works":"刚需"},"formula":"场景×人群×需求","key_success":"主体突出","weak_point":"理性说服","category_guess":"水杯","transferable":["文字层级"],"non_transferable":["原品牌"]}`
}
