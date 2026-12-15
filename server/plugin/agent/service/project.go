package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	knowledgeModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// projectPromptMaxLen 项目上下文拼接的最大字符数（约束注入到 system prompt 的长度）
const projectPromptMaxLen = 4000

var Project = new(projectService)

type projectService struct{}

// SessionProjectContext 会话所属项目的运行时上下文
type SessionProjectContext struct {
	KnowledgeIDs []uint
	PromptPrefix string
	OK           bool
}

// CreateProject 创建项目
func (s *projectService) CreateProject(c *gin.Context, info *request.CreateProject) (*model.Project, error) {
	if err := rejectManagedProjectMembers(c.Request.Context(), info.MemberAgentUUIDs); err != nil {
		return nil, err
	}

	if strings.TrimSpace(info.Name) == "" {
		return nil, errors.New("项目名称不能为空")
	}

	userID := sys_utils.GetUserID(c)
	orgID := sys_utils.GetOrgId(c)
	status := 1

	project := model.Project{
		UUID:            model.NewProjectUUID(),
		Name:            info.Name,
		Description:     info.Description,
		Icon:            info.Icon,
		Instructions:    info.Instructions,
		Status:          &status,
		OrgID:           &orgID,
		VisibilityScope: normalizeProjectVisibilityScope(info.VisibilityScope),
		CreatedBy:       userID,
		KBs:             &[]knowledgeModel.KnowledgeBase{},
		// 团队专家：去重 + 剔除不存在的 agent（项目本身不是 agent，无自引用，selfUUID 传空）
		MemberAgentUUIDs:   normalizeSubAgentUUIDs(info.MemberAgentUUIDs, ""),
		LeaderSystemPrompt: info.LeaderSystemPrompt,
		LeaderLLMID:        info.LeaderLLMID,
	}

	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := s.validateKBs(c, tx, info.KbIDs); err != nil {
			return err
		}
		if err := tx.Create(&project).Error; err != nil {
			return err
		}
		if len(info.KbIDs) > 0 {
			var kbs []knowledgeModel.KnowledgeBase
			if err := tx.Where("id IN ?", uniqueUintIDs(info.KbIDs)).Find(&kbs).Error; err != nil {
				return err
			}
			if len(kbs) > 0 {
				if err := tx.Model(&project).Association("KBs").Replace(kbs); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// UpdateProject 更新项目
func (s *projectService) UpdateProject(c *gin.Context, info request.UpdateProject) error {
	if strings.TrimSpace(info.UUID) == "" {
		return errors.New("uuid不能为空")
	}

	var project model.Project
	if err := global.GVA_DB.Where("uuid = ?", info.UUID).First(&project).Error; err != nil {
		return fmt.Errorf("项目不存在")
	}

	if project.ManagedBy == "operations_analysis" {
		return errors.New("请在运营分析项目中管理该项目")
	}
	if !orgService.Service.Organizational.CanManageOwnedResource(c, project.OrgID, project.CreatedBy) {
		return errors.New("无操作权限")
	}

	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var original model.Project
		if err := tx.Where("uuid = ?", info.UUID).Preload("KBs").First(&original).Error; err != nil {
			return err
		}
		if original.KBs == nil {
			original.KBs = &[]knowledgeModel.KnowledgeBase{}
		}

		updates := map[string]interface{}{
			"updated_by": sys_utils.GetUserID(c),
		}
		if info.Name != nil {
			updates["name"] = *info.Name
		}
		if info.Description != nil {
			updates["description"] = info.Description
		}
		if info.Icon != nil {
			updates["icon"] = info.Icon
		}
		if info.Instructions != nil {
			updates["instructions"] = info.Instructions
		}
		if info.LeaderSystemPrompt != nil {
			updates["leader_system_prompt"] = info.LeaderSystemPrompt
		}
		if info.LeaderLLMID != nil {
			updates["leader_llm_id"] = info.LeaderLLMID
		}
		if info.Status != nil {
			updates["status"] = info.Status
		}
		if info.IsPinned != nil {
			updates["is_pinned"] = *info.IsPinned
		}
		if info.VisibilityScope != nil {
			updates["visibility_scope"] = normalizeProjectVisibilityScope(*info.VisibilityScope)
		}
		if info.MemberAgentUUIDs != nil {
			if err := rejectManagedProjectMembers(c.Request.Context(), *info.MemberAgentUUIDs); err != nil {
				return err
			}
			// map 形式的 .Updates() 不会对 []string 应用 serializer:json（GORM 已知限制），
			// 直接传 []string 会让 PostgreSQL 报 "could not determine data type of parameter"。
			// 这里手动 json.Marshal 成字符串再写入，与 serializer:json 的读路径完全一致。
			// 空数组 = 清空群成员；去重 + 剔除不存在的 agent。
			if b, e := json.Marshal(normalizeSubAgentUUIDs(*info.MemberAgentUUIDs, "")); e == nil {
				updates["member_agent_uuids"] = string(b)
			}
		}

		if info.KbIDs != nil {
			if err := s.validateKBs(c, tx, *info.KbIDs); err != nil {
				return err
			}
		}

		if err := tx.Model(&original).Updates(updates).Error; err != nil {
			return err
		}

		if info.KbIDs != nil {
			// 显式重建关联：先清掉该项目所有 project_knowledge 行，再按去重后的集合插入。
			// project_knowledge 无主键/唯一索引，GORM Association.Replace 在其上会重复累积(踩过坑)，故手动管理。
			if err := tx.Where("project_id = ?", original.ID).Delete(&model.ProjectKnowledge{}).Error; err != nil {
				return err
			}
			ids := uniqueUintIDs(*info.KbIDs)
			if len(ids) > 0 {
				var kbs []knowledgeModel.KnowledgeBase
				if err := tx.Where("id IN ?", ids).Find(&kbs).Error; err != nil {
					return err
				}
				rels := make([]model.ProjectKnowledge, 0, len(kbs))
				for _, kb := range kbs {
					rels = append(rels, model.ProjectKnowledge{ProjectID: original.ID, KnowledgeID: kb.ID})
				}
				if len(rels) > 0 {
					if err := tx.Create(&rels).Error; err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

// DeleteProject 删除项目（软删 + 清 join）
func (s *projectService) DeleteProject(c *gin.Context, uuidStr string) error {
	if strings.TrimSpace(uuidStr) == "" {
		return errors.New("uuid不能为空")
	}

	var project model.Project
	if err := global.GVA_DB.Where("uuid = ?", uuidStr).First(&project).Error; err != nil {
		return fmt.Errorf("项目不存在")
	}

	if project.ManagedBy == "operations_analysis" {
		return errors.New("请在运营分析项目中管理该项目")
	}
	if !orgService.Service.Organizational.CanManageOwnedResource(c, project.OrgID, project.CreatedBy) {
		return errors.New("无操作权限")
	}

	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var original model.Project
		if err := tx.Where("uuid = ?", uuidStr).Preload("KBs").First(&original).Error; err != nil {
			return err
		}
		if original.KBs == nil {
			original.KBs = &[]knowledgeModel.KnowledgeBase{}
		}
		// 清除知识库关联
		if err := tx.Model(&original).Association("KBs").Clear(); err != nil {
			return err
		}
		// 软删项目记忆
		if err := tx.Where("project_id = ?", original.ID).Delete(&model.ProjectMemory{}).Error; err != nil {
			return err
		}
		// 解除旗下会话的项目归属：项目删除后，会话退回为普通「通用助手」对话（agent_uuid 本就是通用助手，
		// 历史保留、仍可继续对话），与「移出项目」(project_id 置空) 同语义。若不置空，会话残留指向已删项目，
		// 前端仍按 project_id 分组并去拉项目 → 报「项目不存在」，形成打不开的孤儿会话。
		if err := tx.Model(&model.AgentSession{}).Where("project_id = ?", original.ID).Update("project_id", nil).Error; err != nil {
			return err
		}
		// 软删项目
		if err := tx.Delete(&original).Error; err != nil {
			return err
		}
		return nil
	})
}

// GetProjectByUUID 根据UUID获取项目（含 KBs + Memories）
func (s *projectService) GetProjectByUUID(c *gin.Context, uuidStr string) (model.Project, error) {
	var project model.Project
	if strings.TrimSpace(uuidStr) == "" {
		return project, errors.New("uuid不能为空")
	}

	if err := global.GVA_DB.Where("uuid = ?", uuidStr).First(&project).Error; err != nil {
		return project, fmt.Errorf("项目不存在")
	}

	if !s.canViewProject(c, &project) {
		return project, errors.New("无操作权限")
	}

	err := global.GVA_DB.Where("uuid = ?", uuidStr).
		Preload("KBs").
		Preload("Memories", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		First(&project).Error
	return project, err
}

// GetProjectList 分页获取项目列表
func (s *projectService) GetProjectList(c *gin.Context, info request.ProjectSearch) (list []model.Project, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	db := global.GVA_DB.Model(&model.Project{}).Where("COALESCE(managed_by, '') <> ? OR org_id = ?", "operations_analysis", sys_utils.GetOrgId(c))
	if strings.TrimSpace(info.Name) != "" {
		db = db.Where("name ILIKE ?", "%"+strings.TrimSpace(info.Name)+"%")
	}
	// 状态过滤：传 status 看指定状态(如 2=归档)；默认排除归档(只看正常)
	if info.Status != nil {
		db = db.Where("status = ?", *info.Status)
	} else {
		db = db.Where("status IS NULL OR status <> ?", 2)
	}
	// 私有硬隔离：他人 private 项目任何等级（含超管/ALL级）不可见，与智能体同口径
	db = db.Where(
		"created_by = ? OR COALESCE(visibility_scope, '') <> ?",
		sys_utils.GetUserID(c),
		orgService.ResourceVisibilityPrivate,
	)
	db = orgService.Service.Organizational.ApplyOwnedResourceFilter(db, c, "org_id", "created_by", "visibility_scope")

	if err = db.Count(&total).Error; err != nil {
		return
	}

	projects := make([]model.Project, 0)
	if limit != 0 {
		// 置顶优先，其次按更新时间
		db = db.Preload("KBs").Order("is_pinned DESC").Order("updated_at DESC").Limit(limit).Offset(offset)
	}
	err = db.Find(&projects).Error
	return projects, total, err
}

// CreateProjectMemory 创建项目记忆
func (s *projectService) CreateProjectMemory(c *gin.Context, info *request.CreateProjectMemory) (*model.ProjectMemory, error) {
	if info.ProjectID == 0 {
		return nil, errors.New("projectID不能为空")
	}
	if strings.TrimSpace(info.Content) == "" {
		return nil, errors.New("记忆内容不能为空")
	}

	if _, err := s.ensureProjectViewable(c, info.ProjectID); err != nil {
		return nil, err
	}

	uid := sys_utils.GetUserID(c)
	projectID := info.ProjectID
	memory := model.ProjectMemory{
		ProjectID: &projectID,
		Title:     info.Title,
		Content:   info.Content,
		Source:    "manual",
		CreatedBy: uid,
	}
	// 项目记忆是「个人单文档」：保证每个项目每个用户只有一条——先删掉本人在该项目的旧记忆，再写这一条。
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("project_id = ? AND created_by = ?", projectID, uid).Delete(&model.ProjectMemory{}).Error; err != nil {
			return err
		}
		return tx.Create(&memory).Error
	}); err != nil {
		return nil, fmt.Errorf("创建项目记忆失败: %v", err)
	}
	return &memory, nil
}

// UpdateProjectMemory 更新项目记忆
func (s *projectService) UpdateProjectMemory(c *gin.Context, info request.UpdateProjectMemory) error {
	if info.ID == 0 {
		return errors.New("ID不能为空")
	}

	var memory model.ProjectMemory
	if err := global.GVA_DB.Where("id = ?", info.ID).First(&memory).Error; err != nil {
		return fmt.Errorf("项目记忆不存在")
	}
	if memory.ProjectID == nil {
		return errors.New("项目记忆未关联项目")
	}
	if _, err := s.ensureProjectViewable(c, *memory.ProjectID); err != nil {
		return err
	}
	// 项目记忆是成员私有：仅本人可改（含超管/ALL级，列表本就只显示自己的，防按ID盲改）
	if memory.CreatedBy != sys_utils.GetUserID(c) {
		return errors.New("无权修改他人的项目记忆")
	}

	updates := map[string]interface{}{}
	if info.Title != nil {
		updates["title"] = info.Title
	}
	if info.Content != nil {
		updates["content"] = *info.Content
	}
	if len(updates) == 0 {
		return nil
	}
	return global.GVA_DB.Model(&memory).Updates(updates).Error
}

// RewriteProjectMemory 用「快速模型」按用户的自然语言指令改写/补充项目记忆（对齐 Claude：输入一句话→AI 改记忆），
// 收敛成单文档保存，返回更新后的完整记忆文本。
func (s *projectService) RewriteProjectMemory(c *gin.Context, info request.RewriteProjectMemory) (*model.ProjectMemory, error) {
	if info.ProjectID == 0 {
		return nil, errors.New("projectID不能为空")
	}
	instruction := strings.TrimSpace(info.Instruction)
	if instruction == "" {
		return nil, errors.New("请输入修改指令")
	}
	if _, err := s.ensureProjectViewable(c, info.ProjectID); err != nil {
		return nil, err
	}
	uid := sys_utils.GetUserID(c)

	// 读现有记忆（个人单文档；历史多条则合并喂给模型）
	var existing []model.ProjectMemory
	global.GVA_DB.Where("project_id = ? AND created_by = ?", info.ProjectID, uid).Order("created_at ASC").Find(&existing)
	var b strings.Builder
	for _, m := range existing {
		if strings.TrimSpace(m.Content) == "" {
			continue
		}
		b.WriteString(strings.TrimSpace(m.Content))
		b.WriteString("\n")
	}
	existingMemory := strings.TrimSpace(b.String())

	// 快速模型改写
	ctx := c.Request.Context()
	chatModel, err := buildFastChatModel(ctx)
	if err != nil {
		return nil, fmt.Errorf("初始化快速模型失败: %v", err)
	}

	sysPrompt := "你是项目记忆编辑助理。项目记忆是一篇【连贯、精炼】的中文文档（用户偏好、明确决定、关键背景、长期目标与约定）。" +
		"我会给你【现有项目记忆】与【用户的修改指令】。请按指令对记忆做最小必要的改写/补充/更正：" +
		"指令涉及的部分按指令更新，其余内容【原样保留】，不要凭空增删无关信息，不要寒暄或解释。" +
		"输出【更新后的完整项目记忆文档】本身（可用 Markdown 小标题/列表组织），不要任何额外说明。" +
		"若现有记忆为空，则直接据指令生成一篇简洁的初始记忆。"
	userPrompt := "【现有项目记忆】\n" + existingMemory + "\n\n【用户的修改指令】\n" + instruction

	result, err := chatModel.Generate(ctx, []*schema.Message{
		{Role: schema.System, Content: sysPrompt},
		{Role: schema.User, Content: userPrompt},
	})
	if err != nil || result == nil {
		return nil, fmt.Errorf("模型改写失败: %v", err)
	}
	if isTruncatedOutput(result) {
		return nil, errors.New("模型输出因长度上限被截断，已放弃本次改写（截断文档不能覆盖完整记忆），请精简记忆后重试")
	}
	doc := strings.TrimSpace(result.Content)
	if doc == "" {
		return nil, errors.New("模型返回为空，请重试")
	}

	// 收敛成单条保存（删旧 + 写新）
	pid := info.ProjectID
	memory := model.ProjectMemory{ProjectID: &pid, Content: doc, Source: "manual", CreatedBy: uid}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("project_id = ? AND created_by = ?", pid, uid).Delete(&model.ProjectMemory{}).Error; err != nil {
			return err
		}
		return tx.Create(&memory).Error
	}); err != nil {
		return nil, fmt.Errorf("保存项目记忆失败: %v", err)
	}
	return &memory, nil
}

// DeleteProjectMemory 删除项目记忆
func (s *projectService) DeleteProjectMemory(c *gin.Context, id uint) error {
	if id == 0 {
		return errors.New("ID不能为空")
	}

	var memory model.ProjectMemory
	if err := global.GVA_DB.Where("id = ?", id).First(&memory).Error; err != nil {
		return fmt.Errorf("项目记忆不存在")
	}
	if memory.ProjectID == nil {
		return errors.New("项目记忆未关联项目")
	}
	if _, err := s.ensureProjectViewable(c, *memory.ProjectID); err != nil {
		return err
	}
	// 项目记忆是成员私有：仅本人可删（含超管/ALL级）
	if memory.CreatedBy != sys_utils.GetUserID(c) {
		return errors.New("无权删除他人的项目记忆")
	}
	return global.GVA_DB.Delete(&memory).Error
}

// GetProjectMemoryList 分页获取项目记忆列表
func (s *projectService) GetProjectMemoryList(c *gin.Context, info request.ProjectMemorySearch) (list []model.ProjectMemory, total int64, err error) {
	if info.ProjectID == 0 {
		return nil, 0, errors.New("projectID不能为空")
	}
	if _, err = s.ensureProjectViewable(c, info.ProjectID); err != nil {
		return nil, 0, err
	}

	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	// 个人私有：每位成员只看自己的项目记忆（不计入团队）
	db := global.GVA_DB.Model(&model.ProjectMemory{}).
		Where("project_id = ? AND created_by = ?", info.ProjectID, sys_utils.GetUserID(c))
	if err = db.Count(&total).Error; err != nil {
		return
	}

	memories := make([]model.ProjectMemory, 0)
	if limit != 0 {
		db = db.Order("created_at DESC").Limit(limit).Offset(offset)
	}
	err = db.Find(&memories).Error
	return memories, total, err
}

// GetProjectSessionList 分页获取项目下的会话列表
func (s *projectService) GetProjectSessionList(c *gin.Context, info request.ProjectSessionSearch) (list []model.AgentSession, total int64, err error) {
	if info.ProjectID == 0 {
		return nil, 0, errors.New("projectID不能为空")
	}
	if _, err = s.ensureProjectViewable(c, info.ProjectID); err != nil {
		return nil, 0, err
	}

	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	db := global.GVA_DB.Model(&model.AgentSession{}).
		Where("project_id = ?", info.ProjectID).
		Where("is_debug = ?", false).
		Where("is_anonymous = ?", false)

	// 项目会话也是私人空间：一律只看自己的（含超管/ALL级），与对话中心口径一致
	db = db.Where("created_by = ?", sys_utils.GetUserID(c))

	if err = db.Count(&total).Error; err != nil {
		return
	}

	sessions := make([]model.AgentSession, 0)
	if limit != 0 {
		db = db.Order("updated_at DESC").Limit(limit).Offset(offset)
	}
	err = db.Find(&sessions).Error
	return sessions, total, err
}

// GetSessionProjectContext 根据会话ID读取其所属项目的运行时上下文（指令 + 记忆 + 知识库）
// 若会话不属于任何项目则返回 OK=false。该方法不依赖 gin.Context，供聊天运行时调用。
func (s *projectService) GetSessionProjectContext(ctx context.Context, sessionID string) (SessionProjectContext, error) {
	result := SessionProjectContext{KnowledgeIDs: []uint{}}
	if strings.TrimSpace(sessionID) == "" {
		return result, nil
	}

	db := global.GVA_DB.WithContext(ctx)

	var session model.AgentSession
	if err := db.Where("session_id = ?", sessionID).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return result, nil
		}
		return result, err
	}
	if session.ProjectID == nil {
		return result, nil
	}

	var project model.Project
	if err := db.Where("id = ?", *session.ProjectID).Preload("KBs").First(&project).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return result, nil
		}
		return result, err
	}

	// 收集知识库 ID（去重）
	if project.KBs != nil {
		seen := make(map[uint]struct{})
		for _, kb := range *project.KBs {
			if _, ok := seen[kb.ID]; ok {
				continue
			}
			seen[kb.ID] = struct{}{}
			result.KnowledgeIDs = append(result.KnowledgeIDs, kb.ID)
		}
	}

	// 读取项目记忆（个人私有：只注入本会话所有者自己的记忆，不计入团队/其他成员；匿名会话无个人记忆）
	var memories []model.ProjectMemory
	if session.CreatedBy != nil {
		if err := db.Where("project_id = ? AND created_by = ?", project.ID, *session.CreatedBy).
			Order("created_at ASC").Find(&memories).Error; err != nil {
			return result, err
		}
	}

	// 拼接 PromptPrefix
	var sb strings.Builder
	instructions := ""
	if project.Instructions != nil {
		instructions = strings.TrimSpace(*project.Instructions)
	}
	if instructions != "" {
		sb.WriteString("# 项目指令\n")
		sb.WriteString(instructions)
		sb.WriteString("\n\n")
	}
	if len(memories) > 0 {
		sb.WriteString("# 项目共享记忆\n")
		for _, m := range memories {
			content := strings.TrimSpace(m.Content)
			if content == "" {
				continue
			}
			sb.WriteString("- ")
			sb.WriteString(content)
			sb.WriteString("\n")
		}
	}

	prefix := strings.TrimRight(sb.String(), "\n")
	if len([]rune(prefix)) > projectPromptMaxLen {
		runes := []rune(prefix)
		prefix = string(runes[:projectPromptMaxLen])
	}
	result.PromptPrefix = prefix
	result.OK = prefix != "" || len(result.KnowledgeIDs) > 0
	return result, nil
}

