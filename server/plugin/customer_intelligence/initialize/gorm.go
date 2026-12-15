package initialize

import (
	"context"
)

// Gorm 明确为 no-op：客户、摘要版本和审计正本都属于独立客户数据服务。
func Gorm(context.Context) {}
