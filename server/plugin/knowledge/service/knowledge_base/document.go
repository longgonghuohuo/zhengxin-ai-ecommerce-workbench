package knowledge_base

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino-ext/components/document/loader/file"
	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/components/document/parser"
	"github.com/cloudwego/eino/schema"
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

type DocumentService struct {
	mutex         sync.Mutex
	documentQueue chan uint     // 文档ID队列
	workerPool    chan struct{} // 工作池信号量
	isRunning     bool          // 处理器运行状态
	stopChan      chan struct{} // 停止信号
}

var DocumentServiceApp = new(DocumentService)

// createSplitterConfigFromDocument 根据Document配置创建SplitterConfig
func (s *DocumentService) createSplitterConfigFromDocument(doc *model.Document) request.SplitterConfig {
	config := request.SplitterConfig{
		Type:        doc.SplitterType,
		ChunkSize:   doc.ChunkSize,
		OverlapSize: doc.OverlapSize,
	}

	// 反序列化自定义分隔符
	if doc.CustomSeparators != "" {
		config.CustomSeparators = utils.DeserializeSeparators(doc.CustomSeparators)
	}

	// 如果配置为空或无效，使用默认配置
	if config.Type == "" {
		defaultConfig := utils.GetDefaultSplitterConfig()
		return defaultConfig
	}

	return config
}

// parseAndChunkDocument 解析文档并分块
func (s *DocumentService) parseAndChunkDocument(doc *model.Document) ([]*schema.Document, int, error) {
	ctx := context.Background()
	fileExt, err := utils.RemoteFileExtension(doc.FilePath)
	if err != nil {
		return nil, 0, err
	}

	// 获取切割器配置
	splitterConfig := s.createSplitterConfigFromDocument(doc)

	// 如果不是txt或markdown文件，需要先转换为markdown
	if fileExt != ".txt" && fileExt != ".md" && fileExt != ".markdown" {
		// 转换为markdown
		markdown, total, err := utils.File2Markdown(ctx, doc.FilePath)
		if err != nil {
			return nil, 0, fmt.Errorf("转换为Markdown失败: %v", err)
		}

		defer func() {
			// 只回写页数；状态保持 Importing，等分块+向量化真正落库后
			// 再由 processDocumentById 统一置为 Completed。
			// （此处提前置 Completed 会出现「显示已完成但 0 分块」的窗口）
			doc.Total = total
			if err := global.GVA_DB.Model(&doc).Update("total", total).Error; err != nil {
				global.GVA_LOG.Error("更新文档页数失败", zap.Uint("document_id", doc.ID), zap.Error(err))
			}
		}()
		docs := []*schema.Document{
			{
				ID:      fmt.Sprintf("%d", doc.ID),
				Content: markdown,
				MetaData: map[string]interface{}{
					"source": doc.FilePath,
				},
			},
		}

		// 使用工厂创建切割器
		factory := &utils.SplitterFactory{}
		splitter, err := factory.CreateSplitter(splitterConfig.Type)
		if err != nil {
			return nil, 0, fmt.Errorf("创建切割器失败: %v", err)
		}

		// 验证配置
		if err := splitter.ValidateConfig(splitterConfig); err != nil {
			return nil, 0, fmt.Errorf("切割器配置无效: %v", err)
		}

		// 执行切割
		chunkedDocs, err := splitter.Split(ctx, docs, splitterConfig)
		if err != nil {
			return nil, 0, fmt.Errorf("文档切割失败: %v", err)
		}
		return chunkedDocs, total, nil
	} else {
		tmpFile, err := os.CreateTemp("", "knowledge-document-*"+fileExt)
		if err != nil {
			return nil, 0, fmt.Errorf("创建临时文件失败: %v", err)
		}
		filePath := tmpFile.Name()
		defer os.Remove(filePath)

		resp, err := utils.OpenRemoteFile(ctx, doc.FilePath)
		if err != nil {
			tmpFile.Close()
			return nil, 0, fmt.Errorf("下载文件失败: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			tmpFile.Close()
			return nil, 0, fmt.Errorf("下载文件失败: %s", resp.Status)
		}

		// 将响应内容复制到本地文件（多读 1 字节以判定是否超限）
		maxBytes := utils.ProcessorConfigInstance().MaxFileSizeBytes()
		written, err := io.Copy(tmpFile, io.LimitReader(resp.Body, maxBytes+1))
		if err != nil {
			tmpFile.Close()
			return nil, 0, fmt.Errorf("保存文件失败: %v", err)
		}
		if written > maxBytes {
			tmpFile.Close()
			return nil, 0, fmt.Errorf("文件大小超过限制 %d MB",
				utils.ProcessorConfigInstance().OCRThresholds.MaxFileSizeMB)
		}
		if err := tmpFile.Close(); err != nil {
			return nil, 0, fmt.Errorf("关闭临时文件失败: %v", err)
		}

		loader, err := file.NewFileLoader(ctx, &file.FileLoaderConfig{
			UseNameAsID: false, // 是否使用文件名作为文档ID
			Parser:      &parser.TextParser{},
		})
		if err != nil {
			return nil, 0, fmt.Errorf("创建文件加载器失败: %v", err)
		}

		docs, err := loader.Load(ctx, document.Source{
			URI: filePath,
		})

		if err != nil {
			return nil, 0, fmt.Errorf("加载文档失败: %v", err)
		}

		// 对于txt和markdown文件，估算页数（基于文本长度）
		totalPages := 0
		for _, doc := range docs {
			// 假设每2000个字符算一页
			pageSize := 2000
			totalPages += (len(doc.Content) + pageSize - 1) / pageSize
		}

		// 使用工厂创建切割器
		factory := &utils.SplitterFactory{}
		splitter, err := factory.CreateSplitter(splitterConfig.Type)
		if err != nil {
			return nil, 0, fmt.Errorf("创建切割器失败: %v", err)
		}

		// 验证配置
		if err := splitter.ValidateConfig(splitterConfig); err != nil {
			return nil, 0, fmt.Errorf("切割器配置无效: %v", err)
		}

		// 执行切割
		chunkedDocs, err := splitter.Split(ctx, docs, splitterConfig)
		if err != nil {
			return nil, 0, fmt.Errorf("文档切割失败: %v", err)
		}

		// 确保分割后的文档块也有元数据
		for i := range chunkedDocs {
			if chunkedDocs[i].MetaData == nil {
				chunkedDocs[i].MetaData = map[string]any{
					"source": doc.FilePath,
				}
			}
		}

		// 更新文档页数信息
		doc.Total = totalPages
		return chunkedDocs, totalPages, nil
	}
}

// StartDocumentProcessor 启动文档处理器 - 使用工作池+队列模式
func (s *DocumentService) StartDocumentProcessor() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// 如果已经运行，则不再重新启动
	if s.isRunning {
		return
	}

	// 初始化队列和工作池
	s.documentQueue = make(chan uint, 100) // 可以调整队列大小
	s.workerPool = make(chan struct{}, 5)  // 并发工作协程数，可以根据服务器资源调整
	s.stopChan = make(chan struct{})
	s.isRunning = true
	s.recoverInterruptedDocuments()

	// 启动工作协程池
	for i := 0; i < 5; i++ {
		go s.documentWorker()
	}

	go s.enqueueUnprocessedDocuments()

	// 启动定期检查未处理文档的协程
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				// 先回收崩溃实例遗留的超时租约，再捞取待处理文档
				s.recoverInterruptedDocuments()
				s.enqueueUnprocessedDocuments()
			case <-s.stopChan:
				return
			}
		}
	}()
}

