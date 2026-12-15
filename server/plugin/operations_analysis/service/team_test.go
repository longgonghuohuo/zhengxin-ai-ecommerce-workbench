package service

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	agentRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/response"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestCreateProjectRequestAcceptsExplicitMemberSelection(t *testing.T) {
	var req request.CreateProject
	if err := json.Unmarshal([]byte(`{"name":"测试项目","memberKeys":["market","review"]}`), &req); err != nil {
		t.Fatal(err)
	}
	field := reflect.ValueOf(req).FieldByName("MemberKeys")
	if !field.IsValid() {
		t.Fatal("CreateProject 缺少 memberKeys 契约")
	}
}

func TestCreateProjectUsesExplicitInitialMembersAndPreservesLegacyDefault(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	seedClaude47(t, db)
	s := TeamService{}

	selected := []string{"market", "review"}
	partial, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "部分成员项目", MemberKeys: &selected})
	if err != nil {
		t.Fatal(err)
	}
	members, err := s.GetTeam(ctx, 11, partial.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 3 || members[0].MemberKey != "leader" || members[1].MemberKey != "market" || members[2].MemberKey != "review" {
		t.Fatalf("显式选择未生效: %+v", members)
	}

	none := []string{}
	leaderOnly, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "仅组长项目", MemberKeys: &none})
	if err != nil {
		t.Fatal(err)
	}
	members, err = s.GetTeam(ctx, 11, leaderOnly.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || members[0].MemberKey != "leader" {
		t.Fatalf("显式空数组应只创建组长: %+v", members)
	}

	legacy, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "旧客户端默认项目"})
	if err != nil {
		t.Fatal(err)
	}
	members, err = s.GetTeam(ctx, 11, legacy.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 6 {
		t.Fatalf("未传 memberKeys 应保持全员默认: %+v", members)
	}
}

func TestSelectedProjectRolesRejectsInvalidKeys(t *testing.T) {
	tests := []struct {
		name string
		keys []string
	}{
		{name: "组长不由客户端传入", keys: []string{"leader"}},
		{name: "重复成员", keys: []string{"market", "market"}},
		{name: "未知成员", keys: []string{"unknown"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := selectedProjectRoles(&test.keys); err == nil {
				t.Fatal("应拒绝非法初始成员列表")
			}
		})
	}
}

func TestDeleteMemberRemovesAccessAndDispatchButPreservesConversations(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	seedClaude47(t, db)
	s := TeamService{}
	project, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "删除成员项目"})
	if err != nil {
		t.Fatal(err)
	}
	var mapping model.Member
	if err := db.Where("project_id = ? AND member_key = ?", project.ID, "review").First(&mapping).Error; err != nil {
		t.Fatal(err)
	}
	if mapping.AgentID == nil {
		t.Fatal("评价分析员关联缺失")
	}
	agent, err := agentService.Service.ManagedAgent.Get(ctx, db, 11, *mapping.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	sessionID, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: project.ID, MemberKey: "review"})
	if err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteMember(ctx, 11, 7, request.DeleteMember{ProjectID: project.ID, MemberKey: "review"}); err != nil {
		t.Fatal(err)
	}
	members, err := s.GetTeam(ctx, 11, project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 5 {
		t.Fatalf("删除后成员数不正确: %+v", members)
	}
	for _, member := range members {
		if member.MemberKey == "review" {
			t.Fatal("删除成员在刷新后被自动加回")
		}
	}
	if _, err := s.GetConfig(ctx, 11, "review", project.ID); err == nil {
		t.Fatal("删除成员仍可读取配置")
	}
	var stored agentModel.Project
	if err := db.First(&stored, project.ID).Error; err != nil {
		t.Fatal(err)
	}
	for _, id := range stored.MemberAgentUUIDs {
		if id == agent.UUID {
			t.Fatal("删除成员仍在组长派发列表")
		}
	}
	var storedAgent agentModel.Agent
	if err := db.First(&storedAgent, *mapping.AgentID).Error; err != nil {
		t.Fatalf("历史成员 Agent 应保留: %v", err)
	}
	if storedAgent.ManagedProjectID != nil {
		t.Fatal("删除成员仍绑定当前项目")
	}
	if err := agentService.Service.ManagedAgent.ValidateChat(ctx, 11, agent.UUID, nil); err == nil {
		t.Fatal("删除成员仍可通过原生聊天入口调用")
	}
	var sessionCount int64
	if err := db.Model(&agentModel.AgentSession{}).Where("session_id = ? AND project_id = ?", sessionID, project.ID).Count(&sessionCount).Error; err != nil {
		t.Fatal(err)
	}
	if sessionCount != 1 {
		t.Fatalf("历史会话未保留: %d", sessionCount)
	}
	if err := s.DeleteMember(ctx, 11, 7, request.DeleteMember{ProjectID: project.ID, MemberKey: "leader"}); err == nil {
		t.Fatal("组长不应允许删除")
	}
	if err := s.DeleteMember(ctx, 22, 7, request.DeleteMember{ProjectID: project.ID, MemberKey: "market"}); err == nil {
		t.Fatal("不应允许跨组织删除成员")
	}
	if err := s.UpdateProject(ctx, 11, 7, request.UpdateProject{
		ProjectID: project.ID,
		CreateProject: request.CreateProject{
			Name: project.Name,
		},
		Status: 2,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteMember(ctx, 11, 7, request.DeleteMember{ProjectID: project.ID, MemberKey: "market"}); err == nil {
		t.Fatal("归档项目不应允许删除成员")
	}
}

func setupTeamDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "team.db")), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&agentModel.Agent{}, &agentModel.AgentSession{}, &agentModel.Project{}, &model.Member{}, &mmModel.Model{}, &mmModel.ModelProvider{}, &mmModel.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	oldDB, oldLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	t.Cleanup(func() { global.GVA_DB = oldDB; global.GVA_LOG = oldLog })
	return db
}

