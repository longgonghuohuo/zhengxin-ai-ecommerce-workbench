package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

// Api 注册API到数据库
func Api(ctx context.Context) {
	entities := []system.SysApi{
		// 知识库管理 - 写操作（需要操作记录）
		{Path: "/knowledge/createKnowledgeBase", Description: "创建知识库", ApiGroup: "知识库", Method: "POST"},
		{Path: "/knowledge/updateKnowledgeBase", Description: "更新知识库", ApiGroup: "知识库", Method: "PUT"},
		{Path: "/knowledge/deleteKnowledgeBase", Description: "删除知识库", ApiGroup: "知识库", Method: "DELETE"},

		// 知识库管理 - 读操作（需要鉴权）
		{Path: "/knowledge/getKnowledgeBase", Description: "获取知识库详情", ApiGroup: "知识库", Method: "GET"},
		{Path: "/knowledge/getKnowledgeBaseList", Description: "获取知识库列表", ApiGroup: "知识库", Method: "GET"},
		{Path: "/knowledge/retrieveKnowledgeBase", Description: "检索知识库", ApiGroup: "知识库", Method: "POST"},

		// 文档管理 - 写操作（需要操作记录）
		{Path: "/knowledge/document/uploadDocument", Description: "上传文档", ApiGroup: "知识库", Method: "POST"},
		{Path: "/knowledge/document/reprocessDocument", Description: "重新处理文档", ApiGroup: "知识库", Method: "POST"},
		{Path: "/knowledge/document/deleteDocumentByIds", Description: "批量删除文档", ApiGroup: "知识库", Method: "DELETE"},

		// 文档管理 - 读操作（需要鉴权）
		{Path: "/knowledge/document/getDocumentList", Description: "获取文档列表", ApiGroup: "知识库", Method: "GET"},
		{Path: "/knowledge/document/getDocumentDetail", Description: "获取文档详情", ApiGroup: "知识库", Method: "GET"},
		{Path: "/knowledge/document/getProcessStatus", Description: "获取文档处理状态", ApiGroup: "知识库", Method: "GET"},

		// 文档块管理 - 写操作（需要操作记录）
		{Path: "/knowledge/chunk/createChunk", Description: "创建文档块", ApiGroup: "知识库", Method: "POST"},
		{Path: "/knowledge/chunk/updateChunk", Description: "更新文档块", ApiGroup: "知识库", Method: "PUT"},
		{Path: "/knowledge/chunk/deleteChunk", Description: "删除文档块", ApiGroup: "知识库", Method: "DELETE"},
		{Path: "/knowledge/chunk/batchCreateChunk", Description: "批量创建文档块", ApiGroup: "知识库", Method: "POST"},
		{Path: "/knowledge/chunk/batchDeleteChunks", Description: "批量删除文档块", ApiGroup: "知识库", Method: "DELETE"},

		// 文档块管理 - 读操作（需要鉴权）
		{Path: "/knowledge/chunk/getChunkDetail", Description: "获取文档块详情", ApiGroup: "知识库", Method: "GET"},
		{Path: "/knowledge/chunk/getChunkList", Description: "获取文档块列表", ApiGroup: "知识库", Method: "GET"},

		// QA管理 - 写操作（需要操作记录）
		{Path: "/knowledge/qa/createQaItem", Description: "创建QA问答", ApiGroup: "知识库-QA", Method: "POST"},
		{Path: "/knowledge/qa/updateQaItem", Description: "更新QA问答", ApiGroup: "知识库-QA", Method: "PUT"},
		{Path: "/knowledge/qa/deleteQaItem", Description: "删除QA问答", ApiGroup: "知识库-QA", Method: "DELETE"},
		{Path: "/knowledge/qa/importQaCsv", Description: "导入QA CSV", ApiGroup: "知识库-QA", Method: "POST"},

		// QA管理 - 读操作（需要鉴权）
		{Path: "/knowledge/qa/getQaItem", Description: "获取QA问答详情", ApiGroup: "知识库-QA", Method: "GET"},
		{Path: "/knowledge/qa/getQaItemList", Description: "获取QA问答列表", ApiGroup: "知识库-QA", Method: "GET"},
		{Path: "/knowledge/qa/downloadQaTemplate", Description: "下载QA导入模板", ApiGroup: "知识库-QA", Method: "GET"},
		{Path: "/knowledge/qa/exportQaCsv", Description: "导出QA CSV", ApiGroup: "知识库-QA", Method: "GET"},

		// 活动日志 - 读操作（需要鉴权）
		{Path: "/knowledge/log/getKnowledgeActivitySummary", Description: "获取知识库活动概览", ApiGroup: "知识库", Method: "GET"},
		{Path: "/knowledge/log/getKnowledgeActivityList", Description: "获取知识库活动日志列表", ApiGroup: "知识库", Method: "GET"},
	}
	utils.RegisterApis(entities...)
}
