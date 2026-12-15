package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"text/template"

	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/gorm"
)

var PromptOptimizer = new(promptOptimizer)

type promptOptimizer struct{}

const optimizeSystemMessage = "You are an expert prompt engineer. Always respond in the same language as the user's input. Output only the requested prompt text without any wrapper, explanation, or markdown code fences."

func normalizeMode(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "system" && mode != "user" {
		return "system"
	}
	return mode
}

// newChatModel 按 modelId 解析 model_manager 模型并通过统一工厂创建 eino 客户端
// (按 provider.type 自动选择 OpenAI兼容 / Claude / Gemini 适配器)
func (s *promptOptimizer) newChatModel(ctx context.Context, modelID uint) (einoModel.BaseChatModel, error) {
	var m mmModel.Model
	if err := global.GVA_DB.Preload("Provider").Where("id = ?", modelID).First(&m).Error; err != nil {
		return nil, fmt.Errorf("模型不存在: %v", err)
	}
	cm, err := agent_builder.BuildChatModel(ctx, m, model.AgentModelConfig{}, "off")
	if err != nil {
		return nil, fmt.Errorf("创建模型客户端失败: %v", err)
	}
	return cm, nil
}

// resolveTemplate 取模板：优先用 templateID，否则取该类型默认（内置优先、sort 最高）
func (s *promptOptimizer) resolveTemplate(templateID *uint, typ string) (*model.PromptOptimizeTemplate, error) {
	var tpl model.PromptOptimizeTemplate
	if templateID != nil && *templateID > 0 {
		if err := global.GVA_DB.Where("id = ?", *templateID).First(&tpl).Error; err != nil {
			return nil, fmt.Errorf("优化模板不存在")
		}
		return &tpl, nil
	}
	err := global.GVA_DB.Where("type = ? AND enabled = ?", typ, true).
		Order("built_in DESC, sort DESC, id ASC").First(&tpl).Error
	if err != nil {
		return nil, fmt.Errorf("没有可用的「%s」优化模板", typ)
	}
	return &tpl, nil
}

// renderTemplate 用 text/template 渲染模板内容
func renderTemplate(tplContent string, data map[string]any) (string, error) {
	t, err := template.New("optimize").Parse(tplContent)
	if err != nil {
		return "", fmt.Errorf("模板解析失败: %v", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("模板渲染失败: %v", err)
	}
	return buf.String(), nil
}

// generate 调用模型生成纯文本
func (s *promptOptimizer) generate(ctx context.Context, chatModel einoModel.BaseChatModel, systemMsg, userMsg string) (string, error) {
	messages := []*schema.Message{
		{Role: schema.System, Content: systemMsg},
		{Role: schema.User, Content: userMsg},
	}
	resp, err := chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}
	if resp == nil {
		return "", fmt.Errorf("模型返回为空")
	}
	return strings.TrimSpace(resp.Content), nil
}

// generateStream 流式生成，每个增量回调 onDelta，返回完整文本
func (s *promptOptimizer) generateStream(ctx context.Context, chatModel einoModel.BaseChatModel, systemMsg, userMsg string, onDelta func(string)) (string, error) {
	messages := []*schema.Message{
		{Role: schema.System, Content: systemMsg},
		{Role: schema.User, Content: userMsg},
	}
	reader, err := chatModel.Stream(ctx, messages)
	if err != nil {
		return "", err
	}
	defer reader.Close()

	var sb strings.Builder
	for {
		if ctx.Err() != nil {
			return sb.String(), ctx.Err()
		}
		chunk, err := reader.Recv()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return sb.String(), err
		}
		if chunk != nil && chunk.Content != "" {
			sb.WriteString(chunk.Content)
			if onDelta != nil {
				onDelta(chunk.Content)
			}
		}
	}
	return strings.TrimSpace(sb.String()), nil
}

// OptimizeStream 流式优化
func (s *promptOptimizer) OptimizeStream(ctx context.Context, req *request.OptimizePromptRequest, onDelta func(string)) (string, error) {
	mode := normalizeMode(req.Mode)
	tpl, err := s.resolveTemplate(req.TemplateID, mode)
	if err != nil {
		return "", err
	}
	userMsg, err := renderTemplate(tpl.Content, map[string]any{
		"OriginalPrompt": req.OriginalPrompt,
		"Requirements":   req.Requirements,
	})
	if err != nil {
		return "", err
	}
	chatModel, err := s.newChatModel(ctx, req.ModelID)
	if err != nil {
		return "", err
	}
	return s.generateStream(ctx, chatModel, optimizeSystemMessage, userMsg, onDelta)
}