func seedClaude47(t *testing.T, db *gorm.DB) uint {
	t.Helper()
	enabled := true
	provider := mmModel.ModelProvider{Name: "Claude 4.7 test provider", Type: "muskloveai", BaseUrl: "https://example.invalid", ApiKey: "test-only", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	claude := mmModel.Model{Name: DefaultModelName, DisplayName: "Claude Opus 4.7", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	if err := db.Create(&claude).Error; err != nil {
		t.Fatal(err)
	}
	return claude.ID
}
func TestTeamInitializationPreservesBlankPromptsAndIsIdempotent(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	s := TeamService{}
	before, err := s.GetTeam(ctx, 11)
	if err != nil || before == nil || len(before) != 0 {
		t.Fatalf("empty team: %v %v", before, err)
	}
	for i := 0; i < 2; i++ {
		if err := s.Initialize(ctx, 11, 7); err != nil {
			t.Fatal(err)
		}
	}
	members, err := s.GetTeam(ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 5 {
		t.Fatalf("want five roles, got %d", len(members))
	}
	for _, m := range members {
		cfg, err := s.GetConfig(ctx, 11, m.MemberKey)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.SystemPrompt != "" || m.Configured || m.ModelReady {
			t.Fatalf("unconfigured member unexpectedly ready: %+v", m)
		}
	}
	var count int64
	if err := db.Model(&agentModel.Agent{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 5 {
		t.Fatalf("duplicate agents: %d", count)
	}
}
func TestTeamConfigurationIsExactAndOrganizationScoped(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	s := TeamService{}
	for _, org := range []uint{11, 22} {
		if err := s.Initialize(ctx, org, 7); err != nil {
			t.Fatal(err)
		}
	}
	prompt := "  你是主图分析员。\n只依据素材分析。\n"
	if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{MemberKey: "main_image", SystemPrompt: prompt}); err != nil {
		t.Fatal(err)
	}
	if err := s.Initialize(ctx, 11, 7); err != nil {
		t.Fatal(err)
	}
	a, err := s.GetConfig(ctx, 11, "main_image")
	if err != nil {
		t.Fatal(err)
	}
	if a.SystemPrompt != prompt {
		t.Fatal("prompt was overwritten or normalized")
	}
	b, err := s.GetConfig(ctx, 22, "main_image")
	if err != nil {
		t.Fatal(err)
	}
	if b.SystemPrompt != "" {
		t.Fatal("cross-organization prompt leak")
	}
	other, err := s.GetConfig(ctx, 11, "detail")
	if err != nil {
		t.Fatal(err)
	}
	if other.SystemPrompt != "" {
		t.Fatal("cross-member prompt leak")
	}
	if err := s.UpdateConfig(ctx, 0, 7, request.UpdateMemberConfig{MemberKey: "main_image", SystemPrompt: "wrong"}); err == nil {
		t.Fatal("missing org accepted")
	}
	if err := s.UpdateConfig(ctx, 33, 7, request.UpdateMemberConfig{MemberKey: "main_image", SystemPrompt: "wrong"}); err == nil {
		t.Fatal("unknown org accepted")
	}
	if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{MemberKey: "invalid"}); err == nil {
		t.Fatal("unknown role accepted")
	}
	var row model.Member
	if err := db.Where("org_id = ?", 11).First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := agentService.Service.ManagedAgent.Get(ctx, db, 22, *row.AgentID); err == nil {
		t.Fatal("facade leaked another org agent")
	}
	if err := agentService.Service.ManagedAgent.Update(ctx, db, 22, 7, *row.AgentID, "wrong", nil); err == nil {
		t.Fatal("facade allowed cross-org update")
	}
}
func TestTeamUsesDefaultModelsAndNeverReturnsCredentials(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	s := TeamService{}
	enabled := true
	provider := mmModel.ModelProvider{Name: "test provider", Type: "muskloveai", BaseUrl: "https://example.invalid/v1", ApiKey: "private-test-credential", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	llm := mmModel.Model{Name: "claude-opus-4-7", DisplayName: "测试视觉模型", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	if err := db.Create(&llm).Error; err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{mmModel.DefaultKeyLLM, mmModel.DefaultKeyVision} {
		if err := db.Create(&mmModel.ModelDefault{Key: key, ModelId: llm.ID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Initialize(ctx, 11, 7); err != nil {
		t.Fatal(err)
	}
	members, err := s.GetTeam(ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range members {
		if !m.ModelReady || m.ModelID == nil || *m.ModelID != llm.ID {
			t.Fatalf("default model not reused: %+v", m)
		}
	}
	raw, err := json.Marshal(members)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), provider.ApiKey) || strings.Contains(string(raw), "apiKey") {
		t.Fatal("credential leaked")
	}
	noVision := false
	if err := db.Model(&llm).Update("vision", noVision).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{MemberKey: "main_image", SystemPrompt: "analyze", ModelID: &llm.ID}); err == nil {
		t.Fatal("nonvisual model accepted for image role")
	}
	if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{MemberKey: "market", SystemPrompt: "analyze", ModelID: &llm.ID}); err == nil {
		t.Fatal("nonvisual model accepted for market role")
	}
	if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{MemberKey: "review", SystemPrompt: "analyze", ModelID: &llm.ID}); err != nil {
		t.Fatal(err)
	}
}

func TestManagedChatRejectsBlankAndModelOverrideBeforeCallingProvider(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	s := TeamService{}
	enabled, disabled := true, false
	provider := mmModel.ModelProvider{Name: "not-contacted", Type: "muskloveai", BaseUrl: "https://example.invalid/v1", ApiKey: "test-not-a-real-key", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	vision := mmModel.Model{Name: "vision", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	textOnly := mmModel.Model{Name: "text", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &disabled}
	for _, m := range []*mmModel.Model{&vision, &textOnly} {
		if err := db.Create(m).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Initialize(ctx, 11, 7); err != nil {
		t.Fatal(err)
	}
	members, err := s.GetTeam(ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	a := members[0]
	for _, member := range members {
		if member.MemberKey == "main_image" {
			a = member
			break
		}
	}
	if a.AgentUUID == "" {
		t.Fatal("main image member missing")
	}
	guard := agentService.Service.ManagedAgent.ValidateChat
	if err := guard(ctx, 11, a.AgentUUID, &vision.ID); err == nil || !strings.Contains(err.Error(), "待配置指令") {
		t.Fatalf("blank instructions bypassed: %v", err)
	}
	if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{MemberKey: "main_image", SystemPrompt: "only analyze supplied images", ModelID: &vision.ID}); err != nil {
		t.Fatal(err)
	}
	if err := guard(ctx, 11, a.AgentUUID, nil); err != nil {
		t.Fatal(err)
	}
	if err := guard(ctx, 22, a.AgentUUID, nil); err == nil {
		t.Fatal("cross-org runtime permitted")
	}
	if err := guard(ctx, 11, a.AgentUUID, &textOnly.ID); err == nil {
		t.Fatal("nonvisual override permitted")
	}
	if err := db.Model(&provider).Update("status", false).Error; err != nil {
		t.Fatal(err)
	}
	if err := guard(ctx, 11, a.AgentUUID, nil); err == nil {
		t.Fatal("disabled provider permitted")
	}
}

func TestProjectMemberConversationDoesNotBecomeLeader(t *testing.T) {
	db := setupTeamDB(t)
	org := uint(11)
	prompt := "组长测试"
	status := 1
	project := agentModel.Project{UUID: uuid.NewString(), Name: "项目A", OrgID: &org, Status: &status, LeaderSystemPrompt: &prompt, MemberAgentUUIDs: []string{uuid.NewString()}}
	if err := db.Create(&project).Error; err != nil {
		t.Fatal(err)
	}
	sid := uuid.New()
	session := agentModel.AgentSession{SessionID: &sid, ProjectID: &project.ID, ProjectChatMode: "member"}
	if err := db.Create(&session).Error; err != nil {
		t.Fatal(err)
	}
	if _, ok := agentService.Project.GetSessionLeaderConfig(context.Background(), sid.String()); ok {
		t.Fatal("member conversation incorrectly becomes project leader")
	}
	if got := agentService.Project.GetSessionProjectMemberUUIDs(context.Background(), sid.String()); len(got) != 0 {
		t.Fatal("member conversation incorrectly dispatches other specialists")
	}
}

func TestProjectsIsolateMembersConversationsAndPreserveLegacy(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	s := TeamService{}
	if err := s.Initialize(ctx, 11, 7); err != nil {
		t.Fatal(err)
	}
	prompt := "  保留旧指令\n"
	if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{MemberKey: "review", SystemPrompt: prompt}); err != nil {
		t.Fatal(err)
	}
	legacyMembers, err := s.GetTeam(ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	legacyUUID := uuid.MustParse(legacyMembers[0].AgentUUID)
	legacySID := uuid.New()
	org := uint(11)
	owner := uint(7)
	tenant := uint(3)
	if err := db.Create(&agentModel.AgentSession{SessionID: &legacySID, AgentUUID: &legacyUUID, OrgID: &org, CreatedBy: &owner, TenantID: &tenant}).Error; err != nil {
		t.Fatal(err)
	}
	seedClaude47(t, db)
	a, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "项目A"})
	if err != nil {
		t.Fatal(err)
	}
	if err := agentService.Service.ManagedProject.ValidateSession(ctx, 11, legacyUUID.String(), legacySID.String()); err != nil {
		t.Fatalf("legacy conversation was not migrated: %v", err)
	}
	b, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "项目B"})
	if err != nil {
		t.Fatal(err)
	}
	ma, err := s.GetTeam(ctx, 11, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	mb, err := s.GetTeam(ctx, 11, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ma) != 6 || len(mb) != 6 || ma[0].MemberKey != "leader" || ma[1].MemberKey != "market" {
		t.Fatalf("expected six roles with leader and market first: %v %v", ma, mb)
	}
	for i := range ma {
		if ma[i].AgentUUID == mb[i].AgentUUID {
			t.Fatal("projects reused an agent")
		}
	}
	ca, err := s.GetConfig(ctx, 11, "review", a.ID)
	if err != nil {
		t.Fatal(err)
	}
	cb, err := s.GetConfig(ctx, 11, "review", b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ca.SystemPrompt != prompt || cb.SystemPrompt != "" {
		t.Fatal("legacy prompt lost or copied across projects")
	}
	if _, err := s.GetTeam(ctx, 22, a.ID); err == nil {
		t.Fatal("other organization read project")
	}
	for _, key := range []string{"leader", "review"} {
		sid, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: a.ID, MemberKey: key})
		if err != nil {
			t.Fatal(err)
		}
		var session agentModel.AgentSession
		if err := db.Where("session_id = ?", sid).First(&session).Error; err != nil {
			t.Fatal(err)
		}
		mode := "member"
		if key == "leader" {
			mode = "leader"
		}
		if session.ProjectChatMode != mode {
			t.Fatalf("wrong chat mode %s", session.ProjectChatMode)
		}
		if err := agentService.Service.ManagedProject.ValidateSession(ctx, 11, session.AgentUUID.String(), sid); err != nil {
			t.Fatal(err)
		}
		if err := agentService.Service.ManagedProject.ValidateSession(ctx, 11, mb[0].AgentUUID, sid); err == nil {
			t.Fatal("cross project session impersonation allowed")
		}
		rows, err := s.GetConversations(ctx, 11, 3, 8, request.MemberQuery{ProjectID: a.ID, MemberKey: key})
		if err != nil || len(rows) != 0 {
			t.Fatal("another user's conversations leaked")
		}
		rows, err = s.GetConversations(ctx, 11, 4, 7, request.MemberQuery{ProjectID: a.ID, MemberKey: key})
		if err != nil || len(rows) != 0 {
			t.Fatal("another tenant's conversations leaked")
		}
	}
	if err := s.UpdateProject(ctx, 11, 7, request.UpdateProject{ProjectID: a.ID, CreateProject: request.CreateProject{Name: "项目A"}, Status: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: a.ID, MemberKey: "leader"}); err == nil {
		t.Fatal("archived project accepts new conversations")
	}
	if err := s.UpdateProject(ctx, 11, 7, request.UpdateProject{ProjectID: a.ID, CreateProject: request.CreateProject{Name: "项目A"}, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: a.ID, MemberKey: "leader"}); err != nil {
		t.Fatal(err)
	}
}

func TestGetTeamBackfillsMissingMarketMemberWithoutChangingExistingMembers(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	s := TeamService{}
	seedClaude47(t, db)
	project, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "旧项目"})
	if err != nil {
		t.Fatal(err)
	}
	prompt := "  保留评价指令\n"
	if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{ProjectID: project.ID, MemberKey: "review", SystemPrompt: prompt}); err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&agentModel.Project{}).Where("id = ?", project.ID).Update("managed_team_version", 0).Error; err != nil {
		t.Fatal(err)
	}

	var market model.Member
	if err := db.Where("project_id = ? AND member_key = ?", project.ID, "market").First(&market).Error; err != nil {
		t.Fatal(err)
	}
	if market.AgentID == nil {
		t.Fatal("market member has no agent")
	}
	marketAgent, err := agentService.Service.ManagedAgent.Get(ctx, db, 11, *market.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Unscoped().Delete(&market).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Unscoped().Delete(&agentModel.Agent{}, *market.AgentID).Error; err != nil {
		t.Fatal(err)
	}

	var stored agentModel.Project
	if err := db.First(&stored, project.ID).Error; err != nil {
		t.Fatal(err)
	}
	keptUUIDs := make([]string, 0, len(stored.MemberAgentUUIDs)-1)
	for _, id := range stored.MemberAgentUUIDs {
		if id != marketAgent.UUID {
			keptUUIDs = append(keptUUIDs, id)
		}
	}
	stored.MemberAgentUUIDs = keptUUIDs
	if err := db.Model(&stored).Select("MemberAgentUUIDs").Updates(&stored).Error; err != nil {
		t.Fatal(err)
	}

	before := make(map[string]uint)
	rows := make([]model.Member, 0)
	if err := db.Where("project_id = ?", project.ID).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.AgentID != nil {
			before[row.MemberKey] = *row.AgentID
		}
	}

	members, err := s.GetTeam(ctx, 11, project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 6 || members[1].MemberKey != "market" {
		t.Fatalf("missing market member was not backfilled: %+v", members)
	}
	for key, id := range before {
		var row model.Member
		if err := db.Where("project_id = ? AND member_key = ?", project.ID, key).First(&row).Error; err != nil {
			t.Fatal(err)
		}
		if row.AgentID == nil || *row.AgentID != id {
			t.Fatalf("existing member %s changed from agent %d to %v", key, id, row.AgentID)
		}
	}
	review, err := s.GetConfig(ctx, 11, "review", project.ID)
	if err != nil || review.SystemPrompt != prompt {
		t.Fatalf("existing prompt changed: %+v %v", review, err)
	}

	if _, err := s.GetTeam(ctx, 11, project.ID); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&model.Member{}).Where("project_id = ?", project.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 6 {
		t.Fatalf("backfill is not idempotent, got %d members", count)
	}
	if err := db.First(&stored, project.ID).Error; err != nil {
		t.Fatal(err)
	}
	if len(stored.MemberAgentUUIDs) != 5 {
		t.Fatalf("project expert list was not synchronized: %v", stored.MemberAgentUUIDs)
	}
}