// recoverInterruptedDocuments 回收租约已过期的「处理中」文档。
// 只回收超时的（或历史遗留的无租约行），绝不动其它实例正在心跳续租的任务——
// 原先无条件重置会让 B 实例一启动就抢走 A 正在处理的文档。
// 启动时调用一次，之后随定时任务周期性调用，以便回收崩溃实例遗留的任务。
func (s *DocumentService) recoverInterruptedDocuments() {
	deadline := time.Now().Add(-documentLeaseTTL)
	res := global.GVA_DB.
		Model(&model.Document{}).
		Where("process_status = ?", model.ImportProcessStatusImporting).
		Where("claimed_at IS NULL OR claimed_at < ?", deadline).
		Updates(map[string]any{
			"process_status": model.ImportProcessStatusUnprocessed,
			"claimed_by":     "",
			"claimed_at":     nil,
		})
	if res.Error != nil {
		global.GVA_LOG.Error("回收超时文档租约失败", zap.Error(res.Error))
		return
	}
	if res.RowsAffected > 0 {
		global.GVA_LOG.Info("已回收超时文档租约", zap.Int64("count", res.RowsAffected))
	}
}

// StopDocumentProcessor 停止文档处理器
func (s *DocumentService) StopDocumentProcessor() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.isRunning {
		return
	}

	// 发送停止信号
	close(s.stopChan)

	// 关闭队列
	close(s.documentQueue)

	s.isRunning = false
	global.GVA_LOG.Info("文档处理器已停止")
}

const (
	// documentLeaseTTL 租约有效期：超过此时长未续期视为持有者已崩溃，可被其它实例回收
	documentLeaseTTL = 10 * time.Minute
	// documentLeaseHeartbeat 续期间隔，须显著小于 TTL
	documentLeaseHeartbeat = time.Minute
)

