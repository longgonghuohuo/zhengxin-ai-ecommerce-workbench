package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	agentPermission "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/permission"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	knowledgeModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	mcpModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var Agent = new(agt)

type agt struct{}

// CreateAgent 创建助理记录
func (s *agt) CreateAgent(c *gin.Context, info *request.CreateAgent) (agent *model.Agent, err error) {
	if err := validateAgentModelConfig(info.ModelConfig); err != nil {
		return nil, err
	}

	contextConfigJSON, err := mergeAgentContextConfig(nil, info.ContextConfig, info.ModelConfig)
	if err != nil {
		return nil, err
	}

	// 检查是否有这个llm - 直接从数据库查询
	var llm mmModel.Model
	if err := global.GVA_DB.Where("id = ?", info.LLMID).First(&llm).Error; err != nil {
		return nil, fmt.Errorf("LLM模型不存在")
	}
	status := 1
	if info.Status != nil {
		status = *info.Status
	}
	isPublic := false
	if info.IsPublic != nil {
		isPublic = *info.IsPublic
	}
	enableUI := false
	if info.EnableUI != nil {
		enableUI = *info.EnableUI
	}
	enableSandbox := false
	if info.EnableSandbox != nil {
		enableSandbox = *info.EnableSandbox
	}
	enableBrowser := false
	if info.EnableBrowser != nil {
		enableBrowser = *info.EnableBrowser
	}
	isCatalogAdmin := orgService.Service.Organizational.IsSuperAdmin(c)
	canManageCategories := agentPermission.CanManageAgentCategories(sys_utils.GetUserAuthorityId(c))
	featured := false
	if isCatalogAdmin && info.Featured != nil {
		featured = *info.Featured
	}
	showInWorkbench := true
	if isCatalogAdmin && info.ShowInWorkbench != nil {
		showInWorkbench = *info.ShowInWorkbench
	}
	displayOrder := 0
	if isCatalogAdmin {
		displayOrder = info.DisplayOrder
	}
	visibilityScope := normalizeAgentVisibilityScope(info.VisibilityScope)
	if err := ensureVisibilityScopeAllowed(c, visibilityScope); err != nil {
		return nil, err
	}
	categoryID, err := resolveAgentCreateCategory(c.Request.Context(), info.Name, visibilityScope, info.CategoryID, canManageCategories)
	if err != nil {
		return nil, err
	}
	// 生成uuid
	uuid := uuid.New()

	// 获取当前用户和组织信息
	userID := sys_utils.GetUserID(c)
	orgID := sys_utils.GetOrgId(c)

	// 创建Agent记录
	agt := model.Agent{
		UUID:            uuid,
		Name:            &info.Name,
		Description:     &info.Description,
		Avatar:          &info.Avatar,
		LlmID:           &llm.ID,
		ImageGenLLMID:   info.ImageGenLLMID,
		SystemPrompt:    &info.SystemPrompt,
		Capability:      &info.Capability,
		OpeningRemark:   &info.OpeningRemark,
		InputGuide:      &info.InputGuide,
		CategoryID:      categoryID,
		DisplayOrder:    displayOrder,
		Featured:        featured,
		ShowInWorkbench: showInWorkbench,
		ContextConfig:   contextConfigJSON,
		SkillNames:      normalizeSkillNames(info.SkillNames),
		WorkflowIDs:     info.WorkflowIDs,
		SubAgentUUIDs:   normalizeSubAgentUUIDs(info.SubAgentUUIDs, uuid.String()),
		Variables:       normalizeAgentVariables(info.Variables),
		CreatedBy:       userID,
		OrgID:           &orgID,
		Status:          &status,
		IsPublic:        isPublic,
		EnableUI:        &enableUI,
		EnableSandbox:   &enableSandbox,
		EnableBrowser:   &enableBrowser,
		VisibilityScope: visibilityScope,
		KBs:             &[]knowledgeModel.KnowledgeBase{}, // 初始化为空切片指针
		McpServers:      &[]mcpModel.McpServer{},           // 初始化为空切片指针
		Tags:            &[]model.AgentTag{},               // 初始化为空切片指针
	}

	// 使用事务来确保一致性
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := Service.AgentCategory.ValidateCategoryID(tx, categoryID); err != nil {
			return err
		}
		if err := s.validateRelatedResources(c, tx, info.KbIDs, info.McpServerIDs); err != nil {
			return err
		}
		// 创建Agent
		if err := tx.Create(&agt).Error; err != nil {
			return err
		}

		// 智能体设为共享(团队/平台)时，引用的本人私有技能同步升级为团队共享
		if visibilityScope != orgService.ResourceVisibilityPrivate {
			if err := AgentSkill.PromoteSkillsToOrganization(c, tx, agt.SkillNames); err != nil {
				return fmt.Errorf("同步共享技能失败: %w", err)
			}
		}

		// 处理知识库关联
		if len(info.KbIDs) > 0 {
			var kbs []knowledgeModel.KnowledgeBase
			if err := tx.Where("id IN ?", info.KbIDs).Find(&kbs).Error; err != nil {
				return err
			}
			if len(kbs) > 0 {
				// 注意这里使用字段名称而不是字符串
				if err := tx.Model(&agt).Association("KBs").Replace(kbs); err != nil {
					return err
				}
			}
		}

		// 处理McpServer关联
		if len(info.McpServerIDs) > 0 {
			var mcpServers []mcpModel.McpServer
			if err := tx.Where("id IN ?", info.McpServerIDs).Find(&mcpServers).Error; err != nil {
				return err
			}
			if len(mcpServers) > 0 {
				// 注意这里使用字段名称而不是字符串
				if err := tx.Model(&agt).Association("McpServers").Replace(mcpServers); err != nil {
					return err
				}
			}
		}

		// 处理标签关联
		if len(info.TagIDs) > 0 {
			var tags []model.AgentTag
			if err := tx.Where("id IN ?", info.TagIDs).Find(&tags).Error; err != nil {
				return err
			}
			if len(tags) > 0 {
				if err := tx.Model(&agt).Association("Tags").Replace(tags); err != nil {
					return err
				}
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	fillAgentModelConfig(&agt)
	return &agt, nil
}

// DeleteAgent 删除助理记录
func (s *agt) DeleteAgent(c *gin.Context, uuid string) (err error) {
	parsedUUID, err := agentuuid.Parse(uuid, "uuid")
	if err != nil {
		return err
	}

	// 获取Agent记录
	var agent model.Agent
	if err := global.GVA_DB.Where("uuid::text = ?", parsedUUID.String()).First(&agent).Error; err != nil {
		return fmt.Errorf("助理不存在")
	}

	if agent.ManagedBy == "operations_analysis" {
		return errors.New("请在运营分析小组中管理该分析员")
	}

	// 检查权限
	if !orgService.Service.Organizational.CanManageOwnedResource(c, agent.OrgID, agent.CreatedBy) {
		return errors.New("无操作权限")
	}

	// 使用事务来确保一致性
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 先获取Agent并预加载关联关系
		var agent model.Agent
		if err := tx.Where("uuid::text = ?", parsedUUID.String()).Preload("KBs").Preload("McpServers").Preload("Tags").First(&agent).Error; err != nil {
			return err
		}

		// 确保KBs和McpServers和Tags不是nil
		if agent.KBs == nil {
			agent.KBs = &[]knowledgeModel.KnowledgeBase{}
		}
		if agent.McpServers == nil {
			agent.McpServers = &[]mcpModel.McpServer{}
		}
		if agent.Tags == nil {
			agent.Tags = &[]model.AgentTag{}
		}

		// 清除知识库关联
		if err := tx.Model(&agent).Association("KBs").Clear(); err != nil {
			return err
		}

		// 清除McpServer关联
		if err := tx.Model(&agent).Association("McpServers").Clear(); err != nil {
			return err
		}

		// 清除标签关联
		if err := tx.Model(&agent).Association("Tags").Clear(); err != nil {
			return err
		}

		// 删除Agent记录
		if err := tx.Delete(&agent).Error; err != nil {
			return err
		}

		return nil
	})

	return err
}

