package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

func Menu(ctx context.Context) {
	entities := []model.SysBaseMenu{
		// 主知识库菜单 - 父菜单 (ParentId: 0)
		{ParentId: 0, Path: "knowledge", Name: "knowledge", Hidden: false, Component: "components/layout/RouterHolder.tsx", Sort: 73, Meta: model.Meta{Title: "知识库", Icon: "database"}},

		// 以下都是子菜单，RegisterMenus会自动设置它们的ParentId为上面父菜单的ID
		{Path: "kb/list", Name: "KnowledgeBaseList", Hidden: false, Component: "plugins/knowledge/pages/knowledge-base-list.tsx", Sort: 1, Meta: model.Meta{Title: "文档知识库", Icon: "book"}},
		{Path: "kb/create", Name: "knowledgeCreate", Hidden: true, Component: "plugins/knowledge/pages/knowledge-base-edit.tsx", Sort: 0, Meta: model.Meta{Title: "知识库新建", Icon: "key"}},
		{Path: "kb/edit", Name: "knowledgeEdit", Hidden: true, Component: "plugins/knowledge/pages/knowledge-base-edit.tsx", Sort: 0, Meta: model.Meta{Title: "知识库编辑", Icon: "monitor"}},
		{Path: "kb/detail", Name: "kbdetail", Hidden: true, Component: "plugins/knowledge/pages/knowledge-base-detail.tsx", Sort: 0, Meta: model.Meta{Title: "知识库详情", Icon: ""}},
		{Path: "qa/list", Name: "QaKnowledgeBaseList", Hidden: false, Component: "plugins/knowledge/pages/qa-knowledge-base-list.tsx", Sort: 2, Meta: model.Meta{Title: "QA知识库", Icon: "message-square"}},
		{Path: "qa/create", Name: "QaKnowledgeBaseCreate", Hidden: true, Component: "plugins/knowledge/pages/knowledge-base-edit.tsx", Sort: 0, Meta: model.Meta{Title: "QA知识库新建", Icon: "key"}},
		{Path: "qa/edit", Name: "QaKnowledgeBaseEdit", Hidden: true, Component: "plugins/knowledge/pages/knowledge-base-edit.tsx", Sort: 0, Meta: model.Meta{Title: "QA知识库编辑", Icon: "monitor"}},
		{Path: "qa/detail", Name: "QaKnowledgeBaseDetail", Hidden: true, Component: "plugins/knowledge/pages/qa-knowledge-base-detail.tsx", Sort: 0, Meta: model.Meta{Title: "QA知识库详情", Icon: ""}},

		// 其他功能路由
		{Path: "search", Name: "KnowledgeSearch", Hidden: true, Component: "plugins/knowledge/components/search/knowledge-base-search.tsx", Sort: 4, Meta: model.Meta{Title: "知识搜索", Icon: "search"}},
		{Path: "stats", Name: "KnowledgeLog", Hidden: true, Component: "plugins/knowledge/pages/knowledge-base-log.tsx", Sort: 5, Meta: model.Meta{Title: "知识库状态", Icon: "file-text"}},
	}
	for _, authorityID := range []uint{888, 8881, 9527} {
		if err := utils.RegisterMenusForAuthority(authorityID, entities...); err != nil {
			global.GVA_LOG.Error("知识库菜单注册失败", zap.Uint("authorityID", authorityID), zap.Error(err))
		}
	}
}
