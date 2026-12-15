package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model/request"
	res "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model/response"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	showcase "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/service"
	"go.uber.org/zap"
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
	c := res.Config{MaxImages: maxImages, Categories: categoryOptions()}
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
	for _, id := range in.AssetIDs {
		if err := checkGrant(ctx, id, owner, org); err != nil {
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
	task := model.Task{OrgID: &org, OwnerID: &owner, RequestKey: key, Input: datatypes.JSON(raw), Status: "queued", Analysis: datatypes.JSON(`{}`), Check: datatypes.JSON(`{}`), PromptVersion: model.PromptVersion, VisionModelID: &vision.ID, VisionModelName: displayName(vision), ImageModelID: &image.ID, ImageModelName: displayName(image)}
	created := global.GVA_DB.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "org_id"}, {Name: "owner_id"}, {Name: "request_key"}}, DoNothing: true}).Create(&task)
	if created.Error != nil {
		return nil, fmt.Errorf("保存低角度广告图任务失败: %w", created.Error)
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
	// PostgreSQL JSONB 可能重排键序，比较归一化后的 Input 而不是原始字节。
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
	return s == "queued" || s == "analyzing" || s == "generating" || s == "checking"
}

// SuperAdminAuthorityID 是允许把结果发布为全局案例的角色；案例对所有组织可见，不能随业务菜单开放。
const SuperAdminAuthorityID = 888

// PublishShowcase 把本人一条成功任务登记为跨组织可见的效果案例。幂等：已发布且案例仍存在则直接返回。
func (s *TaskService) PublishShowcase(ctx context.Context, r req.PublishShowcaseRequest, owner, org, authority uint) (*model.Task, error) {
	if authority != SuperAdminAuthorityID {
		return nil, fmt.Errorf("只有超级管理员可以把结果设为效果案例")
	}
	task, err := s.GetTaskDetail(ctx, r.ID, owner, org)
	if err != nil {
		return nil, err
	}
	if task.ShowcaseID != nil {
		if _, err := showcase.Service.Showcase.Get(ctx, *task.ShowcaseID); err == nil {
			return task, nil
		}
		// 案例已被管理员删除：清掉回写，允许重新发布。
		if err := scoped(ctx, owner, org).Model(&model.Task{}).Where("id = ?", task.ID).Update("showcase_id", nil).Error; err != nil {
			return nil, fmt.Errorf("清理失效案例引用失败: %w", err)
		}
	}
	if task.Status != "succeeded" || task.ResultAssetID == nil {
		return nil, fmt.Errorf("只有生成成功的任务才能设为效果案例")
	}
	var check model.Check
	if err := json.Unmarshal(task.Check, &check); err != nil {
		return nil, fmt.Errorf("任务核对结果无法解析，不能设为效果案例: %w", err)
	}
	if check.Status != "passed" && check.Status != "needs_review" {
		return nil, fmt.Errorf("自动核对未完成或发现不一致的结果不能设为效果案例")
	}
	var in model.Input
	if err := json.Unmarshal(task.Input, &in); err != nil || len(in.AssetIDs) == 0 {
		return nil, fmt.Errorf("任务输入无法解析: %v", err)
	}
	var analysis model.Analysis
	if err := json.Unmarshal(task.Analysis, &analysis); err != nil {
		return nil, fmt.Errorf("任务识别结果无法解析: %w", err)
	}
	category := analysis.Category
	if category == "" {
		category = in.Category
	}
	title := strings.TrimSpace(r.Title)
	if title == "" {
		title = fmt.Sprintf("%s · %s", categoryLabel(category), task.CreatedAt.Format("2006-01-02"))
	}
	item, err := showcase.Service.Showcase.Create(ctx, showcase.CreateInput{
		PluginKey: model.PluginKey, Title: title, Category: category,
		BeforeAssetID: in.AssetIDs[0], AfterAssetID: *task.ResultAssetID, AssetOrgID: org,
		SourceTaskID: task.ID, CreatedBy: owner,
	})
	if err != nil {
		return nil, err
	}
	updated := scoped(ctx, owner, org).Model(&model.Task{}).Where("id = ? AND showcase_id IS NULL", task.ID).Update("showcase_id", item.ID)
	if updated.Error != nil {
		return nil, fmt.Errorf("案例已登记但回写任务失败: %w", updated.Error)
	}
	if updated.RowsAffected == 0 {
		// 并发发布：另一次调用已回写，本次登记的重复案例删掉，返回任务现状。
		if delErr := showcase.Service.Showcase.Delete(ctx, item.ID); delErr != nil {
			global.GVA_LOG.Warn("清理重复效果案例失败", zap.Error(delErr), zap.Uint("showcaseId", item.ID), zap.Uint("taskId", task.ID))
		}
	}
	return s.GetTaskDetail(ctx, task.ID, owner, org)
}
