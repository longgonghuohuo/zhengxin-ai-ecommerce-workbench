package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	knowledgeModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	knowledgeRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	knowledgeResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/response"
	knowledgeService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/product_analysis/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/product_analysis/model/response"
	productService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/product_analysis/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

type ProductAnalysisAPI struct{}

// GetConfig 获取产品分析插件配置。
// @Tags 产品分析助手
// @Summary 获取分析服务和请求上限，不返回引擎地址或 Token
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=service.Config} "配置"
// @Router /productAnalysis/getConfig [get]
func (a *ProductAnalysisAPI) GetConfig(c *gin.Context) {
	commonResponse.OkWithData(productService.GetConfig(c.Request.Context()), c)
}

// GetKnowledgeBaseOptions 获取当前用户有权查看的知识库最小选项集。
// @Tags 产品分析助手
// @Summary 获取可选知识库
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=[]response.KnowledgeBaseOption} "知识库选项"
// @Router /productAnalysis/getKnowledgeBaseOptions [get]
func (a *ProductAnalysisAPI) GetKnowledgeBaseOptions(c *gin.Context) {
	list, _, err := knowledgeService.ServiceGroupApp.KnowledgeBaseService.GetKnowledgeBaseList(c, knowledgeRequest.KnowledgeBaseSearch{
		PageInfo: commonRequest.PageInfo{Page: 1, PageSize: 999},
	})
	if err != nil {
		commonResponse.FailWithMessage("获取知识库列表失败", c)
		return
	}
	options := make([]modelResponse.KnowledgeBaseOption, 0, len(list))
	for _, knowledgeBase := range list {
		if knowledgeBase.Status != knowledgeModel.StatusEnabled {
			continue
		}
		options = append(options, modelResponse.KnowledgeBaseOption{
			ID:            knowledgeBase.ID,
			Name:          knowledgeBase.Name,
			Description:   knowledgeBase.Description,
			ContentType:   knowledgeBase.ContentType,
			DocumentCount: knowledgeBase.DocumentCount,
		})
	}
	commonResponse.OkWithData(options, c)
}

// DownloadUsageGuide 下载产品分析助手使用说明。
// @Tags 产品分析助手
// @Summary 下载含虚构示例的产品分析使用说明（DOCX），需登录
// @Security ApiKeyAuth
// @Produce application/vnd.openxmlformats-officedocument.wordprocessingml.document
// @Success 200 {file} binary "使用说明文档"
// @Router /productAnalysis/downloadUsageGuide [get]
func (a *ProductAnalysisAPI) DownloadUsageGuide(c *gin.Context) {
	c.Header("Content-Disposition",
		`attachment; filename="product-analysis-guide.docx"; filename*=UTF-8''`+url.PathEscape(productService.UsageGuideFileName))
	c.Data(http.StatusOK,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		productService.UsageGuideDocx())
}

// Analyze 执行市场、竞品、详情页、评价、买家或完整分析。
// @Tags 产品分析助手
// @Summary 代理兼容的 multipart 产品分析请求
// @Security ApiKeyAuth
// @Accept multipart/form-data
// @Produce application/json
// @Router /productAnalysis/analyze [post]
func (a *ProductAnalysisAPI) Analyze(c *gin.Context) {
	logger := newFailureLogger(c, "analyze")
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, productService.MaxAnalyzeRequestBytes)
	if err := c.Request.ParseMultipartForm(productService.MultipartMemoryBytes()); err != nil {
		logger.fail("parse_form", 0, err, "")
		commonResponse.FailWithMessage("无法读取上传资料或请求超过 200MB", c)
		return
	}
	if c.Request.MultipartForm == nil {
		logger.fail("parse_form", 0, errors.New("multipart 表单为空"), "")
		commonResponse.FailWithMessage("上传表单无效", c)
		return
	}
	defer func() {
		if err := c.Request.MultipartForm.RemoveAll(); err != nil {
			global.GVA_LOG.Warn("清理产品分析上传临时文件失败: " + err.Error())
		}
	}()
	logger.describeForm(c.Request.MultipartForm)

	knowledgeBaseIDs, err := parseKnowledgeBaseIDs(c.Request.MultipartForm.Value["knowledgeBaseIDs"])
	if err != nil {
		logger.fail("knowledge_ids", 0, err, "")
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	knowledgeContext, err := retrieveKnowledgeContext(
		c,
		knowledgeBaseIDs,
		buildMultipartKnowledgeQuery(c.Request.MultipartForm),
	)
	if err != nil {
		logger.fail("knowledge_retrieve", 0, err, "")
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	engine, err := productService.NewEngineFromEnv()
	if err != nil {
		logger.fail("engine_config", 0, err, "")
		commonResponse.FailWithMessage("产品分析服务未配置："+err.Error(), c)
		return
	}
	payload, status, err := engine.Analyze(c.Request.Context(), c.Request.MultipartForm, knowledgeContext)
	respondWithUpstream(payload, status, err, logger, c)
}

// AnalyzeNeigong 执行内功问诊模型任务。
// @Tags 产品分析助手
// @Summary 代理严格 JSON 内功问诊任务
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.AnalyzeNeigongRequest true "内功问诊任务与知识库选择"
// @Router /productAnalysis/analyzeNeigong [post]
func (a *ProductAnalysisAPI) AnalyzeNeigong(c *gin.Context) {
	logger := newFailureLogger(c, "analyzeNeigong")
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, productService.MaxNeigongRequestBytes+1024*1024)
	var req modelRequest.AnalyzeNeigongRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.fail("parse_json", 0, err, "")
		commonResponse.FailWithMessage("内功问诊请求格式无效", c)
		return
	}
	logger.entry.TotalBytes = int64(len(req.Task))
	logger.entry.Module = neigongTaskKind(req.Task)
	engine, err := productService.NewEngineFromEnv()
	if err != nil {
		logger.fail("engine_config", 0, err, "")
		commonResponse.FailWithMessage("产品分析服务未配置："+err.Error(), c)
		return
	}
	payload, status, err := engine.AnalyzeNeigong(c.Request.Context(), req.Task)
	respondWithUpstream(payload, status, err, logger, c)
}

