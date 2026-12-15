package knowledge_base

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/utils"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type ChunkService struct{}

var ChunkServiceApp = new(ChunkService)

// chunkContentMaxRunes 单个知识块内容长度上限（按字符数），防止超长内容打爆向量化接口
const chunkContentMaxRunes = 10000

// normalizeChunkContent 清洗并校验知识块内容：去首尾空白、拒绝空内容与超长内容
func normalizeChunkContent(content string) (string, error) {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return "", fmt.Errorf("知识块内容不能为空")
	}
	if runeCount := len([]rune(trimmed)); runeCount > chunkContentMaxRunes {
		return "", fmt.Errorf("知识块内容过长（%d 字），最多支持 %d 字", runeCount, chunkContentMaxRunes)
	}
	return trimmed, nil
}

// 检查知识库权限
func (s *ChunkService) CheckKnowledgeBaseAuth(c *gin.Context, knowledgeBaseID uint, isEdit bool) (model.KnowledgeBase, error) {
	if knowledgeBaseID == 0 {
		return model.KnowledgeBase{}, fmt.Errorf("知识库ID不能为空")
	}

	// 获取知识库
	var knowledgeBase model.KnowledgeBase
	if err := global.GVA_DB.First(&knowledgeBase, knowledgeBaseID).Error; err != nil {
		return model.KnowledgeBase{}, fmt.Errorf("不存在的知识库 %v", err)
	}

	authorized := orgService.Service.Organizational.CanViewOwnedResource(
		c,
		knowledgeBase.OrgID,
		knowledgeBase.CreatedBy,
		knowledgeBase.VisibilityScope,
	)
	if isEdit {
		authorized = orgService.Service.Organizational.CanManageOwnedResource(
			c,
			knowledgeBase.OrgID,
			knowledgeBase.CreatedBy,
		)
	}
	if !authorized {
		return model.KnowledgeBase{}, fmt.Errorf("无权限访问知识库")
	}
	return knowledgeBase, nil
}

// 从各种请求中获取知识库ID
func (s *ChunkService) getKnowledgeBaseID(req interface{}) (uint, error) {
	switch r := req.(type) {
	case request.CreateChunkRequest:
		if r.KnowledgeBaseID > 0 {
			return r.KnowledgeBaseID, nil
		}
		if r.DocumentID > 0 {
			var document model.Document
			if err := global.GVA_DB.First(&document, r.DocumentID).Error; err != nil {
				return 0, fmt.Errorf("不存在的文档 %v", err)
			}
			return document.KnowledgeBaseID, nil
		}
		return 0, fmt.Errorf("未提供有效的知识库ID或文档ID")

	case request.GetChunkListRequest:
		if r.KnowledgeBaseID > 0 {
			return r.KnowledgeBaseID, nil
		}
		if r.DocumentID > 0 {
			var document model.Document
			if err := global.GVA_DB.First(&document, r.DocumentID).Error; err != nil {
				return 0, fmt.Errorf("不存在的文档 %v", err)
			}
			return document.KnowledgeBaseID, nil
		}
		return 0, fmt.Errorf("未提供有效的知识库ID或文档ID")

	case request.DeleteChunkRequest:
		var chunk model.Chunk
		if err := global.GVA_DB.First(&chunk, r.ChunkID).Error; err != nil {
			return 0, fmt.Errorf("不存在的文档块 %v", err)
		}
		return chunk.KnowledgeBaseID, nil

	case request.BatchDeleteChunksRequest:
		if len(r.ChunkIDs) == 0 {
			return 0, fmt.Errorf("未提供要删除的文档块ID")
		}
		var chunk model.Chunk
		if err := global.GVA_DB.First(&chunk, r.ChunkIDs[0]).Error; err != nil {
			return 0, fmt.Errorf("不存在的文档块 %v", err)
		}
		return chunk.KnowledgeBaseID, nil

	case request.UpdateChunkRequest:
		var chunk model.Chunk
		if err := global.GVA_DB.First(&chunk, r.ID).Error; err != nil {
			return 0, fmt.Errorf("不存在的文档块 %v", err)
		}
		return chunk.KnowledgeBaseID, nil

	case request.BatchCreateChunkRequest:
		if len(r.Chunks) == 0 {
			return 0, fmt.Errorf("请求数据为空")
		}
		firstKbID, err := s.getKnowledgeBaseID(r.Chunks[0])
		if err != nil {
			return 0, err
		}
		for i := 1; i < len(r.Chunks); i++ {
			kbID, err := s.getKnowledgeBaseID(r.Chunks[i])
			if err != nil {
				return 0, err
			}
			if kbID != firstKbID {
				return 0, fmt.Errorf("批量操作的文档块必须属于同一个知识库")
			}
		}
		return firstKbID, nil

	case uint:
		return r, nil

	default:
		return 0, fmt.Errorf("不支持的请求类型")
	}
}

