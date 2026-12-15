package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	entities := []model.SysBaseMenu{
		{
			ParentId:  0,
			Path:      "sse",
			Name:      "sse",
			Hidden:    false,
			Component: "components/layout/RouterHolder.tsx",
			Sort:      8,
			Meta:      model.Meta{Title: "消息中心", Icon: "message-circle"},
		},
		{
			ParentId:  0,
			Path:      "messages",
			Name:      "MessageList",
			Hidden:    false,
			Component: "plugins/sse/view/message.tsx",
			Sort:      1,
			Meta:      model.Meta{Title: "站内消息", Icon: "mail"},
		},
		{
			ParentId:  0,
			Path:      "message-detail/:id",
			Name:      "MessageDetail",
			Hidden:    true,
			Component: "plugins/sse/view/msg-detail.tsx",
			Sort:      2,
			Meta:      model.Meta{Title: "消息详情", Icon: "file-text"},
		},
		{
			ParentId:  0,
			Path:      "sse-management",
			Name:      "SSEMessageManagement",
			Hidden:    false,
			Component: "plugins/sse/view/sse-message.tsx",
			Sort:      3,
			Meta:      model.Meta{Title: "消息管理", Icon: "settings"},
		},
		{
			ParentId:  0,
			Path:      "sse-form",
			Name:      "SSEMessageForm",
			Hidden:    true,
			Component: "plugins/sse/form/sse-message.tsx",
			Sort:      4,
			Meta:      model.Meta{Title: "消息表单", Icon: "edit"},
		},
	}
	utils.RegisterMenus(entities...)
}
