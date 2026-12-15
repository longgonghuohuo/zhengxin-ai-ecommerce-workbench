package api

import (
	"strconv"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var SseMessage = new(SSEMsg)

type SSEMsg struct{}

// CreateSSEMessage 创建消息体
//
//	@Tags		SSEMessage
//	@Summary	创建消息体
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Param		data	body		model.SSEMessage				true	"创建消息体"
//	@Success	200		{object}	response.Response{msg=string}	"创建成功"
//	@Router		/SSEMsg/createSSEMessage [post]
func (a *SSEMsg) CreateSSEMessage(c *gin.Context) {
	if !requireSSEAdmin(c) {
		return
	}

	var info model.SSEMessage
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if !isInternalLink(info.Link) {
		response.FailWithMessage("link 必须是以 / 开头的站内路径", c)
		return
	}
	err = sseMessage.CreateSSEMessage(&info)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}

	// 创建成功后实时推送；payload 形状与 SendNotification 一致（前端 handleNotification 读 id/title/content/type/link）
	notification := model.SSEMessageEvent{
		Event: "notification",
		Data: map[string]any{
			"id": info.ID, "title": info.Title, "content": info.Content, "type": info.Type, "link": info.Link,
		},
	}
	hub := service.GetSSEHub()
	if info.ReceiverId != 0 {
		hub.BroadcastToUser(info.ReceiverId, notification)
	} else {
		hub.BroadcastToAll(notification)
	}
	response.OkWithMessage("创建成功", c)
}