// CreateChunk 创建文档块
func (s *ChunkService) CreateChunk(c *gin.Context, req request.CreateChunkRequest) error {
	content, err := normalizeChunkContent(req.Content)
	if err != nil {
		return err
	}

	knowledgeBaseID, err := s.getKnowledgeBaseID(req)
	if err != nil {
		return err
	}

	// 同时携带 documentID 与 knowledgeBaseID 时校验归属一致，防止把知识块挂到别的知识库的文档下
	if req.DocumentID > 0 {
		var document model.Document
		if err := global.GVA_DB.First(&document, req.DocumentID).Error; err != nil {
			return fmt.Errorf("不存在的文档 %v", err)
		}
		if document.KnowledgeBaseID != knowledgeBaseID {
			return fmt.Errorf("文档不属于当前知识库")
		}
	}

	knowledgeBase, err := s.CheckKnowledgeBaseAuth(c, knowledgeBaseID, true)
	if err != nil {
		return err
	}

	ctx := c.Request.Context()
	if err := requireKnowledgeAIBalance(ctx, knowledgeBase); err != nil {
		return err
	}
	vectorStore, err := utils.GetVectorStore(ctx)
	if err != nil {
		return fmt.Errorf("初始化向量存储失败: %v", err)
	}

	// 向量化内容：剥离附件标签，避免 URL 噪声污染向量
	embedding, err := vectorStore.EmbedText(ctx, utils.BuildEmbeddingText(content))
	if err != nil {
		return fmt.Errorf("向量化失败: %v", err)
	}

	// 创建文档块
	chunk := model.Chunk{
		DocumentID:      req.DocumentID,
		KnowledgeBaseID: knowledgeBaseID,
		Content:         content,
		Embedding:       embedding,
	}

	if err := global.GVA_DB.Create(&chunk).Error; err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBaseID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceChunk,
		ResourceID:      chunk.ID,
		Action:          model.ActivityActionChunkCreated,
		Message:         "新增知识块",
		Detail:          fmt.Sprintf("内容长度：%d", len([]rune(content))),
		DocumentID:      uintPtr(req.DocumentID),
		ChunkID:         uintPtr(chunk.ID),
		OperatorID:      uintPtr(sys_utils.GetUserID(c)),
		ChunkDelta:      1,
	})

	return nil
}

// GetChunkList 获取文档块列表
func (s *ChunkService) GetChunkList(c *gin.Context, req request.GetChunkListRequest) (list []model.Chunk, total int64, err error) {
	knowledgeBaseID, err := s.getKnowledgeBaseID(req)
	if err != nil {
		return nil, 0, err
	}

	_, err = s.CheckKnowledgeBaseAuth(c, knowledgeBaseID, false)
	if err != nil {
		return nil, 0, err
	}

	limit := req.PageSize
	offset := req.PageSize * (req.Page - 1)
	db := global.GVA_DB.Model(&model.Chunk{})

	if req.DocumentID > 0 {
		db = db.Where("document_id = ?", req.DocumentID)
	} else if req.KnowledgeBaseID > 0 {
		db = db.Where("knowledge_base_id = ?", req.KnowledgeBaseID)
	}
	if req.Content != "" {
		db = db.Where("content LIKE ?", "%"+req.Content+"%")
	}

	err = db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	if limit != 0 {
		db = db.Offset(offset).Limit(limit)
	}
	err = db.Find(&list).Error

	return list, total, err
}

// GetChunkDetail 获取文档块详情
func (s *ChunkService) GetChunkDetail(c *gin.Context, id uint) (model.Chunk, error) {
	if id == 0 {
		return model.Chunk{}, fmt.Errorf("文档块ID不能为空")
	}

	var chunk model.Chunk
	if err := global.GVA_DB.First(&chunk, id).Error; err != nil {
		return model.Chunk{}, fmt.Errorf("不存在的文档块 %v", err)
	}

	if _, err := s.CheckKnowledgeBaseAuth(c, chunk.KnowledgeBaseID, false); err != nil {
		return model.Chunk{}, err
	}

	return chunk, nil
}