// GetSessionProjectMemberUUIDs 读取会话所属项目的群成员 agent UUID 列表（项目「拉群」）。
// 不依赖 gin.Context，供聊天运行时调用；只读、错误/无项目时降级返回空，绝不影响主链路。
func (s *projectService) GetSessionProjectMemberUUIDs(ctx context.Context, sessionID string) []string {
	if strings.TrimSpace(sessionID) == "" {
		return nil
	}
	db := global.GVA_DB.WithContext(ctx)

	var session model.AgentSession
	if err := db.Where("session_id = ?", sessionID).First(&session).Error; err != nil {
		return nil
	}
	if session.ProjectID == nil || session.ProjectChatMode == "member" {
		return nil
	}

	var project model.Project
	if err := db.Select("member_agent_uuids").Where("id = ?", *session.ProjectID).First(&project).Error; err != nil {
		return nil
	}
	return project.MemberAgentUUIDs
}

// defaultLeaderPrompt 项目组长缺省提示词（未配置时用）；编排纪律由系统在 chat 链路自动注入，无需写在这里。
const defaultLeaderPrompt = "你是项目组长，负责理解用户的任务，并协调本项目的团队专家一起完成。"

// SessionLeaderConfig 会话所属项目的「组长」配置（v2：项目会话的 host = 项目组长，非游离 agent）。
type SessionLeaderConfig struct {
	ManagedBy    string
	ProjectID    uint
	SystemPrompt string
	LLMID        uint
	ProjectName  string
}

