package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	sysutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

func resolveAgentEnterpriseScope(agentUUID *uuid.UUID) (tenantID, orgID uint, err error) {
	if agentUUID == nil || *agentUUID == uuid.Nil {
		return 0, 0, errors.New("智能体缺少企业归属")
	}
	var agent model.Agent
	if err = global.GVA_DB.Select("org_id").Where("uuid = ?", *agentUUID).First(&agent).Error; err != nil {
		return 0, 0, err
	}
	if agent.OrgID == nil || *agent.OrgID == 0 {
		return 0, 0, errors.New("智能体缺少组织归属")
	}
	orgID = *agent.OrgID
	tenantID, err = sysutils.ResolveTenantID(orgID)
	if err != nil || tenantID == 0 {
		return 0, 0, errors.New("无法解析智能体企业归属")
	}
	return tenantID, orgID, nil
}

func resolveProjectEnterpriseScope(projectID uint) (tenantID, orgID uint, err error) {
	if projectID == 0 {
		return 0, 0, errors.New("项目缺少企业归属")
	}
	var project model.Project
	if err = global.GVA_DB.Select("org_id").Where("id = ?", projectID).First(&project).Error; err != nil {
		return 0, 0, err
	}
	if project.OrgID == nil || *project.OrgID == 0 {
		return 0, 0, errors.New("项目缺少组织归属")
	}
	orgID = *project.OrgID
	tenantID, err = sysutils.ResolveTenantID(orgID)
	if err != nil || tenantID == 0 {
		return 0, 0, errors.New("无法解析项目企业归属")
	}
	return tenantID, orgID, nil
}
