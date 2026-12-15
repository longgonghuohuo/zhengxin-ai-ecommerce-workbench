package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	if err := utils.RegisterMenusForAuthority(888,
		systemModel.SysBaseMenu{ParentId: 0, Path: "viralVideoReplicator", Name: "ViralVideoReplicator", Hidden: false,
			Component: "components/layout/RouterHolder.tsx", Sort: 16, Meta: systemModel.Meta{Title: "爆款短视频", Icon: "clapperboard"}},
		systemModel.SysBaseMenu{Path: "workbench", Name: "ViralVideoReplicatorWorkbench", Hidden: false,
			Component: "plugins/viral-video-replicator/pages/viral-video-replicator-page.tsx", Sort: 1,
			Meta: systemModel.Meta{Title: "视频复刻工作台", Icon: "wand-sparkles"}},
		systemModel.SysBaseMenu{Path: "history", Name: "ViralVideoReplicatorHistory", Hidden: false,
			Component: "plugins/viral-video-replicator/pages/viral-video-replicator-history-page.tsx", Sort: 2,
			Meta: systemModel.Meta{Title: "生成记录", Icon: "history"}},
	); err != nil {
		global.GVA_LOG.Error("注册 viral_video_replicator 菜单失败", zap.Error(err))
	}
}
