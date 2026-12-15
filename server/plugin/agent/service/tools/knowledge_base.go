package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	knowledgeService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service"
	knowledgeUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/utils"
)

// sanitizeToolName 清理工具名称，确保符合OpenAI API要求 (^[a-zA-Z0-9_-]+$)
func sanitizeToolName(name string) string {
	// 1. 替换空格为下划线
	name = strings.ReplaceAll(name, " ", "_")

	// 2. 移除所有不符合要求的字符，只保留字母、数字、下划线和连字符
	reg := regexp.MustCompile(`[^a-zA-Z0-9_-]`)
	name = reg.ReplaceAllString(name, "")

	// 3. 确保名称不为空，如果为空则使用默认值
	if name == "" {
		name = "tool"
	}

	// 4. 确保长度不超过64个字符
	if len(name) > 60 { // 留4个字符给后缀
		name = name[:60]
	}

	return name
}

func getKnowledgeBaseTool(kbIDs []uint) tool.InvokableTool {
	return &KnowledgeBaseTool{
		kbIDs: kbIDs,
	}
}

type KnowledgeBaseTool struct {
	// 知识库ID
	kbIDs []uint
}

func (t *KnowledgeBaseTool) Info(ctx context.Context) (*schema.ToolInfo, error) {

	kbs, err := knowledgeService.ServiceGroupApp.KnowledgeBaseService.GetKnowledgeBaseListByIDs(ctx, t.kbIDs) // 使用传入的 ctx
	if err != nil {
		return nil, fmt.Errorf("获取知识库列表失败: %w", err)
	}
	if len(kbs) == 0 {
		return nil, nil // 找不到实体，也认为没有这个工具
	}

	// --- Retriever 初始化完成 ---
	// kb-name 是知识库的名称, 从kbs中获取,拼装成字符串
	kbNames := make([]string, len(kbs))
	for i, kb := range kbs {
		kbNames[i] = kb.Name
	}
	kbName := strings.Join(kbNames, "_")

	// kb-id 是知识库的ID,从kbs中获取,拼装成字符串
	kbIDList := make([]string, len(kbs))
	for i, kb := range kbs {
		kbIDList[i] = strconv.Itoa(int(kb.ID))
	}
	kbID := strings.Join(kbIDList, "_")
	// 知识库描述,是从kbs中获取的 tag,拼装成字符串
	kbTags := make([]string, len(kbs))
	for i, kb := range kbs {
		kbTags[i] = kb.Tags
	}
	// kbTag := strings.Join(kbTags, "_")
	// kbDesc := "知识库工具，该工具每轮对话只允许调用1次" + " 知识库标签: " + kbTag + kbName
	// 定义 ToolInfo (工具的描述信息)
	kbDesc := `
	【知识库查询工具】

	功能：查询"%s"知识库获取信息。

	使用流程：
	1. 调用此工具查询信息
	2. 获取结果后，立即直接回答用户原始问题
	3. 不要说"根据知识库"或类似表述，就像这些信息是你已知的一样
	4. 不要再次调用此工具，一次查询就足够

	输入：精确的查询关键词
	输出：相关文档内容

	注意：使用此工具后必须直接给出答案，不允许进一步查询。
	`

	// 添加调试信息和验证
	originalName := "knowledge_base_" + kbID
	cleanedName := sanitizeToolName(originalName)

	// 验证清理后的名称是否符合要求（使用MCP文件中的函数）
	if !isValidToolName(cleanedName) {
		// 工具名称不符合要求，跳过
		return nil, fmt.Errorf("知识库工具名称不符合要求: %s", cleanedName)
	}

	kbToolInfo := &schema.ToolInfo{
		Name: cleanedName, // 使用清理后的名称
		Desc: fmt.Sprintf(kbDesc, kbName),
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			// 参数名 "query" 必须与 KnowledgeBaseInput 结构体的字段名 (或 json tag) 一致
			"query": {
				Type:     "string",
				Desc:     "用于在知识库中查找的具体问题或搜索关键词。",
				Required: true,
			},
		}),
	}
	return kbToolInfo, nil
}

func (t *KnowledgeBaseTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	// 1. 解析输入参数
	var params struct {
		Query string `json:"query"` // 这里的 "query" 必须和你 Info 中定义的参数名一致
	}
	err := json.Unmarshal([]byte(argumentsInJSON), &params)
	if err != nil {
		return "", fmt.Errorf("解析工具输入参数失败: %w. 输入: %s", err, argumentsInJSON)
	}
	query := params.Query // 获取解析后的查询语句

	kbs, err := knowledgeService.ServiceGroupApp.KnowledgeBaseService.GetKnowledgeBaseListByIDs(ctx, t.kbIDs) // 使用传入的 ctx
	if err != nil {
		return "", fmt.Errorf("获取知识库列表失败: %w", err)
	}
	if len(kbs) == 0 {
		// 注意：绝不能返回空字符串——工具结果会作为 role=tool 消息回灌给模型，
		// 部分 OpenAI 兼容模型(如 DeepSeek)要求 content 非空，空内容会报 400 "missing field content"。
		return "（未配置可用知识库，无法检索）", nil
	}

	// 初始化 VectorStore
	vectorStore, err := knowledgeUtils.GetVectorStore(ctx)
	if err != nil {
		return "", fmt.Errorf("初始化向量存储失败: %w", err)
	}

	// 配置检索参数 (可以考虑从 Agent 配置或默认值读取)
	topK := 3
	scoreThreshold := 0.5

	// 使用 VectorStore 执行检索
	results, err := vectorStore.SearchChunks(ctx, query, t.kbIDs, topK, scoreThreshold)
	if err != nil {
		return "", fmt.Errorf("知识库检索失败: %w", err)
	}

	// 构建结果字符串
	var documentsStr string
	for _, result := range results {
		documentsStr += fmt.Sprintf("内容: %s\n分数: %.4f\n---\n", result.Content, result.Score)
	}

	// 无命中也要返回非空内容：工具结果作为 role=tool 消息回灌模型，空 content 会被 DeepSeek 等拒绝(400)。
	if documentsStr == "" {
		return fmt.Sprintf("未在知识库中检索到与「%s」相关的内容。", query), nil
	}

	return documentsStr, nil
}
