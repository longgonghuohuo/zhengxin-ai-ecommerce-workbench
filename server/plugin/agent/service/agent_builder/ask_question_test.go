package agent_builder

import (
	"encoding/json"
	"testing"
)

// ask_question 参数 → question 组件 JSON：形状必须与 render_ui question 一致(前端零改动复用面板)。
func TestBuildQuestionUIFromAskArgs(t *testing.T) {
	// 单选
	out := buildQuestionUIFromAskArgs(`{"question":"想主打哪类人群？","options":["宝妈","学生党","上班族"]}`)
	var node map[string]any
	if err := json.Unmarshal([]byte(out), &node); err != nil {
		t.Fatalf("输出不是合法JSON: %v\n%s", err, out)
	}
	if node["type"] != "question" {
		t.Fatalf("type 应为 question: %v", node["type"])
	}
	if node["question"] != "想主打哪类人群？" {
		t.Fatalf("question 丢失: %v", node["question"])
	}
	if opts, ok := node["options"].([]any); !ok || len(opts) != 3 {
		t.Fatalf("options 应有3项: %v", node["options"])
	}
	if _, has := node["multiple"]; has {
		t.Fatalf("单选不应带 multiple 字段: %v", node["multiple"])
	}

	// 多选
	out2 := buildQuestionUIFromAskArgs(`{"question":"选哪些渠道？","options":["渠道A","渠道B"],"multiple":true}`)
	var node2 map[string]any
	_ = json.Unmarshal([]byte(out2), &node2)
	if node2["multiple"] != true {
		t.Fatalf("多选应带 multiple=true: %v", node2["multiple"])
	}

	// 填空(无选项)
	out3 := buildQuestionUIFromAskArgs(`{"question":"你的品牌名是？"}`)
	var node3 map[string]any
	_ = json.Unmarshal([]byte(out3), &node3)
	if node3["question"] != "你的品牌名是？" {
		t.Fatalf("填空题 question 丢失: %v", node3)
	}
	if _, has := node3["options"]; has {
		t.Fatalf("填空题不应带 options: %v", node3["options"])
	}

	// 空 question → 跳过
	if s := buildQuestionUIFromAskArgs(`{"question":"  "}`); s != "" {
		t.Fatalf("空 question 应返回空串: %q", s)
	}
	// 截断的 JSON → 修复后仍可用
	if s := buildQuestionUIFromAskArgs(`{"question":"想主打哪类人群？","options":["宝妈","学`); s == "" {
		t.Fatal("截断参数应能修复出 question")
	}
}
