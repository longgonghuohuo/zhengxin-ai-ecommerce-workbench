package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	sysUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type WorkspaceTodayApi struct{}

// GetWorkspaceToday 获取今日工作
// @Tags 企业 AI 工作台
// @Summary 获取当前用户角色的工作模板及实时推导的完成状态
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=response.WorkspaceToday} "获取成功"
// @Router /enterpriseWorkspace/getWorkspaceToday [get]
func (a *WorkspaceTodayApi) GetWorkspaceToday(c *gin.Context) {
	userID := sysUtils.GetUserID(c)
	authorityID := sysUtils.GetUserAuthorityId(c)
	today, err := todayService.GetWorkspaceToday(userID, authorityID)
	if err != nil {
		global.GVA_LOG.Error("查询今日工作失败", zap.Error(err),
			zap.Uint("userID", userID), zap.Uint("authorityID", authorityID))
		response.FailWithMessage("获取今日工作失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(today, "获取成功", c)
}
