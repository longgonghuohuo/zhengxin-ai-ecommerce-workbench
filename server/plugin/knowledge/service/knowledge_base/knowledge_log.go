package knowledge_base

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	kbResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/response"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type KnowledgeLogService struct{}

var KnowledgeLogServiceApp = new(KnowledgeLogService)

type knowledgeActivityDailyRow struct {
	ActivityDate  string `gorm:"column:activity_date"`
	ActivityCount int64  `gorm:"column:activity_count"`
	DocumentDelta int64  `gorm:"column:document_delta"`
	ChunkDelta    int64  `gorm:"column:chunk_delta"`
}

func uintPtr(value uint) *uint {
	if value == 0 {
		return nil
	}
	v := value
	return &v
}

func normalizeKnowledgeActivityLog(entry *model.KnowledgeActivityLog) {
	if entry.Source == "" {
		entry.Source = model.ActivitySourceUser
	}
	if entry.Level == "" {
		entry.Level = model.ActivityLevelInfo
	}
}

func (s *KnowledgeLogService) recordActivityWithDB(db *gorm.DB, entry model.KnowledgeActivityLog) error {
	if db == nil {
		db = global.GVA_DB
	}
	normalizeKnowledgeActivityLog(&entry)
	return db.Create(&entry).Error
}

func (s *KnowledgeLogService) RecordActivity(entry model.KnowledgeActivityLog) error {
	return s.recordActivityWithDB(global.GVA_DB, entry)
}

func (s *KnowledgeLogService) RecordActivityAsync(entry model.KnowledgeActivityLog) {
	if err := s.RecordActivity(entry); err != nil {
		global.GVA_LOG.Warn("记录知识库活动日志失败",
			zap.String("action", entry.Action),
			zap.Uint("knowledge_base_id", entry.KnowledgeBaseID),
			zap.Error(err))
	}
}

func (s *KnowledgeLogService) RecordActivityAsyncWithDB(db *gorm.DB, entry model.KnowledgeActivityLog) {
	if err := s.recordActivityWithDB(db, entry); err != nil {
		global.GVA_LOG.Warn("记录知识库活动日志失败",
			zap.String("action", entry.Action),
			zap.Uint("knowledge_base_id", entry.KnowledgeBaseID),
			zap.Error(err))
	}
}

func parseKnowledgeActivityDateRange(startDate, endDate string) (time.Time, time.Time, error) {
	var start time.Time
	var end time.Time
	var err error

	if startDate != "" {
		start, err = time.ParseInLocation("2006-01-02", startDate, time.Local)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("开始日期格式错误")
		}
	}

	if endDate != "" {
		end, err = time.ParseInLocation("2006-01-02", endDate, time.Local)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("结束日期格式错误")
		}
		end = end.AddDate(0, 0, 1)
	}

	if !start.IsZero() && !end.IsZero() && !start.Before(end) {
		return time.Time{}, time.Time{}, fmt.Errorf("开始日期不能晚于结束日期")
	}

	return start, end, nil
}

func (s *KnowledgeLogService) scopedActivityQuery(c *gin.Context, knowledgeBaseID uint) (*gorm.DB, error) {
	db := global.GVA_DB.Model(&model.KnowledgeActivityLog{})

	if knowledgeBaseID > 0 {
		var knowledgeBase model.KnowledgeBase
		if err := global.GVA_DB.Unscoped().
			Select("id", "org_id").
			First(&knowledgeBase, knowledgeBaseID).Error; err != nil {
			return nil, fmt.Errorf("不存在的知识库 %v", err)
		}
		if !orgService.Service.Organizational.CheckResourcePermission(c, knowledgeBase.OrgID, false) {
			return nil, fmt.Errorf("无权限访问知识库")
		}
		db = db.Where("knowledge_base_id = ?", knowledgeBaseID)
	} else {
		db = orgService.Service.Organizational.ApplyOrgFilter(db, c)
	}

	return db, nil
}

