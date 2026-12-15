package knowledge_base

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/utils"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type QaService struct{}

var QaServiceApp = new(QaService)

type qaQuestionDraft struct {
	Question           string
	QuestionNormalized string
	IsPrimary          bool
}

func normalizeQuestionText(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
}

func splitSimilarQuestions(raw string) []string {
	return strings.FieldsFunc(raw, func(r rune) bool {
		return r == '|' || r == ';' || r == '；' || r == '\n' || r == '\r'
	})
}

func buildQaQuestionDrafts(standardQuestion string, similarQuestions []string, existingQuestions []string, mergeExisting bool) ([]qaQuestionDraft, error) {
	standardQuestion = strings.TrimSpace(standardQuestion)
	if standardQuestion == "" {
		return nil, fmt.Errorf("标准问不能为空")
	}

	standardNormalized := normalizeQuestionText(standardQuestion)
	if standardNormalized == "" {
		return nil, fmt.Errorf("标准问不能为空")
	}

	candidates := []string{standardQuestion}
	if mergeExisting {
		candidates = append(candidates, existingQuestions...)
	}
	candidates = append(candidates, similarQuestions...)

	seen := map[string]struct{}{}
	drafts := make([]qaQuestionDraft, 0, len(candidates))
	for _, candidate := range candidates {
		question := strings.TrimSpace(candidate)
		if question == "" {
			continue
		}
		normalized := normalizeQuestionText(question)
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		drafts = append(drafts, qaQuestionDraft{
			Question:           question,
			QuestionNormalized: normalized,
			IsPrimary:          normalized == standardNormalized,
		})
	}

	if len(drafts) == 0 {
		return nil, fmt.Errorf("至少提供一个有效问题")
	}
	return drafts, nil
}

func (s *QaService) getQaKnowledgeBase(c *gin.Context, knowledgeBaseID uint, isEdit bool) (model.KnowledgeBase, error) {
	knowledgeBase, err := ChunkServiceApp.CheckKnowledgeBaseAuth(c, knowledgeBaseID, isEdit)
	if err != nil {
		return model.KnowledgeBase{}, err
	}
	if knowledgeBase.ContentType == "" {
		knowledgeBase.ContentType = model.KnowledgeBaseContentTypeDocument
	}
	if knowledgeBase.ContentType != model.KnowledgeBaseContentTypeQA {
		return model.KnowledgeBase{}, fmt.Errorf("当前知识库不是QA知识库")
	}
	return knowledgeBase, nil
}

func (s *QaService) saveQaItemTx(ctx context.Context, tx *gorm.DB, knowledgeBase model.KnowledgeBase, item *model.QaItem, standardQuestion string, similarQuestions []string, answer string, operatorID uint, mergeExisting bool) (bool, int64, int, error) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return false, 0, 0, fmt.Errorf("答案不能为空")
	}

	var existingQuestions []string
	if item != nil && item.ID > 0 && mergeExisting {
		var questionRows []model.QaQuestion
		if err := tx.Where("qa_item_id = ?", item.ID).Order("is_primary DESC, id ASC").Find(&questionRows).Error; err != nil {
			return false, 0, 0, err
		}
		existingQuestions = make([]string, 0, len(questionRows))
		for _, questionRow := range questionRows {
			existingQuestions = append(existingQuestions, questionRow.Question)
		}
	}

	drafts, err := buildQaQuestionDrafts(standardQuestion, similarQuestions, existingQuestions, mergeExisting)
	if err != nil {
		return false, 0, 0, err
	}

	questions := make([]string, 0, len(drafts))
	totalQuestionLength := int64(0)
	for _, draft := range drafts {
		questions = append(questions, draft.Question)
		totalQuestionLength += int64(len(draft.Question))
	}
	if err := requireKnowledgeAIBalance(ctx, knowledgeBase); err != nil {
		return false, 0, 0, err
	}

	vectorStore, err := utils.GetVectorStore(ctx)
	if err != nil {
		return false, 0, 0, fmt.Errorf("初始化向量存储失败: %v", err)
	}

	vectors, err := vectorStore.EmbedTexts(ctx, questions)
	if err != nil {
		return false, 0, 0, fmt.Errorf("问题向量化失败: %v", err)
	}

	created := item == nil || item.ID == 0
	if created {
		if item == nil {
			item = &model.QaItem{}
		}
		item.KnowledgeBaseID = knowledgeBase.ID
		item.StandardQuestion = strings.TrimSpace(standardQuestion)
		item.StandardQuestionNormalized = normalizeQuestionText(standardQuestion)
		item.Answer = answer
		item.CreatedBy = operatorID
		item.UpdatedBy = operatorID
		if err := tx.Create(item).Error; err != nil {
			return false, 0, 0, err
		}
	} else {
		updates := map[string]any{
			"standard_question":            strings.TrimSpace(standardQuestion),
			"standard_question_normalized": normalizeQuestionText(standardQuestion),
			"answer":                       answer,
			"updated_by":                   operatorID,
		}
		if err := tx.Model(&model.QaItem{}).Where("id = ?", item.ID).Updates(updates).Error; err != nil {
			return false, 0, 0, err
		}
	}

	if err := tx.Where("qa_item_id = ?", item.ID).Delete(&model.QaQuestion{}).Error; err != nil {
		return false, 0, 0, err
	}

	questionModels := make([]model.QaQuestion, 0, len(drafts))
	for index, draft := range drafts {
		questionModels = append(questionModels, model.QaQuestion{
			QaItemID:           item.ID,
			KnowledgeBaseID:    knowledgeBase.ID,
			Question:           draft.Question,
			QuestionNormalized: draft.QuestionNormalized,
			IsPrimary:          draft.IsPrimary,
			Embedding:          vectors[index],
		})
	}

	if len(questionModels) > 0 {
		if err := tx.Create(&questionModels).Error; err != nil {
			return false, 0, 0, err
		}
	}

	return created, totalQuestionLength, len(questionModels), nil
}