// UpdateAgent 更新助理记录
// Author [yourname](https://github.com/yourname)
func (s *agt) UpdateAgent(c *gin.Context, agt request.UpdateAgent) (err error) {
	if err := validateAgentModelConfig(agt.ModelConfig); err != nil {
		return err
	}
	parsedUUID, err := agentuuid.Parse(agt.UUID, "uuid")
	if err != nil {
		return err
	}

	// 获取Agent记录
	var agent model.Agent
	if err := global.GVA_DB.Where("uuid::text = ?", parsedUUID.String()).First(&agent).Error; err != nil {
		return fmt.Errorf("助理不存在")
	}

	if agent.ManagedBy == "operations_analysis" {
		return errors.New("请在运营分析小组中管理该分析员")
	}

	// 检查权限
	if !orgService.Service.Organizational.CanManageOwnedResource(c, agent.OrgID, agent.CreatedBy) {
		return errors.New("无操作权限")
	}

	// 使用事务来确保一致性
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 先获取原始Agent，并预加载关联关系
		var originalAgent model.Agent
		if err := tx.Where("uuid::text = ?", parsedUUID.String()).Preload("KBs").Preload("McpServers").Preload("Tags").First(&originalAgent).Error; err != nil {
			return err
		}

		// 确保KBs和McpServers和Tags不是nil
		if originalAgent.KBs == nil {
			originalAgent.KBs = &[]knowledgeModel.KnowledgeBase{}
		}
		if originalAgent.McpServers == nil {
			originalAgent.McpServers = &[]mcpModel.McpServer{}
		}
		if originalAgent.Tags == nil {
			originalAgent.Tags = &[]model.AgentTag{}
		}

		// 构建更新字段map，只更新非nil的字段
		updates := map[string]interface{}{
			"updated_by": sys_utils.GetUserID(c),
		}

		if agt.Name != nil {
			updates["name"] = agt.Name
		}
		if agt.Description != nil {
			updates["description"] = agt.Description
		}
		if agt.Avatar != nil {
			updates["avatar"] = agt.Avatar
		}
		if agt.LLMID != nil {
			updates["llm_id"] = agt.LLMID
		}
		if agt.ImageGenLLMID != nil {
			updates["image_gen_llm_id"] = agt.ImageGenLLMID
		}
		if agt.SystemPrompt != nil {
			updates["system_prompt"] = agt.SystemPrompt
		}
		if agt.Capability != nil {
			updates["capability"] = agt.Capability
		}
		if agt.OpeningRemark != nil {
			updates["opening_remark"] = agt.OpeningRemark
		}
		if agt.InputGuide != nil {
			updates["input_guide"] = agt.InputGuide
		}
		isCatalogAdmin := orgService.Service.Organizational.IsSuperAdmin(c)
		canManageCategories := agentPermission.CanManageAgentCategories(sys_utils.GetUserAuthorityId(c))
		if canManageCategories && agt.CategoryID != nil {
			if *agt.CategoryID == 0 {
				updates["category_id"] = nil
			} else {
				if err := Service.AgentCategory.ValidateCategoryID(tx, agt.CategoryID); err != nil {
					return err
				}
				updates["category_id"] = agt.CategoryID
			}
		}
		if isCatalogAdmin && agt.DisplayOrder != nil {
			updates["display_order"] = agt.DisplayOrder
		}
		if isCatalogAdmin && agt.Featured != nil {
			updates["featured"] = agt.Featured
		}
		if isCatalogAdmin && agt.ShowInWorkbench != nil {
			updates["show_in_workbench"] = agt.ShowInWorkbench
		}
		if agt.ContextConfig != nil || agt.ModelConfig != nil {
			rawContextConfig := ""
			if agt.ContextConfig != nil {
				rawContextConfig = *agt.ContextConfig
			}
			nextContextConfig, buildErr := mergeAgentContextConfig(originalAgent.ContextConfig, rawContextConfig, agt.ModelConfig)
			if buildErr != nil {
				return buildErr
			}
			updates["context_config"] = nextContextConfig
		}
		if agt.Status != nil {
			updates["status"] = agt.Status
		}
		if agt.IsPublic != nil {
			updates["is_public"] = agt.IsPublic
		}
		if agt.EnableUI != nil {
			updates["enable_ui"] = agt.EnableUI
		}
		if agt.EnableSandbox != nil {
			updates["enable_sandbox"] = agt.EnableSandbox
		}
		if agt.EnableBrowser != nil {
			updates["enable_browser"] = agt.EnableBrowser
		}
		if agt.VisibilityScope != nil {
			nextScope := normalizeAgentVisibilityScope(*agt.VisibilityScope)
			if err := ensureVisibilityScopeAllowed(c, nextScope); err != nil {
				return err
			}
			updates["visibility_scope"] = nextScope
		}
		// 注意：map 形式的 .Updates() 不会对 []string 应用 serializer:json（GORM 已知限制），
		// 直接传 []string 会让 PostgreSQL 报 "could not determine data type of parameter"。
		// 这里手动 json.Marshal 成字符串再写入，与 serializer:json 的读路径完全一致。
		if agt.SkillNames != nil {
			if b, e := json.Marshal(normalizeSkillNames(*agt.SkillNames)); e == nil {
				updates["skill_names"] = string(b)
			}
		}
		if agt.WorkflowIDs != nil {
			if b, e := json.Marshal(*agt.WorkflowIDs); e == nil {
				updates["workflow_ids"] = string(b)
			}
		}
		if agt.SubAgentUUIDs != nil {
			// 空数组 = 清空；剔除自身 UUID、去重、剔除不存在的 agent
			if b, e := json.Marshal(normalizeSubAgentUUIDs(*agt.SubAgentUUIDs, parsedUUID.String())); e == nil {
				updates["sub_agent_uuids"] = string(b)
			}
		}
		if agt.Variables != nil {
			// 空数组 = 清空开场变量
			if b, e := json.Marshal(normalizeAgentVariables(*agt.Variables)); e == nil {
				updates["variables"] = string(b)
			}
		}

		if err := s.validateRelatedResources(c, tx, sliceFromPointer(agt.KbIDs), sliceFromPointer(agt.McpServerIDs)); err != nil {
			return err
		}

		// 更新Agent记录（只更新传入的字段）
		if err := tx.Model(&originalAgent).Updates(updates).Error; err != nil {
			return err
		}

		// 智能体最终为共享(团队/平台)时，引用的本人私有技能同步升级为团队共享。
		// 最终值 = 本次传入值，未传则取原值；技能列表同理。
		finalScope := originalAgent.VisibilityScope
		if v, ok := updates["visibility_scope"].(string); ok {
			finalScope = v
		}
		finalSkills := originalAgent.SkillNames
		if agt.SkillNames != nil {
			finalSkills = normalizeSkillNames(*agt.SkillNames)
		}
		if finalScope != orgService.ResourceVisibilityPrivate {
			if err := AgentSkill.PromoteSkillsToOrganization(c, tx, finalSkills); err != nil {
				return fmt.Errorf("同步共享技能失败: %w", err)
			}
		}

		// 处理知识库关联 - 只有当KbIDs不为nil时才处理
		if agt.KbIDs != nil {
			if len(*agt.KbIDs) > 0 {
				var kbs []knowledgeModel.KnowledgeBase
				if err := tx.Where("id IN ?", *agt.KbIDs).Find(&kbs).Error; err != nil {
					return err
				}
				if len(kbs) > 0 {
					// 清空现有关联，然后添加新关联
					if err := tx.Model(&originalAgent).Association("KBs").Clear(); err != nil {
						return err
					}
					if err := tx.Model(&originalAgent).Association("KBs").Append(kbs); err != nil {
						return err
					}
				}
			} else {
				// 如果传入空数组，则清空关联
				if err := tx.Model(&originalAgent).Association("KBs").Clear(); err != nil {
					return err
				}
			}
		}
		// 如果KbIDs为nil，则不做任何操作，保持原有关联

		// 处理McpServer关联 - 只有当McpServerIDs不为nil时才处理
		if agt.McpServerIDs != nil {
			if len(*agt.McpServerIDs) > 0 {
				var mcpServers []mcpModel.McpServer
				if err := tx.Where("id IN ?", *agt.McpServerIDs).Find(&mcpServers).Error; err != nil {
					return err
				}
				if len(mcpServers) > 0 {
					// 清空现有关联，然后添加新关联
					if err := tx.Model(&originalAgent).Association("McpServers").Clear(); err != nil {
						return err
					}
					if err := tx.Model(&originalAgent).Association("McpServers").Append(mcpServers); err != nil {
						return err
					}
				}
			} else {
				// 如果传入空数组，则清空关联
				if err := tx.Model(&originalAgent).Association("McpServers").Clear(); err != nil {
					return err
				}
			}
		}
		// 如果McpServerIDs为nil，则不做任何操作，保持原有关联

		// 处理标签关联 - 只有当TagIDs不为nil时才处理
		if agt.TagIDs != nil {
			if len(*agt.TagIDs) > 0 {
				var tags []model.AgentTag
				if err := tx.Where("id IN ?", *agt.TagIDs).Find(&tags).Error; err != nil {
					return err
				}
				if len(tags) > 0 {
					// 清空现有关联，然后添加新关联
					if err := tx.Model(&originalAgent).Association("Tags").Clear(); err != nil {
						return err
					}
					if err := tx.Model(&originalAgent).Association("Tags").Append(tags); err != nil {
						return err
					}
				}
			} else {
				// 如果传入空数组，则清空关联
				if err := tx.Model(&originalAgent).Association("Tags").Clear(); err != nil {
					return err
				}
			}
		}
		// 如果TagIDs为nil，则不做任何操作，保持原有关联

		return nil
	})

	return err
}

