package system

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/config"
)

// 配置文件结构体
type System struct {
	Config config.Server `json:"config"`
}
