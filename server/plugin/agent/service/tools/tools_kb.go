package tools

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	knowledgeService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service" // 知识库服务
	knowledgeUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/utils"
)

// retrieveKnowledge 是执行知识库检索的核心逻辑函数
// 它接收具体的输入类型，返回具体的输出类型
func retrieveKnowledge(ctx context.Context, vectorStore *knowledgeUtils.VectorStore, kbIDs []uint, query string, topK int, threshold float64) (documentsStr string, err error) {
	if query == "" {
		return "", fmt.Errorf("输入参数 'query' 不能为空")
	}

	// 使用 VectorStore 执行检索
	results, err := vectorStore.SearchChunks(ctx, query, kbIDs, topK, threshold)
	if err != nil {
		return "", fmt.Errorf("知识库检索失败: %w", err)
	}

	// 构建更加结构化的输出，引导模型进行总结
	documentsStr = "【知识库检索结果】\n以下是单次查询的全部结果，请基于这些信息直接回答，不要再次查询：\n\n"

	// 添加检索到的文档内容，并标记每个文档的边界
	for i, result := range results {
		documentsStr += fmt.Sprintf("文档[%d]开始\n---\n%s\n---\n文档[%d]结束\n\n", i+1, result.Content, i+1)
	}

	documentsStr += "\n【行动计划】\n"
	documentsStr += "1. 分析上述检索到的信息\n"
	documentsStr += "2. 确定哪些信息可以回答用户问题\n"
	documentsStr += "3. 直接回答用户问题，不要提及知识库\n"
	documentsStr += "4. 如果信息不足，给出基于现有信息的最佳回答\n"
	documentsStr += "\n开始执行第3步：直接回答用户问题...\n"

	return documentsStr, nil
}

// createKnowledgeBaseTool 负责创建知识库工具实例
func CreateKnowledgeBaseTool(ctx context.Context, kbIDs []uint) (tool.BaseTool, error) {
	// --- 初始化 VectorStore ---
	vectorStore, err := knowledgeUtils.GetVectorStore(ctx)
	if err != nil {
		return nil, fmt.Errorf("初始化向量存储失败: %w", err)
	}

	kbs, err := knowledgeService.ServiceGroupApp.KnowledgeBaseService.GetKnowledgeBaseListByIDs(ctx, kbIDs) // 使用传入的 ctx
	if err != nil {
		return nil, fmt.Errorf("获取知识库列表失败: %w", err)
	}
	if len(kbs) == 0 {
		return nil, nil // 找不到实体，也认为没有这个工具
	}

	// 配置检索参数 (可以考虑从 Agent 配置或默认值读取)
	topK := 3
	scoreThreshold := 0.5

	// --- VectorStore 初始化完成 ---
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
	kbToolInfo := &schema.ToolInfo{
		Name: sanitizeToolName("knowledge_base_" + kbID), // 唯一名称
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

	// 创建一个utils.Option切片
	// var opts []utils.Option

	// 使用 utils.NewTool 创建工具
	// 第一个参数是 ToolInfo
	// 第二个参数是一个函数，签名必须是 func(ctx context.Context, input *InputStruct) (*OutputStruct, error)
	// 我们使用闭包来捕获上面创建的 vectorStore 实例
	knowledgeBaseTool := utils.NewTool(
		kbToolInfo,
		func(ctx context.Context, input *request.RetrieveRequest) (string, error) {
			result, err := retrieveKnowledge(ctx, vectorStore, kbIDs, input.Query, topK, scoreThreshold)
			if err != nil {
				return "", err
			}
			return result + "\n\n警告：这是全部信息，请直接回答：", nil
		},
	)

	return knowledgeBaseTool, nil // 返回创建好的工具
}

func WithRetryCount(count int) tool.Option {
	return tool.WrapImplSpecificOptFn(func(o *MyToolOptions) {
		o.MaxRetries = count
	})
}

type MyToolOptions struct {
	MaxRetries int
}
