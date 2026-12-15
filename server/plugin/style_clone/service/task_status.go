package service

import (
	"encoding/json"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	imageModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/response"
	"go.uber.org/zap"
)

// TaskStatusService 查询本插件下发的出图任务进度。
//
// 出图是异步的（gpt-image 单张 15~90 秒），BatchGenerate 只负责把任务丢进队列。
// 页面必须能轮询进度并把成图显示出来，否则用户只看到一句"已下发"，
// 图生成完也无处可见——生成历史在 ai_image_gen 的页面里，本插件用户不一定有那个菜单。
//
// 走本插件自己的接口而不是直接查 ai_image_gen 的列表接口：
// 后者的 casbin 规则属于那个插件，本插件用户不一定被授权，直接调会 403。
type TaskStatusService struct{}

// Get 按任务 ID 查进度。只返回调用者自己创建的、且来源是本插件的任务，避免越权看到别人的图。
func (s *TaskStatusService) Get(taskIDs []uint, userID uint) (*response.TaskStatusResponse, error) {
	if len(taskIDs) == 0 {
		return &response.TaskStatusResponse{Items: make([]response.TaskStatusItem, 0)}, nil
	}
	var rows []imageModel.AiImage
	if err := global.GVA_DB.
		Where("id IN ? AND created_by = ? AND biz_ref = ?", taskIDs, userID, bizRefStyleClone).
		Order("id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询出图任务进度失败: %w", err)
	}

	items := make([]response.TaskStatusItem, 0, len(rows))
	for i := range rows {
		row := rows[i]
		items = append(items, response.TaskStatusItem{
			ID:           row.ID,
			Status:       row.Status,
			ImageUrls:    parseResultImages(row.ResultImages, row.ID),
			ErrorMessage: row.ErrorMessage,
		})
	}
	return &response.TaskStatusResponse{Items: items}, nil
}

// parseResultImages 结果图以 JSON 数组存在 result_images 字段里。
// 解析失败不影响其余任务展示，但必须留痕——否则用户只看到"成功却没有图"，无从排查。
func parseResultImages(raw string, taskID uint) []string {
	urls := make([]string, 0)
	if raw == "" {
		return urls
	}
	if err := json.Unmarshal([]byte(raw), &urls); err != nil {
		global.GVA_LOG.Warn("解析出图结果 URL 失败",
			zap.Uint("taskID", taskID), zap.String("raw", truncateForLog(raw)), zap.Error(err))
		return make([]string, 0)
	}
	return urls
}

func truncateForLog(s string) string {
	const max = 200
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
