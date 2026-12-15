package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/service"

var (
	Api                = new(api)
	recruitmentService = service.Service.Recruitment
)

type api struct {
	Recruitment RecruitmentAPI
}
