package response

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
)

type RetrieveKBResponse struct {
	ID               uint                // 知识库ID
	CreatedAt        time.Time           // 创建时间
	UpdatedAt        time.Time           // 更新时间
	Name             string              `json:"name"`                    // 知识库名称
	Score            float64             `json:"score"`                   // 相似度分数
	Query            string              `json:"query"`                   // 查询内容
	Source           int                 `json:"source"`                  // 来源
	ResourceType     string              `json:"resourceType"`            // 资源类型
	ResourceID       uint                `json:"resourceID"`              // 资源ID
	QaItemID         *uint               `json:"qaItemID,omitempty"`      // QA条目ID
	StandardQuestion string              `json:"standardQuestion"`        // QA标准问
	MatchedQuestion  string              `json:"matchedQuestion"`         // 命中的问题
	Answer           string              `json:"answer"`                  // QA答案
	Document         string              `json:"document"`                // 文档内容
	KB               model.KnowledgeBase `json:"kb"`                      // 所属知识库
	DocumentInfo     *model.Document     `json:"document_info,omitempty"` // 文档信息
}
