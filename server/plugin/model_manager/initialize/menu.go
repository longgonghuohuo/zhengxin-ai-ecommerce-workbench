package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

func Menu(ctx context.Context) {
	entities := []model.SysBaseMenu{
		// 模型管理父菜单
		{ParentId: 0, Path: "modelManager", Name: "modelManager", Hidden: false, Component: "components/layout/RouterHolder.tsx", Sort: 75, Meta: model.Meta{Title: "模型管理", Icon: "model-manager-llm"}},
		// 模型管理页面
		{ParentId: 0, Path: "model", Name: "modelManagerModel", Hidden: false, Component: "plugins/model-manager/pages/model-manager-page.tsx", Sort: 1, Meta: model.Meta{Title: "大语言模型", Icon: "brain"}},
		// 嵌入模型（放最后）
		{ParentId: 0, Path: "embedding-model", Name: "EmbeddingModel", Hidden: false, Component: "plugins/model-manager/pages/embedding-model-page.tsx", Sort: 7, Meta: model.Meta{Title: "嵌入模型", Icon: "database"}},
		// 图片模型
		{ParentId: 0, Path: "image-model", Name: "ImageModel", Hidden: false, Component: "plugins/model-manager/pages/image-model-page.tsx", Sort: 2, Meta: model.Meta{Title: "图片模型", Icon: "image"}},
		// 视频模型
		{ParentId: 0, Path: "video-model", Name: "VideoModel", Hidden: false, Component: "plugins/model-manager/pages/video-model-page.tsx", Sort: 3, Meta: model.Meta{Title: "视频模型", Icon: "video"}},
		// 音乐模型
		{ParentId: 0, Path: "music-model", Name: "MusicModel", Hidden: false, Component: "plugins/model-manager/pages/music-model-page.tsx", Sort: 4, Meta: model.Meta{Title: "音乐模型", Icon: "music"}},
		// 语音识别模型
		{ParentId: 0, Path: "asr-model", Name: "AsrModel", Hidden: false, Component: "plugins/model-manager/pages/asr-model-page.tsx", Sort: 5, Meta: model.Meta{Title: "语音识别", Icon: "mic"}},
		// 重排模型（倒数第二）
		{ParentId: 0, Path: "rerank-model", Name: "RerankModel", Hidden: false, Component: "plugins/model-manager/pages/rerank-model-page.tsx", Sort: 6, Meta: model.Meta{Title: "重排模型", Icon: "list-ordered"}},
		// 语音生成（TTS，当前供应商 MiniMax）
		{ParentId: 0, Path: "voice-model", Name: "VoiceModel", Hidden: false, Component: "plugins/model-manager/pages/voice-model-page.tsx", Sort: 8, Meta: model.Meta{Title: "语音生成", Icon: "audio-lines"}},
		// 数字人（供应商凭证管理，当前供应商飞天；无可选模型）
		{ParentId: 0, Path: "digital-human-model", Name: "DigitalHumanModel", Hidden: false, Component: "plugins/model-manager/pages/digital-human-model-page.tsx", Sort: 9, Meta: model.Meta{Title: "数字人", Icon: "user-round"}},
		// AI 搜索（联网搜索引擎：知乎 / 博查，供 agent web_search 工具分发）
		{ParentId: 0, Path: "search-model", Name: "SearchModel", Hidden: false, Component: "plugins/model-manager/pages/search-model-page.tsx", Sort: 10, Meta: model.Meta{Title: "AI 搜索", Icon: "search"}},
		{ParentId: 0, Path: "doc-parse-model", Name: "DocParseModel", Hidden: false, Component: "plugins/model-manager/pages/doc-parse-model-page.tsx", Sort: 11, Meta: model.Meta{Title: "文档解析", Icon: "document"}},
		// 图片识别（OCR：图片转文字/Markdown，如 DeepSeek-OCR）
		{ParentId: 0, Path: "ocr-model", Name: "OcrModel", Hidden: false, Component: "plugins/model-manager/pages/ocr-model-page.tsx", Sort: 12, Meta: model.Meta{Title: "图片识别", Icon: "scan-text"}},
	}
	if err := utils.RegisterMenusForAuthority(888, entities...); err != nil {
		global.GVA_LOG.Error("模型管理菜单注册失败", zap.Error(err))
	}
}