// GetAgent 根据uuid获取助理记录
// Author [yourname](https://github.com/yourname)
func (s *agt) GetAgent(c *gin.Context, uuid string) (agt model.Agent, err error) {
	parsedUUID, err := agentuuid.Parse(uuid, "uuid")
	if err != nil {
		return agt, err
	}

	// 获取Agent记录
	if err := global.GVA_DB.Where("uuid::text = ?", parsedUUID.String()).First(&agt).Error; err != nil {
		return agt, fmt.Errorf("助理不存在")
	}

	// 检查权限（含 platform 公用与组织获配级联，与列表过滤同语义）
	if !s.canViewAgent(c, &agt) {
		return agt, errors.New("无操作权限")
	}

	db := global.GVA_DB.Model(&model.Agent{})
	err = db.Where("uuid::text = ?", parsedUUID.String()).Preload("LLM", func(db *gorm.DB) *gorm.DB {
		return db.Select("id, name, display_name, reasoning")
	}).Preload("KBs").Preload("McpServers").Preload("Tags").Preload("Category").Preload("Org").First(&agt).Error
	if err == nil {
		fillAgentModelConfig(&agt)
		fillModelCapabilities(agt.LLM)
	}
	return
}

// DefaultAgentUUID 通用助手固定 UUID：新对话不选 agent 时的默认兜底（类 Claude 默认模型）
const DefaultAgentUUID = "00000000-0000-0000-0000-00000000a9e7"