// UpdateChunk 更新文档块
func (s *ChunkService) UpdateChunk(c *gin.Context, req request.UpdateChunkRequest) error {
	content, err := normalizeChunkContent(req.Content)
	if err != nil {
		return err
	}

	knowledgeBaseID, err := s.getKnowledgeBaseID(req)
	if err != nil {
		return err
	}

	knowledgeBase, err := s.CheckKnowledgeBaseAuth(c, knowledgeBaseID, true)
	if err != nil {
		return err
	}

	var chunk model.Chunk
	if err := global.GVA_DB.First(&chunk, req.ID).Error; err != nil {
		return fmt.Errorf("不存在的文档块 %v", err)
	}

	// 内容未变化时跳过重复向量化与写库
	if chunk.Content == content {
		return nil
	}

	ctx := c.Request.Context()
	if err := requireKnowledgeAIBalance(ctx, knowledgeBase); err != nil {
		return err
	}
	vectorStore, err := utils.GetVectorStore(ctx)
	if err != nil {
		return fmt.Errorf("初始化向量存储失败: %v", err)
	}

	// 重新向量化内容：剥离附件标签，避免 URL 噪声污染向量
	embedding, err := vectorStore.EmbedText(ctx, utils.BuildEmbeddingText(content))
	if err != nil {
		return fmt.Errorf("向量化失败: %v", err)
	}

	// 更新数据库记录
	oldLength := len([]rune(chunk.Content))
	if err := global.GVA_DB.Model(&chunk).Updates(map[string]interface{}{
		"content":   content,
		"embedding": embedding,
	}).Error; err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBaseID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceChunk,
		ResourceID:      chunk.ID,
		Action:          model.ActivityActionChunkUpdated,
		Message:         "更新知识块",
		Detail:          fmt.Sprintf("内容长度：%d -> %d", oldLength, len([]rune(content))),
		DocumentID:      uintPtr(chunk.DocumentID),
		ChunkID:         uintPtr(chunk.ID),
		OperatorID:      uintPtr(sys_utils.GetUserID(c)),
	})

	return nil
}

// DeleteChunk 删除文档块
func (s *ChunkService) DeleteChunk(c *gin.Context, req request.DeleteChunkRequest) error {
	knowledgeBaseID, err := s.getKnowledgeBaseID(req)
	if err != nil {
		return err
	}

	knowledgeBase, err := s.CheckKnowledgeBaseAuth(c, knowledgeBaseID, true)
	if err != nil {
		return err
	}

	var chunk model.Chunk
	if err := global.GVA_DB.First(&chunk, req.ChunkID).Error; err != nil {
		return fmt.Errorf("不存在的文档块 %v", err)
	}

	// 直接删除数据库记录（向量存储在同一行，会一起删除）
	if err := global.GVA_DB.Delete(&chunk).Error; err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBaseID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceChunk,
		ResourceID:      chunk.ID,
		Action:          model.ActivityActionChunkDeleted,
		Message:         "删除知识块",
		Detail:          fmt.Sprintf("内容长度：%d", len(chunk.Content)),
		DocumentID:      uintPtr(chunk.DocumentID),
		ChunkID:         uintPtr(chunk.ID),
		OperatorID:      uintPtr(sys_utils.GetUserID(c)),
		ChunkDelta:      -1,
	})

	return nil
}

// BatchDeleteChunks 批量删除文档块
func (s *ChunkService) BatchDeleteChunks(c *gin.Context, req request.BatchDeleteChunksRequest) error {
	if len(req.ChunkIDs) == 0 {
		return nil
	}

	var chunks []model.Chunk
	if err := global.GVA_DB.Where("id IN ?", req.ChunkIDs).Find(&chunks).Error; err != nil {
		return err
	}
	if len(chunks) == 0 {
		return nil
	}

	type deleteLogContext struct {
		OrgID *uint
		Count int64
	}

	authedKnowledgeBases := make(map[uint]deleteLogContext, len(chunks))
	for _, chunk := range chunks {
		info, ok := authedKnowledgeBases[chunk.KnowledgeBaseID]
		if !ok {
			knowledgeBase, err := s.CheckKnowledgeBaseAuth(c, chunk.KnowledgeBaseID, true)
			if err != nil {
				return err
			}
			info.OrgID = knowledgeBase.OrgID
		}
		info.Count++
		authedKnowledgeBases[chunk.KnowledgeBaseID] = info
	}

	// 批量删除数据库记录
	if err := global.GVA_DB.Where("id IN ?", req.ChunkIDs).Delete(&model.Chunk{}).Error; err != nil {
		return err
	}

	operatorID := uintPtr(sys_utils.GetUserID(c))
	for knowledgeBaseID, info := range authedKnowledgeBases {
		KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
			KnowledgeBaseID: knowledgeBaseID,
			OrgID:           info.OrgID,
			ResourceType:    model.ActivityResourceChunk,
			Action:          model.ActivityActionChunkDeleted,
			Message:         fmt.Sprintf("批量删除知识块 %d 个", info.Count),
			Detail:          fmt.Sprintf("批量删除 chunkIDs：%v", req.ChunkIDs),
			OperatorID:      operatorID,
			ChunkDelta:      -info.Count,
		})
	}

	return nil
}