// GetSessionLeaderConfig 若会话归属某项目，返回该项目「组长」的运行配置（host 用）；否则 ok=false。
// 组长是项目自带的编排人格：SystemPrompt 取 LeaderSystemPrompt(空给缺省)，LLMID 取 LeaderLLMID(空回退默认LLM)。
// 只读降级，不依赖 gin.Context。
func (s *projectService) GetSessionLeaderConfig(ctx context.Context, sessionID string) (cfg SessionLeaderConfig, ok bool) {
	if strings.TrimSpace(sessionID) == "" {
		return SessionLeaderConfig{}, false
	}
	db := global.GVA_DB.WithContext(ctx)

	var session model.AgentSession
	if err := db.Where("session_id = ?", sessionID).First(&session).Error; err != nil {
		return SessionLeaderConfig{}, false
	}
	if session.ProjectID == nil || session.ProjectChatMode == "member" {
		return SessionLeaderConfig{}, false
	}

	var project model.Project
	if err := db.Select("id, name, leader_system_prompt, leader_llm_id, managed_by").Where("id = ?", *session.ProjectID).First(&project).Error; err != nil {
		return SessionLeaderConfig{}, false
	}

	cfg.ProjectName = project.Name
	cfg.ProjectID = project.ID
	cfg.ManagedBy = project.ManagedBy
	if project.LeaderSystemPrompt != nil {
		cfg.SystemPrompt = strings.TrimSpace(*project.LeaderSystemPrompt)
	}
	if project.ManagedBy == "operations_analysis" {
		cfg.SystemPrompt = agent_builder.OperationsLeaderPrompt + "\n" + cfg.SystemPrompt
	} else if cfg.SystemPrompt == "" {
		cfg.SystemPrompt = defaultLeaderPrompt
	}
	if project.LeaderLLMID != nil && *project.LeaderLLMID > 0 {
		cfg.LLMID = *project.LeaderLLMID
	} else if m, err := (&mmService.DefaultService{}).GetDefaultLLM(ctx); err == nil {
		cfg.LLMID = m.ID
	}
	return cfg, true
}