func (s *KnowledgeLogService) applyActivityDateFilters(db *gorm.DB, startDate, endDate string) (*gorm.DB, error) {
	start, end, err := parseKnowledgeActivityDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}
	if !start.IsZero() {
		db = db.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		db = db.Where("created_at < ?", end)
	}
	return db, nil
}

func (s *KnowledgeLogService) GetKnowledgeActivitySummary(c *gin.Context, req request.KnowledgeActivitySummaryRequest) (kbResponse.KnowledgeActivitySummary, error) {
	summary := kbResponse.KnowledgeActivitySummary{
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
	}

	baseQuery, err := s.scopedActivityQuery(c, req.KnowledgeBaseID)
	if err != nil {
		return summary, err
	}

	baseQuery, err = s.applyActivityDateFilters(baseQuery, req.StartDate, req.EndDate)
	if err != nil {
		return summary, err
	}

	if err := baseQuery.Session(&gorm.Session{}).Count(&summary.ActivityCount).Error; err != nil {
		return summary, err
	}

	if err := baseQuery.Session(&gorm.Session{}).
		Where("action = ?", model.ActivityActionDocumentUploaded).
		Count(&summary.UploadCount).Error; err != nil {
		return summary, err
	}

	if err := baseQuery.Session(&gorm.Session{}).
		Where("action = ?", model.ActivityActionDocumentReprocessed).
		Count(&summary.ReprocessCount).Error; err != nil {
		return summary, err
	}

	if err := baseQuery.Session(&gorm.Session{}).
		Where("action = ?", model.ActivityActionDocumentProcessCompleted).
		Count(&summary.SuccessCount).Error; err != nil {
		return summary, err
	}

	if err := baseQuery.Session(&gorm.Session{}).
		Where("action = ?", model.ActivityActionDocumentProcessFailed).
		Count(&summary.FailureCount).Error; err != nil {
		return summary, err
	}

	deleteActions := []string{
		model.ActivityActionKnowledgeBaseDeleted,
		model.ActivityActionDocumentDeleted,
		model.ActivityActionChunkDeleted,
		model.ActivityActionQaItemDeleted,
	}
	if err := baseQuery.Session(&gorm.Session{}).
		Where("action IN ?", deleteActions).
		Count(&summary.DeleteCount).Error; err != nil {
		return summary, err
	}

	chunkEditActions := []string{
		model.ActivityActionChunkCreated,
		model.ActivityActionChunkUpdated,
		model.ActivityActionChunkDeleted,
		model.ActivityActionQaItemCreated,
		model.ActivityActionQaItemUpdated,
		model.ActivityActionQaItemDeleted,
		model.ActivityActionQaItemImported,
	}
	if err := baseQuery.Session(&gorm.Session{}).
		Where("action IN ?", chunkEditActions).
		Count(&summary.ChunkEditCount).Error; err != nil {
		return summary, err
	}

	type actionStatRow struct {
		Action string `gorm:"column:action"`
		Count  int64  `gorm:"column:count"`
	}

	var actionRows []actionStatRow
	if err := baseQuery.Session(&gorm.Session{}).
		Select("action, COUNT(*) AS count").
		Group("action").
		Order("count DESC").
		Scan(&actionRows).Error; err != nil {
		return summary, err
	}

	summary.ActionStats = make([]kbResponse.KnowledgeActivityActionStat, 0, len(actionRows))
	for _, row := range actionRows {
		summary.ActionStats = append(summary.ActionStats, kbResponse.KnowledgeActivityActionStat{
			Action: row.Action,
			Count:  row.Count,
		})
	}

	var dailyRows []knowledgeActivityDailyRow
	if err := baseQuery.Session(&gorm.Session{}).
		Select(`
			TO_CHAR(DATE(created_at), 'YYYY-MM-DD') AS activity_date,
			COUNT(*) AS activity_count,
			COALESCE(SUM(document_delta), 0) AS document_delta,
			COALESCE(SUM(chunk_delta), 0) AS chunk_delta
		`).
		Group("DATE(created_at)").
		Order("DATE(created_at) ASC").
		Scan(&dailyRows).Error; err != nil {
		return summary, err
	}

	summary.ActivityDays = int64(len(dailyRows))

	currentDocumentCount, currentChunkCount, err := s.getCurrentResourceCounts(c, req.KnowledgeBaseID)
	if err != nil {
		return summary, err
	}
	summary.CurrentDocumentCount = currentDocumentCount
	summary.CurrentChunkCount = currentChunkCount

	var totalDocumentDelta int64
	var totalChunkDelta int64
	for _, row := range dailyRows {
		totalDocumentDelta += row.DocumentDelta
		totalChunkDelta += row.ChunkDelta
	}

	runningDocumentCount := currentDocumentCount - totalDocumentDelta
	runningChunkCount := currentChunkCount - totalChunkDelta
	if runningDocumentCount < 0 {
		runningDocumentCount = 0
	}
	if runningChunkCount < 0 {
		runningChunkCount = 0
	}

	summary.Trend = make([]kbResponse.KnowledgeActivityTrendPoint, 0, len(dailyRows))
	for _, row := range dailyRows {
		runningDocumentCount += row.DocumentDelta
		runningChunkCount += row.ChunkDelta
		if runningDocumentCount < 0 {
			runningDocumentCount = 0
		}
		if runningChunkCount < 0 {
			runningChunkCount = 0
		}

		summary.Trend = append(summary.Trend, kbResponse.KnowledgeActivityTrendPoint{
			Date:          row.ActivityDate,
			ActivityCount: row.ActivityCount,
			DocumentCount: runningDocumentCount,
			ChunkCount:    runningChunkCount,
		})
	}

	return summary, nil
}