// failureLogger 收集一次请求的定位信息，失败时整条写入 log/product_analysis/。
type failureLogger struct {
	start time.Time
	entry productService.ErrorLogEntry
}

func newFailureLogger(c *gin.Context, endpoint string) *failureLogger {
	return &failureLogger{
		start: time.Now(),
		entry: productService.ErrorLogEntry{
			Endpoint: endpoint,
			UserID:   utils.GetUserID(c),
			Username: utils.GetUserName(c),
			ClientIP: c.ClientIP(),
		},
	}
}

func (l *failureLogger) describeForm(form *multipart.Form) {
	if values := form.Value["module"]; len(values) > 0 {
		l.entry.Module = values[0]
	}
	files := make([]string, 0)
	for field, headers := range form.File {
		for _, header := range headers {
			l.entry.TotalBytes += header.Size
			if len(files) < 50 {
				files = append(files, fmt.Sprintf("%s/%s(%d)", field, header.Filename, header.Size))
			}
		}
	}
	l.entry.Files = files
}

func (l *failureLogger) fail(stage string, upstreamStatus int, err error, upstream string) {
	entry := l.entry
	entry.Stage = stage
	entry.UpstreamState = upstreamStatus
	if err != nil {
		entry.Error = err.Error()
	}
	entry.Upstream = productService.Snippet(upstream, 2000)
	entry.DurationMs = time.Since(l.start).Milliseconds()
	productService.WriteErrorLog(entry)
}