// IterateStream 流式迭代
func (s *promptOptimizer) IterateStream(ctx context.Context, req *request.IteratePromptRequest, onDelta func(string)) (string, error) {
	tpl, err := s.resolveTemplate(req.TemplateID, "iterate")
	if err != nil {
		return "", err
	}
	userMsg, err := renderTemplate(tpl.Content, map[string]any{
		"LastPrompt":     req.LastPrompt,
		"OriginalPrompt": req.OriginalPrompt,
		"Instruction":    req.Instruction,
	})
	if err != nil {
		return "", err
	}
	chatModel, err := s.newChatModel(ctx, req.ModelID)
	if err != nil {
		return "", err
	}
	return s.generateStream(ctx, chatModel, optimizeSystemMessage, userMsg, onDelta)
}

// applyVariables 用变量表替换 {{key}}
func applyVariables(text string, vars map[string]string) string {
	if len(vars) == 0 || text == "" {
		return text
	}
	for k, v := range vars {
		text = strings.ReplaceAll(text, "{{"+k+"}}", v)
	}
	return text
}

// Optimize 优化提示词
func (s *promptOptimizer) Optimize(ctx context.Context, req *request.OptimizePromptRequest) (*response.OptimizePromptResponse, error) {
	mode := normalizeMode(req.Mode)
	tpl, err := s.resolveTemplate(req.TemplateID, mode)
	if err != nil {
		return nil, err
	}
	userMsg, err := renderTemplate(tpl.Content, map[string]any{
		"OriginalPrompt": req.OriginalPrompt,
		"Requirements":   req.Requirements,
	})
	if err != nil {
		return nil, err
	}
	chatModel, err := s.newChatModel(ctx, req.ModelID)
	if err != nil {
		return nil, err
	}
	out, err := s.generate(ctx, chatModel, optimizeSystemMessage, userMsg)
	if err != nil {
		return nil, fmt.Errorf("优化失败: %v", err)
	}
	return &response.OptimizePromptResponse{OptimizedPrompt: out}, nil
}

// Iterate 迭代优化
func (s *promptOptimizer) Iterate(ctx context.Context, req *request.IteratePromptRequest) (*response.OptimizePromptResponse, error) {
	tpl, err := s.resolveTemplate(req.TemplateID, "iterate")
	if err != nil {
		return nil, err
	}
	userMsg, err := renderTemplate(tpl.Content, map[string]any{
		"LastPrompt":     req.LastPrompt,
		"OriginalPrompt": req.OriginalPrompt,
		"Instruction":    req.Instruction,
	})
	if err != nil {
		return nil, err
	}
	chatModel, err := s.newChatModel(ctx, req.ModelID)
	if err != nil {
		return nil, err
	}
	out, err := s.generate(ctx, chatModel, optimizeSystemMessage, userMsg)
	if err != nil {
		return nil, fmt.Errorf("迭代失败: %v", err)
	}
	return &response.OptimizePromptResponse{OptimizedPrompt: out}, nil
}

// buildTestConversation 根据多轮消息/单轮输入构建对话（已做变量替换）
func buildTestConversation(req *request.CompareTestRequest) []*schema.Message {
	msgs := make([]*schema.Message, 0)
	if len(req.Messages) > 0 {
		for _, m := range req.Messages {
			content := applyVariables(m.Content, req.Variables)
			role := schema.User
			if strings.ToLower(strings.TrimSpace(m.Role)) == "assistant" {
				role = schema.Assistant
			}
			msgs = append(msgs, &schema.Message{Role: role, Content: content})
		}
		return msgs
	}
	input := applyVariables(req.TestInput, req.Variables)
	if input != "" {
		msgs = append(msgs, &schema.Message{Role: schema.User, Content: input})
	}
	return msgs
}

// assembleTestMessages 组装测试对话：system 模式提示词作系统提示 + 对话；user 模式提示词作首条用户消息 + 后续对话
func assembleTestMessages(mode, prompt string, conversation []*schema.Message) []*schema.Message {
	var messages []*schema.Message
	if mode == "system" {
		messages = append(messages, &schema.Message{Role: schema.System, Content: prompt})
		if len(conversation) == 0 {
			messages = append(messages, &schema.Message{Role: schema.User, Content: "请按照系统提示词开始。"})
		} else {
			messages = append(messages, conversation...)
		}
	} else {
		messages = append(messages, &schema.Message{Role: schema.User, Content: prompt})
		messages = append(messages, conversation...)
	}
	return messages
}

