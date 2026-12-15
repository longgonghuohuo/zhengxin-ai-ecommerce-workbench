package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/api"
)

type ChunkRouter struct{}

func (s *ChunkRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	chunkRouter := private.Group("chunk")
	{
		chunkRouter.GET("getChunkDetail", api.ApiGroupApp.ChunkApi.GetChunkDetail)          // 获取文档块详情
		chunkRouter.GET("getChunkList", api.ApiGroupApp.ChunkApi.GetChunkList)              // 获取文档块列表
		chunkRouter.PUT("updateChunk", api.ApiGroupApp.ChunkApi.UpdateChunk)                // 更新文档块
		chunkRouter.DELETE("deleteChunk", api.ApiGroupApp.ChunkApi.DeleteChunk)             // 删除文档块
		chunkRouter.DELETE("batchDeleteChunks", api.ApiGroupApp.ChunkApi.BatchDeleteChunks) // 批量删除文档块
		chunkRouter.POST("createChunk", api.ApiGroupApp.ChunkApi.CreateChunk)               // 创建文档块
		chunkRouter.POST("batchCreateChunk", api.ApiGroupApp.ChunkApi.BatchCreateChunk)     // 批量创建文档块
	}
}