func (s *QaService) CreateQaItem(c *gin.Context, req request.CreateQaItemRequest) error {
	knowledgeBase, err := s.getQaKnowledgeBase(c, req.KnowledgeBaseID, true)
	if err != nil {
		return err
	}

	operatorID := sys_utils.GetUserID(c)
	ctx := c.Request.Context()
	var qaItem model.QaItem
	var questionCount int
	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		created, _, count, saveErr := s.saveQaItemTx(ctx, tx, knowledgeBase, &qaItem, req.StandardQuestion, req.SimilarQuestions, req.Answer, operatorID, false)
		if saveErr != nil {
			return saveErr
		}
		if !created {
			return fmt.Errorf("创建QA失败")
		}
		questionCount = count
		return nil
	}); err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBase.ID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceQaItem,
		ResourceID:      qaItem.ID,
		Action:          model.ActivityActionQaItemCreated,
		Message:         fmt.Sprintf("新增QA问答「%s」", qaItem.StandardQuestion),
		Detail:          fmt.Sprintf("问题数：%d", questionCount),
		OperatorID:      uintPtr(operatorID),
	})

	return nil
}

func (s *QaService) UpdateQaItem(c *gin.Context, req request.UpdateQaItemRequest) error {
	var qaItem model.QaItem
	if err := global.GVA_DB.First(&qaItem, req.ID).Error; err != nil {
		return fmt.Errorf("查询QA问答失败: %v", err)
	}

	knowledgeBase, err := s.getQaKnowledgeBase(c, qaItem.KnowledgeBaseID, true)
	if err != nil {
		return err
	}

	operatorID := sys_utils.GetUserID(c)
	ctx := c.Request.Context()
	var questionCount int
	beforeQuestion := qaItem.StandardQuestion
	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		_, _, count, saveErr := s.saveQaItemTx(ctx, tx, knowledgeBase, &qaItem, req.StandardQuestion, req.SimilarQuestions, req.Answer, operatorID, false)
		if saveErr != nil {
			return saveErr
		}
		questionCount = count
		return nil
	}); err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBase.ID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceQaItem,
		ResourceID:      qaItem.ID,
		Action:          model.ActivityActionQaItemUpdated,
		Message:         fmt.Sprintf("更新QA问答「%s」", strings.TrimSpace(req.StandardQuestion)),
		Detail:          fmt.Sprintf("标准问：%s -> %s\n问题数：%d", beforeQuestion, strings.TrimSpace(req.StandardQuestion), questionCount),
		OperatorID:      uintPtr(operatorID),
	})

	return nil
}

func (s *QaService) DeleteQaItem(c *gin.Context, id uint) error {
	var qaItem model.QaItem
	if err := global.GVA_DB.First(&qaItem, id).Error; err != nil {
		return fmt.Errorf("查询QA问答失败: %v", err)
	}

	knowledgeBase, err := s.getQaKnowledgeBase(c, qaItem.KnowledgeBaseID, true)
	if err != nil {
		return err
	}

	var questionCount int64
	if err := global.GVA_DB.Model(&model.QaQuestion{}).Where("qa_item_id = ?", qaItem.ID).Count(&questionCount).Error; err != nil {
		return err
	}

	if err := global.GVA_DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("qa_item_id = ?", qaItem.ID).Delete(&model.QaQuestion{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&qaItem).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBase.ID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceQaItem,
		ResourceID:      qaItem.ID,
		Action:          model.ActivityActionQaItemDeleted,
		Message:         fmt.Sprintf("删除QA问答「%s」", qaItem.StandardQuestion),
		Detail:          fmt.Sprintf("删除问题数：%d", questionCount),
		OperatorID:      uintPtr(sys_utils.GetUserID(c)),
	})

	return nil
}

