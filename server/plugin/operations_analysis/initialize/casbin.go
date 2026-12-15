package initialize

import (
	"context"
	"fmt"
	"strconv"

	pluginUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Casbin(ctx context.Context) error {
	authorityIDs, err := analysisAuthorityIDs(ctx)
	if err != nil {
		return err
	}
	for _, authorityID := range authorityIDs {
		if err := pluginUtils.RegisterCasbinForAPIMethods(strconv.FormatUint(uint64(authorityID), 10), apiContracts...); err != nil {
			return fmt.Errorf("给角色 %d 注册运营分析小组权限失败: %w", authorityID, err)
		}
	}
	return nil
}