// processInstanceID 本进程唯一标识。必须每次启动都不同：
// 若用 hostname+pid，重启后 pid 可能复用，会把上一世的残留误判成自己的在途任务。
var processInstanceID = func() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "unknown"
	}
	return fmt.Sprintf("%s-%d-%d", host, os.Getpid(), time.Now().UnixNano())
}()

// claimDocument 原子抢占一篇待处理文档：仅当当前状态仍为「未处理」时才能置为「处理中」，
// 同时写入租约（持有者 + 时间戳）。返回 true 表示本实例成功抢到。
// 多副本部署时，条件更新是唯一的互斥手段——无条件 Update 会让两个实例
// 同时认领同一篇文档、重复解析并重复扣积分。
func claimDocument(docID uint) bool {
	now := time.Now()
	res := global.GVA_DB.Model(&model.Document{}).
		Where("id = ? AND process_status = ?", docID, model.ImportProcessStatusUnprocessed).
		Updates(map[string]any{
			"process_status": model.ImportProcessStatusImporting,
			"error_message":  "",
			"claimed_by":     processInstanceID,
			"claimed_at":     now,
		})
	if res.Error != nil {
		global.GVA_LOG.Error("抢占文档失败", zap.Uint("document_id", docID), zap.Error(res.Error))
		return false
	}
	return res.RowsAffected > 0
}

// releaseDocument 归还文档（入队失败时回滚到未处理，交给定时任务重试）。
// 只归还自己持有的租约，避免误伤其它实例。
func releaseDocument(docID uint) error {
	return global.GVA_DB.Model(&model.Document{}).
		Where("id = ? AND process_status = ? AND claimed_by = ?",
			docID, model.ImportProcessStatusImporting, processInstanceID).
		Updates(map[string]any{
			"process_status": model.ImportProcessStatusUnprocessed,
			"claimed_by":     "",
			"claimed_at":     nil,
		}).Error
}

// markDocumentReprocessing 原子进入重新处理状态并立即建立租约。
// 没有租约的「处理中」任务会被巡检当成崩溃残留并重复入队。
func markDocumentReprocessing(docID uint) error {
	res := global.GVA_DB.Model(&model.Document{}).
		Where("id = ? AND process_status <> ?", docID, model.ImportProcessStatusImporting).
		Updates(map[string]any{
			"process_status": model.ImportProcessStatusImporting,
			"error_message":  "",
			"claimed_by":     processInstanceID,
			"claimed_at":     time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("文档正在处理中，请勿重复提交")
	}
	return nil
}

// finishDocument 落终态（已完成/失败）并释放租约
func finishDocument(docID uint, status int, errorMessage ...string) error {
	message := ""
	if len(errorMessage) > 0 {
		message = errorMessage[0]
	}
	return global.GVA_DB.Model(&model.Document{}).
		Where("id = ?", docID).
		Updates(map[string]any{
			"process_status": status,
			"error_message":  message,
			"claimed_by":     "",
			"claimed_at":     nil,
		}).Error
}

func failDocument(docID uint, reason string) {
	if err := finishDocument(docID, model.ImportProcessStatusFailed, reason); err != nil {
		global.GVA_LOG.Error("记录文档处理失败状态失败",
			zap.Uint("document_id", docID),
			zap.String("process_error", reason),
			zap.Error(err))
	}
}

// startLeaseHeartbeat 处理期间定期续租，返回停止函数。
// 大文件 OCR 可能远超 TTL，没有续租就会被其它实例判定为超时而重复处理。
func startLeaseHeartbeat(docID uint) func() {
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(documentLeaseHeartbeat)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				global.GVA_DB.Model(&model.Document{}).
					Where("id = ? AND claimed_by = ?", docID, processInstanceID).
					Update("claimed_at", time.Now())
			case <-done:
				return
			}
		}
	}()
	return func() { close(done) }
}

// enqueueUnprocessedDocuments 将未处理的文档加入队列
func (s *DocumentService) enqueueUnprocessedDocuments() {
	var documents []model.Document
	if err := global.GVA_DB.Where("process_status = ?", model.ImportProcessStatusUnprocessed).Limit(100).Find(&documents).Error; err != nil {
		global.GVA_LOG.Error("查找未处理文档失败", zap.Error(err))
		return
	}

	count := 0
	for _, doc := range documents {
		// 原子抢占：抢不到说明已被其它实例/协程认领，跳过
		if !claimDocument(doc.ID) {
			continue
		}

		// 将文档ID放入队列，如果队列已满则等待空间
		select {
		case s.documentQueue <- doc.ID:
			count++
		case <-s.stopChan:
			if err := releaseDocument(doc.ID); err != nil {
				global.GVA_LOG.Error("停止处理器时归还文档失败", zap.Uint("document_id", doc.ID), zap.Error(err))
			}
			return
		case <-time.After(5 * time.Second):
			// 队列满时，回滚文档状态
			if err := releaseDocument(doc.ID); err != nil {
				global.GVA_LOG.Error("队列满时归还文档失败", zap.Uint("document_id", doc.ID), zap.Error(err))
			}
			global.GVA_LOG.Warn("文档队列已满，暂时跳过", zap.Uint("document_id", doc.ID))
		}
	}

	if count > 0 {
		global.GVA_LOG.Info("已将文档加入处理队列", zap.Int("count", count))
	}
}

