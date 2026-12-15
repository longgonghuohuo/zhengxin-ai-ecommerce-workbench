package service

import (
	"fmt"

	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
)

// Actor 是 API 层解析出的不可伪造业务身份。
type Actor struct {
	UserID       uint
	SourceOrgID  uint
	CompanyID    uint
	CompanyAdmin bool
	SuperAdmin   bool
}

func (a Actor) CanEdit(ownerID uint) bool {
	return a.SuperAdmin || a.CompanyAdmin || (a.UserID != 0 && a.UserID == ownerID)
}

func (a Actor) CanDelete() bool { return a.SuperAdmin || a.CompanyAdmin }

// ResolveActor 把登录部门归一到公司租户，并在后端重新判定成员与管理员身份。
func ResolveActor(userID, sourceOrgID, authorityID uint) (Actor, error) {
	actor := Actor{UserID: userID, SourceOrgID: sourceOrgID, SuperAdmin: authorityID == 888}
	if userID == 0 || sourceOrgID == 0 {
		return Actor{}, fmt.Errorf("用户或组织身份无效")
	}
	companyID, err := orgService.Service.Organizational.ResolveCompanyID(sourceOrgID)
	if err != nil {
		return Actor{}, err
	}
	actor.CompanyID = companyID
	if !actor.SuperAdmin && !orgService.Service.Organizational.IsNodeMember(sourceOrgID, userID) {
		return Actor{}, fmt.Errorf("当前用户不是登录组织成员")
	}
	actor.CompanyAdmin = orgService.Service.Organizational.IsNodeAdminUser(userID, companyID)
	return actor, nil
}