// GetOrCreateDefaultAgent 获取（不存在则创建）「通用助手」——使用 model_manager 默认对话模型、通用人设，不挂特定知识库/工具。
// 新对话不选 agent 时由它兜底，用户上来即可打字。
func (s *agt) GetOrCreateDefaultAgent(c *gin.Context) (*model.Agent, error) {
	defUUID, perr := uuid.Parse(DefaultAgentUUID)
	if perr != nil {
		return nil, perr
	}

	var existing model.Agent
	err := global.GVA_DB.Where("uuid::text = ?", defUUID.String()).
		Preload("LLM", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, display_name, reasoning")
		}).First(&existing).Error
	if err == nil {
		// 自愈：通用助手必须是平台公用——它是所有组织的对话兜底，
		// 挂在创建者组织+organization 会让其它组织的低权限成员 403。
		if existing.VisibilityScope != orgService.ResourceVisibilityPlatform {
			if uerr := global.GVA_DB.Model(&model.Agent{}).
				Where("uuid::text = ?", defUUID.String()).
				Update("visibility_scope", orgService.ResourceVisibilityPlatform).Error; uerr == nil {
				existing.VisibilityScope = orgService.ResourceVisibilityPlatform
			}
		}
		fillAgentModelConfig(&existing)
		fillModelCapabilities(existing.LLM)
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 默认对话模型
	llm, lerr := mmService.Service.DefaultService.GetDefaultLLM(c)
	if lerr != nil {
		return nil, fmt.Errorf("请先在「模型管理」设置默认对话模型：%v", lerr)
	}

	ctxCfg, cerr := mergeAgentContextConfig(nil, "", nil)
	if cerr != nil {
		return nil, cerr
	}

	name := "通用助手"
	avatar := "🤖"
	prompt := "你是一个通用 AI 助手，友好、严谨、乐于助人。用简洁清晰的中文回答用户的问题，需要时主动澄清、分点说明、给出可执行的建议。"
	status := 1
	enableUI := false
	orgID := sys_utils.GetOrgId(c)
	userID := sys_utils.GetUserID(c)

	agt := model.Agent{
		UUID:            defUUID,
		Name:            &name,
		Avatar:          &avatar,
		LlmID:           &llm.ID,
		SystemPrompt:    &prompt,
		ContextConfig:   ctxCfg,
		Status:          &status,
		EnableUI:        &enableUI,
		OrgID:           &orgID,
		CreatedBy:       userID,
		VisibilityScope: orgService.ResourceVisibilityPlatform, // 全组织对话兜底，必须平台公用
		SkillNames:      []string{},
		SubAgentUUIDs:   []string{},
		KBs:             &[]knowledgeModel.KnowledgeBase{},
		McpServers:      &[]mcpModel.McpServer{},
		Tags:            &[]model.AgentTag{},
	}
	if err := global.GVA_DB.Create(&agt).Error; err != nil {
		// 并发兜底：唯一索引冲突则重查
		var again model.Agent
		if e2 := global.GVA_DB.Where("uuid::text = ?", defUUID.String()).First(&again).Error; e2 == nil {
			return &again, nil
		}
		return nil, err
	}
	fillAgentModelConfig(&agt)
	return &agt, nil
}

// CreationAgentUUID 「AI 创作台」固定创作助手 UUID：多模态生成(图片/视频/…)的对话工作台绑定它。
// chat.go 据此 UUID 追加视频/音乐等生成工具(按 model_manager 默认模型是否配置决定可用性)。
const CreationAgentUUID = "00000000-0000-0000-0000-0000000c8ea7"

// creationAgentPrompt 创作助手人设。
const creationAgentPrompt = "你是「AI 创作台」的多模态创作助手，帮用户把想法变成图片、视频等内容。" +
	"用户描述需求(或上传参考、@主体)后，直接调用对应生成工具产出，不要反问确认、不要长篇解释；" +
	"关键信息缺失时用合理默认补全。改图/改视频时优先复用用户引用或上一次生成的素材。生成完成后用一两句话说明即可。"

