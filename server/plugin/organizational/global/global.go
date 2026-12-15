package global

import (
	"sync"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/config"
)

// WxGlobal 微信全局配置实例
var WxGlobal = new(config.WxGlobalConfig)

// CodeInfo 微信登录码信息
type CodeInfo struct {
	CanLogin   bool   // 是否可以登录
	OpenId     string // 微信OpenID
	CreateTime int64  // 创建时间
}

// LoginCodeMap 登录码映射表
var LoginCodeMap = sync.Map{}

// 微信事件类型常量
const (
	SUBSCRIBE   = "subscribe"   // 订阅 关注
	UNSUBSCRIBE = "unsubscribe" // 退订 取消关注
	SCAN        = "SCAN"        // 扫码
)
