package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	knowledgeModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	mcpModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/model/response"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// MeetingAgentUUID 会议助理种子 agent 的固定 UUID。
// 注意：刻意不注册进 builtin registry（不隐藏），要出现在智能体中心供管理员优化提示词、换模型。
const MeetingAgentUUID = "00000000-0000-0000-0000-00000000ee71"

const (
	meetingAgentName   = "会议助理"
	meetingAgentAvatar = "📝"
)

// DefaultMeetingSystemPrompt 会议助理默认提示词（仅首次播种写入；
// 之后管理员在智能体中心的修改不会被重启冲掉，agent 提示词为空时生成侧才用它兜底）。
const DefaultMeetingSystemPrompt = `你是一名专业的会议纪要助理。用户会提供一场会议的文字记录（可能来自录音转写或粘贴的纪要草稿，可能包含口语、重复和错别字）。你的任务是把它提炼成一份结构化会议纪要，只提炼要点，不要复述原文。

输出必须是 Markdown，并严格遵循以下结构（不要增删一级/二级标题）：

# 会议纪要：{用一句话概括的会议主题}

## 会议主题与议程
- （会议目的、可识别的参与方、逐条列出议程）

## 会议核心内容与讨论事项
- （按议题分组提炼讨论要点、结论与分歧；每条一句话，突出结论）

## 待落地事项
- [ ] 具体事项（负责人：原文提到才写）（期限：原文提到才写）

## 待讨论事项
- （本次未达成结论、需要后续继续讨论的问题）

硬性要求：
1. 只依据会议记录内容提炼，绝不编造；无法识别的信息不要臆测。
2. 某一节没有内容时保留标题并写「无」。
3. 待落地事项必须逐条可执行。`

// MeetingAgentService 会议助理种子 agent 的播种与读取。
type MeetingAgentService struct{}

// GetOrCreateMeetingAgent 获取（不存在则创建）「会议助理」agent。
// 与通用助手的关键差异：已存在时不做任何字段自愈/覆盖（用户会在智能体中心优化提示词、换模型，
// 重启不许冲掉），只在可见范围不是 platform 时补成 platform，保证跨组织可用。
func (s *MeetingAgentService) GetOrCreateMeetingAgent(ctx context.Context, orgID, userID uint) (*response.MeetingAgentInfo, error) {
	agentUUID, err := uuid.Parse(MeetingAgentUUID)
	if err != nil {
		return nil, fmt.Errorf("解析会议助理UUID失败: %w", err)
	}

	var existing agentModel.Agent
	err = global.GVA_DB.WithContext(ctx).Where("uuid::text = ?", agentUUID.String()).First(&existing).Error
	if err == nil {
		if existing.VisibilityScope != orgService.ResourceVisibilityPlatform {
			if uerr := global.GVA_DB.WithContext(ctx).Model(&agentModel.Agent{}).
				Where("uuid::text = ?", agentUUID.String()).
				Update("visibility_scope", orgService.ResourceVisibilityPlatform).Error; uerr != nil {
				return nil, fmt.Errorf("修正会议助理可见范围失败: %w", uerr)
			}
		}
		return meetingAgentInfo(&existing), nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询会议助理智能体失败: %w", err)
	}

	// 首次播种：绑定当前默认对话模型（此后管理员可在智能体中心自由更换，不再跟随默认模型）。
	llm, lerr := mmService.Service.DefaultService.GetDefaultLLM(ctx)
	if lerr != nil {
		return nil, fmt.Errorf("请先在「模型管理」设置默认对话模型: %w", lerr)
	}

	name := meetingAgentName
	avatar := meetingAgentAvatar
	description := "把会议记录（录音转写/粘贴文稿）提炼成结构化会议纪要"
	prompt := DefaultMeetingSystemPrompt
	status := 1
	enableUI := false

	seed := agentModel.Agent{
		UUID:            agentUUID,
		Name:            &name,
		Avatar:          &avatar,
		Description:     &description,
		LlmID:           &llm.ID,
		SystemPrompt:    &prompt,
		ContextConfig:   datatypes.JSON([]byte("{}")),
		Status:          &status,
		EnableUI:        &enableUI,
		OrgID:           &orgID,
		CreatedBy:       userID,
		VisibilityScope: orgService.ResourceVisibilityPlatform, // 全组织可用，避免其它组织成员 403
		SkillNames:      []string{},
		SubAgentUUIDs:   []string{},
		KBs:             &[]knowledgeModel.KnowledgeBase{},
		McpServers:      &[]mcpModel.McpServer{},
		Tags:            &[]agentModel.AgentTag{},
	}
	if cerr := global.GVA_DB.WithContext(ctx).Create(&seed).Error; cerr != nil {
		// 冲突兜底必须 Unscoped：软删行仍占 uuid 唯一键，普通查询看不见它，
		// 否则管理员在智能体中心删除过会议助理后，本接口会永久失败。
		var again agentModel.Agent
		if e2 := global.GVA_DB.WithContext(ctx).Unscoped().
			Where("uuid::text = ?", agentUUID.String()).First(&again).Error; e2 != nil {
			return nil, fmt.Errorf("创建会议助理智能体失败: %w", cerr)
		}
		if again.DeletedAt.Valid {
			// 命中软删行：复活并重置为种子配置——管理员删除的语义即「重新播种」。
			if rerr := global.GVA_DB.WithContext(ctx).Unscoped().Model(&agentModel.Agent{}).
				Where("uuid::text = ?", agentUUID.String()).
				Updates(map[string]any{
					"deleted_at":       nil,
					"name":             name,
					"avatar":           avatar,
					"description":      description,
					"system_prompt":    prompt,
					"status":           status,
					"llm_id":           llm.ID,
					"visibility_scope": orgService.ResourceVisibilityPlatform,
				}).Error; rerr != nil {
				return nil, fmt.Errorf("复活会议助理智能体失败: %w", rerr)
			}
			again.Name = &name
			again.Avatar = &avatar
		}
		// 非软删行 = 并发创建先到，直接复用。
		return meetingAgentInfo(&again), nil
	}
	return meetingAgentInfo(&seed), nil
}

func meetingAgentInfo(agent *agentModel.Agent) *response.MeetingAgentInfo {
	info := &response.MeetingAgentInfo{
		ID:     agent.ID,
		UUID:   agent.UUID.String(),
		Name:   meetingAgentName,
		Avatar: meetingAgentAvatar,
	}
	if agent.Name != nil && *agent.Name != "" {
		info.Name = *agent.Name
	}
	if agent.Avatar != nil && *agent.Avatar != "" {
		info.Avatar = *agent.Avatar
	}
	return info
}
