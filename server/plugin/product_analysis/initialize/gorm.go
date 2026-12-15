package initialize

import "context"

// Gorm 保留完整插件初始化顺序；产品分析首版不新增持久化表。
func Gorm(_ context.Context) {}