// BatchCreateChunkBase 批量创建文档块基础方法
func (s *ChunkService) BatchCreateChunkBase(ctx context.Context, docs []*schema.Document, knowledgeBase model.KnowledgeBase, documentID uint) (int64, error) {
	if len(docs) == 0 {
		return 0, fmt.Errorf("文档列表为空")
	}

	// 过滤和验证文档内容
	validDocs := make([]*schema.Document, 0, len(docs))
	for i, doc := range docs {
		if doc == nil {
			global.GVA_LOG.Warn("跳过空文档", zap.Int("index", i))
			continue
		}

		content := strings.TrimSpace(doc.Content)
		if len(content) == 0 {
			global.GVA_LOG.Warn("跳过空内容文档", zap.Int("index", i))
			continue
		}

		if len(content) < 10 {
			global.GVA_LOG.Warn("跳过内容过短的文档", zap.Int("index", i), zap.Int("length", len(content)))
			continue
		}

		doc.Content = content
		validDocs = append(validDocs, doc)
	}

	if len(validDocs) == 0 {
		return 0, fmt.Errorf("没有有效的文档内容可以处理")
	}
	if err := requireKnowledgeAIBalance(ctx, knowledgeBase); err != nil {
		return 0, err
	}

	// 获取向量存储
	vectorStore, err := utils.GetVectorStore(ctx)
	if err != nil {
		return 0, fmt.Errorf("初始化向量存储失败: %v", err)
	}

	// 提取文本内容（向量化输入剥离附件标签，存库内容保留原文）
	texts := make([]string, len(validDocs))
	for i, doc := range validDocs {
		texts[i] = utils.BuildEmbeddingText(doc.Content)
	}

	// 批量向量化
	embeddings, err := vectorStore.EmbedTexts(ctx, texts)
	if err != nil {
		return 0, fmt.Errorf("批量向量化失败: %v", err)
	}

	// 准备批量插入到数据库的文档块
	chunks := make([]model.Chunk, len(validDocs))
	for i, item := range validDocs {
		chunks[i] = model.Chunk{
			DocumentID:      documentID,
			KnowledgeBaseID: knowledgeBase.ID,
			Content:         item.Content,
			Embedding:       embeddings[i],
		}
	}

	if err := global.GVA_DB.Create(&chunks).Error; err != nil {
		return 0, err
	}

	return int64(len(chunks)), nil
}

// BatchCreateChunk 批量创建文档块
func (s *ChunkService) BatchCreateChunk(c *gin.Context, req request.BatchCreateChunkRequest) error {
	if len(req.Chunks) == 0 {
		return fmt.Errorf("请求数据为空")
	}

	knowledgeBaseID, err := s.getKnowledgeBaseID(req)
	if err != nil {
		return err
	}

	knowledgeBase, err := s.CheckKnowledgeBaseAuth(c, knowledgeBaseID, true)
	if err != nil {
		return err
	}

	ctx := c.Request.Context()

	// 准备文档列表用于向量化
	docs := make([]*schema.Document, len(req.Chunks))
	for i, item := range req.Chunks {
		docs[i] = &schema.Document{
			Content: item.Content,
		}
	}

	createdChunkCount, err := s.BatchCreateChunkBase(ctx, docs, knowledgeBase, req.Chunks[0].DocumentID)
	if err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBase.ID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceChunk,
		Action:          model.ActivityActionChunkCreated,
		Message:         fmt.Sprintf("批量新增知识块 %d 个", len(req.Chunks)),
		Detail:          fmt.Sprintf("所属文档：%d", req.Chunks[0].DocumentID),
		DocumentID:      uintPtr(req.Chunks[0].DocumentID),
		OperatorID:      uintPtr(sys_utils.GetUserID(c)),
		ChunkDelta:      createdChunkCount,
	})

	return nil
}