func (s *QaService) GetQaItem(c *gin.Context, id uint) (model.QaItem, error) {
	var qaItem model.QaItem
	if err := global.GVA_DB.Preload("Questions", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("is_primary DESC, id ASC")
	}).First(&qaItem, id).Error; err != nil {
		return model.QaItem{}, fmt.Errorf("查询QA问答失败: %v", err)
	}

	if _, err := s.getQaKnowledgeBase(c, qaItem.KnowledgeBaseID, false); err != nil {
		return model.QaItem{}, err
	}
	qaItem.QuestionCount = int64(len(qaItem.Questions))
	return qaItem, nil
}

func (s *QaService) GetQaItemList(c *gin.Context, req request.GetQaItemListRequest) (list []model.QaItem, total int64, err error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	if _, err := s.getQaKnowledgeBase(c, req.KnowledgeBaseID, false); err != nil {
		return nil, 0, err
	}

	db := global.GVA_DB.Model(&model.QaItem{}).Where("knowledge_base_id = ?", req.KnowledgeBaseID)
	if req.Keyword != "" {
		keyword := "%" + strings.TrimSpace(req.Keyword) + "%"
		db = db.Where("standard_question LIKE ? OR answer LIKE ?", keyword, keyword)
	}

	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := req.PageSize * (req.Page - 1)
	if err := db.Order("updated_at DESC").Limit(req.PageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	if len(list) == 0 {
		return list, total, nil
	}

	itemIDs := make([]uint, 0, len(list))
	for _, item := range list {
		itemIDs = append(itemIDs, item.ID)
	}

	type questionCountRow struct {
		QaItemID uint  `gorm:"column:qa_item_id"`
		Count    int64 `gorm:"column:count"`
	}
	var countRows []questionCountRow
	if err := global.GVA_DB.Model(&model.QaQuestion{}).
		Select("qa_item_id, COUNT(*) AS count").
		Where("qa_item_id IN ?", itemIDs).
		Group("qa_item_id").
		Scan(&countRows).Error; err != nil {
		return nil, 0, err
	}

	countMap := make(map[uint]int64, len(countRows))
	for _, row := range countRows {
		countMap[row.QaItemID] = row.Count
	}
	for index := range list {
		list[index].QuestionCount = countMap[list[index].ID]
	}

	return list, total, nil
}

func (s *QaService) ImportQaCsv(c *gin.Context, knowledgeBaseID uint, file io.Reader) (request.ImportQaCsvResult, error) {
	result := request.ImportQaCsvResult{Errors: []request.QaImportError{}}

	knowledgeBase, err := s.getQaKnowledgeBase(c, knowledgeBaseID, true)
	if err != nil {
		return result, err
	}

	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		return result, fmt.Errorf("读取CSV文件失败: %w", err)
	}
	if len(rows) < 2 {
		return result, fmt.Errorf("CSV文件为空或只有表头")
	}

	if len(rows[0]) > 0 {
		rows[0][0] = strings.TrimPrefix(rows[0][0], "\xEF\xBB\xBF")
	}

	ctx := c.Request.Context()
	operatorID := sys_utils.GetUserID(c)
	totalQuestionLength := int64(0)

	for index, row := range rows[1:] {
		rowNum := index + 2
		if len(row) < 3 {
			result.Failed++
			result.Errors = append(result.Errors, request.QaImportError{Row: rowNum, Message: "列数不足，至少需要标准问、相似问、答案"})
			continue
		}

		standardQuestion := strings.TrimSpace(row[0])
		answer := strings.TrimSpace(row[2])
		if standardQuestion == "" {
			result.Failed++
			result.Errors = append(result.Errors, request.QaImportError{Row: rowNum, Message: "标准问不能为空"})
			continue
		}
		if answer == "" {
			result.Failed++
			result.Errors = append(result.Errors, request.QaImportError{Row: rowNum, Message: "答案不能为空"})
			continue
		}

		similarQuestions := splitSimilarQuestions(row[1])
		normalized := normalizeQuestionText(standardQuestion)
		var existing model.QaItem
		findErr := global.GVA_DB.Where("knowledge_base_id = ? AND standard_question_normalized = ?", knowledgeBaseID, normalized).First(&existing).Error
		if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
			result.Failed++
			result.Errors = append(result.Errors, request.QaImportError{Row: rowNum, Message: "查询重复问答失败"})
			continue
		}

		var embeddedLength int64
		if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if findErr == nil && existing.ID > 0 {
				_, length, _, saveErr := s.saveQaItemTx(ctx, tx, knowledgeBase, &existing, standardQuestion, similarQuestions, answer, operatorID, true)
				embeddedLength = length
				return saveErr
			}

			var qaItem model.QaItem
			_, length, _, saveErr := s.saveQaItemTx(ctx, tx, knowledgeBase, &qaItem, standardQuestion, similarQuestions, answer, operatorID, false)
			embeddedLength = length
			return saveErr
		}); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, request.QaImportError{Row: rowNum, Message: err.Error()})
			continue
		}

		totalQuestionLength += embeddedLength
		result.Success++
	}

	if result.Success > 0 && knowledgeBase.OrgID != nil && *knowledgeBase.OrgID > 0 {
		cents, _ := mmService.EmbeddingPoints(context.Background(), int(totalQuestionLength))
		if cents < 1 {
			cents = 1
		}

		pointsReq := orgReqModel.PointsRequest{
			OrgNodeId:       *knowledgeBase.OrgID,
			Points:          cents,
			TransactionType: utils.TransactionImportQA,
			OperatorID:      operatorID,
			OperatorType:    "user", // 操作者本人(GetUserID)，纳入个人配额
			Source:          utils.SourceKnowledgeBase,
			Remarks:         fmt.Sprintf("导入QA知识库，知识库: %s，成功: %d，失败: %d", knowledgeBase.Name, result.Success, result.Failed),
		}

		if deductErr := orgService.Service.Organizational.DeductPoints(pointsReq); deductErr != nil {
			global.GVA_LOG.Error("QA导入积分扣除失败", zap.Error(deductErr))
		}
	}

	if result.Success > 0 {
		KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
			KnowledgeBaseID: knowledgeBase.ID,
			OrgID:           knowledgeBase.OrgID,
			ResourceType:    model.ActivityResourceQaItem,
			Action:          model.ActivityActionQaItemImported,
			Message:         fmt.Sprintf("批量导入QA问答 %d 条", result.Success),
			Detail:          fmt.Sprintf("失败 %d 条", result.Failed),
			OperatorID:      uintPtr(operatorID),
		})
	}
	if result.Failed > 0 {
		KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
			KnowledgeBaseID: knowledgeBase.ID,
			OrgID:           knowledgeBase.OrgID,
			ResourceType:    model.ActivityResourceQaItem,
			Action:          model.ActivityActionQaItemImportErr,
			Level:           model.ActivityLevelError,
			Message:         fmt.Sprintf("QA导入失败 %d 条", result.Failed),
			Detail:          fmt.Sprintf("成功 %d 条", result.Success),
			OperatorID:      uintPtr(operatorID),
		})
	}

	return result, nil
}