// documentWorker 文档处理工作协程
func (s *DocumentService) documentWorker() {
	for docID := range s.documentQueue {
		// 获取工作池令牌
		s.workerPool <- struct{}{}

		// 处理文档
		s.processDocumentById(docID)

		// 释放工作池令牌
		<-s.workerPool
	}
}

// processDocumentById 根据ID处理单个文档
func (s *DocumentService) processDocumentById(docID uint) {
	// 获取文档信息
	var doc model.Document
	if err := global.GVA_DB.First(&doc, docID).Error; err != nil {
		global.GVA_LOG.Error("获取文档失败", zap.Uint("document_id", docID), zap.Error(err))
		return
	}

	// 确保状态为处理中；正常路径下入队前已抢占，这里只兜底处理未抢占的情况。
	// 抢不到说明已有其它实例在处理，直接放弃，避免重复解析与重复扣费。
	if doc.ProcessStatus != model.ImportProcessStatusImporting {
		if !claimDocument(doc.ID) {
			global.GVA_LOG.Warn("文档已被其它任务认领，跳过", zap.Uint("document_id", doc.ID))
			return
		}
		doc.ProcessStatus = model.ImportProcessStatusImporting
	}

	// 处理期间持续续租，防止大文件 OCR 超过 TTL 被其它实例回收后重复处理
	stopHeartbeat := startLeaseHeartbeat(doc.ID)
	defer stopHeartbeat()

	knowledgeBase, err := KnowledgeBaseServiceApp.GetKnowledgeBaseByID(doc.KnowledgeBaseID)
	if err != nil {
		global.GVA_LOG.Error("获取知识库失败", zap.Uint("document_id", doc.ID), zap.Error(err))
		failDocument(doc.ID, "处理前获取知识库失败: "+err.Error())
		KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
			KnowledgeBaseID: doc.KnowledgeBaseID,
			ResourceType:    model.ActivityResourceDocument,
			ResourceID:      doc.ID,
			Action:          model.ActivityActionDocumentProcessFailed,
			Source:          model.ActivitySourceSystem,
			Level:           model.ActivityLevelError,
			Message:         fmt.Sprintf("文档处理失败「%s」", doc.Title),
			Detail:          "处理前获取知识库失败: " + err.Error(),
			DocumentID:      uintPtr(doc.ID),
			OperatorID:      uintPtr(doc.CreatedBy),
		})
		return
	}

	// 解析并分块文档
	chunkedDocs, totalPages, err := s.parseAndChunkDocument(&doc)
	if err != nil {
		global.GVA_LOG.Error("文档解析分块失败", zap.Uint("document_id", doc.ID), zap.Error(err))
		// 更新文档状态为失败
		failDocument(doc.ID, err.Error())
		KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
			KnowledgeBaseID: doc.KnowledgeBaseID,
			OrgID:           knowledgeBase.OrgID,
			ResourceType:    model.ActivityResourceDocument,
			ResourceID:      doc.ID,
			Action:          model.ActivityActionDocumentProcessFailed,
			Source:          model.ActivitySourceSystem,
			Level:           model.ActivityLevelError,
			Message:         fmt.Sprintf("文档处理失败「%s」", doc.Title),
			Detail:          err.Error(),
			DocumentID:      uintPtr(doc.ID),
			OperatorID:      uintPtr(doc.CreatedBy),
		})
		return
	}

	ctx := context.Background()

	// 计算消费金额（分）
	// 1. 文件解析成本：按「默认文档解析服务」的每页价 × 服务商倍率。
	//    换服务商(火山/阿里云 0.02、TextIn 0.045 元/页)时单价自动跟着成本走，
	//    不再是写死的 0.1 元/页。未配置默认解析服务时按 0 计，不阻断入库。
	fileParseCents, parseCostErr := mmService.DocParsePoints(ctx, totalPages)
	if parseCostErr != nil {
		global.GVA_LOG.Warn("文档解析计价失败，本次不计解析费",
			zap.Uint("document_id", doc.ID), zap.Error(parseCostErr))
	}

	// 2. 嵌入成本：按默认嵌入模型真实价 × 服务商倍率（分）
	var totalTokens int
	for _, chunk := range chunkedDocs {
		totalTokens += len(chunk.Content)
	}
	embeddingCents, _ := mmService.EmbeddingPoints(context.Background(), totalTokens)

	// 3. 合计（分），最小 1 分
	totalPoints := fileParseCents + embeddingCents
	if totalPoints < 1 {
		totalPoints = 1
	}

	// 调试信息：打印分块结果
	global.GVA_LOG.Info("文档分块完成",
		zap.Uint("document_id", doc.ID),
		zap.Int("chunks_count", len(chunkedDocs)),
		zap.Int("total_pages", totalPages))

	for i, chunk := range chunkedDocs {
		if chunk != nil {
			global.GVA_LOG.Debug("分块内容",
				zap.Int("chunk_index", i),
				zap.Int("content_length", len(chunk.Content)),
				zap.String("content_preview", func() string {
					if len(chunk.Content) > 200 {
						return chunk.Content[:200]
					}
					return chunk.Content
				}()))
		} else {
			global.GVA_LOG.Warn("发现空分块", zap.Int("chunk_index", i))
		}
	}

	createdChunkCount, err := ChunkServiceApp.BatchCreateChunkBase(ctx, chunkedDocs, knowledgeBase, doc.ID)
	if err != nil {
		global.GVA_LOG.Error("向量化和保存分块失败", zap.Uint("document_id", doc.ID), zap.Error(err))
		// 更新文档状态为失败
		failDocument(doc.ID, "保存分块失败: "+err.Error())
		KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
			KnowledgeBaseID: doc.KnowledgeBaseID,
			OrgID:           knowledgeBase.OrgID,
			ResourceType:    model.ActivityResourceDocument,
			ResourceID:      doc.ID,
			Action:          model.ActivityActionDocumentProcessFailed,
			Source:          model.ActivitySourceSystem,
			Level:           model.ActivityLevelError,
			Message:         fmt.Sprintf("文档处理失败「%s」", doc.Title),
			Detail:          "保存分块失败: " + err.Error(),
			DocumentID:      uintPtr(doc.ID),
			OperatorID:      uintPtr(doc.CreatedBy),
		})
		return
	}

	// 向量化和分块落库成功后再扣积分，避免上游模型失败时产生扣费流水。
	// 扣费仍保持 best-effort，不回滚已经生成的知识块。
	if knowledgeBase.OrgID != nil && *knowledgeBase.OrgID > 0 {
		pointsReq := orgReqModel.PointsRequest{
			OrgNodeId:       *knowledgeBase.OrgID,
			Points:          int(totalPoints),
			TransactionType: utils.TransactionParseDocument,
			OperatorID:      doc.CreatedBy,
			OperatorType:    "user",
			Source:          utils.SourceKnowledgeBase,
			Remarks:         fmt.Sprintf("处理文档 %s, ID: %d, 知识库: %s, 页数: %d, 总token数: %d", doc.Title, doc.ID, knowledgeBase.Name, totalPages, totalTokens),
		}
		if deductErr := orgService.Service.Organizational.DeductPoints(pointsReq); deductErr != nil {
			global.GVA_LOG.Error("文档处理积分扣除失败",
				zap.Error(deductErr),
				zap.Uint("document_id", doc.ID),
				zap.Uint("orgID", *knowledgeBase.OrgID),
				zap.Int("points", int(totalPoints)))
		}
	}

	// 更新文档状态为已完成
	if err := finishDocument(doc.ID, model.ImportProcessStatusCompleted); err != nil {
		global.GVA_LOG.Error("更新文档状态失败", zap.Uint("document_id", doc.ID), zap.Error(err))
	} else {
		global.GVA_LOG.Info("文档处理完成", zap.Uint("document_id", doc.ID))
		KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
			KnowledgeBaseID: doc.KnowledgeBaseID,
			OrgID:           knowledgeBase.OrgID,
			ResourceType:    model.ActivityResourceDocument,
			ResourceID:      doc.ID,
			Action:          model.ActivityActionDocumentProcessCompleted,
			Source:          model.ActivitySourceSystem,
			Message:         fmt.Sprintf("文档处理完成「%s」", doc.Title),
			Detail:          fmt.Sprintf("总页数：%d，生成分块：%d", totalPages, createdChunkCount),
			DocumentID:      uintPtr(doc.ID),
			OperatorID:      uintPtr(doc.CreatedBy),
			ChunkDelta:      createdChunkCount,
		})
	}
}

