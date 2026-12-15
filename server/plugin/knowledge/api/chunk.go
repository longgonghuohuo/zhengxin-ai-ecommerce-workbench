package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service"
)

type ChunkApi struct{}

// GetChunkDetail 获取文档块详情
// @Tags KB-KnowledgeBase
// @Summary 获取文档块详情
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id query int true "文档块ID"
// @Success 200 {object} response.Response{data=model.Chunk,msg=string} "获取成功"
// @Router /knowledge/chunk/getChunkDetail [get]
func (a *ChunkApi) GetChunkDetail(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	chunk, err := service.ServiceGroupApp.ChunkService.GetChunkDetail(c, uint(id))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(chunk, c)
}

// GetChunkList 获取文档块列表
// @Tags KB-KnowledgeBase
// @Summary 获取文档块列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.GetChunkListRequest true "获取文档块列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /knowledge/chunk/getChunkList [get]
func (a *ChunkApi) GetChunkList(c *gin.Context) {
	var req request.GetChunkListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	chunks, total, err := service.ServiceGroupApp.ChunkService.GetChunkList(c, req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(gin.H{
		"list":     chunks,
		"total":    total,
		"page":     req.Page,
		"pageSize": req.PageSize,
	}, c)
}

// UpdateChunk 更新文档块
// @Tags KB-KnowledgeBase
// @Summary 更新文档块
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id query int true "文档块ID"
// @Param data body request.UpdateChunkRequest true "更新文档块"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /knowledge/chunk/updateChunk [put]
func (a *ChunkApi) UpdateChunk(c *gin.Context) {
	var req request.UpdateChunkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := service.ServiceGroupApp.ChunkService.UpdateChunk(c, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("更新成功", c)
}

// DeleteChunk 删除文档块
// @Tags KB-KnowledgeBase
// @Summary 删除文档块
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.DeleteChunkRequest true "删除文档块"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /knowledge/chunk/deleteChunk [delete]
func (a *ChunkApi) DeleteChunk(c *gin.Context) {
	var req request.DeleteChunkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := service.ServiceGroupApp.ChunkService.DeleteChunk(c, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// BatchDeleteChunks 批量删除文档块
// @Tags KB-KnowledgeBase
// @Summary 批量删除文档块
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.BatchDeleteChunksRequest true "批量删除文档块"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /knowledge/chunk/batchDeleteChunks [delete]
func (a *ChunkApi) BatchDeleteChunks(c *gin.Context) {
	var req request.BatchDeleteChunksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := service.ServiceGroupApp.ChunkService.BatchDeleteChunks(c, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// CreateChunk 创建文档块
// @Tags KB-KnowledgeBase
// @Summary 创建文档块
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateChunkRequest true "创建文档块"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /knowledge/chunk/createChunk [post]
func (a *ChunkApi) CreateChunk(c *gin.Context) {
	var req request.CreateChunkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := service.ServiceGroupApp.ChunkService.CreateChunk(c, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("创建成功", c)
}

// BatchCreateChunk 批量创建文档块
// @Tags KB-KnowledgeBase
// @Summary 批量创建文档块
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.BatchCreateChunkRequest true "批量创建文档块"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /knowledge/chunk/batchCreateChunk [post]
func (a *ChunkApi) BatchCreateChunk(c *gin.Context) {
	var req request.BatchCreateChunkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := service.ServiceGroupApp.ChunkService.BatchCreateChunk(c, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("创建成功", c)
}
