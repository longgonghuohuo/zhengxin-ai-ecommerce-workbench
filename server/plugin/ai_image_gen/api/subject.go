package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type SubjectApi struct{}

// CreateSubject 创建主体
//
//	@Tags		主体库
//	@Summary	创建主体
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.CreateSubjectRequest				true	"主体信息"
//	@Success	200		{object}	response.Response{data=model.AigSubject}	"创建成功"
//	@Router		/aiImageGen/subject/createSubject [post]
func (a *SubjectApi) CreateSubject(c *gin.Context) {
	var req request.CreateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	subject, err := service.ServiceGroupApp.SubjectService.CreateSubject(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("创建主体失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(subject, "创建成功", c)
}

// UpdateSubject 更新主体
//
//	@Tags		主体库
//	@Summary	更新主体
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.UpdateSubjectRequest				true	"主体信息(含ID)"
//	@Success	200		{object}	response.Response{data=model.AigSubject}	"更新成功"
//	@Router		/aiImageGen/subject/updateSubject [put]
func (a *SubjectApi) UpdateSubject(c *gin.Context) {
	var req request.UpdateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	subject, err := service.ServiceGroupApp.SubjectService.UpdateSubject(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("更新主体失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(subject, "更新成功", c)
}

// DeleteSubject 删除主体
//
//	@Tags		主体库
//	@Summary	删除主体
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		ID	query		uint							true	"主体ID"
//	@Success	200	{object}	response.Response{msg=string}	"删除成功"
//	@Router		/aiImageGen/subject/deleteSubject [delete]
func (a *SubjectApi) DeleteSubject(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("ID"), 10, 64)
	if err != nil || id == 0 {
		response.FailWithMessage("参数ID不合法", c)
		return
	}
	if err := service.ServiceGroupApp.SubjectService.DeleteSubject(uint(id), utils.GetUserID(c), utils.GetOrgId(c)); err != nil {
		global.GVA_LOG.Error("删除主体失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// FindSubject 获取单个主体
//
//	@Tags		主体库
//	@Summary	获取单个主体
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		ID	query		uint										true	"主体ID"
//	@Success	200	{object}	response.Response{data=model.AigSubject}	"获取成功"
//	@Router		/aiImageGen/subject/findSubject [get]
func (a *SubjectApi) FindSubject(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("ID"), 10, 64)
	if err != nil || id == 0 {
		response.FailWithMessage("参数ID不合法", c)
		return
	}
	subject, err := service.ServiceGroupApp.SubjectService.FindSubject(uint(id), utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("查询主体失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(subject, "获取成功", c)
}

// ListSubject 获取主体分页列表
//
//	@Tags		主体库
//	@Summary	获取主体分页列表
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		keyword		query		string										false	"关键词(名称/备注)"
//	@Param		status		query		int											false	"状态(1启用2归档,0全部)"
//	@Param		page		query		int											false	"页码"
//	@Param		pageSize	query		int											false	"每页数量"
//	@Success	200			{object}	response.Response{data=response.PageResult}	"获取成功"
//	@Router		/aiImageGen/subject/listSubject [get]
func (a *SubjectApi) ListSubject(c *gin.Context) {
	var req request.SubjectSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}
	list, total, err := service.ServiceGroupApp.SubjectService.ListSubject(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("查询主体列表失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}
