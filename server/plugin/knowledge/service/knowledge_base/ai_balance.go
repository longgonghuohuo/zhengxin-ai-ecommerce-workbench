package knowledge_base

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
)

func requireKnowledgeAIBalance(ctx context.Context, knowledgeBase model.KnowledgeBase) error {
	if knowledgeBase.OrgID == nil || *knowledgeBase.OrgID == 0 {
		return fmt.Errorf("检查组织积分失败: 知识库缺少组织上下文")
	}
	_, err := orgService.RequirePositiveAIBalance(ctx, *knowledgeBase.OrgID)
	return err
}