// CompareTest 对比测试（非流式）：用原始/优化两版提示词跑同一测试对话
// 支持：独立测试模型(TestModelID)、变量替换({{key}})、多轮消息(Messages)。
func (s *promptOptimizer) CompareTest(ctx context.Context, req *request.CompareTestRequest) (*response.CompareTestResponse, error) {
	mode := normalizeMode(req.Mode)
	testModelID := req.TestModelID
	if testModelID == 0 {
		testModelID = req.ModelID
	}
	chatModel, err := s.newChatModel(ctx, testModelID)
	if err != nil {
		return nil, err
	}
	conversation := buildTestConversation(req)

	run := func(prompt string) (string, error) {
		messages := assembleTestMessages(mode, applyVariables(prompt, req.Variables), conversation)
		resp, genErr := chatModel.Generate(ctx, messages)
		if genErr != nil {
			return "", genErr
		}
		if resp == nil {
			return "", fmt.Errorf("模型返回为空")
		}
		return strings.TrimSpace(resp.Content), nil
	}

	originalOut, err := run(req.OriginalPrompt)
	if err != nil {
		return nil, fmt.Errorf("原始提示词测试失败: %v", err)
	}
	optimizedOut, err := run(req.OptimizedPrompt)
	if err != nil {
		return nil, fmt.Errorf("优化提示词测试失败: %v", err)
	}
	return &response.CompareTestResponse{OriginalOutput: originalOut, OptimizedOutput: optimizedOut}, nil
}

// CompareTestStream 对比测试（流式）：原始/优化两版并行流式输出，onDelta(side, delta)，side 为 original/optimized
func (s *promptOptimizer) CompareTestStream(
	ctx context.Context,
	req *request.CompareTestRequest,
	onDelta func(side, delta string),
	onSideDone func(side, full string),
) error {
	mode := normalizeMode(req.Mode)
	testModelID := req.TestModelID
	if testModelID == 0 {
		testModelID = req.ModelID
	}
	conversation := buildTestConversation(req)

	// 每个分支独立创建 chatModel，避免并发共用
	runSide := func(side, prompt string) error {
		cm, err := s.newChatModel(ctx, testModelID)
		if err != nil {
			return err
		}
		messages := assembleTestMessages(mode, applyVariables(prompt, req.Variables), conversation)
		reader, err := cm.Stream(ctx, messages)
		if err != nil {
			return err
		}
		defer reader.Close()
		var sb strings.Builder
		for {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			chunk, err := reader.Recv()
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return err
			}
			if chunk != nil && chunk.Content != "" {
				sb.WriteString(chunk.Content)
				if onDelta != nil {
					onDelta(side, chunk.Content)
				}
			}
		}
		if onSideDone != nil {
			onSideDone(side, strings.TrimSpace(sb.String()))
		}
		return nil
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	setErr := func(label string, e error) {
		if e == nil {
			return
		}
		mu.Lock()
		if firstErr == nil {
			firstErr = fmt.Errorf("%s测试失败: %v", label, e)
		}
		mu.Unlock()
	}
	wg.Add(2)
	go func() { defer wg.Done(); setErr("原始提示词", runSide("original", req.OriginalPrompt)) }()
	go func() { defer wg.Done(); setErr("优化提示词", runSide("optimized", req.OptimizedPrompt)) }()
	wg.Wait()
	return firstErr
}

// ============== 收藏 ==============

func (s *promptOptimizer) CreateFavorite(req *request.CreateOptimizeFavoriteRequest, userID *uint, tenantID, orgID uint) (*model.PromptOptimizeFavorite, error) {
	fav := &model.PromptOptimizeFavorite{
		Title:           strings.TrimSpace(req.Title),
		Mode:            req.Mode,
		OriginalPrompt:  req.OriginalPrompt,
		OptimizedPrompt: req.OptimizedPrompt,
		ModelName:       req.ModelName,
		CreatedBy:       userID,
		TenantID:        tenantID,
		OrgID:           orgID,
	}
	if err := global.GVA_DB.Create(fav).Error; err != nil {
		return nil, err
	}
	return fav, nil
}

