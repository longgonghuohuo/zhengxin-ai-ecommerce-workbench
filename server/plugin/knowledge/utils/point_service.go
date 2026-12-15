package utils

import (
	"fmt"

	orgReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
)

// 积分交易类型常量
const (
	// 积分来源 (使用字符串常量，更有意义)
	SourceKnowledgeBase = "knowledge_base" // 知识库
	SourceDocument      = "document"       // 文档相关

	// 交易类型
	TransactionRetrieveKB    = "retrieve_kb"    // 检索知识库
	TransactionParseDocument = "parse_document" // 解析文档
	TransactionImportQA      = "import_qa"      // 导入QA问答
)

const (
	EmbeddingCost = 0.2 // 每百万token的代价，，bge-m3是0.07，我们简简单单收个三倍不过分吧
	// 注：文件解析每页价格原先写死在这里（FileParseCost = 0.1），
	// 现已改为跟随「模型管理 → 默认文档解析服务」的 PagePrice × 服务商倍率，
	// 见 model_manager/service/billing.go 的 DocParsePoints。
)

// DeductPoints 扣除积分
// req: 积分请求，使用organizational提供的PointsRequest结构体
// 注意: 使用前必须设置必填字段 OrgNodeId, Points, TransactionType, OperatorID, OperatorType
func DeductPoints(req orgReqModel.PointsRequest) error {
	if req.Points <= 0 {
		return fmt.Errorf("扣除积分数量必须为正数")
	}

	// 调用organizational的积分服务扣除积分
	return orgService.Service.Organizational.DeductPoints(req)
}

// NewPointsRequest 创建积分请求辅助函数
func NewPointsRequest() orgReqModel.PointsRequest {
	return orgReqModel.PointsRequest{}
}