// validateKBs 校验知识库存在且当前用户有权关联
func (s *projectService) validateKBs(c *gin.Context, tx *gorm.DB, kbIDs []uint) error {
	ids := uniqueUintIDs(kbIDs)
	if len(ids) == 0 {
		return nil
	}
	var kbs []knowledgeModel.KnowledgeBase
	if err := tx.Where("id IN ?", ids).Find(&kbs).Error; err != nil {
		return err
	}
	if len(kbs) != len(ids) {
		return fmt.Errorf("存在无效的知识库关联")
	}
	for _, kb := range kbs {
		if !orgService.Service.Organizational.CanViewOwnedResource(c, kb.OrgID, kb.CreatedBy, kb.VisibilityScope) {
			return fmt.Errorf("无权关联知识库「%s」", kb.Name)
		}
	}
	return nil
}

// ensureProjectManageable 校验项目存在且当前用户可管理
func (s *projectService) ensureProjectManageable(c *gin.Context, projectID uint) (model.Project, error) {
	var project model.Project
	if err := global.GVA_DB.Where("id = ?", projectID).First(&project).Error; err != nil {
		return project, fmt.Errorf("项目不存在")
	}
	if project.ManagedBy == "operations_analysis" && (project.OrgID == nil || *project.OrgID != sys_utils.GetOrgId(c)) {
		return project, errors.New("无操作权限")
	}
	if !orgService.Service.Organizational.CanManageOwnedResource(c, project.OrgID, project.CreatedBy) {
		return project, errors.New("无操作权限")
	}
	return project, nil
}

