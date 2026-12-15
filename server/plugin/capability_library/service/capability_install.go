package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/response"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

// CapabilityInstallService 「从能力库安装」：脱敏目录 + 自助安装到当前组织。
// 红线（spec 2026-08-25-capability-install-center）：目录 SQL 只 Select 白名单列，
// master_content / internal_note 不进查询更不进响应；安装动作在服务端做白名单复制。
type CapabilityInstallService struct{}

// catalogColumns 目录查询的白名单列——新增展示字段先过 spec 红线再进这里。
var catalogColumns = []string{
	"id", "asset_uuid", "name", "asset_type", "business_module", "scene",
	"primary_category", "secondary_category", "description", "problem",
	"input_content", "output_content", "platforms", "tags",
}

// GetInstallCatalog 安装目录：启用资产分页 + 当前组织已安装标记（产物存活才算已装）。
func (s *CapabilityInstallService) GetInstallCatalog(c *gin.Context, search request.InstallCatalogSearch) ([]response.CapabilityCatalogItem, int64, error) {
	if search.Page <= 0 {
		search.Page = 1
	}
	if search.PageSize <= 0 || search.PageSize > 100 {
		search.PageSize = 24
	}

	db := global.GVA_DB.Model(&model.CapabilityAsset{}).Where("status = 1")
	if t := strings.TrimSpace(search.AssetType); t != "" {
		db = db.Where("asset_type = ?", t)
	}
	if m := strings.TrimSpace(search.BusinessModule); m != "" {
		db = db.Where("business_module = ?", m)
	}
	if kw := strings.TrimSpace(search.Keyword); kw != "" {
		like := "%" + kw + "%"
		db = db.Where("name ILIKE ? OR problem ILIKE ? OR scene ILIKE ? OR description ILIKE ?", like, like, like, like)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计安装目录失败: %w", err)
	}

	assets := make([]model.CapabilityAsset, 0)
	if err := db.Select(catalogColumns).
		Order("business_module ASC, id ASC").
		Limit(search.PageSize).Offset(search.PageSize * (search.Page - 1)).
		Find(&assets).Error; err != nil {
		return nil, 0, fmt.Errorf("查询安装目录失败: %w", err)
	}

	installed, err := s.aliveInstallsForOrg(c, assets)
	if err != nil {
		return nil, 0, err
	}

	items := make([]response.CapabilityCatalogItem, 0, len(assets))
	for i := range assets {
		a := &assets[i]
		item := response.CapabilityCatalogItem{
			AssetUUID:         a.AssetUUID.String(),
			Name:              a.Name,
			AssetType:         a.AssetType,
			BusinessModule:    a.BusinessModule,
			Scene:             a.Scene,
			PrimaryCategory:   a.PrimaryCategory,
			SecondaryCategory: a.SecondaryCategory,
			Description:       a.Description,
			Problem:           a.Problem,
			Input:             a.Input,
			Output:            a.Output,
			Platforms:         append([]string{}, a.Platforms...),
			Tags:              append([]string{}, a.Tags...),
		}
		if rec, ok := installed[a.AssetUUID]; ok {
			item.Installed = true
			if rec.AgentUUID != nil {
				item.AgentUUID = rec.AgentUUID.String()
			}
		}
		items = append(items, item)
	}
	return items, total, nil
}

// aliveInstallsForOrg 当前组织对这批资产的「存活」安装记录：产物（agent/skill）被删的记录
// 现场硬删（本表所有删除都走 Unscoped——软删行会占 (org_id, asset_uuid) 唯一索引），让资产回到可安装状态。
func (s *CapabilityInstallService) aliveInstallsForOrg(c *gin.Context, assets []model.CapabilityAsset) (map[uuid.UUID]*model.CapabilityInstall, error) {
	result := make(map[uuid.UUID]*model.CapabilityInstall)
	orgID := sys_utils.GetOrgId(c)
	if orgID == 0 || len(assets) == 0 {
		return result, nil
	}
	uuids := make([]uuid.UUID, 0, len(assets))
	for i := range assets {
		uuids = append(uuids, assets[i].AssetUUID)
	}

	records := make([]model.CapabilityInstall, 0)
	if err := global.GVA_DB.
		Where("org_id = ? AND asset_uuid IN ?", orgID, uuids).
		Find(&records).Error; err != nil {
		return nil, fmt.Errorf("查询安装记录失败: %w", err)
	}
	if len(records) == 0 {
		return result, nil
	}

	staleIDs := make([]uint, 0)
	for i := range records {
		rec := &records[i]
		alive, err := s.installTargetAlive(rec)
		if err != nil {
			return nil, err
		}
		if alive {
			result[rec.AssetUUID] = rec
		} else {
			staleIDs = append(staleIDs, rec.ID)
		}
	}
	if len(staleIDs) > 0 {
		if err := global.GVA_DB.Unscoped().Where("id IN ?", staleIDs).Delete(&model.CapabilityInstall{}).Error; err != nil {
			// 清理失败不阻断目录展示，但要留痕：下次进目录会再试
			global.GVA_LOG.Warn("清理失效安装记录失败", zap.Uints("installIDs", staleIDs), zap.Error(err))
		}
	}
	return result, nil
}