func (s *QaService) GenerateQaTemplate() (*bytes.Buffer, error) {
	buf := &bytes.Buffer{}
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(buf)
	if err := writer.Write([]string{"标准问", "相似问", "答案"}); err != nil {
		return nil, fmt.Errorf("写入模板表头失败: %w", err)
	}
	if err := writer.Write([]string{"如何退款", "退款怎么申请|我要退款", "请在订单页提交退款申请"}); err != nil {
		return nil, fmt.Errorf("写入模板示例失败: %w", err)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("生成模板失败: %w", err)
	}
	return buf, nil
}

func (s *QaService) ExportQaCsv(c *gin.Context, knowledgeBaseID uint) (*bytes.Buffer, string, error) {
	knowledgeBase, err := s.getQaKnowledgeBase(c, knowledgeBaseID, false)
	if err != nil {
		return nil, "", err
	}

	var qaItems []model.QaItem
	if err := global.GVA_DB.
		Preload("Questions", func(tx *gorm.DB) *gorm.DB {
			return tx.Where("deleted_at IS NULL").Order("is_primary DESC, id ASC")
		}).
		Where("knowledge_base_id = ?", knowledgeBaseID).
		Order("id ASC").
		Find(&qaItems).Error; err != nil {
		return nil, "", fmt.Errorf("查询QA问答失败: %w", err)
	}

	buf := &bytes.Buffer{}
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(buf)
	if err := writer.Write([]string{"标准问", "相似问", "答案"}); err != nil {
		return nil, "", fmt.Errorf("写入导出表头失败: %w", err)
	}

	for _, qaItem := range qaItems {
		similarQuestions := make([]string, 0, len(qaItem.Questions))
		for _, question := range qaItem.Questions {
			if question.IsPrimary {
				continue
			}
			similarQuestions = append(similarQuestions, question.Question)
		}

		if err := writer.Write([]string{
			qaItem.StandardQuestion,
			strings.Join(similarQuestions, "|"),
			qaItem.Answer,
		}); err != nil {
			return nil, "", fmt.Errorf("写入导出内容失败: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, "", fmt.Errorf("导出CSV失败: %w", err)
	}

	fileName := fmt.Sprintf("qa_knowledge_%d_export.csv", knowledgeBase.ID)
	return buf, fileName, nil
}