func (s *promptOptimizer) ListFavorites(userID, tenantID uint) ([]model.PromptOptimizeFavorite, error) {
	list := make([]model.PromptOptimizeFavorite, 0)
	if err := global.GVA_DB.Where("created_by = ? AND tenant_id = ?", userID, tenantID).Order("id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (s *promptOptimizer) DeleteFavorite(id uint, userID, tenantID uint) error {
	result := global.GVA_DB.Where("id = ? AND created_by = ? AND tenant_id = ?", id, userID, tenantID).Delete(&model.PromptOptimizeFavorite{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("收藏不存在或无权限")
	}
	return nil
}

// ============== 优化模板 CRUD ==============

func (s *promptOptimizer) CreateTemplate(req *request.CreateOptimizeTemplateRequest, userID *uint) (*model.PromptOptimizeTemplate, error) {
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	tpl := &model.PromptOptimizeTemplate{
		Name:        strings.TrimSpace(req.Name),
		Type:        strings.TrimSpace(req.Type),
		Content:     req.Content,
		Description: req.Description,
		BuiltIn:     false,
		Sort:        req.Sort,
		Enabled:     enabled,
		CreatedBy:   userID,
	}
	if err := global.GVA_DB.Create(tpl).Error; err != nil {
		return nil, err
	}
	return tpl, nil
}

func (s *promptOptimizer) UpdateTemplate(req *request.UpdateOptimizeTemplateRequest) error {
	updates := map[string]interface{}{
		"name":        strings.TrimSpace(req.Name),
		"type":        strings.TrimSpace(req.Type),
		"content":     req.Content,
		"description": req.Description,
		"sort":        req.Sort,
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}
	result := global.GVA_DB.Model(&model.PromptOptimizeTemplate{}).Where("id = ?", req.ID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("模板不存在")
	}
	return nil
}

func (s *promptOptimizer) DeleteTemplate(id uint) error {
	var tpl model.PromptOptimizeTemplate
	if err := global.GVA_DB.Where("id = ?", id).First(&tpl).Error; err != nil {
		return fmt.Errorf("模板不存在")
	}
	if tpl.BuiltIn {
		return fmt.Errorf("内置模板不可删除，可改为停用")
	}
	return global.GVA_DB.Delete(&model.PromptOptimizeTemplate{}, id).Error
}

func (s *promptOptimizer) GetTemplateList(req *request.OptimizeTemplateSearch) (*response.OptimizeTemplateListResponse, error) {
	list := make([]model.PromptOptimizeTemplate, 0)
	var total int64
	db := global.GVA_DB.Model(&model.PromptOptimizeTemplate{})
	if req.Type != "" {
		db = db.Where("type = ?", req.Type)
	}
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		db = db.Where("name LIKE ? OR description LIKE ?", kw, kw)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}
	db = db.Order("built_in DESC, sort DESC, id ASC")
	if req.Page > 0 && req.PageSize > 0 {
		db = db.Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize)
	}
	if err := db.Find(&list).Error; err != nil {
		return nil, err
	}
	return &response.OptimizeTemplateListResponse{List: list, Total: total}, nil
}

// GetEnabledTemplates 返回全部启用模板（供前端下拉选择）
func (s *promptOptimizer) GetEnabledTemplates() ([]model.PromptOptimizeTemplate, error) {
	list := make([]model.PromptOptimizeTemplate, 0)
	if err := global.GVA_DB.Where("enabled = ?", true).
		Order("type ASC, built_in DESC, sort DESC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// SeedTemplatesIfEmpty 首次启动写入内置模板（按 name 幂等）
func (s *promptOptimizer) SeedTemplatesIfEmpty() {
	for _, bt := range builtinOptimizeTemplates {
		var existing model.PromptOptimizeTemplate
		err := global.GVA_DB.Where("name = ? AND built_in = ?", bt.name, true).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		tpl := model.PromptOptimizeTemplate{
			Name:        bt.name,
			Type:        bt.typ,
			Content:     bt.content,
			Description: bt.description,
			BuiltIn:     true,
			Sort:        bt.sort,
			Enabled:     true,
		}
		if err := global.GVA_DB.Create(&tpl).Error; err != nil {
			global.GVA_LOG.Warn("写入内置优化模板失败: " + err.Error())
		}
	}
}