// ensureProjectViewable 校验项目存在且当前用户可查看
func (s *projectService) ensureProjectViewable(c *gin.Context, projectID uint) (model.Project, error) {
	var project model.Project
	if err := global.GVA_DB.Where("id = ?", projectID).First(&project).Error; err != nil {
		return project, fmt.Errorf("项目不存在")
	}
	if !s.canViewProject(c, &project) {
		return project, errors.New("无操作权限")
	}
	return project, nil
}

// canViewProject 项目可见性（与智能体同口径）：
// 私有(private)硬隔离——仅创建者可见（含超管/ALL级）；其余沿用组织树可见性判断。
func (s *projectService) canViewProject(c *gin.Context, p *model.Project) bool {
	if p != nil && p.ManagedBy == "operations_analysis" && (p.OrgID == nil || *p.OrgID != sys_utils.GetOrgId(c)) {
		return false
	}
	uid := sys_utils.GetUserID(c)
	if p.CreatedBy != 0 && p.CreatedBy == uid {
		return orgService.Service.Organizational.CanViewOwnedResource(c, p.OrgID, p.CreatedBy, p.VisibilityScope)
	}
	if normalizeProjectVisibilityScope(p.VisibilityScope) == orgService.ResourceVisibilityPrivate {
		return false
	}
	return orgService.Service.Organizational.CanViewOwnedResource(c, p.OrgID, p.CreatedBy, p.VisibilityScope)
}

