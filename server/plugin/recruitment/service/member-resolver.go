package service

import (
	"context"
	"fmt"

	organizationalservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
)

type tenantMemberResolver interface {
	List(ctx context.Context, tenantID uint) ([]pluginresponse.MemberOption, error)
	Resolve(ctx context.Context, tenantID, userID uint) (pluginresponse.MemberOption, error)
}

type organizationalMemberResolver struct{}

func (organizationalMemberResolver) List(_ context.Context, tenantID uint) ([]pluginresponse.MemberOption, error) {
	members, err := organizationalservice.Service.Organizational.GetUser(tenantID)
	if err != nil {
		return nil, fmt.Errorf("读取当前企业成员失败: %w", err)
	}
	result := make([]pluginresponse.MemberOption, 0, len(members))
	for _, member := range members {
		if member == nil || member.ID == 0 {
			continue
		}
		result = append(result, pluginresponse.MemberOption{ID: member.ID, Name: member.NickName})
	}
	return result, nil
}

func (r organizationalMemberResolver) Resolve(ctx context.Context, tenantID, userID uint) (pluginresponse.MemberOption, error) {
	if tenantID == 0 || userID == 0 {
		return pluginresponse.MemberOption{}, fmt.Errorf("%w: 负责人或企业身份无效", ErrInvalid)
	}
	members, err := r.List(ctx, tenantID)
	if err != nil {
		return pluginresponse.MemberOption{}, err
	}
	for _, member := range members {
		if member.ID == userID {
			return member, nil
		}
	}
	return pluginresponse.MemberOption{}, fmt.Errorf("%w: 负责人不是当前企业的有效成员", ErrInvalid)
}