// installTargetAlive 安装产物是否仍存活：按「未删除」判定（停用仍算已安装，恢复启用即可用）。
func (s *CapabilityInstallService) installTargetAlive(rec *model.CapabilityInstall) (bool, error) {
	switch rec.AssetType {
	case model.AssetTypeAgent:
		if rec.AgentUUID == nil {
			return false, nil
		}
		var cnt int64
		if err := global.GVA_DB.Model(&agentModel.Agent{}).
			Where("uuid = ?", *rec.AgentUUID).Count(&cnt).Error; err != nil {
			return false, fmt.Errorf("检查安装产物失败: %w", err)
		}
		return cnt > 0, nil
	case model.AssetTypeSkill:
		if rec.SkillID == nil {
			return false, nil
		}
		var cnt int64
		if err := global.GVA_DB.Model(&agentModel.AgentSkill{}).
			Where("id = ?", *rec.SkillID).Count(&cnt).Error; err != nil {
			return false, fmt.Errorf("检查安装产物失败: %w", err)
		}
		return cnt > 0, nil
	default:
		return false, nil
	}
}

// InstallCapabilityAsset 把一项能力资产安装到当前登录组织：
// agent 型 → 白名单复制为企业智能体（organization 可见，不公开）；skill 型 → 团队共享技能。
// 同一资产同组织存活产物存在时拒绝重复安装。
func (s *CapabilityInstallService) InstallCapabilityAsset(c *gin.Context, req request.InstallCapabilityAsset) (*response.InstallCapabilityResult, error) {
	assetUUID, err := uuid.Parse(strings.TrimSpace(req.AssetUUID))
	if err != nil {
		return nil, errors.New("assetUUID 不合法")
	}
	orgID := sys_utils.GetOrgId(c)
	if orgID == 0 {
		return nil, errors.New("当前登录组织缺失，无法安装")
	}

	var asset model.CapabilityAsset
	if err := global.GVA_DB.Where("asset_uuid = ? AND status = 1", assetUUID).First(&asset).Error; err != nil {
		return nil, errors.New("能力资产不存在或已停用")
	}

	existing := make([]model.CapabilityInstall, 0)
	if err := global.GVA_DB.Where("org_id = ? AND asset_uuid = ?", orgID, assetUUID).Find(&existing).Error; err != nil {
		return nil, fmt.Errorf("查询安装记录失败: %w", err)
	}
	for i := range existing {
		alive, err := s.installTargetAlive(&existing[i])
		if err != nil {
			return nil, err
		}
		if alive {
			return nil, errors.New("该能力已安装到当前组织，删除对应智能体/技能后可重装")
		}
	}

	// 记录先行：占位记录先落库吃 (org_id, asset_uuid) 唯一索引，挡并发双装；
	// 产物创建成功后回填引用，失败则硬删占位记录（保持可重装）。
	placeholder := &model.CapabilityInstall{
		AssetID:   &asset.ID,
		AssetUUID: asset.AssetUUID,
		AssetType: asset.AssetType,
		OrgID:     &orgID,
		CreatedBy: sys_utils.GetUserID(c),
	}
	if err := global.GVA_DB.Create(placeholder).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "唯一") {
			return nil, errors.New("该能力正在安装或已安装到当前组织")
		}
		return nil, fmt.Errorf("写入安装记录失败: %w", err)
	}
	rollback := func() {
		if err := global.GVA_DB.Unscoped().Delete(placeholder).Error; err != nil {
			global.GVA_LOG.Warn("回滚安装占位记录失败",
				zap.Uint("installID", placeholder.ID), zap.Error(err))
		}
	}

	var result *response.InstallCapabilityResult
	var installErr error
	switch asset.AssetType {
	case model.AssetTypeAgent:
		result, installErr = s.installAsAgent(c, &asset, placeholder)
	case model.AssetTypeSkill:
		result, installErr = s.installAsSkill(c, &asset, placeholder)
	default:
		installErr = fmt.Errorf("未知能力类型: %s", asset.AssetType)
	}
	if installErr != nil {
		rollback()
		return nil, installErr
	}
	return result, nil
}

// GetInstallModules 安装目录的业务模块列表（脱敏货架的筛选下拉；独立于管理端筛选接口，授权面一致）。
func (s *CapabilityInstallService) GetInstallModules(c *gin.Context) ([]string, error) {
	_ = c
	modules := make([]string, 0)
	if err := global.GVA_DB.Model(&model.CapabilityAsset{}).
		Where("status = 1 AND btrim(coalesce(business_module,'')) <> ''").
		Distinct().Order("business_module ASC").
		Pluck("business_module", &modules).Error; err != nil {
		return nil, fmt.Errorf("查询业务模块失败: %w", err)
	}
	return modules, nil
}

