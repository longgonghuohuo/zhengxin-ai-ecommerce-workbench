package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var apiEntities = []model.SysApi{
	// AI图片生成相关API
	{Path: "/aiImageGen/aiImage/createAiImage", Description: "创建AI图片生成任务", ApiGroup: "ai-image-gen-AI图片生成", Method: "POST"},
	{Path: "/aiImageGen/aiImage/batchCreateAiImage", Description: "批量创建AI图片生成任务", ApiGroup: "ai-image-gen-AI图片生成", Method: "POST"},
	{Path: "/aiImageGen/aiImage/getAiImageList", Description: "获取任务列表", ApiGroup: "ai-image-gen-AI图片生成", Method: "GET"},
	{Path: "/aiImageGen/aiImage/getAiImage", Description: "获取单个任务", ApiGroup: "ai-image-gen-AI图片生成", Method: "GET"},
	{Path: "/aiImageGen/aiImage/deleteAiImage", Description: "删除任务", ApiGroup: "ai-image-gen-AI图片生成", Method: "DELETE"},
	{Path: "/aiImageGen/aiImage/deleteFailedAiImages", Description: "清除失败的图片任务", ApiGroup: "ai-image-gen-AI图片生成", Method: "DELETE"},
	{Path: "/aiImageGen/aiImage/batchDeleteAiImages", Description: "批量删除图片任务", ApiGroup: "ai-image-gen-AI图片生成", Method: "POST"},
	{Path: "/aiImageGen/aiImage/getSupportedModels", Description: "获取支持的模型列表", ApiGroup: "ai-image-gen-AI图片生成", Method: "GET"},
	{Path: "/aiImageGen/aiImage/proxyImage", Description: "代理获取图片", ApiGroup: "ai-image-gen-AI图片生成", Method: "GET"},

	// AI视频生成相关API
	{Path: "/aiImageGen/aiVideo/createAiVideo", Description: "创建AI视频生成任务", ApiGroup: "ai-image-gen-AI视频生成", Method: "POST"},
	{Path: "/aiImageGen/aiVideo/getAiVideoList", Description: "获取视频任务列表", ApiGroup: "ai-image-gen-AI视频生成", Method: "GET"},
	{Path: "/aiImageGen/aiVideo/getAiVideo", Description: "获取单个视频任务", ApiGroup: "ai-image-gen-AI视频生成", Method: "GET"},
	{Path: "/aiImageGen/aiVideo/deleteAiVideo", Description: "删除视频任务", ApiGroup: "ai-image-gen-AI视频生成", Method: "DELETE"},
	{Path: "/aiImageGen/aiVideo/deleteFailedAiVideos", Description: "清除失败的视频任务", ApiGroup: "ai-image-gen-AI视频生成", Method: "DELETE"},
	{Path: "/aiImageGen/aiVideo/batchDeleteAiVideos", Description: "批量删除视频任务", ApiGroup: "ai-image-gen-AI视频生成", Method: "POST"},
	{Path: "/aiImageGen/aiVideo/getSupportedVideoModels", Description: "获取支持的视频模型列表", ApiGroup: "ai-image-gen-AI视频生成", Method: "GET"},

	// 提示词库相关API
	{Path: "/aiImageGen/promptTemplate/create", Description: "创建提示词模板", ApiGroup: "ai-image-gen-提示词库", Method: "POST"},
	{Path: "/aiImageGen/promptTemplate/update", Description: "更新提示词模板", ApiGroup: "ai-image-gen-提示词库", Method: "PUT"},
	{Path: "/aiImageGen/promptTemplate/delete", Description: "删除提示词模板", ApiGroup: "ai-image-gen-提示词库", Method: "DELETE"},
	{Path: "/aiImageGen/promptTemplate/get", Description: "获取提示词模板", ApiGroup: "ai-image-gen-提示词库", Method: "GET"},
	{Path: "/aiImageGen/promptTemplate/list", Description: "获取提示词模板列表", ApiGroup: "ai-image-gen-提示词库", Method: "GET"},
	{Path: "/aiImageGen/promptTemplate/all", Description: "获取所有提示词模板", ApiGroup: "ai-image-gen-提示词库", Method: "GET"},

	// 提示词词典相关API
	{Path: "/aiImageGen/promptDict/create", Description: "创建词典词条", ApiGroup: "ai-image-gen-提示词词典", Method: "POST"},
	{Path: "/aiImageGen/promptDict/update", Description: "更新词典词条", ApiGroup: "ai-image-gen-提示词词典", Method: "PUT"},
	{Path: "/aiImageGen/promptDict/delete", Description: "删除词典词条", ApiGroup: "ai-image-gen-提示词词典", Method: "DELETE"},
	{Path: "/aiImageGen/promptDict/get", Description: "获取词典词条", ApiGroup: "ai-image-gen-提示词词典", Method: "GET"},
	{Path: "/aiImageGen/promptDict/list", Description: "获取词典词条列表", ApiGroup: "ai-image-gen-提示词词典", Method: "GET"},
	{Path: "/aiImageGen/promptDict/all", Description: "获取全部词典词条", ApiGroup: "ai-image-gen-提示词词典", Method: "GET"},
	{Path: "/aiImageGen/promptDict/tree", Description: "获取词典分类树", ApiGroup: "ai-image-gen-提示词词典", Method: "GET"},
	{Path: "/aiImageGen/promptDict/batchImport", Description: "批量导入词典", ApiGroup: "ai-image-gen-提示词词典", Method: "POST"},
	{Path: "/aiImageGen/promptDict/translate", Description: "翻译提示词", ApiGroup: "ai-image-gen-提示词词典", Method: "POST"},
	{Path: "/aiImageGen/promptDict/expandPrompts", Description: "母提示词批量繁殖", ApiGroup: "ai-image-gen-提示词词典", Method: "POST"},

	// 主体库相关API
	{Path: "/aiImageGen/subject/createSubject", Description: "创建主体", ApiGroup: "ai-image-gen-主体库", Method: "POST"},
	{Path: "/aiImageGen/subject/updateSubject", Description: "更新主体", ApiGroup: "ai-image-gen-主体库", Method: "PUT"},
	{Path: "/aiImageGen/subject/deleteSubject", Description: "删除主体", ApiGroup: "ai-image-gen-主体库", Method: "DELETE"},
	{Path: "/aiImageGen/subject/findSubject", Description: "获取单个主体", ApiGroup: "ai-image-gen-主体库", Method: "GET"},
	{Path: "/aiImageGen/subject/listSubject", Description: "获取主体列表", ApiGroup: "ai-image-gen-主体库", Method: "GET"},

	// 视觉策划相关API
	{Path: "/aiImageGen/scheme/listSchemeScenes", Description: "获取视觉策划场景列表", ApiGroup: "ai-image-gen-视觉策划", Method: "GET"},
	{Path: "/aiImageGen/scheme/createSchemePlan", Description: "创建视觉策划方案", ApiGroup: "ai-image-gen-视觉策划", Method: "POST"},
	{Path: "/aiImageGen/scheme/findSchemePlan", Description: "获取视觉策划方案", ApiGroup: "ai-image-gen-视觉策划", Method: "GET"},
	{Path: "/aiImageGen/scheme/getSchemePlanList", Description: "获取视觉策划方案列表", ApiGroup: "ai-image-gen-视觉策划", Method: "GET"},
	{Path: "/aiImageGen/scheme/deleteSchemePlan", Description: "删除视觉策划方案", ApiGroup: "ai-image-gen-视觉策划", Method: "DELETE"},
	{Path: "/aiImageGen/scheme/updateScheme", Description: "更新视觉策划项", ApiGroup: "ai-image-gen-视觉策划", Method: "PUT"},
	{Path: "/aiImageGen/scheme/generateSchemes", Description: "批量执行视觉策划", ApiGroup: "ai-image-gen-视觉策划", Method: "POST"},
	{Path: "/aiImageGen/scheme/previewAssembledPrompt", Description: "预览视觉策划提示词", ApiGroup: "ai-image-gen-视觉策划", Method: "POST"},
}

func Api(ctx context.Context) {
	_ = ctx
	utils.RegisterApis(apiEntities...)
}