// GetOrCreateCreationAgent 获取(不存在则创建)「创作助手」——对话式多模态创作工作台绑定的 agent。
// 对话模型用 model_manager 默认 LLM；生图能力用默认图片模型(未配置则无生图，前端据此不显示图片能力)。
// 视频/音乐/配音/数字人等工具由 chat.go 按默认模型是否配置动态追加(见 CreationAgentUUID)。
func (s *agt) GetOrCreateCreationAgent(c *gin.Context) (*model.Agent, error) {
	uid, perr := uuid.Parse(CreationAgentUUID)
	if perr != nil {
		return nil, perr
	}

	var existing model.Agent
	err := global.GVA_DB.Where("uuid::text = ?", uid.String()).
		Preload("LLM", func(db *gorm.DB) *gorm.DB { return db.Select("id, name, display_name, reasoning") }).
		First(&existing).Error
	if err == nil {
		// 自愈：平台公用 + 同步默认图片模型(默认模型改了也跟上)
		updates := map[string]interface{}{}
		if existing.VisibilityScope != orgService.ResourceVisibilityPlatform {
			updates["visibility_scope"] = orgService.ResourceVisibilityPlatform
		}
		if img, ierr := mmService.Service.DefaultService.GetDefault(c, mmModel.DefaultKeyImage); ierr == nil {
			if existing.ImageGenLLMID == nil || *existing.ImageGenLLMID != img.ID {
				updates["image_gen_llm_id"] = img.ID
			}
		}
		if len(updates) > 0 {
			_ = global.GVA_DB.Model(&model.Agent{}).Where("uuid::text = ?", uid.String()).Updates(updates).Error
		}
		fillAgentModelConfig(&existing)
		fillModelCapabilities(existing.LLM)
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	llm, lerr := mmService.Service.DefaultService.GetDefaultLLM(c)
	if lerr != nil {
		return nil, fmt.Errorf("请先在「模型管理」设置默认对话模型：%v", lerr)
	}
	ctxCfg, cerr := mergeAgentContextConfig(nil, "", nil)
	if cerr != nil {
		return nil, cerr
	}

	name := "创作助手"
	avatar := "🎨"
	prompt := creationAgentPrompt
	status := 1
	enableUI := false
	orgID := sys_utils.GetOrgId(c)
	userID := sys_utils.GetUserID(c)

	agt := model.Agent{
		UUID:            uid,
		Name:            &name,
		Avatar:          &avatar,
		LlmID:           &llm.ID,
		SystemPrompt:    &prompt,
		ContextConfig:   ctxCfg,
		Status:          &status,
		EnableUI:        &enableUI,
		OrgID:           &orgID,
		CreatedBy:       userID,
		VisibilityScope: orgService.ResourceVisibilityPlatform,
		SkillNames:      []string{},
		SubAgentUUIDs:   []string{},
		KBs:             &[]knowledgeModel.KnowledgeBase{},
		McpServers:      &[]mcpModel.McpServer{},
		Tags:            &[]model.AgentTag{},
	}
	// 默认图片模型(可选)：配了才有生图能力
	if img, ierr := mmService.Service.DefaultService.GetDefault(c, mmModel.DefaultKeyImage); ierr == nil {
		agt.ImageGenLLMID = &img.ID
	}
	if err := global.GVA_DB.Create(&agt).Error; err != nil {
		var again model.Agent
		if e2 := global.GVA_DB.Where("uuid::text = ?", uid.String()).First(&again).Error; e2 == nil {
			return &again, nil
		}
		return nil, err
	}
	fillAgentModelConfig(&agt)
	return &agt, nil
}

// EnsureAgentAccess 校验当前用户是否可以访问指定助理
func (s *agt) EnsureAgentAccess(c *gin.Context, agentUUID string) error {
	var agt model.Agent
	parsedAgentUUID, err := agentuuid.Parse(agentUUID, "agentUUID")
	if err != nil {
		return err
	}

	if err := global.GVA_DB.Select("uuid", "org_id", "created_by", "visibility_scope", "managed_by").Where("uuid::text = ?", parsedAgentUUID.String()).First(&agt).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("助理不存在")
		}
		return err
	}

	if !s.canViewAgent(c, &agt) {
		return errors.New("无操作权限")
	}

	return nil
}

// GetAgentInfoList 分页获取助理记录
// Author [yourname](https://github.com/yourname)
func (s *agt) GetAgentInfoList(c *gin.Context, info request.AgentSearch) (list []model.Agent, total int64, err error) {

	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&model.Agent{})
	agts := make([]model.Agent, 0)
	// 如果有条件搜索 下方会自动创建搜索语句
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	if strings.TrimSpace(info.Name) != "" {
		keyword := "%" + strings.TrimSpace(info.Name) + "%"
		db = db.Where("(name ILIKE ? OR description ILIKE ? OR capability ILIKE ?)", keyword, keyword, keyword)
	}
	// 按标签过滤：命中该标签关系的 agent（agent_tag_relation 带软删除，Model 会自动加 deleted_at IS NULL）
	if info.TagID != nil && *info.TagID > 0 {
		db = db.Where("id IN (?)", global.GVA_DB.Model(&model.AgentTagRelation{}).
			Select("agent_id").Where("tag_id = ?", *info.TagID))
	}
	if len(info.TagIDs) > 0 {
		db = db.Where("id IN (?)", global.GVA_DB.Model(&model.AgentTagRelation{}).
			Select("agent_id").Where("tag_id IN ?", info.TagIDs).
			Group("agent_id").Having("COUNT(DISTINCT tag_id) = ?", len(info.TagIDs)))
	}
	// 仅未分类：不在任何标签关系里的 agent
	if info.Untagged {
		db = db.Where("id NOT IN (?)", global.GVA_DB.Model(&model.AgentTagRelation{}).
			Select("agent_id"))
	}
	if info.CategoryID != nil && *info.CategoryID > 0 {
		db = db.Where("category_id = ?", *info.CategoryID)
	}
	if info.Uncategorized {
		db = db.Where("category_id IS NULL")
	}
	if info.WorkbenchOnly {
		db = db.Where("COALESCE(status, 1) <> 0").Where("show_in_workbench = ?", true)
	}
	if info.SharedCatalogOnly {
		db = db.Where("COALESCE(visibility_scope, '') <> ?", orgService.ResourceVisibilityPrivate)
	}
	if info.PlatformOnly {
		db = db.Where("visibility_scope = ?", orgService.ResourceVisibilityPlatform)
	}
	if info.OrgSharedOnly {
		db = db.Where("COALESCE(visibility_scope, '') <> ?", orgService.ResourceVisibilityPlatform)
	}

	// 「分配给我的」视图：排除自建与内建 agent(工作台/画布的运行时载体，非可挑选的智能体)
	if info.ExcludeMine {
		db = db.Where("created_by <> ?", sys_utils.GetUserID(c)).
			Where("CAST(uuid AS TEXT) NOT IN ?", BuiltinAgentUUIDs())
	}
	// 工作台分类网格：仅排除内建 agent；是否包含私有资源由调用方的内部过滤项决定。
	if info.ExcludeDefault {
		db = db.Where("CAST(uuid AS TEXT) NOT IN ?", BuiltinAgentUUIDs())
	}

	// 应用可见性过滤（层级可达 ∪ platform 公用 ∪ 组织获配级联）
	db = s.applyAgentVisibilityFilter(db, c)

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		// 加载LLM和ImageGenLLM对象的DisplayName字段
		db = db.Preload("LLM", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, display_name, reasoning")
		}).Preload("ImageGenLLM", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, display_name, reasoning")
		}).Preload("KBs").Preload("McpServers").Preload("Tags").Preload("Category").Preload("Org").
			Order("featured DESC, display_order ASC, created_at DESC").Limit(limit).Offset(offset)
	}
	err = db.Find(&agts).Error
	if err == nil {
		for index := range agts {
			fillAgentModelConfig(&agts[index])
			fillModelCapabilities(agts[index].LLM)
			fillModelCapabilities(agts[index].ImageGenLLM)
		}
	}

	return agts, total, err
}