// installAsAgent 白名单复制：名称/简介/母版→系统提示词。InternalNote 等内部字段在此不存在（红线）。
func (s *CapabilityInstallService) installAsAgent(c *gin.Context, asset *model.CapabilityAsset, placeholder *model.CapabilityInstall) (*response.InstallCapabilityResult, error) {
	categoryID, categoryErr := agentService.ResolveSceneCategory(c.Request.Context(), asset.Name)
	if categoryErr != nil {
		return nil, categoryErr
	}

	llm, err := mmService.Service.DefaultService.GetDefaultLLM(c.Request.Context())
	if err != nil {
		return nil, errors.New("未配置默认对话模型，请先在「模型管理」设置后再安装")
	}

	visibility := orgService.ResourceVisibilityOrganization
	isPublic := false
	created, err := agentService.Agent.CreateAgent(c, &agentRequest.CreateAgent{
		CategoryID:      categoryID,
		Name:            asset.Name,
		Description:     strings.TrimSpace(asset.Description),
		Avatar:          "🧩",
		LLMID:           llm.ID,
		SystemPrompt:    asset.MasterContent,
		IsPublic:        &isPublic,
		VisibilityScope: visibility,
	})
	if err != nil {
		return nil, fmt.Errorf("创建企业智能体失败: %w", err)
	}

	s.fillInstallTarget(placeholder, map[string]interface{}{"agent_uuid": created.UUID})

	// 输入引导 best-effort 异步生成：失败只留痕，占位文案兜底，不影响安装结果
	name, desc, master := asset.Name, asset.Description, asset.MasterContent
	agentUUID := created.UUID
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.GVA_LOG.Error("安装后生成输入引导 panic", zap.Any("recover", r))
			}
		}()
		guide, gErr := agentService.Agent.GenerateInputGuide(context.Background(), name, desc, master)
		if gErr != nil {
			global.GVA_LOG.Warn("安装后生成输入引导失败", zap.String("agentUUID", agentUUID.String()), zap.Error(gErr))
			return
		}
		if uErr := global.GVA_DB.Model(&agentModel.Agent{}).
			Where("uuid = ?", agentUUID).Update("input_guide", guide).Error; uErr != nil {
			global.GVA_LOG.Warn("安装后写入输入引导失败", zap.String("agentUUID", agentUUID.String()), zap.Error(uErr))
		}
	}()

	return &response.InstallCapabilityResult{
		AssetType: asset.AssetType,
		AgentUUID: created.UUID.String(),
	}, nil
}

// installAsSkill 白名单复制：名称/描述/母版=Content/Files；团队共享。技能名全局唯一，冲突由技能服务返回明确错误。
func (s *CapabilityInstallService) installAsSkill(c *gin.Context, asset *model.CapabilityAsset, placeholder *model.CapabilityInstall) (*response.InstallCapabilityResult, error) {
	categoryID, categoryErr := agentService.ResolveSceneCategory(c.Request.Context(), asset.Name)
	if categoryErr != nil {
		return nil, categoryErr
	}

	files := make([]agentModel.SkillFile, 0, len(asset.Files))
	for _, f := range asset.Files {
		files = append(files, agentModel.SkillFile{Path: f.Path, Content: f.Content})
	}
	skill, err := agentService.AgentSkill.CreateAgentSkill(c, &agentRequest.CreateAgentSkill{
		CategoryID:      categoryID,
		Name:            asset.Name,
		Description:     strings.TrimSpace(asset.Description),
		Content:         asset.MasterContent,
		VisibilityScope: orgService.ResourceVisibilityOrganization,
		Files:           files,
	})
	if err != nil {
		return nil, fmt.Errorf("创建团队技能失败: %w", err)
	}

	s.fillInstallTarget(placeholder, map[string]interface{}{"skill_id": skill.ID})

	return &response.InstallCapabilityResult{
		AssetType: asset.AssetType,
		SkillID:   skill.ID,
		SkillName: skill.Name,
	}, nil
}

// fillInstallTarget 产物创建成功后回填占位记录的产物引用；失败不回滚产物（已可用），但留痕——
// 缺引用只影响「已安装跳转」，防重仍由占位记录的唯一索引保证。
func (s *CapabilityInstallService) fillInstallTarget(rec *model.CapabilityInstall, updates map[string]interface{}) {
	if err := global.GVA_DB.Model(&model.CapabilityInstall{}).Where("id = ?", rec.ID).Updates(updates).Error; err != nil {
		global.GVA_LOG.Warn("回填安装产物引用失败",
			zap.String("assetUUID", rec.AssetUUID.String()),
			zap.Uintp("orgID", rec.OrgID), zap.Error(err))
	}
}
