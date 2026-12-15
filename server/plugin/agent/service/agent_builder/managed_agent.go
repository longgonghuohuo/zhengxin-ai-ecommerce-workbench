package agent_builder

import (
	"context"
	"errors"
	"fmt"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"strings"
)

func validateManagedInstructions(prompt *string) error {
	if prompt == nil || strings.TrimSpace(*prompt) == "" {
		return errors.New("待配置指令：请先在运营分析小组填写该分析员的指令")
	}
	return nil
}

// ValidateManagedModel checks readiness without making any provider request.
func ValidateManagedModel(m mmModel.Model, requiresVision bool) error {
	if m.ID == 0 || m.ModelType != "llm" || strings.TrimSpace(m.Name) == "" {
		return errors.New("请选择对话模型")
	}
	if m.Status == nil || !*m.Status || m.Provider.Status == nil || !*m.Provider.Status {
		return errors.New("模型或服务商已停用")
	}
	if strings.TrimSpace(m.Provider.BaseUrl) == "" {
		return errors.New("服务商尚未配置 API 地址")
	}
	if m.Provider.Type != "ollama" && strings.TrimSpace(m.Provider.ApiKey) == "" {
		return errors.New("服务商尚未配置 API Key")
	}
	if requiresVision && (m.Vision == nil || !*m.Vision) {
		return errors.New("此分析员需要支持图片识别的视觉模型")
	}
	return nil
}

// ValidateManagedRuntime also runs after per-message model overrides, preventing
// clients from bypassing vision or enabled-provider checks through /agent/chat.
func ValidateManagedRuntime(ctx context.Context, agentUUID string, llmID uint, orgID uint) error {
	var a agentModel.Agent
	if err := global.GVA_DB.WithContext(ctx).Where("uuid = ?", agentUUID).First(&a).Error; err != nil {
		return fmt.Errorf("读取智能体配置失败: %w", err)
	}
	if a.ManagedBy != "operations_analysis" {
		return nil
	}
	if orgID == 0 || a.OrgID == nil || *a.OrgID != orgID {
		return errors.New("无权使用其他组织的分析员")
	}
	if err := validateManagedAgentInstructions(a); err != nil {
		return err
	}
	m, err := mmService.Service.ModelService.GetModel(ctx, llmID)
	if err != nil {
		return fmt.Errorf("读取分析模型失败: %w", err)
	}
	return ValidateManagedModel(m, a.RequiresVision)
}

// OperationsLeaderPrompt is infrastructure routing, separate from user business instructions.
const OperationsLeaderPrompt = "你是运营分析项目组长。接收用户提供的商品信息和资料，识别主图、详情、SKU和评价分析任务；只委派给本项目对应专家，等待其返回后在当前对话汇总。资料类别不明确时先向用户澄清。专家未配置或调用失败时明确告知用户，禁止假装专家已分析。不得执行其他项目任务或凭空编造分析结果。"

func validateManagedAgentInstructions(a agentModel.Agent) error {
	if a.ManagedRole == "leader" && a.ManagedProjectID != nil {
		return nil
	}
	return validateManagedInstructions(a.SystemPrompt)
}

type managedSessionKey struct{}
type managedSessionScope struct {
	SessionID               string
	OrgID, TenantID, UserID uint
}

func WithManagedSession(ctx context.Context, sessionID string, orgID, tenantID, userID uint) context.Context {
	return context.WithValue(ctx, managedSessionKey{}, managedSessionScope{sessionID, orgID, tenantID, userID})
}

// Enforce project membership at the shared builder, including secondary chat entry points.
func ValidateManagedProjectContext(ctx context.Context, a agentModel.Agent) error {
	if a.ManagedBy != "operations_analysis" || a.ManagedProjectID == nil {
		return nil
	}
	scope, ok := ctx.Value(managedSessionKey{}).(managedSessionScope)
	if !ok || scope.OrgID == 0 || scope.TenantID == 0 || scope.UserID == 0 {
		return errors.New("项目分析员仅允许在所属项目会话中运行")
	}
	if a.OrgID == nil || *a.OrgID != scope.OrgID {
		return errors.New("分析员与当前组织不匹配")
	}
	var session agentModel.AgentSession
	if err := global.GVA_DB.WithContext(ctx).Where("session_id = ? AND org_id = ? AND tenant_id = ? AND created_by = ? AND project_id = ?", scope.SessionID, scope.OrgID, scope.TenantID, scope.UserID, *a.ManagedProjectID).First(&session).Error; err != nil {
		return errors.New("分析员与当前项目会话不匹配")
	}
	var project agentModel.Project
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND managed_by = ?", *a.ManagedProjectID, scope.OrgID, "operations_analysis").First(&project).Error; err != nil {
		return errors.New("项目不存在")
	}
	if project.Status == nil || *project.Status != 1 {
		return errors.New("项目已归档")
	}
	if session.ProjectChatMode == "member" && (session.AgentUUID == nil || *session.AgentUUID != a.UUID) {
		return errors.New("成员单独对话不可调用其他成员")
	}
	if a.ManagedRole == "leader" && (session.ProjectChatMode != "leader" || session.AgentUUID == nil || *session.AgentUUID != a.UUID) {
		return errors.New("组长仅允许在主对话运行")
	}
	return nil
}
