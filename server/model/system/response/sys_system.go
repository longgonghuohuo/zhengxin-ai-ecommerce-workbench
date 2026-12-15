package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/config"

type SysConfigResponse struct {
	Config config.Server `json:"config"`
}
