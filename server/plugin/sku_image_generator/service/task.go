package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model/request"
	res "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model/response"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskService struct{}

func identity(owner, org uint) error {
	if global.GVA_DB == nil || owner == 0 || org == 0 {
		return fmt.Errorf("用户、组织或数据库不可用")
	}
	return nil
}
func scoped(ctx context.Context, owner, org uint) *gorm.DB {
	return global.GVA_DB.WithContext(ctx).Where("owner_id = ? AND org_id = ?", owner, org)
}
func (s *TaskService) GetConfig(ctx context.Context) res.Config {
	c := res.Config{MaxImages: 8}
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil || global.GVA_ASYNQ_MUX == nil {
		c.Reason = "数据库或任务队列尚未就绪"
		return c
	}
	vision, err := mm.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil {
		c.Reason = "请配置默认视觉模型"
		return c
	}
	if _, err := makeVisionModel(ctx, vision); err != nil {
		c.Reason = "默认视觉模型配置不可用"
		return c
	}
	image, err := mm.ResolveImageModel(ctx, nil)
	if err != nil {
		c.Reason = err.Error()
		return c
	}
	c.Available = true
	c.VisionModel = displayName(vision)
	c.ImageModel = displayName(image)
	return c
}
func (s *TaskService) CreateTask(ctx context.Context, r req.CreateTaskRequest, owner, org uint) (*model.Task, error) {
	if err := identity(owner, org); err != nil {
		return nil, err
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("任务队列不可用")
	}
	in, err := normalizeInput(r.Input)
	if err != nil {
		return nil, err
	}
	key := strings.TrimSpace(r.RequestKey)
	if len(key) < 8 || len(key) > 80 {
		return nil, fmt.Errorf("提交标识无效")
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	var existing model.Task
	err = scoped(ctx, owner, org).Where("request_key = ?", key).First(&existing).Error
	if err == nil {
		return sameRequest(existing, raw)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	for _, c := range in.Components {
		if err := checkGrant(ctx, c.AssetID, owner, org); err != nil {
			return nil, fmt.Errorf("图片不可访问: %w", err)
		}
	}
	vision, err := mm.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil {
		return nil, fmt.Errorf("默认视觉模型未配置: %w", err)
	}
	if _, err := makeVisionModel(ctx, vision); err != nil {
		return nil, fmt.Errorf("视觉模型不可用: %w", err)
	}
	image, err := mm.ResolveImageModel(ctx, nil)
	if err != nil {
		return nil, err
	}
	task := model.Task{OrgID: &org, OwnerID: &owner, RequestKey: key, Input: datatypes.JSON(raw), Status: "queued", Plan: datatypes.JSON(`{}`), Check: datatypes.JSON(`{}`), PromptVersion: model.PromptVersion, VisionModelID: &vision.ID, VisionModelName: displayName(vision), ImageModelID: &image.ID, ImageModelName: displayName(image)}
	created := global.GVA_DB.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "org_id"}, {Name: "owner_id"}, {Name: "request_key"}}, DoNothing: true}).Create(&task)
	if created.Error != nil {
		return nil, fmt.Errorf("保存 SKU 任务失败: %w", created.Error)
	}
	if created.RowsAffected == 0 {
		if err := scoped(ctx, owner, org).Where("request_key = ?", key).First(&existing).Error; err != nil {
			return nil, err
		}
		return sameRequest(existing, raw)
	}
	if err := enqueue(task.ID); err != nil {
		recordFailure(task.ID, err)
		return nil, err
	}
	return &task, nil
}
func sameRequest(task model.Task, raw []byte) (*model.Task, error) {
	// PostgreSQL JSONB may reorder keys; compare normalized Input, not raw bytes.
	var old model.Input
	if err := json.Unmarshal(task.Input, &old); err != nil {
		return nil, err
	}
	before, err := json.Marshal(old)
	if err != nil {
		return nil, err
	}
	if string(before) != string(raw) {
		return nil, fmt.Errorf("提交标识已用于另一组要求，请重新提交")
	}
	return &task, nil
}
func (s *TaskService) GetTaskDetail(ctx context.Context, id, owner, org uint) (*model.Task, error) {
	if err := identity(owner, org); err != nil {
		return nil, err
	}
	var task model.Task
	if err := scoped(ctx, owner, org).Where("id = ?", id).First(&task).Error; err != nil {
		return nil, fmt.Errorf("任务不存在或无权访问: %w", err)
	}
	if active(task.Status) && task.UpdatedAt.Before(time.Now().Add(-25*time.Minute)) {
		recordFailure(task.ID, fmt.Errorf("任务超时或服务中断，请沿用要求重新生成"))
		if err := scoped(ctx, owner, org).Where("id = ?", id).First(&task).Error; err != nil {
			return nil, err
		}
	}
	return &task, nil
}
func (s *TaskService) GetTaskList(ctx context.Context, r req.TaskSearch, owner, org uint) ([]model.Task, int64, error) {
	out := make([]model.Task, 0)
	if err := identity(owner, org); err != nil {
		return out, 0, err
	}
	db := scoped(ctx, owner, org).Model(&model.Task{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return out, 0, err
	}
	err := db.Scopes(r.Paginate()).Order("id DESC").Find(&out).Error
	return out, total, err
}
func active(s string) bool {
	return s == "queued" || s == "planning" || s == "generating" || s == "checking"
}