func TestProjectEmptyExpertsAreUnavailableAndLeaderPromptStaysBlank(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	s := TeamService{}
	seedClaude47(t, db)
	p, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "待配置项目"})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := s.GetConfig(ctx, 11, "leader", p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SystemPrompt != "" {
		t.Fatal("leader business prompt should be blank")
	}
	experts, note, err := agentService.Service.ManagedProject.ReadyExperts(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(experts) != 0 || strings.Count(note, "不可调用") != 5 {
		t.Fatalf("draft experts exposed as callable: %v %s", experts, note)
	}
	sid, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: p.ID, MemberKey: "leader"})
	if err != nil {
		t.Fatal(err)
	}
	leader, ok := agentService.Project.GetSessionLeaderConfig(ctx, sid)
	if !ok || !strings.Contains(leader.SystemPrompt, "运营分析项目组长") {
		t.Fatal("leader routing protocol missing")
	}
}

func TestManagedProjectRejectsOtherEntryPoints(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	s := TeamService{}
	seedClaude47(t, db)
	a, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "A"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "B"})
	if err != nil {
		t.Fatal(err)
	}
	members, err := s.GetTeam(ctx, 11, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	var expert agentModel.Agent
	if err := db.Where("uuid = ?", members[1].AgentUUID).First(&expert).Error; err != nil {
		t.Fatal(err)
	}
	if err := agent_builder.ValidateManagedProjectContext(ctx, expert); err == nil {
		t.Fatal("unscoped secondary entry point accepted")
	}
	sid, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: a.ID, MemberKey: "leader"})
	if err != nil {
		t.Fatal(err)
	}
	scoped := agent_builder.WithManagedSession(ctx, sid, 11, 3, 7)
	if err := agent_builder.ValidateManagedProjectContext(scoped, expert); err != nil {
		t.Fatalf("own project expert rejected: %v", err)
	}
	other, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: b.ID, MemberKey: "leader"})
	if err != nil {
		t.Fatal(err)
	}
	if err := agent_builder.ValidateManagedProjectContext(agent_builder.WithManagedSession(ctx, other, 11, 3, 7), expert); err == nil {
		t.Fatal("foreign project expert accepted")
	}
	if err := agent_builder.ValidateManagedProjectContext(agent_builder.WithManagedSession(ctx, sid, 11, 3, 8), expert); err == nil {
		t.Fatal("other user's scope accepted")
	}
	if err := agentService.Service.ManagedAgent.RejectExternalUse(ctx, expert.UUID.String()); err == nil {
		t.Fatal("external API channel accepted managed expert")
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/agent/project/createProject", nil)
	if _, err := agentService.Project.CreateProject(c, &agentRequest.CreateProject{Name: "普通项目", MemberAgentUUIDs: []string{expert.UUID.String()}}); err == nil {
		t.Fatal("ordinary project attached managed expert")
	}
	if err := s.UpdateProject(ctx, 11, 7, request.UpdateProject{ProjectID: a.ID, CreateProject: request.CreateProject{Name: "A"}, Status: 2}); err != nil {
		t.Fatal(err)
	}
	if err := agent_builder.ValidateManagedProjectContext(scoped, expert); err == nil {
		t.Fatal("archived project expert accepted")
	}
}

