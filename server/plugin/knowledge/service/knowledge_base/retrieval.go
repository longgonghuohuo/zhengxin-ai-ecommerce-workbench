package knowledge_base

import (
	"context"
	"fmt"
	"math"
	"sort"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/response"
	utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/utils"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

type retrieveExecutionResult struct {
	Results        []*response.RetrieveKBResponse
	RawResultCount int
}

func normalizeRetrieveRequest(req *request.RetrieveRequest) {
	if req.TopK <= 0 {
		req.TopK = 5
	}
	if req.ScoreThreshold <= 0 || req.ScoreThreshold > 1 {
		req.ScoreThreshold = 0.5
	}
}

func (s *KnowledgeBaseService) executeRetrieve(
	ctx context.Context,
	kbs []model.KnowledgeBase,
	req *request.RetrieveRequest,
) (*retrieveExecutionResult, error) {
	if req.Query == "" {
		return nil, fmt.Errorf("查询内容不能为空")
	}

	normalizeRetrieveRequest(req)

	vectorStore, err := utils.GetVectorStore(ctx)
	if err != nil {
		return nil, fmt.Errorf("初始化向量存储失败: %v", err)
	}

	documentKbIDs := make([]uint, 0, len(kbs))
	qaKbIDs := make([]uint, 0, len(kbs))
	kbMap := make(map[uint]model.KnowledgeBase, len(kbs))
	for _, kb := range kbs {
		if kb.ContentType == "" {
			kb.ContentType = model.KnowledgeBaseContentTypeDocument
		}
		kbMap[kb.ID] = kb
		if kb.ContentType == model.KnowledgeBaseContentTypeQA {
			qaKbIDs = append(qaKbIDs, kb.ID)
			continue
		}
		documentKbIDs = append(documentKbIDs, kb.ID)
	}

	documentResults := make([]utils.ChunkSearchResult, 0)
	if len(documentKbIDs) > 0 {
		documentResults, err = vectorStore.SearchChunks(ctx, req.Query, documentKbIDs, req.TopK, req.ScoreThreshold)
		if err != nil {
			return nil, fmt.Errorf("搜索文档知识库失败: %v", err)
		}
	}

	qaResults := make([]utils.QaQuestionSearchResult, 0)
	if len(qaKbIDs) > 0 {
		qaResults, err = vectorStore.SearchQaQuestions(ctx, req.Query, qaKbIDs, req.TopK, req.ScoreThreshold)
		if err != nil {
			return nil, fmt.Errorf("搜索QA知识库失败: %v", err)
		}
	}

	totalResultCount := len(documentResults) + len(qaResults)

	documentIDs := make([]uint, 0, len(documentResults))
	for _, result := range documentResults {
		if result.DocumentID > 0 {
			documentIDs = append(documentIDs, result.DocumentID)
		}
	}

	qaItemIDs := make([]uint, 0, len(qaResults))
	for _, result := range qaResults {
		if result.QaItemID > 0 {
			qaItemIDs = append(qaItemIDs, result.QaItemID)
		}
	}

	var documentMap map[uint]*model.Document
	if len(documentIDs) > 0 {
		var documents []model.Document
		if err := global.GVA_DB.WithContext(ctx).Where("id IN ?", documentIDs).Find(&documents).Error; err != nil {
			global.GVA_LOG.Error("查询相关文档信息失败", zap.Error(err), zap.Uints("documentIDs", documentIDs))
		} else {
			documentMap = make(map[uint]*model.Document, len(documents))
			for i := range documents {
				documentMap[documents[i].ID] = &documents[i]
			}
		}
	}

	var qaItemMap map[uint]*model.QaItem
	if len(qaItemIDs) > 0 {
		var qaItems []model.QaItem
		if err := global.GVA_DB.WithContext(ctx).Where("id IN ?", qaItemIDs).Find(&qaItems).Error; err != nil {
			global.GVA_LOG.Error("查询相关QA信息失败", zap.Error(err), zap.Uints("qaItemIDs", qaItemIDs))
		} else {
			qaItemMap = make(map[uint]*model.QaItem, len(qaItems))
			for i := range qaItems {
				qaItemMap[qaItems[i].ID] = &qaItems[i]
			}
		}
	}

	type retrievalEntry struct {
		score float64
		resp  *response.RetrieveKBResponse
	}

	results := make([]retrievalEntry, 0, totalResultCount)
	for _, result := range documentResults {
		kb, exists := kbMap[result.KnowledgeBaseID]
		if !exists {
			global.GVA_LOG.Error("找不到知识库记录", zap.Uint("knowledgeBaseID", result.KnowledgeBaseID))
			continue
		}

		var documentInfo *model.Document
		if documentMap != nil && result.DocumentID > 0 {
			documentInfo = documentMap[result.DocumentID]
		}

		resp := &response.RetrieveKBResponse{
			ID:               kb.ID,
			CreatedAt:        kb.CreatedAt,
			UpdatedAt:        kb.UpdatedAt,
			Name:             kb.Name,
			Score:            math.Max(0, math.Min(1, result.Score)),
			Query:            req.Query,
			Source:           int(result.ID),
			ResourceType:     "chunk",
			ResourceID:       result.ID,
			Document:         result.Content,
			KB:               kb,
			DocumentInfo:     documentInfo,
			StandardQuestion: "",
			MatchedQuestion:  "",
			Answer:           "",
		}
		results = append(results, retrievalEntry{score: resp.Score, resp: resp})
	}

	for _, result := range qaResults {
		kb, exists := kbMap[result.KnowledgeBaseID]
		if !exists {
			global.GVA_LOG.Error("找不到QA知识库记录", zap.Uint("knowledgeBaseID", result.KnowledgeBaseID))
			continue
		}

		qaItem := qaItemMap[result.QaItemID]
		if qaItem == nil {
			continue
		}

		qaItemID := qaItem.ID
		resp := &response.RetrieveKBResponse{
			ID:               kb.ID,
			CreatedAt:        qaItem.CreatedAt,
			UpdatedAt:        qaItem.UpdatedAt,
			Name:             kb.Name,
			Score:            math.Max(0, math.Min(1, result.Score)),
			Query:            req.Query,
			Source:           int(result.ID),
			ResourceType:     "qa",
			ResourceID:       result.ID,
			QaItemID:         &qaItemID,
			StandardQuestion: qaItem.StandardQuestion,
			MatchedQuestion:  result.Question,
			Answer:           qaItem.Answer,
			Document:         qaItem.Answer,
			KB:               kb,
		}
		results = append(results, retrievalEntry{score: resp.Score, resp: resp})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].score == results[j].score {
			return results[i].resp.ResourceID > results[j].resp.ResourceID
		}
		return results[i].score > results[j].score
	})

	finalResults := make([]*response.RetrieveKBResponse, 0, len(results))
	for _, item := range results {
		finalResults = append(finalResults, item.resp)
	}
	if req.TopK > 0 && len(finalResults) > req.TopK {
		finalResults = finalResults[:req.TopK]
	}

	return &retrieveExecutionResult{
		Results:        finalResults,
		RawResultCount: totalResultCount,
	}, nil
}