func normalizeProjectVisibilityScope(scope string) string {
	switch scope {
	case orgService.ResourceVisibilityPrivate:
		return orgService.ResourceVisibilityPrivate
	case orgService.ResourceVisibilityOrganization:
		return orgService.ResourceVisibilityOrganization
	default:
		return orgService.ResourceVisibilityOrganization
	}
}

// ===== 项目上下文注入 / 自动记忆沉淀 =====

const (
	// projectAutoMemoryMax 单个项目自动记忆上限，避免无限增长
	projectAutoMemoryMax = 80
	// autoMemoryRecentMsgs 自动沉淀时回看的最近消息条数
	autoMemoryRecentMsgs = 12
	// autoMemoryMaxNewPerRun 单次最多新增的自动记忆条数
	autoMemoryMaxNewPerRun = 3
)

// MergeContext 把会话所属项目的上下文合并进给定运行时配置：项目知识库去重并入 kbIDs，
// 项目指令+记忆拼到 systemPrompt 之前。会话不属于任何项目时原样返回，供 SSE / OpenAI 两条聊天链路复用。
func (s *projectService) MergeContext(ctx context.Context, sessionID string, kbIDs []uint, systemPrompt string) ([]uint, string) {
	projectCtx, err := s.GetSessionProjectContext(ctx, sessionID)
	if err != nil {
		global.GVA_LOG.Warn("获取项目上下文失败", zap.String("sessionID", sessionID), zap.Error(err))
		return kbIDs, systemPrompt
	}
	if !projectCtx.OK {
		return kbIDs, systemPrompt
	}
	if len(projectCtx.KnowledgeIDs) > 0 {
		seen := make(map[uint]struct{}, len(kbIDs))
		for _, id := range kbIDs {
			seen[id] = struct{}{}
		}
		for _, id := range projectCtx.KnowledgeIDs {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			kbIDs = append(kbIDs, id)
		}
	}
	if projectCtx.PromptPrefix != "" {
		systemPrompt = projectCtx.PromptPrefix + "\n\n" + systemPrompt
	}
	return kbIDs, systemPrompt
}