func TestProjectPrefersClaude47ForAllMembers(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	enabled := true
	provider := mmModel.ModelProvider{Name: "test provider", Type: "muskloveai", BaseUrl: "https://example.invalid", ApiKey: "test-only", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	other := mmModel.Model{Name: "claude-opus-4-8", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	preferred := mmModel.Model{Name: "claude-opus-4-7", DisplayName: "Claude Opus 4.7", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	for _, m := range []*mmModel.Model{&other, &preferred} {
		if err := db.Create(m).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []string{mmModel.DefaultKeyLLM, mmModel.DefaultKeyVision} {
		if err := db.Create(&mmModel.ModelDefault{Key: key, ModelId: other.ID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	s := TeamService{}
	p, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "Claude47项目"})
	if err != nil {
		t.Fatal(err)
	}
	members, err := s.GetTeam(ctx, 11, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range members {
		if m.ModelID == nil || *m.ModelID != preferred.ID {
			t.Fatalf("%s selected model %v, want Claude 4.7 ID %d", m.MemberKey, m.ModelID, preferred.ID)
		}
	}
	sid, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: p.ID, MemberKey: "leader"})
	if err != nil {
		t.Fatal(err)
	}
	leader, ok := agentService.Project.GetSessionLeaderConfig(ctx, sid)
	if !ok || leader.LLMID != preferred.ID {
		t.Fatal("leader runtime did not select Claude 4.7")
	}
}

func TestProjectListCreatesIdempotentDefaultTemplateAndKeepsManualProjectsBlank(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	enabled := true
	provider := mmModel.ModelProvider{Name: "default template provider", Type: "muskloveai", BaseUrl: "https://example.invalid", ApiKey: "test-only", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	claude := mmModel.Model{Name: DefaultModelName, DisplayName: "Claude Opus 4.7", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	if err := db.Create(&claude).Error; err != nil {
		t.Fatal(err)
	}

	s := TeamService{}
	source, err := s.CreateProject(ctx, 99, 7, request.CreateProject{Name: defaultProjectName})
	if err != nil {
		t.Fatal(err)
	}
	templatePrompts := map[string]string{
		"leader": "  组长线上模板\n保留原始格式。\n", "market": "市场线上模板", "main_image": "主图线上模板",
		"detail": "详情线上模板", "sku": "SKU 线上模板", "review": "评价线上模板",
	}
	for memberKey, prompt := range templatePrompts {
		if err := s.UpdateConfig(ctx, 99, 7, request.UpdateMemberConfig{ProjectID: source.ID, MemberKey: memberKey, SystemPrompt: prompt, ModelID: &claude.ID}); err != nil {
			t.Fatal(err)
		}
	}
	for attempt := 0; attempt < 2; attempt++ {
		projects, err := s.GetProjectList(ctx, 11, 7)
		if err != nil {
			t.Fatal(err)
		}
		if len(projects) != 1 || !projects[0].IsDefault || projects[0].Name != defaultProjectName {
			t.Fatalf("default project mismatch: %+v", projects)
		}
	}

	projects, err := s.GetProjectList(ctx, 11, 7)
	if err != nil {
		t.Fatal(err)
	}
	defaultID := projects[0].ID
	members, err := s.GetTeam(ctx, 11, defaultID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 6 {
		t.Fatalf("want six default members, got %d", len(members))
	}
	for _, member := range members {
		config, err := s.GetConfig(ctx, 11, member.MemberKey, defaultID)
		if err != nil {
			t.Fatal(err)
		}
		if config.SystemPrompt != templatePrompts[member.MemberKey] || !member.Configured {
			t.Fatalf("default prompt mismatch for %s", member.MemberKey)
		}
		if config.ModelID == nil || *config.ModelID != claude.ID || !member.ModelReady {
			t.Fatalf("default model mismatch for %s: %+v", member.MemberKey, config)
		}
	}

	manual, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "从零配置"})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"leader", "market", "main_image", "detail", "sku", "review"} {
		config, err := s.GetConfig(ctx, 11, key, manual.ID)
		if err != nil {
			t.Fatal(err)
		}
		if config.SystemPrompt != "" {
			t.Fatalf("manual project copied %s prompt", key)
		}
		if config.ModelID == nil || *config.ModelID != claude.ID {
			t.Fatalf("manual project did not default %s to Claude 4.7", key)
		}
	}

	custom, err := s.CreateMember(ctx, 11, 7, request.CreateMember{
		ProjectID: manual.ID, Name: "新品分析", Description: "分析新品机会", SystemPrompt: "只分析新品资料。",
	})
	if err != nil {
		t.Fatal(err)
	}
	if custom.ModelID == nil || *custom.ModelID != claude.ID {
		t.Fatalf("custom member did not default to Claude 4.7: %+v", custom)
	}
}

func TestCreateProjectRequiresClaude47(t *testing.T) {
	db := setupTeamDB(t)
	s := TeamService{}
	if _, err := s.CreateProject(context.Background(), 11, 7, request.CreateProject{Name: "不能生成半成品"}); err == nil || !strings.Contains(err.Error(), "Claude Opus 4.7") {
		t.Fatalf("missing Claude 4.7 was not rejected: %v", err)
	}
	var count int64
	if err := db.Model(&agentModel.Project{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("failed creation left %d projects", count)
	}
}

func TestProjectListRequiresConfiguredDefaultTemplate(t *testing.T) {
	db := setupTeamDB(t)
	seedClaude47(t, db)
	s := TeamService{}
	if _, err := s.GetProjectList(context.Background(), 11, 7); err == nil || !strings.Contains(err.Error(), "默认模板项目") {
		t.Fatalf("missing configured template was not rejected: %v", err)
	}
	var count int64
	if err := db.Model(&agentModel.Project{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("failed default creation left %d projects", count)
	}
}

func TestProjectListNeverOverwritesExistingProjectConfiguration(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	enabled := true
	provider := mmModel.ModelProvider{Name: "existing project provider", Type: "muskloveai", BaseUrl: "https://example.invalid", ApiKey: "test-only", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	claude := mmModel.Model{Name: DefaultModelName, DisplayName: "Claude Opus 4.7", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	if err := db.Create(&claude).Error; err != nil {
		t.Fatal(err)
	}
	s := TeamService{}
	existing, err := s.CreateProject(ctx, 22, 9, request.CreateProject{Name: "已有项目"})
	if err != nil {
		t.Fatal(err)
	}
	want := "  已有提示词保持原样。\n"
	if err := s.UpdateConfig(ctx, 22, 9, request.UpdateMemberConfig{ProjectID: existing.ID, MemberKey: "review", SystemPrompt: want, ModelID: &claude.ID}); err != nil {
		t.Fatal(err)
	}
	projects, err := s.GetProjectList(ctx, 22, 9)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].ID != existing.ID || !projects[0].IsDefault {
		t.Fatalf("existing project was replaced: %+v", projects)
	}
	config, err := s.GetConfig(ctx, 22, "review", existing.ID)
	if err != nil || config.SystemPrompt != want {
		t.Fatalf("existing configuration changed: %+v %v", config, err)
	}
}

func TestCreateCustomMemberPersistsMetadataAndJoinsProjectExperts(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	enabled := true
	provider := mmModel.ModelProvider{Name: "custom member provider", Type: "muskloveai", BaseUrl: "https://example.invalid", ApiKey: "test-only", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	vision := mmModel.Model{Name: "claude-opus-4-7", DisplayName: "Claude Opus 4.7", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	if err := db.Create(&vision).Error; err != nil {
		t.Fatal(err)
	}
	s := TeamService{}
	project, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "自定义成员项目"})
	if err != nil {
		t.Fatal(err)
	}
	prompt := "  只分析价格资料。\n保留原始格式。\n"
	created, err := s.CreateMember(ctx, 11, 7, request.CreateMember{
		ProjectID: project.ID, Name: "  价格策略分析  ", Description: "  分析价格带与促销结构  ", SystemPrompt: prompt, ModelID: &vision.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !created.Custom || !strings.HasPrefix(created.MemberKey, "custom_") || len(created.MemberKey) > 32 {
		t.Fatalf("invalid custom member identity: %+v", created)
	}
	if created.Name != "价格策略分析" || created.Description != "分析价格带与促销结构" || !created.RequiresVision || !created.Configured || !created.ModelReady {
		t.Fatalf("custom member metadata was not preserved: %+v", created)
	}
	config, err := s.GetConfig(ctx, 11, created.MemberKey, project.ID)
	if err != nil || config.SystemPrompt != prompt || config.ModelID == nil || *config.ModelID != vision.ID {
		t.Fatalf("custom member configuration mismatch: %+v %v", config, err)
	}
	members, err := s.GetTeam(ctx, 11, project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 7 || members[6].MemberKey != created.MemberKey {
		t.Fatalf("custom member must follow fixed members: %+v", members)
	}
	var stored agentModel.Project
	if err := db.First(&stored, project.ID).Error; err != nil {
		t.Fatal(err)
	}
	if len(stored.MemberAgentUUIDs) != 6 || stored.MemberAgentUUIDs[5] != created.AgentUUID {
		t.Fatalf("custom member missing from expert list: %v", stored.MemberAgentUUIDs)
	}
	if _, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: project.ID, MemberKey: created.MemberKey}); err != nil {
		t.Fatalf("custom member conversation rejected: %v", err)
	}

	var agentsBefore int64
	if err := db.Model(&agentModel.Agent{}).Count(&agentsBefore).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateMember(ctx, 11, 7, request.CreateMember{ProjectID: project.ID, Name: "价格策略分析", Description: "重复", ModelID: &vision.ID}); err == nil {
		t.Fatal("duplicate custom member name accepted")
	}
	var agentsAfter int64
	if err := db.Model(&agentModel.Agent{}).Count(&agentsAfter).Error; err != nil {
		t.Fatal(err)
	}
	if agentsAfter != agentsBefore {
		t.Fatal("failed creation left an orphan agent")
	}
	if _, err := s.GetConfig(ctx, 22, created.MemberKey, project.ID); err == nil {
		t.Fatal("other organization read custom member")
	}
	if err := s.UpdateProject(ctx, 11, 7, request.UpdateProject{ProjectID: project.ID, CreateProject: request.CreateProject{Name: project.Name}, Status: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateMember(ctx, 11, 7, request.CreateMember{ProjectID: project.ID, Name: "归档后新增", Description: "应拒绝", ModelID: &vision.ID}); err == nil {
		t.Fatal("archived project accepted custom member")
	}
}

func TestCopyProjectClonesAllMemberConfigurationWithoutConversations(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	modelID := seedClaude47(t, db)
	s := TeamService{}

	source, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "原项目", Description: "原项目说明"})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"leader", "market", "main_image", "detail", "sku", "review"} {
		if err := s.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{
			ProjectID: source.ID, MemberKey: key, SystemPrompt: "提示词-" + key, ModelID: &modelID,
		}); err != nil {
			t.Fatalf("configure %s: %v", key, err)
		}
	}
	custom, err := s.CreateMember(ctx, 11, 7, request.CreateMember{
		ProjectID: source.ID, Name: "价格策略", Description: "分析价格与促销", SystemPrompt: "只分析价格。", ModelID: &modelID,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"leader", custom.MemberKey} {
		if _, err := s.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: source.ID, MemberKey: key}); err != nil {
			t.Fatalf("create source conversation for %s: %v", key, err)
		}
	}
	if err := s.UpdateProject(ctx, 11, 7, request.UpdateProject{
		ProjectID: source.ID, CreateProject: request.CreateProject{Name: source.Name, Description: source.Description}, Status: 2,
	}); err != nil {
		t.Fatal(err)
	}

	copy, err := s.CopyProject(ctx, 11, 7, request.CopyProject{
		SourceProjectID: source.ID, Name: "原项目 - 副本", Description: "副本说明",
	})
	if err != nil {
		t.Fatalf("copy project: %v", err)
	}
	if copy.ID == source.ID || copy.Name != "原项目 - 副本" || copy.Description != "副本说明" || copy.Status != 1 || copy.IsDefault {
		t.Fatalf("unexpected project copy: %+v", copy)
	}

	sourceMembers, err := s.GetTeam(ctx, 11, source.ID)
	if err != nil {
		t.Fatal(err)
	}
	copyMembers, err := s.GetTeam(ctx, 11, copy.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(copyMembers) != len(sourceMembers) || len(copyMembers) != 7 {
		t.Fatalf("member count mismatch: source=%d copy=%d", len(sourceMembers), len(copyMembers))
	}

	sourceByKey := make(map[string]response.Member, len(sourceMembers))
	var sourceCustom response.Member
	for _, member := range sourceMembers {
		sourceByKey[member.MemberKey] = member
		if member.Custom {
			sourceCustom = member
		}
	}
	for _, member := range copyMembers {
		if member.AgentUUID == "" {
			t.Fatalf("copy member has no agent UUID: %+v", member)
		}
		var original response.Member
		if member.Custom {
			original = sourceCustom
			if member.MemberKey == original.MemberKey {
				t.Fatal("custom member key was reused")
			}
		} else {
			original = sourceByKey[member.MemberKey]
		}
		if member.AgentUUID == original.AgentUUID {
			t.Fatalf("agent UUID was reused for %s", member.MemberKey)
		}
		if member.Name != original.Name || member.Description != original.Description || member.RequiresVision != original.RequiresVision || member.ModelID == nil || *member.ModelID != modelID {
			t.Fatalf("member metadata mismatch: original=%+v copy=%+v", original, member)
		}
		originalConfig, err := s.GetConfig(ctx, 11, original.MemberKey, source.ID)
		if err != nil {
			t.Fatal(err)
		}
		copyConfig, err := s.GetConfig(ctx, 11, member.MemberKey, copy.ID)
		if err != nil {
			t.Fatal(err)
		}
		if copyConfig.SystemPrompt != originalConfig.SystemPrompt || copyConfig.ModelID == nil || *copyConfig.ModelID != *originalConfig.ModelID {
			t.Fatalf("member config mismatch: original=%+v copy=%+v", originalConfig, copyConfig)
		}
	}

	var copySessions int64
	if err := db.Model(&agentModel.AgentSession{}).Where("project_id = ?", copy.ID).Count(&copySessions).Error; err != nil {
		t.Fatal(err)
	}
	if copySessions != 0 {
		t.Fatalf("copy unexpectedly has %d conversations", copySessions)
	}
	var sourceSessions int64
	if err := db.Model(&agentModel.AgentSession{}).Where("project_id = ?", source.ID).Count(&sourceSessions).Error; err != nil {
		t.Fatal(err)
	}
	if sourceSessions != 2 {
		t.Fatalf("source conversations changed: %d", sourceSessions)
	}
}

func TestCopyProjectEnforcesOrganizationAndRollsBackPartialCopy(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	seedClaude47(t, db)
	s := TeamService{}
	source, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "事务源项目"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.CopyProject(ctx, 22, 7, request.CopyProject{SourceProjectID: source.ID, Name: "越权副本"}); err == nil {
		t.Fatal("other organization copied the project")
	}

	counts := func() (int64, int64, int64) {
		t.Helper()
		var projects, agents, members int64
		if err := db.Model(&agentModel.Project{}).Count(&projects).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&agentModel.Agent{}).Count(&agents).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&model.Member{}).Count(&members).Error; err != nil {
			t.Fatal(err)
		}
		return projects, agents, members
	}
	projectsBefore, agentsBefore, membersBefore := counts()
	trigger := fmt.Sprintf(`CREATE TRIGGER reject_detail_copy
		BEFORE INSERT ON operations_analysis_members
		WHEN NEW.project_id <> %d AND NEW.member_key = 'detail'
		BEGIN SELECT RAISE(FAIL, 'forced copy failure'); END`, source.ID)
	if err := db.Exec(trigger).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := s.CopyProject(ctx, 11, 7, request.CopyProject{SourceProjectID: source.ID, Name: "应回滚副本"}); err == nil {
		t.Fatal("copy unexpectedly succeeded despite forced member failure")
	}
	projectsAfter, agentsAfter, membersAfter := counts()
	if projectsAfter != projectsBefore || agentsAfter != agentsBefore || membersAfter != membersBefore {
		t.Fatalf(
			"failed copy left partial data: projects %d->%d agents %d->%d members %d->%d",
			projectsBefore, projectsAfter, agentsBefore, agentsAfter, membersBefore, membersAfter,
		)
	}
}

func TestCreateCustomMemberRequiresVisionModelAndEnforcesLimit(t *testing.T) {
	db := setupTeamDB(t)
	ctx := context.Background()
	enabled, disabled := true, false
	provider := mmModel.ModelProvider{Name: "model validation provider", Type: "muskloveai", BaseUrl: "https://example.invalid", ApiKey: "test-only", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	textOnly := mmModel.Model{Name: "text-only", ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &disabled}
	vision := mmModel.Model{Name: DefaultModelName, ModelType: "llm", ProviderId: provider.ID, Status: &enabled, Vision: &enabled, FunctionCall: &enabled}
	if err := db.Create(&textOnly).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&vision).Error; err != nil {
		t.Fatal(err)
	}
	s := TeamService{}
	project, err := s.CreateProject(ctx, 11, 7, request.CreateProject{Name: "数量限制项目"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateMember(ctx, 11, 7, request.CreateMember{ProjectID: project.ID, Name: "纯文本", Description: "应拒绝", ModelID: &textOnly.ID}); err == nil {
		t.Fatal("text-only model accepted for custom member")
	}
	for i := 0; i < customMemberLimit; i++ {
		if _, err := s.CreateMember(ctx, 11, 7, request.CreateMember{ProjectID: project.ID, Name: fmt.Sprintf("自定义成员 %02d", i), Description: "测试数量上限", ModelID: &vision.ID}); err != nil {
			t.Fatalf("create member %d: %v", i, err)
		}
	}
	if _, err := s.CreateMember(ctx, 11, 7, request.CreateMember{ProjectID: project.ID, Name: "超出上限", Description: "应拒绝", ModelID: &vision.ID}); err == nil {
		t.Fatal("custom member limit was not enforced")
	}
}