// GetDocumentList 获取文档列表
func (s *DocumentService) GetDocumentList(c *gin.Context, req request.GetDocumentListRequest) (list []model.Document, total int64, err error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	limit := req.PageSize
	offset := req.PageSize * (req.Page - 1)
	db := global.GVA_DB.
		Model(&model.Document{}).
		Joins("JOIN knowledge_bases ON knowledge_bases.id = kb_documents.knowledge_base_id AND knowledge_bases.deleted_at IS NULL")

	var documents []model.Document

	if req.Status > 0 {
		db = db.Where("kb_documents.process_status = ?", req.Status-1)
	}

	if req.KnowledgeBaseID > 0 {
		if _, err := ChunkServiceApp.CheckKnowledgeBaseAuth(c, req.KnowledgeBaseID, false); err != nil {
			return nil, 0, err
		}
		db = db.Where("kb_documents.knowledge_base_id = ?", req.KnowledgeBaseID)
	} else {
		db = orgService.Service.Organizational.ApplyOrgFilter(db, c)
	}

	if req.Title != "" {
		db = db.Where("kb_documents.title LIKE ?", "%"+req.Title+"%")
	}

	err = db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = db.Preload("KnowledgeBase").Limit(limit).Offset(offset).Order("kb_documents.created_at desc").Find(&documents).Error
	return documents, total, err
}