// GetAgentCategoryGroups 按一级分类聚合工作台目录。标签继续作为组内多维筛选条件。
func (s *agt) GetAgentCategoryGroups(c *gin.Context, info request.AgentSearch, previewLimit int) ([]agentResponse.AgentCategoryGroup, error) {
	if previewLimit <= 0 {
		previewLimit = 8
	}

	// 停用分类只从客户工作台隐藏；超级管理员仍需在 Agent 中心看到它，
	// 否则分类内已有资产会从后台货架消失，无法重新归类或恢复启用。
	includeDisabled := shouldIncludeDisabledAgentCategories(c, info)
	categories, err := Service.AgentCategory.GetAgentCategoryList(includeDisabled)
	if err != nil {
		return nil, err
	}
	groups := make([]agentResponse.AgentCategoryGroup, 0, len(categories)+1)
	preview := func(categoryID *uint, uncategorized bool) ([]model.Agent, int64, error) {
		q := info
		q.CategoryID = categoryID
		q.Uncategorized = uncategorized
		q.Page = 1
		q.PageSize = previewLimit
		return s.GetAgentInfoList(c, q)
	}

	for i := range categories {
		category := categories[i]
		agents, total, err := preview(&category.ID, false)
		if err != nil {
			return nil, err
		}
		if total == 0 {
			continue
		}
		categoryCopy := category
		groups = append(groups, agentResponse.AgentCategoryGroup{
			Category: &categoryCopy,
			Total:    total,
			Agents:   agents,
		})
	}

	uncategorizedAgents, uncategorizedTotal, err := preview(nil, true)
	if err != nil {
		return nil, err
	}
	if uncategorizedTotal > 0 {
		groups = append(groups, agentResponse.AgentCategoryGroup{
			Category: nil,
			Total:    uncategorizedTotal,
			Agents:   uncategorizedAgents,
		})
	}
	return groups, nil
}

func shouldIncludeDisabledAgentCategories(c *gin.Context, info request.AgentSearch) bool {
	return !info.WorkbenchOnly && agentPermission.CanManageAgentCategories(sys_utils.GetUserAuthorityId(c))
}

// GetAgentTagGroups 按标签分组获取助理：每个标签返回前 previewLimit 个 + 该组总数，
// 外加一个「未分类」组置底。空组（总数 0）不返回。前端按需展开某组再用 GetAgentInfoList(tagID/untagged) 拉全部。
func (s *agt) GetAgentTagGroups(c *gin.Context, info request.AgentSearch, previewLimit int) ([]agentResponse.AgentTagGroup, error) {
	if previewLimit <= 0 {
		previewLimit = 8
	}

	var tags []model.AgentTag
	if err := global.GVA_DB.Order("created_at DESC").Find(&tags).Error; err != nil {
		return nil, fmt.Errorf("获取标签失败: %v", err)
	}

	groups := make([]agentResponse.AgentTagGroup, 0, len(tags)+1)

	preview := func(tagID *uint, untagged bool) ([]model.Agent, int64, error) {
		q := info
		q.TagID = tagID
		q.Untagged = untagged
		q.Page = 1
		q.PageSize = previewLimit
		return s.GetAgentInfoList(c, q)
	}

	// 每个标签一组
	for i := range tags {
		tag := tags[i]
		agents, total, err := preview(&tag.ID, false)
		if err != nil {
			return nil, err
		}
		if total == 0 {
			continue
		}
		tagCopy := tag
		groups = append(groups, agentResponse.AgentTagGroup{
			Tag:    &tagCopy,
			Total:  total,
			Agents: agents,
		})
	}

	// 未分类组置底
	untaggedAgents, untaggedTotal, err := preview(nil, true)
	if err != nil {
		return nil, err
	}
	if untaggedTotal > 0 {
		groups = append(groups, agentResponse.AgentTagGroup{
			Tag:    nil,
			Total:  untaggedTotal,
			Agents: untaggedAgents,
		})
	}

	return groups, nil
}

// ListAccessibleAgentUUIDs 获取当前用户可访问的助理 UUID 列表
func (s *agt) ListAccessibleAgentUUIDs(c *gin.Context) ([]uuid.UUID, error) {
	db := global.GVA_DB.Model(&model.Agent{})
	db = s.applyAgentVisibilityFilter(db, c)

	var ids []uuid.UUID
	if err := db.Pluck("uuid", &ids).Error; err != nil {
		return nil, err
	}

	return ids, nil
}