func neigongTaskKind(task json.RawMessage) string {
	var probe struct {
		Kind string `json:"kind"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(task, &probe); err != nil {
		return ""
	}
	if probe.Kind != "" {
		return probe.Kind
	}
	return probe.Type
}

func parseKnowledgeBaseIDs(values []string) ([]uint, error) {
	if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
		return []uint{}, nil
	}
	if len(values) != 1 {
		return nil, errors.New("知识库选择格式无效")
	}
	var ids []uint
	if err := json.Unmarshal([]byte(values[0]), &ids); err != nil {
		return nil, errors.New("知识库选择格式无效")
	}
	return normalizeKnowledgeBaseIDs(ids)
}

func normalizeKnowledgeBaseIDs(ids []uint) ([]uint, error) {
	if len(ids) > productService.MaxKnowledgeBaseIDs {
		return nil, fmt.Errorf("最多选择 %d 个知识库", productService.MaxKnowledgeBaseIDs)
	}
	seen := make(map[uint]struct{}, len(ids))
	normalized := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			return nil, errors.New("知识库 ID 无效")
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	sort.Slice(normalized, func(i, j int) bool { return normalized[i] < normalized[j] })
	return normalized, nil
}

func retrieveKnowledgeContext(c *gin.Context, ids []uint, query string) (string, error) {
	if len(ids) == 0 {
		return "", nil
	}
	for _, id := range ids {
		knowledgeBase, err := knowledgeService.ServiceGroupApp.KnowledgeBaseService.GetKnowledgeBase(c, id)
		if err != nil {
			return "", errors.New("所选知识库不存在或无访问权限")
		}
		if knowledgeBase.Status != knowledgeModel.StatusEnabled {
			return "", errors.New("所选知识库已停用")
		}
	}
	results, err := knowledgeService.ServiceGroupApp.KnowledgeBaseService.Retrieve(c, &knowledgeRequest.RetrieveRequest{
		Query:            cleanKnowledgeQuery(query),
		TopK:             5,
		ScoreThreshold:   0.35,
		KnowledgeBaseIDs: ids,
	})
	if err != nil {
		return "", errors.New("知识库检索失败")
	}
	// Retrieve 会再次查库；返回模型前再校验一次当前可见性和启用状态，
	// 避免检索期间权限或状态变化后把结果继续送入外部引擎。
	for _, id := range ids {
		knowledgeBase, validationErr := knowledgeService.ServiceGroupApp.KnowledgeBaseService.GetKnowledgeBase(c, id)
		if validationErr != nil {
			return "", errors.New("所选知识库不存在或无访问权限")
		}
		if knowledgeBase.Status != knowledgeModel.StatusEnabled {
			return "", errors.New("所选知识库已停用")
		}
	}
	return productService.BuildKnowledgeContext(mapKnowledgeHits(results)), nil
}

func mapKnowledgeHits(results []*knowledgeResponse.RetrieveKBResponse) []productService.KnowledgeHit {
	hits := make([]productService.KnowledgeHit, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		title := result.StandardQuestion
		if title == "" && result.DocumentInfo != nil {
			title = result.DocumentInfo.Title
		}
		content := result.Document
		if result.Answer != "" {
			content = result.Answer
		}
		hits = append(hits, productService.KnowledgeHit{
			KnowledgeBaseName: result.Name,
			Score:             result.Score,
			Title:             title,
			Content:           content,
		})
	}
	return hits
}

func buildMultipartKnowledgeQuery(form *multipart.Form) string {
	module := "产品"
	if values := form.Value["module"]; len(values) > 0 {
		module = values[0]
	}
	parts := []string{"产品分析", module}
	for _, key := range []string{"ownFiles", "targetFiles"} {
		for _, header := range form.File[key] {
			parts = append(parts, strings.TrimSuffix(filepath.Base(header.Filename), filepath.Ext(header.Filename)))
			if len(parts) >= 10 {
				return cleanKnowledgeQuery(strings.Join(parts, " "))
			}
		}
	}
	return cleanKnowledgeQuery(strings.Join(parts, " "))
}

func cleanKnowledgeQuery(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	if value == "" {
		return "产品分析"
	}
	runes := []rune(value)
	if len(runes) > 300 {
		value = string(runes[:300])
	}
	return value
}

func respondWithUpstream(payload json.RawMessage, status int, err error, logger *failureLogger, c *gin.Context) {
	if err != nil {
		logger.fail("upstream_call", status, err, string(payload))
		_ = c.Error(err).SetType(gin.ErrorTypePrivate)
		commonResponse.FailWithMessage("产品分析服务暂时不可用", c)
		return
	}
	if status >= http.StatusOK && status < http.StatusMultipleChoices {
		commonResponse.OkWithData(payload, c)
		return
	}
	upstreamMessage := extractUpstreamMessage(payload)
	logger.fail("upstream_status", status, fmt.Errorf("产品分析上游返回状态 %d", status), string(payload))
	_ = c.Error(fmt.Errorf("产品分析上游返回状态 %d", status)).SetType(gin.ErrorTypePrivate)
	message := "产品分析失败（上游状态 " + strconv.Itoa(status) + "）"
	if upstreamMessage != "" {
		message += "：" + upstreamMessage
	}
	commonResponse.FailWithMessage(message, c)
}

// extractUpstreamMessage 取上游 JSON 里给人看的错误说明，便于用户反馈时直接截图定位。
func extractUpstreamMessage(payload json.RawMessage) string {
	var body struct {
		Message string `json:"message"`
		Error   any    `json:"error"`
	}
	if len(payload) == 0 || json.Unmarshal(payload, &body) != nil {
		return ""
	}
	if body.Message != "" {
		return productService.Snippet(body.Message, 200)
	}
	switch value := body.Error.(type) {
	case string:
		return productService.Snippet(value, 200)
	case map[string]any:
		if message, ok := value["message"].(string); ok {
			return productService.Snippet(message, 200)
		}
	}
	return ""
}