// GetDocumentDetail 获取文档详情
func (s *DocumentService) GetDocumentDetail(c *gin.Context, id uint) (model.Document, error) {
	if id == 0 {
		return model.Document{}, fmt.Errorf("文档ID不能为空")
	}

	var document model.Document
	if err := global.GVA_DB.Preload("KnowledgeBase").First(&document, id).Error; err != nil {
		return model.Document{}, err
	}
	if _, err := ChunkServiceApp.CheckKnowledgeBaseAuth(c, document.KnowledgeBaseID, false); err != nil {
		return model.Document{}, err
	}
	return document, nil
}

// GetDocumentProcessStatus 获取文档处理状态
func (s *DocumentService) GetDocumentProcessStatus(c *gin.Context, id uint) (model.Document, error) {
	if id == 0 {
		return model.Document{}, fmt.Errorf("文档ID不能为空")
	}

	var document model.Document
	if err := global.GVA_DB.First(&document, id).Error; err != nil {
		return model.Document{}, err
	}
	if _, err := ChunkServiceApp.CheckKnowledgeBaseAuth(c, document.KnowledgeBaseID, false); err != nil {
		return model.Document{}, err
	}
	return document, nil
}

// ReprocessDocument 重新处理文档
func (s *DocumentService) ReprocessDocument(c *gin.Context, id uint) error {
	var document model.Document
	if err := global.GVA_DB.First(&document, id).Error; err != nil {
		return err
	}
	// 获取文档所属的知识库
	knowledgeBase, err := KnowledgeBaseServiceApp.GetKnowledgeBaseByID(document.KnowledgeBaseID)
	if err != nil {
		global.GVA_LOG.Error("获取知识库失败", zap.Uint("document_id", id), zap.Error(err))
		return err
	}
	// 检查权限
	_, err = ChunkServiceApp.CheckKnowledgeBaseAuth(c, knowledgeBase.ID, true)
	if err != nil {
		global.GVA_LOG.Error("检查知识库权限失败", zap.Uint("document_id", id), zap.Error(err))
		return err
	}

	var existingChunkCount int64
	if err := global.GVA_DB.Model(&model.Chunk{}).Where("document_id = ?", id).Count(&existingChunkCount).Error; err != nil {
		return err
	}
	if err := markDocumentReprocessing(document.ID); err != nil {
		global.GVA_LOG.Warn("文档无法进入重新处理状态", zap.Uint("document_id", id), zap.Error(err))
		return err
	}

	// 删除文档关联的所有chunks
	if err := global.GVA_DB.Where("document_id = ?", id).Delete(&model.Chunk{}).Error; err != nil {
		global.GVA_LOG.Error("删除文档关联的chunks失败", zap.Uint("document_id", id), zap.Error(err))
		failDocument(document.ID, "重新处理前清理旧分块失败: "+err.Error())
		return err
	}

	KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
		KnowledgeBaseID: knowledgeBase.ID,
		OrgID:           knowledgeBase.OrgID,
		ResourceType:    model.ActivityResourceDocument,
		ResourceID:      document.ID,
		Action:          model.ActivityActionDocumentReprocessed,
		Message:         fmt.Sprintf("重新处理文档「%s」", document.Title),
		Detail:          fmt.Sprintf("已清理旧分块 %d 个，重新进入处理流程", existingChunkCount),
		DocumentID:      uintPtr(document.ID),
		OperatorID:      uintPtr(sys_utils.GetUserID(c)),
		ChunkDelta:      -existingChunkCount,
	})

	// 启动处理器（如果还没启动）
	if !s.isRunning {
		s.StartDocumentProcessor()
	}

	// 将文档添加到队列
	if s.isRunning && s.documentQueue != nil {
		select {
		case s.documentQueue <- document.ID:
			global.GVA_LOG.Info("文档已加入重新处理队列", zap.Uint("document_id", document.ID))
		default:
			// 队列已满，回退到未处理状态，让定期任务处理
			if err := releaseDocument(document.ID); err != nil {
				global.GVA_LOG.Error("队列满时归还重处理文档失败", zap.Uint("document_id", document.ID), zap.Error(err))
				return err
			}
			global.GVA_LOG.Warn("文档队列已满，将稍后处理", zap.Uint("document_id", document.ID))
		}
		return nil
	}

	// 如果处理器未运行，直接设置为未处理状态
	return releaseDocument(document.ID)
}