// CopyAgent 复制助理
func (s *agt) CopyAgent(c *gin.Context, uuidStr string) (*model.Agent, error) {
	// 获取当前组织ID
	orgId := sys_utils.GetOrgId(c)
	if orgId == 0 {
		return nil, fmt.Errorf("组织ID不能为空")
	}

	// 获取原助理信息
	originalAgent, err := s.GetAgent(c, uuidStr)
	if err != nil {
		return nil, fmt.Errorf("获取助理失败: %v", err)
	}

	if originalAgent.ManagedBy == "operations_analysis" {
		return nil, errors.New("运营分析成员请在项目中配置，不能复制为独立智能体")
	}
	// 生成新的UUID
	newUUID := uuid.New()

	copyScope := normalizeAgentVisibilityScope(originalAgent.VisibilityScope)
	copyCategoryID := originalAgent.CategoryID
	copyDisplayOrder := originalAgent.DisplayOrder
	copyFeatured := originalAgent.Featured
	if !orgService.Service.Organizational.IsSuperAdmin(c) {
		if copyScope == orgService.ResourceVisibilityPlatform {
			copyScope = orgService.ResourceVisibilityOrganization
		}
		copyCategoryID = nil
		copyDisplayOrder = 0
		copyFeatured = false
	}

	// 创建新的助理。普通成员复制平台模板时生成组织内副本，不继承平台目录管理权。
	newAgent := model.Agent{
		UUID:            newUUID,
		Name:            originalAgent.Name,
		Description:     originalAgent.Description,
		Avatar:          originalAgent.Avatar,
		SystemPrompt:    originalAgent.SystemPrompt,
		Capability:      originalAgent.Capability,
		OpeningRemark:   originalAgent.OpeningRemark,
		CategoryID:      copyCategoryID,
		DisplayOrder:    copyDisplayOrder,
		Featured:        copyFeatured,
		ShowInWorkbench: originalAgent.ShowInWorkbench,
		Status:          originalAgent.Status,
		LlmID:           originalAgent.LlmID,
		ImageGenLLMID:   originalAgent.ImageGenLLMID,
		EnableUI:        originalAgent.EnableUI,
		EnableSandbox:   originalAgent.EnableSandbox,
		EnableBrowser:   originalAgent.EnableBrowser,
		ContextConfig:   originalAgent.ContextConfig,
		SkillNames:      append([]string(nil), originalAgent.SkillNames...),
		WorkflowIDs:     append([]uint(nil), originalAgent.WorkflowIDs...),
		SubAgentUUIDs:   append([]string(nil), originalAgent.SubAgentUUIDs...),
		Variables:       append([]model.AgentVariable(nil), originalAgent.Variables...),
		CreatedBy:       sys_utils.GetUserID(c),
		OrgID:           &orgId,
		VisibilityScope: copyScope,
		IsPublic:        false,
		KBs:             &[]knowledgeModel.KnowledgeBase{}, // 初始化为空切片指针
		McpServers:      &[]mcpModel.McpServer{},           // 初始化为空切片指针
		Tags:            &[]model.AgentTag{},               // 初始化为空切片指针
	}

	// 使用事务确保数据一致性
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 保存新助理
		if err := tx.Create(&newAgent).Error; err != nil {
			return fmt.Errorf("创建助理失败: %v", err)
		}

		// 复制关联的知识库
		if originalAgent.KBs != nil && len(*originalAgent.KBs) > 0 {
			if err := tx.Model(&newAgent).Association("KBs").Replace(*originalAgent.KBs); err != nil {
				return fmt.Errorf("复制知识库关联失败: %v", err)
			}
		}

		// 复制关联的MCP服务器
		if originalAgent.McpServers != nil && len(*originalAgent.McpServers) > 0 {
			if err := tx.Model(&newAgent).Association("McpServers").Replace(*originalAgent.McpServers); err != nil {
				return fmt.Errorf("复制MCP服务器关联失败: %v", err)
			}
		}

		// 复制关联的标签
		if originalAgent.Tags != nil && len(*originalAgent.Tags) > 0 {
			if err := tx.Model(&newAgent).Association("Tags").Replace(*originalAgent.Tags); err != nil {
				return fmt.Errorf("复制标签关联失败: %v", err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	fillAgentModelConfig(&newAgent)
	return &newAgent, nil
}

// IncrementAgentUsage 增加助理使用次数
func (s *agt) IncrementAgentUsage(c *gin.Context, id uint) error {
	// 获取助理信息
	var agent model.Agent
	if err := global.GVA_DB.Where("id = ?", id).First(&agent).Error; err != nil {
		return fmt.Errorf("获取助理失败: %v", err)
	}

	// 更新助理的使用次数
	if err := global.GVA_DB.Model(&agent).Update("usage_count", *agent.UsageCount+1).Error; err != nil {
		return fmt.Errorf("更新助理使用次数失败: %v", err)
	}
	return nil
}

// GetSessionExperts 返回本会话当前可 @ 的专家(子agent)列表。
//
// 专家来源 = 主 agent 自带 SubAgentUUIDs ∪ 会话所属项目群成员（与聊天运行时 mergeSubAgentUUIDs 一致），
// 解析成 {uuid, name, avatar}。两种入参方式（二选一，sessionID 优先）：
//   - sessionID 非空：从会话取主 agent UUID 与项目群成员；
//   - 否则用 agentUUID（主 agent）+ projectID（可选）直接组装。
//
// 只读、降级安全：任一来源取不到都当空，不报错（返回空列表）。
func (s *agt) GetSessionExperts(c *gin.Context, sessionID, agentUUID string, projectID *uint) ([]agentResponse.SessionExpert, error) {
	ctx := c.Request.Context()

	hostUUID := strings.TrimSpace(agentUUID)
	var memberUUIDs []string

	if sid := strings.TrimSpace(sessionID); sid != "" {
		// 从会话解析主 agent 与项目群成员
		sessionUUID, err := agentuuid.Parse(sid, "sessionID")
		if err != nil {
			return nil, err
		}
		var session model.AgentSession
		if err := global.GVA_DB.Where("session_id = ?", sessionUUID).First(&session).Error; err != nil {
			return nil, fmt.Errorf("会话不存在")
		}
		// 鉴权：校验当前用户可访问该会话
		if err := AgentSession.ValidateSessionAccess(c, sid, ""); err != nil {
			return nil, err
		}
		if session.AgentUUID != nil {
			hostUUID = session.AgentUUID.String()
		}
		memberUUIDs = Project.GetSessionProjectMemberUUIDs(ctx, sid)
	} else {
		// 直接用 agentUUID + projectID
		if hostUUID == "" {
			return nil, fmt.Errorf("sessionID 与 agentUUID 不能同时为空")
		}
		if err := s.EnsureAgentAccess(c, hostUUID); err != nil {
			return nil, err
		}
		if projectID != nil && *projectID > 0 {
			var project model.Project
			if err := global.GVA_DB.WithContext(ctx).Select("member_agent_uuids").
				Where("id = ?", *projectID).First(&project).Error; err == nil {
				memberUUIDs = project.MemberAgentUUIDs
			}
		}
	}

	// 主 agent 自带的子 agent UUID 列表
	var owned []string
	if hostUUID != "" {
		if parsed, err := agentuuid.Parse(hostUUID, "agentUUID"); err == nil {
			var host model.Agent
			if err := global.GVA_DB.Select("sub_agent_uuids").
				Where("uuid::text = ?", parsed.String()).First(&host).Error; err == nil {
				owned = host.SubAgentUUIDs
			}
		}
	}

	// 合并去重、剔除主持人自身（复用聊天运行时同款逻辑）
	expertUUIDs := mergeSubAgentUUIDs(hostUUID, owned, memberUUIDs)
	if len(expertUUIDs) == 0 {
		return []agentResponse.SessionExpert{}, nil
	}

	// 解析成基本信息（按 uuid 批量查，保持 expertUUIDs 顺序）
	var agents []model.Agent
	if err := global.GVA_DB.Select("uuid, name, avatar").
		Where("LOWER(uuid::text) IN ?", expertUUIDs).Find(&agents).Error; err != nil {
		return nil, err
	}
	byUUID := make(map[string]model.Agent, len(agents))
	for _, a := range agents {
		byUUID[strings.ToLower(a.UUID.String())] = a
	}

	experts := make([]agentResponse.SessionExpert, 0, len(expertUUIDs))
	for _, u := range expertUUIDs {
		a, ok := byUUID[u]
		if !ok {
			continue
		}
		experts = append(experts, agentResponse.SessionExpert{
			UUID:   a.UUID.String(),
			Name:   stringPointerValue(a.Name),
			Avatar: stringPointerValue(a.Avatar),
		})
	}
	return experts, nil
}

// normalizeAgentVariables 清洗开场变量定义：剔除空 key、key 去重（保留先出现的）、
// label 缺省回退 key、类型收敛到已知枚举（未知一律按 text）。
func normalizeAgentVariables(vars []model.AgentVariable) []model.AgentVariable {
	if len(vars) == 0 {
		return []model.AgentVariable{}
	}
	result := make([]model.AgentVariable, 0, len(vars))
	exists := make(map[string]struct{}, len(vars))
	for _, v := range vars {
		v.Key = strings.TrimSpace(v.Key)
		if v.Key == "" {
			continue
		}
		if _, ok := exists[v.Key]; ok {
			continue
		}
		exists[v.Key] = struct{}{}
		if strings.TrimSpace(v.Label) == "" {
			v.Label = v.Key
		}
		switch v.Type {
		case "text", "paragraph", "select", "number":
		default:
			v.Type = "text"
		}
		result = append(result, v)
	}
	return result
}

func normalizeSkillNames(skillNames []string) []string {
	if len(skillNames) == 0 {
		return []string{}
	}

	result := make([]string, 0, len(skillNames))
	exists := make(map[string]struct{}, len(skillNames))
	for _, name := range skillNames {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			continue
		}
		if _, ok := exists[trimmed]; ok {
			continue
		}
		exists[trimmed] = struct{}{}
		result = append(result, trimmed)
	}

	if len(result) == 0 {
		return []string{}
	}

	return result
}

// normalizeSubAgentUUIDs 规范化子 Agent UUID 列表：
//   - 去重、剔除空白
//   - 剔除自身 UUID（selfUUID 为空字符串表示创建场景，不做自引用过滤）
//   - 剔除数据库中不存在的 Agent UUID
//
// 返回的切片永不为 nil（空 = 清空子 agent）。
func normalizeSubAgentUUIDs(subAgentUUIDs []string, selfUUID string) []string {
	if len(subAgentUUIDs) == 0 {
		return []string{}
	}

	selfNormalized := strings.ToLower(strings.TrimSpace(selfUUID))

	// 第一步：去重 + 剔除自身 + 校验 UUID 合法
	candidates := make([]string, 0, len(subAgentUUIDs))
	seen := make(map[string]struct{}, len(subAgentUUIDs))
	for _, raw := range subAgentUUIDs {
		parsed, err := agentuuid.Parse(raw, "subAgentUUID")
		if err != nil {
			global.GVA_LOG.Warn("跳过非法子Agent UUID", zap.String("uuid", raw))
			continue
		}
		normalized := strings.ToLower(parsed.String())
		if normalized == selfNormalized {
			// 剔除自引用
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		candidates = append(candidates, normalized)
	}

	if len(candidates) == 0 {
		return []string{}
	}

	// 第二步：剔除数据库中不存在的 Agent
	var existing []string
	if err := global.GVA_DB.Model(&model.Agent{}).
		Where("LOWER(uuid::text) IN ?", candidates).
		Pluck("LOWER(uuid::text)", &existing).Error; err != nil {
		global.GVA_LOG.Error("校验子Agent存在性失败", zap.Error(err))
		// 校验失败时保守返回已通过基本校验的候选项，避免静默丢全部
		return candidates
	}
	existingSet := make(map[string]struct{}, len(existing))
	for _, e := range existing {
		existingSet[strings.ToLower(e)] = struct{}{}
	}

	result := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if _, ok := existingSet[c]; ok {
			result = append(result, c)
		} else {
			global.GVA_LOG.Warn("跳过不存在的子Agent", zap.String("uuid", c))
		}
	}
	return result
}

func normalizeAgentVisibilityScope(scope string) string {
	switch scope {
	case orgService.ResourceVisibilityPrivate:
		return orgService.ResourceVisibilityPrivate
	case orgService.ResourceVisibilityOrganization:
		return orgService.ResourceVisibilityOrganization
	case orgService.ResourceVisibilityPlatform:
		return orgService.ResourceVisibilityPlatform
	default:
		return orgService.ResourceVisibilityOrganization
	}
}

// ensureVisibilityScopeAllowed platform（平台公用）档仅超级管理员可设，防普通用户把自家 agent 广播到全平台。
func ensureVisibilityScopeAllowed(c *gin.Context, scope string) error {
	if scope == orgService.ResourceVisibilityPlatform && !orgService.Service.Organizational.IsSuperAdmin(c) {
		return errors.New("仅超级管理员可将助理设为平台公用")
	}
	return nil
}

func (s *agt) validateRelatedResources(c *gin.Context, tx *gorm.DB, kbIDs []uint, mcpServerIDs []uint) error {
	if len(kbIDs) > 0 {
		var kbs []knowledgeModel.KnowledgeBase
		if err := tx.Where("id IN ?", uniqueUintIDs(kbIDs)).Find(&kbs).Error; err != nil {
			return err
		}
		if len(kbs) != len(uniqueUintIDs(kbIDs)) {
			return fmt.Errorf("存在无效的知识库关联")
		}
		for _, kb := range kbs {
			if !orgService.Service.Organizational.CanViewOwnedResource(c, kb.OrgID, kb.CreatedBy, kb.VisibilityScope) {
				return fmt.Errorf("无权关联知识库「%s」", kb.Name)
			}
		}
	}

	if len(mcpServerIDs) > 0 {
		var mcpServers []mcpModel.McpServer
		if err := tx.Where("id IN ?", uniqueUintIDs(mcpServerIDs)).Find(&mcpServers).Error; err != nil {
			return err
		}
		if len(mcpServers) != len(uniqueUintIDs(mcpServerIDs)) {
			return fmt.Errorf("存在无效的MCP服务关联")
		}
		for _, server := range mcpServers {
			if !orgService.Service.Organizational.CanViewOwnedResource(c, server.OrgID, server.CreatedBy, server.VisibilityScope) {
				return fmt.Errorf("无权关联MCP服务「%s」", stringPointerValue(server.Name))
			}
		}
	}

	return nil
}

func uniqueUintIDs(ids []uint) []uint {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[uint]struct{}, len(ids))
	result := make([]uint, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func sliceFromPointer(values *[]uint) []uint {
	if values == nil {
		return nil
	}
	return *values
}

func stringPointerValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