func (s *KnowledgeLogService) GetKnowledgeActivityList(c *gin.Context, req request.KnowledgeActivityLogSearch) (list []model.KnowledgeActivityLog, total int64, err error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	db, err := s.scopedActivityQuery(c, req.KnowledgeBaseID)
	if err != nil {
		return nil, 0, err
	}

	db, err = s.applyActivityDateFilters(db, req.StartDate, req.EndDate)
	if err != nil {
		return nil, 0, err
	}

	if req.Action != "" {
		db = db.Where("action = ?", req.Action)
	}
	if req.ResourceType != "" {
		db = db.Where("resource_type = ?", req.ResourceType)
	}
	if req.Source != "" {
		db = db.Where("source = ?", req.Source)
	}

	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := req.PageSize * (req.Page - 1)
	err = db.Session(&gorm.Session{}).
		Preload("Operator", func(tx *gorm.DB) *gorm.DB {
			return tx.Select("id", "username", "nick_name", "header_img")
		}).
		Order("created_at DESC").
		Limit(req.PageSize).
		Offset(offset).
		Find(&list).Error

	return list, total, err
}

func (s *KnowledgeLogService) getCurrentResourceCounts(c *gin.Context, knowledgeBaseID uint) (int64, int64, error) {
	documentDB := global.GVA_DB.Model(&model.Document{}).
		Joins("JOIN knowledge_bases ON knowledge_bases.id = kb_documents.knowledge_base_id AND knowledge_bases.deleted_at IS NULL")
	chunkDB := global.GVA_DB.Model(&model.Chunk{}).
		Joins("JOIN knowledge_bases ON knowledge_bases.id = kb_chunks.knowledge_base_id AND knowledge_bases.deleted_at IS NULL")

	if knowledgeBaseID > 0 {
		documentDB = documentDB.Where("kb_documents.knowledge_base_id = ?", knowledgeBaseID)
		chunkDB = chunkDB.Where("kb_chunks.knowledge_base_id = ?", knowledgeBaseID)
	} else {
		documentDB = orgService.Service.Organizational.ApplyOrgFilter(documentDB, c)
		chunkDB = orgService.Service.Organizational.ApplyOrgFilter(chunkDB, c)
	}

	var documentCount int64
	if err := documentDB.Count(&documentCount).Error; err != nil {
		return 0, 0, err
	}

	var chunkCount int64
	if err := chunkDB.Count(&chunkCount).Error; err != nil {
		return 0, 0, err
	}

	return documentCount, chunkCount, nil
}