// UploadDocument 上传文档
func (s *DocumentService) UploadDocument(c *gin.Context, req request.UploadDocument) error {
	// 转换知识库ID为uint
	userID := sys_utils.GetUserID(c)
	if userID == 0 {
		return fmt.Errorf("未登录")
	}

	// 检查权限
	knowledgeBase, err := ChunkServiceApp.CheckKnowledgeBaseAuth(c, req.KnowledgeBaseID, true)
	if err != nil {
		global.GVA_LOG.Error("检查知识库权限失败", zap.Uint("document_id", req.KnowledgeBaseID), zap.Error(err))
		return err
	}

	// 设置默认切割配置
	defaultConfig := utils.GetDefaultSplitterConfig()

	// 使用用户配置或默认配置
	splitterConfig := req.SplitterConfig
	if splitterConfig.Type == "" {
		splitterConfig = defaultConfig
	}

	// 启动处理器（如果还没启动）
	if !s.isRunning {
		s.StartDocumentProcessor()
	}

	// 使用waitGroup等待所有文档处理完成
	var wg sync.WaitGroup
	errChan := make(chan error, len(req.FileUrls))

	for _, fileUrl := range req.FileUrls {
		wg.Add(1)
		go func(fileURL string) {
			defer wg.Done()

			parsedFileURL, parseErr := utils.ParseRemoteFileURL(fileURL)
			if parseErr != nil {
				global.GVA_LOG.Warn("文件 URL 不安全，已拒绝", zap.String("file_url", fileURL), zap.Error(parseErr))
				errChan <- parseErr
				return
			}

			// 只解码 URL path，避免签名 query 干扰文件名和扩展名。
			decodedFilePath, decodeErr := url.PathUnescape(parsedFileURL.Path)
			if decodeErr != nil {
				global.GVA_LOG.Warn("解码文件 URL 路径失败，已拒绝", zap.String("file_url", fileURL), zap.Error(decodeErr))
				errChan <- decodeErr
				return
			}

			// 扩展名白名单前置校验：不落库、不占队列，直接把错误回给上传方
			fileExt := strings.ToLower(filepath.Ext(decodedFilePath))
			if typeErr := utils.ProcessorConfigInstance().ValidateFileType(fileExt); typeErr != nil {
				global.GVA_LOG.Warn("文件类型不支持，已拒绝", zap.String("file", decodedFilePath), zap.Error(typeErr))
				errChan <- typeErr
				return
			}

			// 创建文档记录时保存切割配置
			document := model.Document{
				Title:            filepath.Base(decodedFilePath),
				FileType:         fileExt,
				FilePath:         fileURL,
				KnowledgeBaseID:  req.KnowledgeBaseID,
				ProcessStatus:    model.ImportProcessStatusUnprocessed,
				SplitterType:     splitterConfig.Type,
				ChunkSize:        splitterConfig.ChunkSize,
				OverlapSize:      splitterConfig.OverlapSize,
				CustomSeparators: utils.SerializeSeparators(splitterConfig.CustomSeparators),
				CreatedBy:        userID,
			}

			// 保存文档记录
			if dbErr := global.GVA_DB.Create(&document).Error; dbErr != nil {
				global.GVA_LOG.Error("创建文档记录失败", zap.Error(dbErr))
				errChan <- dbErr
				return
			}

			KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
				KnowledgeBaseID: req.KnowledgeBaseID,
				OrgID:           knowledgeBase.OrgID,
				ResourceType:    model.ActivityResourceDocument,
				ResourceID:      document.ID,
				Action:          model.ActivityActionDocumentUploaded,
				Message:         fmt.Sprintf("上传文档「%s」", document.Title),
				Detail:          fmt.Sprintf("文件类型：%s", document.FileType),
				DocumentID:      uintPtr(document.ID),
				OperatorID:      uintPtr(userID),
				DocumentDelta:   1,
			})

			// 如果工作池已经启动，尝试将文档加入处理队列
			if s.isRunning && s.documentQueue != nil {
				// 原子抢占后再入队；抢不到说明定时任务已捞走，交给它处理即可
				if !claimDocument(document.ID) {
					return
				}

				// 将文档添加到队列
				select {
				case s.documentQueue <- document.ID:
					global.GVA_LOG.Info("文档已加入处理队列", zap.Uint("document_id", document.ID))
				default:
					// 队列已满，回退到未处理状态，让定期任务处理
					releaseDocument(document.ID)
					global.GVA_LOG.Warn("文档队列已满，将稍后处理", zap.Uint("document_id", document.ID))
				}
			}
		}(fileUrl)
	}

	// 等待所有goroutine完成
	wg.Wait()
	close(errChan)

	// 检查是否有错误
	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// GetDocumentChunks 获取文档分块列表