// AutoExtractMemoryAsync 在一轮对话结束后异步从最近对话中沉淀项目记忆（仅当会话归属项目）。
// 不阻塞聊天响应；用独立后台 context，避免请求结束后被取消。
func (s *projectService) AutoExtractMemoryAsync(sessionID string) {
	if strings.TrimSpace(sessionID) == "" {
		return
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.GVA_LOG.Error("项目记忆自动沉淀异常", zap.Any("recover", r))
			}
		}()
		s.autoExtractMemory(context.Background(), sessionID)
	}()
}

func (s *projectService) autoExtractMemory(ctx context.Context, sessionID string) {
	db := global.GVA_DB.WithContext(ctx)

	var session model.AgentSession
	if err := db.Where("session_id = ?", sessionID).First(&session).Error; err != nil || session.ProjectID == nil {
		return
	}
	if session.CreatedBy == nil {
		return // 匿名会话不沉淀个人记忆
	}
	if session.OrgID == nil {
		global.GVA_LOG.Warn("跳过项目记忆自动沉淀: 会话缺少组织上下文", zap.String("sessionID", sessionID))
		return
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, *session.OrgID); err != nil {
		global.GVA_LOG.Warn("跳过项目记忆自动沉淀: 组织积分检查未通过",
			zap.String("sessionID", sessionID), zap.Uint("orgID", *session.OrgID), zap.Error(err))
		return
	}
	projectID := *session.ProjectID
	memOwner := *session.CreatedBy

	// 最近对话（按时间倒序取 N 条后翻正）
	var msgs []model.AgentMessage
	if err := db.Where("session_id = ?", sessionID).Order("created_at DESC").Limit(autoMemoryRecentMsgs).Find(&msgs).Error; err != nil || len(msgs) == 0 {
		return
	}
	var convo strings.Builder
	for i := len(msgs) - 1; i >= 0; i-- {
		text := partsToPlainText(msgs[i].Content)
		if strings.TrimSpace(text) == "" {
			continue
		}
		role := "用户"
		if msgs[i].Role == schema.Assistant {
			role = "助手"
		}
		convo.WriteString(role)
		convo.WriteString("：")
		convo.WriteString(text)
		convo.WriteString("\n")
	}
	conversation := strings.TrimSpace(convo.String())
	if conversation == "" {
		return
	}

	// 项目记忆是「单文档」(对齐 Claude)：读现有记忆(历史可能有多条，合并喂给模型，最终收敛成一条)，
	// 与最近对话一起交给模型，重新合成一篇更新后的完整记忆。
	var existing []model.ProjectMemory
	db.Where("project_id = ? AND created_by = ?", projectID, memOwner).Order("created_at ASC").Find(&existing)
	var existingDoc strings.Builder
	for _, m := range existing {
		if strings.TrimSpace(m.Content) == "" {
			continue
		}
		existingDoc.WriteString(strings.TrimSpace(m.Content))
		existingDoc.WriteString("\n")
	}
	existingMemory := strings.TrimSpace(existingDoc.String())

	// 快速模型合成
	chatModel, err := buildFastChatModel(ctx)
	if err != nil {
		return
	}

	sysPrompt := "你是项目记忆助理。项目记忆是一篇【连贯、精炼】的中文文档，记录该项目里值得长期记住的稳定信息" +
		"（用户偏好、明确决定、关键背景、长期目标与约定）。我会给你【现有项目记忆】与【最近对话】，" +
		"请输出【更新后的完整项目记忆文档】：在现有记忆基础上，整合本次对话中新增或变化的长期信息，删去过时内容，" +
		"保持精炼连贯（可分小段，不要写流水账、寒暄或一次性内容）。" +
		"如果本次对话没有任何值得更新的内容，就原样输出现有记忆；若现有记忆为空且无可记录内容，只输出 NONE。"
	userPrompt := "【现有项目记忆】\n" + existingMemory + "\n\n【最近对话】\n" + conversation

	result, err := chatModel.Generate(ctx, []*schema.Message{
		{Role: schema.System, Content: sysPrompt},
		{Role: schema.User, Content: userPrompt},
	})
	if err != nil || result == nil {
		return
	}
	if isTruncatedOutput(result) {
		global.GVA_LOG.Warn("项目记忆合成输出被截断，放弃本轮以免覆盖完整记忆", zap.Uint("projectID", projectID))
		return
	}
	doc := strings.TrimSpace(result.Content)
	if doc == "" || strings.EqualFold(doc, "NONE") || doc == existingMemory {
		return // 无实质更新
	}

	// 收敛成单条：删掉该项目所有旧记忆，写入这一条合成文档。
	pid := projectID
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("project_id = ? AND created_by = ?", projectID, memOwner).Delete(&model.ProjectMemory{}).Error; err != nil {
			return err
		}
		return tx.Create(&model.ProjectMemory{ProjectID: &pid, Content: doc, Source: "auto", CreatedBy: memOwner}).Error
	}); err != nil {
		global.GVA_LOG.Warn("写入项目记忆(单文档)失败", zap.Error(err))
		return
	}
	global.GVA_LOG.Info("项目记忆已更新(单文档)", zap.Uint("projectID", projectID))
}

// partsToPlainText 把消息内容(jsonb parts)拼成纯文本
func partsToPlainText(parts *model.ChatMessageParts) string {
	if parts == nil {
		return ""
	}
	var b strings.Builder
	for _, p := range *parts {
		if p.Text != "" {
			b.WriteString(p.Text)
			b.WriteString(" ")
		}
	}
	return strings.TrimSpace(b.String())
}

// normalizeMemory 归一化记忆文本，用于去重比较
func normalizeMemory(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimLeft(s, "-•* ")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "　", "")
	return strings.TrimSpace(s)
}

func rejectManagedProjectMembers(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.Agent{}).Where("uuid IN ? AND managed_by = ?", ids, "operations_analysis").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("运营分析成员只能由所属运营项目管理")
	}
	return nil
}
