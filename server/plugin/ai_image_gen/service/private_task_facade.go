package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
)

// FindTaskIDsByBizRefPrefix is a narrow recovery facade for trusted server-side callers.
// It returns only numeric task IDs and always scopes the lookup by both owner and billing org;
// prompts, provider errors, and result payloads never leave ai_image_gen through this method.
func (s *AiImageService) FindTaskIDsByBizRefPrefix(
	ctx context.Context,
	bizRefPrefix string,
	userID, orgID uint,
) ([]uint, error) {
	prefix := strings.TrimSpace(bizRefPrefix)
	if prefix == "" || len(prefix) > 240 || userID == 0 || orgID == 0 {
		return nil, fmt.Errorf("私密图片任务恢复参数无效")
	}
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("图片任务数据库未初始化")
	}

	ids := make([]uint, 0)
	pattern := escapeSQLLike(prefix) + "%"
	err := global.GVA_DB.WithContext(ctx).Model(&model.AiImage{}).
		Where("created_by = ? AND org_id = ? AND private_content = ? AND biz_ref LIKE ? ESCAPE '\\'", userID, orgID, true, pattern).
		Order("id ASC").
		Pluck("id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("按业务引用恢复图片任务失败: %w", err)
	}
	return ids, nil
}

func escapeSQLLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}