func (s *DocumentService) GetDocumentChunks(req request.GetDocumentChunksListRequest) (interface{}, int64, error) {
	limit := req.PageSize
	offset := req.PageSize * (req.Page - 1)
	db := global.GVA_DB.Model(&model.Chunk{})

	var chunks []model.Chunk
	var total int64
	db = db.Where("document_id = ?", req.ID)

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = db.Limit(limit).Offset(offset).Find(&chunks).Error
	return chunks, total, err
}

// BatchDeleteDocuments 批量删除文档
func (s *DocumentService) BatchDeleteDocuments(c *gin.Context, req request.BatchDeleteDocumentsRequest) error {
	if len(req.DocumentIDs) == 0 {
		return nil
	}

	var documents []model.Document
	if err := global.GVA_DB.Where("id IN ?", req.DocumentIDs).Find(&documents).Error; err != nil {
		return err
	}
	if len(documents) == 0 {
		return nil
	}

	authedKnowledgeBases := make(map[uint]struct{}, len(documents))
	type deleteLogContext struct {
		OrgID       *uint
		DocumentIDs []uint
		DocumentCnt int64
		ChunkCnt    int64
	}

	logContexts := make(map[uint]deleteLogContext, len(documents))
	for _, doc := range documents {
		if _, ok := authedKnowledgeBases[doc.KnowledgeBaseID]; !ok {
			knowledgeBase, err := ChunkServiceApp.CheckKnowledgeBaseAuth(c, doc.KnowledgeBaseID, true)
			if err != nil {
				return err
			}
			authedKnowledgeBases[doc.KnowledgeBaseID] = struct{}{}
			logContexts[doc.KnowledgeBaseID] = deleteLogContext{OrgID: knowledgeBase.OrgID}
		}

		info := logContexts[doc.KnowledgeBaseID]
		info.DocumentCnt++
		info.DocumentIDs = append(info.DocumentIDs, doc.ID)
		logContexts[doc.KnowledgeBaseID] = info
	}

	type chunkCountRow struct {
		KnowledgeBaseID uint  `gorm:"column:knowledge_base_id"`
		Count           int64 `gorm:"column:count"`
	}

	var chunkCountRows []chunkCountRow
	if err := global.GVA_DB.Model(&model.Chunk{}).
		Select("knowledge_base_id, COUNT(*) AS count").
		Where("document_id IN ?", req.DocumentIDs).
		Group("knowledge_base_id").
		Scan(&chunkCountRows).Error; err != nil {
		return err
	}

	for _, row := range chunkCountRows {
		info := logContexts[row.KnowledgeBaseID]
		info.ChunkCnt = row.Count
		logContexts[row.KnowledgeBaseID] = info
	}

	if err := global.GVA_DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("document_id IN ?", req.DocumentIDs).Delete(&model.Chunk{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id IN ?", req.DocumentIDs).Delete(&model.Document{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	operatorID := uintPtr(sys_utils.GetUserID(c))
	for knowledgeBaseID, info := range logContexts {
		KnowledgeLogServiceApp.RecordActivityAsync(model.KnowledgeActivityLog{
			KnowledgeBaseID: knowledgeBaseID,
			OrgID:           info.OrgID,
			ResourceType:    model.ActivityResourceDocument,
			Action:          model.ActivityActionDocumentDeleted,
			Message:         fmt.Sprintf("批量删除文档 %d 个", info.DocumentCnt),
			Detail:          fmt.Sprintf("删除文档 IDs：%v，共删除分块 %d 个", info.DocumentIDs, info.ChunkCnt),
			OperatorID:      operatorID,
			DocumentDelta:   -info.DocumentCnt,
			ChunkDelta:      -info.ChunkCnt,
		})
	}

	return nil
}
