package response

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
)

type PolicyPathResponse struct {
	Paths []request.CasbinInfo `json:"paths"`
}