// DeleteSSEMessage 删除消息体
//
//	@Tags		SSEMessage
//	@Summary	删除消息体
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Param		data	body		model.SSEMessage				true	"删除消息体"
//	@Success	200		{object}	response.Response{msg=string}	"删除成功"
//	@Router		/SSEMsg/deleteSSEMessage [delete]
func (a *SSEMsg) DeleteSSEMessage(c *gin.Context) {
	// 创建业务用Context
	userId, ok := requireSSEUser(c)
	if !ok {
		return
	}

	ID := c.Query("ID")
	// 将字符串ID转换为uint类型
	idUint, err := strconv.ParseUint(ID, 10, 32)
	if err != nil {
		global.GVA_LOG.Error("ID转换失败!", zap.Error(err))
		response.FailWithMessage("ID格式错误", c)
		return
	}
	// userId := c.GetUint("userId")
	err = sseMessage.DeleteSSEMessage(uint(idUint), userId)
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// DeleteSSEMessageByIds 批量删除消息体
//
//	@Tags		SSEMessage
//	@Summary	批量删除消息体
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{msg=string}	"批量删除成功"
//	@Router		/SSEMsg/deleteSSEMessageByIds [delete]
func (a *SSEMsg) DeleteSSEMessageByIds(c *gin.Context) {
	// 创建业务用Context
	userId, ok := requireSSEUser(c)
	if !ok {
		return
	}

	IDs := c.QueryArray("IDs[]")

	err := sseMessage.DeleteSSEMessageByIds(IDs, userId)
	if err != nil {
		global.GVA_LOG.Error("批量删除失败!", zap.Error(err))
		response.FailWithMessage("批量删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("批量删除成功", c)
}

// DeleteSSEMessageByIdsAsAdmin 管理员批量删除消息体
//
//	@Tags		SSEMessage
//	@Summary	管理员批量删除消息体
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{msg=string}	"批量删除成功"
//	@Router		/SSEMsg/deleteSSEMessageByIdsAsAdmin [delete]
func (a *SSEMsg) DeleteSSEMessageByIdsAsAdmin(c *gin.Context) {
	if !requireSSEAdmin(c) {
		return
	}

	IDs := c.QueryArray("IDs[]")
	err := sseMessage.DeleteSSEMessageByIdsAsAdmin(IDs)
	if err != nil {
		global.GVA_LOG.Error("管理员批量删除失败!", zap.Error(err))
		response.FailWithMessage("管理员批量删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("管理员批量删除成功", c)
}

// DeleteSSEMessageAsAdmin 管理员删除消息体
//
//	@Tags		SSEMessage
//	@Summary	管理员删除消息体
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Param		data	body		model.SSEMessage				true	"管理员删除消息体"
//	@Success	200		{object}	response.Response{msg=string}	"删除成功"
//	@Router		/SSEMsg/deleteSSEMessageAsAdmin [delete]
func (a *SSEMsg) DeleteSSEMessageAsAdmin(c *gin.Context) {
	if !requireSSEAdmin(c) {
		return
	}

	ID := c.Query("ID")
	idUint, err := strconv.ParseUint(ID, 10, 32)
	if err != nil {
		global.GVA_LOG.Error("ID转换失败!", zap.Error(err))
		response.FailWithMessage("ID格式错误", c)
		return
	}

	err = sseMessage.DeleteSSEMessageAsAdmin(uint(idUint))
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// MarkAsRead 标记为已读
//
//	@Tags		SSEMessage
//	@Summary	标记消息为已读
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Param		data	body		model.UserMessageStatus			true	"标记消息为已读"
//	@Success	200		{object}	response.Response{msg=string}	"标记成功"
//	@Router		/SSEMsg/markAsRead [put]
func (a *SSEMsg) MarkMessageAsRead(c *gin.Context) {
	userId, ok := requireSSEUser(c)
	if !ok {
		return
	}

	var info model.SSEMessage
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = sseMessage.MarkMessageAsRead(info.ID, userId)
	if err != nil {
		global.GVA_LOG.Error("标记失败!", zap.Error(err))
		response.FailWithMessage("标记失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("标记成功", c)
}

// UpdateSSEMessage 更新消息体
//
//	@Tags		SSEMessage
//	@Summary	更新消息体
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Param		data	body		model.SSEMessage				true	"更新消息体"
//	@Success	200		{object}	response.Response{msg=string}	"更新成功"
//	@Router		/SSEMsg/updateSSEMessage [put]
func (a *SSEMsg) UpdateSSEMessage(c *gin.Context) {
	if !requireSSEAdmin(c) {
		return
	}

	var info model.SSEMessage
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if !isInternalLink(info.Link) {
		response.FailWithMessage("link 必须是以 / 开头的站内路径", c)
		return
	}
	err = sseMessage.UpdateSSEMessage(info)
	if err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// FindSSEMessage 用id查询消息体
//
//	@Tags		SSEMessage
//	@Summary	用id查询消息体
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Param		ID	query		uint												true	"用id查询消息体"
//	@Success	200	{object}	response.Response{data=model.SSEMessage,msg=string}	"查询成功"
//	@Router		/SSEMsg/findSSEMessage [get]
func (a *SSEMsg) FindSSEMessage(c *gin.Context) {
	// 创建业务用Context
	userId, ok := requireSSEUser(c)
	if !ok {
		return
	}

	ID := c.Query("ID")

	if isSSEAdmin(c) {
		reSSEMsg, err := sseMessage.GetSSEMessage(ID)
		if err != nil {
			global.GVA_LOG.Error("查询失败!", zap.Error(err))
			response.FailWithMessage("查询失败:"+err.Error(), c)
			return
		}
		response.OkWithData(reSSEMsg, c)
		return
	}

	idUint, err := strconv.ParseUint(ID, 10, 32)
	if err != nil {
		global.GVA_LOG.Error("ID转换失败!", zap.Error(err))
		response.FailWithMessage("ID格式错误", c)
		return
	}

	reSSEMsg, err := sseMessage.GetSSEMessageForUser(uint(idUint), userId)
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(reSSEMsg, c)
}

func (a *SSEMsg) GetSSEMessageListAll(c *gin.Context) {
	// 创建业务用Context
	if !requireSSEAdmin(c) {
		return
	}

	var pageInfo request.SSEMessageSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// userId := utils.GetUserID(c)
	list, total, err := sseMessage.GetSSEMessageListAll(pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// GetSSEMessageList 分页获取消息体列表
//
//	@Tags		SSEMessage
//	@Summary	分页获取消息体列表
//	@Security	ApiKeyAuth
//	@Accept		application/json
//	@Produce	application/json
//	@Param		data	query		request.SSEMessageSearch								true	"分页获取消息体列表"
//	@Success	200		{object}	response.Response{data=response.PageResult,msg=string}	"获取成功"
//	@Router		/SSEMsg/getSSEMessageList [get]
func (a *SSEMsg) GetSSEMessageList(c *gin.Context) {
	// 创建业务用Context
	userId, ok := requireSSEUser(c)
	if !ok {
		return
	}

	var pageInfo request.SSEMessageSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := sseMessage.GetSSEMessageInfoList(pageInfo, userId)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