func (s *KnowledgeBaseService) deductRetrievePoints(
	orgID uint,
	operatorID uint,
	req *request.RetrieveRequest,
	totalResultCount int,
) {
	if totalResultCount <= 0 || orgID == 0 || operatorID == 0 {
		return
	}

	queryLength := len(req.Query)
	// 按默认嵌入模型真实价 × 服务商倍率计费（分）；未配价/失败回退最小 1 分
	cents, _ := mmService.EmbeddingPoints(context.Background(), queryLength)
	if cents < 1 {
		cents = 1
	}

	remarks := fmt.Sprintf(
		"检索知识库, 查询: %s, 知识库IDs: %v, 结果数量: %d, 查询长度: %d字符",
		req.Query,
		req.KnowledgeBaseIDs,
		totalResultCount,
		queryLength,
	)

	pointsReq := orgReqModel.PointsRequest{
		OrgNodeId:       orgID,
		Points:          cents,
		TransactionType: utils.TransactionRetrieveKB,
		OperatorID:      operatorID,
		OperatorType:    "user", // 检索发起人本人，纳入个人配额
		Source:          utils.SourceKnowledgeBase,
		Remarks:         remarks,
	}

	if err := orgService.Service.Organizational.DeductPoints(pointsReq); err != nil {
		global.GVA_LOG.Error("积分扣除失败",
			zap.Error(err),
			zap.Uint("orgID", orgID),
			zap.Uint("userID", operatorID),
			zap.String("query", req.Query),
		)
	}
}

// ExecuteInternalRetrieve 免 HTTP 上下文的内部检索入口（供 workflow 知识库检索节点等服务端调用方复用），
// 按单个知识库执行检索并按组织扣除检索积分。
func (s *KnowledgeBaseService) ExecuteInternalRetrieve(
	ctx context.Context,
	kb model.KnowledgeBase,
	req *request.RetrieveRequest,
) ([]*response.RetrieveKBResponse, error) {
	normalizeRetrieveRequest(req)
	req.KnowledgeBaseIDs = []uint{kb.ID}

	execution, err := s.executeRetrieve(ctx, []model.KnowledgeBase{kb}, req)
	if err != nil {
		return nil, err
	}

	if kb.OrgID != nil {
		s.deductRetrievePoints(*kb.OrgID, kb.CreatedBy, req, execution.RawResultCount)
	}

	return execution.Results, nil
}
