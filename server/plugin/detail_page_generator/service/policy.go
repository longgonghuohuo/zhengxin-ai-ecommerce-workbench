package service

import (
	"fmt"

	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
)

// Actor is the server-resolved company identity used by every task operation.
type Actor struct {
	UserID       uint
	SourceOrgID  uint
	CompanyID    uint
	CompanyAdmin bool
	SuperAdmin   bool
}

func (a Actor) CanManage(ownerID uint) bool {
	return a.SuperAdmin || a.CompanyAdmin || (a.UserID != 0 && a.UserID == ownerID)
}

func (a Actor) CanDelete(ownerID uint) bool { return a.CanManage(ownerID) }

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

func validateActor(actor Actor) error {
	if actor.UserID == 0 || actor.SourceOrgID == 0 || actor.CompanyID == 0 {
		return fmt.Errorf("用户或公司租户身份无效")
	}
	return nil
}
