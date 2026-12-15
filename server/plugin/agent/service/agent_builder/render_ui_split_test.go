package agent_builder

import (
	"encoding/json"
	"strings"
	"testing"
)

// 模型把 question 嵌进 card.children 的真实形状：应摘出 question、剩余树保留其他内容。
func TestSplitRenderUIArguments_NestedQuestion(t *testing.T) {
	args := `{"ui":{"type":"card","title":"产品开发全流程指南","children":[` +
		`{"type":"text","variant":"title","text":"第一阶段"},` +
		`{"type":"question","question":"你目前想开发哪类产品？","options":["实体产品","虚拟产品"]}]}}`

	tree, questions, rootIsQuestion, title := SplitRenderUIArguments(args)
	if rootIsQuestion {
		t.Fatal("根不是 question，不应判为 rootIsQuestion")
	}
	if len(questions) != 1 {
		t.Fatalf("应摘出 1 个 question，得到 %d", len(questions))
	}
	if !strings.Contains(string(questions[0]), "你目前想开发哪类产品") {
		t.Fatalf("question 内容不对: %s", questions[0])
	}
	if strings.Contains(string(tree), "question\"") && strings.Contains(string(tree), "options") {
		t.Fatalf("剩余树不应再含 question 节点: %s", tree)
	}
	var node map[string]any
	if err := json.Unmarshal(tree, &node); err != nil {
		t.Fatalf("剩余树不是合法JSON: %v", err)
	}
	if children, _ := node["children"].([]any); len(children) != 1 {
		t.Fatalf("剩余树应只剩 1 个子节点，得到 %d", len(children))
	}
	if title != "产品开发全流程指南" {
		t.Fatalf("title 不对: %s", title)
	}
	if IsEmptyUITree(tree) {
		t.Fatal("剩余树有内容，不应判空")
	}
}

// 整棵树就是 question：走提问面板通道。
func TestSplitRenderUIArguments_RootQuestion(t *testing.T) {
	args := `{"ui":{"type":"question","question":"想主打哪类人群？","options":["宝妈","学生党"]}}`
	_, questions, rootIsQuestion, _ := SplitRenderUIArguments(args)
	if !rootIsQuestion {
		t.Fatal("根是 question 应判为 rootIsQuestion")
	}
	if len(questions) != 0 {
		t.Fatal("rootIsQuestion 时不应再摘 questions")
	}
}

// 只有 question 的 card：摘除后树为空，不建造物。
func TestSplitRenderUIArguments_OnlyQuestionInCard(t *testing.T) {
	args := `{"ui":{"type":"card","children":[{"type":"question","question":"选一个？","options":["A","B"]}]}}`
	tree, questions, rootIsQuestion, _ := SplitRenderUIArguments(args)
	if rootIsQuestion || len(questions) != 1 {
		t.Fatalf("应摘出 1 个 question, rootIsQuestion=%v n=%d", rootIsQuestion, len(questions))
	}
	if !IsEmptyUITree(tree) {
		t.Fatalf("摘空后的树应判空: %s", tree)
	}
}
