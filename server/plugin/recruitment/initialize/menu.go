package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	if err := utils.RegisterMenusForAuthority(888,
		systemmodel.SysBaseMenu{
			Path: "recruitment", Name: "Recruitment", Hidden: false,
			Component: "components/layout/RouterHolder.tsx", Sort: 17,
			Meta: systemmodel.Meta{Title: "招聘工作台", Icon: "briefcase-business"},
		},
		systemmodel.SysBaseMenu{
			Path: "workspace", Name: "RecruitmentWorkspace", Hidden: false,
			Component: "plugins/recruitment/pages/recruitment-workspace-page.tsx", Sort: 1,
			Meta: systemmodel.Meta{Title: "招聘工作台", Icon: "users-round"},
		},
		systemmodel.SysBaseMenu{
			Path: "candidate-task", Name: "RecruitmentCandidateTask", Hidden: true,
			Component: "plugins/recruitment/pages/candidate-task-page.tsx", Sort: 2,
			Meta: systemmodel.Meta{Title: "候选人任务", Icon: "user-round-check", ActiveName: "RecruitmentWorkspace"},
		},
	); err != nil {
		global.GVA_LOG.Error("招聘工作台菜单注册失败", zap.Error(err))
	}
}
