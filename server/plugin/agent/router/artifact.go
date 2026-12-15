package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type ArtifactRouter struct{}

var Artifact = new(ArtifactRouter)

// Init 初始化 artifact 路由(读 + 我的画廊 + 分享；公开页免登录)。
func (a *ArtifactRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	artifactRouter := private.Group("artifact")
	{
		artifactRouter.GET("listBySession", api.Api.Artifact.ListSessionArtifacts)
		artifactRouter.GET("getArtifact", api.Api.Artifact.GetArtifact)
		artifactRouter.GET("getArtifactVersions", api.Api.Artifact.GetArtifactVersions)
		artifactRouter.GET("listMine", api.Api.Artifact.ListMineArtifacts)
		artifactRouter.POST("saveByUser", api.Api.Artifact.SaveArtifactByUser)
		artifactRouter.POST("publish", api.Api.Artifact.PublishArtifact)
		artifactRouter.POST("unpublish", api.Api.Artifact.UnpublishArtifact)
		// 个人批注(通用能力：选中原文 + 留言留档；由调用方决定是否在 UI 暴露)
		artifactRouter.POST("createAnnotation", api.Api.Artifact.CreateArtifactAnnotation)
		artifactRouter.GET("listAnnotations", api.Api.Artifact.ListArtifactAnnotations)
		artifactRouter.POST("updateAnnotation", api.Api.Artifact.UpdateArtifactAnnotation)
		artifactRouter.POST("deleteAnnotation", api.Api.Artifact.DeleteArtifactAnnotation)
	}

	// 公开页(免登录)：按令牌取已分享 artifact
	publicRouter := public.Group("artifact")
	{
		publicRouter.GET("getPublicArtifact", api.Api.Artifact.GetPublicArtifact)
	}
}
