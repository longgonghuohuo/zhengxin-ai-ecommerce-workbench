package service

import (
	"errors"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"strconv"
)

func (s *TeamService) CanConfigure(authorityID uint) (bool, error) {
	e := utils.GetCasbin()
	if e == nil {
		return false, errors.New("权限系统不可用")
	}
	for _, p := range []struct{ path, method string }{
		{"/operationsAnalysis/createProject", "POST"}, {"/operationsAnalysis/copyProject", "POST"}, {"/operationsAnalysis/updateProject", "PUT"}, {"/operationsAnalysis/getMemberConfig", "GET"},
		{"/operationsAnalysis/updateMemberConfig", "PUT"}, {"/operationsAnalysis/getModelOptions", "GET"}, {"/operationsAnalysis/createMember", "POST"},
		{"/operationsAnalysis/deleteMember", "DELETE"},
	} {
		ok, err := e.Enforce(strconv.FormatUint(uint64(authorityID), 10), p.path, p.method)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}
