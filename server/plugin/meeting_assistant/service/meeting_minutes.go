package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/model/request"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MeetingMinutesService 会议纪要业务逻辑。范围口径：本人创建（created_by）+ 当前组织（org_id）。
type MeetingMinutesService struct{}

// ownedScope 归属过滤：所有详情/改/删都必须带，防止越权（IDOR）。
func ownedScope(userID, orgID uint) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("created_by = ? AND org_id = ?", userID, orgID)
	}
}

// CreateMeetingMinutes 创建记录：paste 直接落 transcribed；file/recording 落 transcribing 并入队转写。
func (s *MeetingMinutesService) CreateMeetingMinutes(ctx context.Context, req request.CreateMeetingMinutesRequest, userID, orgID uint) (*model.MeetingMinutes, error) {
	if orgID == 0 {
		// 计费与归属都挂在组织上，无组织身份会绕过 ASR 扣费，直接拒绝。
		return nil, fmt.Errorf("无组织身份不能使用会议助理")
	}
	record := model.MeetingMinutes{
		OrgID:        &orgID,
		CreatedBy:    userID,
		Title:        trimText(req.Title, 255),
		SourceType:   req.SourceType,
		QueueVersion: 1,
	}
	switch req.SourceType {
	case model.SourceTypePaste:
		transcript := strings.TrimSpace(req.Transcript)
		if transcript == "" {
			return nil, fmt.Errorf("粘贴的会议记录不能为空")
		}
		record.Transcript = transcript
		record.Status = model.StatusTranscribed
	case model.SourceTypeFile, model.SourceTypeRecording:
		fileURL := strings.TrimSpace(req.SourceFileURL)
		if fileURL == "" {
			return nil, fmt.Errorf("请先上传文稿或录音文件")
		}
		if err := validateSourceFileURL(ctx, fileURL); err != nil {
			return nil, err
		}
		record.SourceFileURL = fileURL
		record.AudioDurationSec = req.AudioDurationSec
		record.Status = model.StatusTranscribing
	default:
		return nil, fmt.Errorf("不支持的来源类型: %s", req.SourceType)
	}

	if err := global.GVA_DB.WithContext(ctx).Create(&record).Error; err != nil {
		return nil, fmt.Errorf("创建会议纪要记录失败: %w", err)
	}
	if record.Status == model.StatusTranscribing {
		if err := enqueueMinutesTask(PrepareTaskType, &record); err != nil {
			markMinutesFailed(&record, model.StatusTranscribeFailed, err)
			return nil, fmt.Errorf("转写任务入队失败: %w", err)
		}
	}
	return &record, nil
}

// GetMeetingMinutesList 分页查询本人在当前组织创建的记录（keyword 按标题模糊）。
func (s *MeetingMinutesService) GetMeetingMinutesList(ctx context.Context, req request.MeetingMinutesSearch, userID, orgID uint) ([]model.MeetingMinutes, int64, error) {
	db := global.GVA_DB.WithContext(ctx).Model(&model.MeetingMinutes{}).Scopes(ownedScope(userID, orgID))
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		db = db.Where("title LIKE ?", "%"+keyword+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计会议纪要数量失败: %w", err)
	}
	list := make([]model.MeetingMinutes, 0)
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询会议纪要列表失败: %w", err)
	}
	return list, total, nil
}

// GetMeetingMinutesDetail 按 ID 查详情（含 transcript / minutesMd）。
func (s *MeetingMinutesService) GetMeetingMinutesDetail(ctx context.Context, id, userID, orgID uint) (*model.MeetingMinutes, error) {
	var record model.MeetingMinutes
	err := global.GVA_DB.WithContext(ctx).Scopes(ownedScope(userID, orgID)).
		Where("id = ?", id).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("会议纪要不存在或无权访问: id=%d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("查询会议纪要详情失败: %w", err)
	}
	return &record, nil
}

// UpdateMeetingMinutes 编辑标题/转写稿/纪要：只更新传入的非 nil 字段。
// 状态门：transcribing/generating 进行中拒绝编辑 transcript/minutesMd（会被 worker 完成写覆盖），title 放行。
func (s *MeetingMinutesService) UpdateMeetingMinutes(ctx context.Context, req request.UpdateMeetingMinutesRequest, userID, orgID uint) error {
	updates := map[string]any{}
	if req.Title != nil {
		updates["title"] = trimText(*req.Title, 255)
	}
	if req.Transcript != nil {
		updates["transcript"] = *req.Transcript
	}
	if req.MinutesMD != nil {
		updates["minutes_md"] = *req.MinutesMD
	}
	if len(updates) == 0 {
		return fmt.Errorf("没有需要更新的字段")
	}
	editsContent := req.Transcript != nil || req.MinutesMD != nil

	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var record model.MeetingMinutes
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Scopes(ownedScope(userID, orgID)).
			Where("id = ?", req.ID).First(&record).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("会议纪要不存在或无权操作: id=%d", req.ID)
			}
			return fmt.Errorf("锁定会议纪要记录失败: %w", err)
		}
		if editsContent &&
			(record.Status == model.StatusTranscribing || record.Status == model.StatusGenerating) {
			return fmt.Errorf("转写或生成进行中，暂不能编辑转写稿/纪要")
		}
		res := tx.Model(&model.MeetingMinutes{}).Where("id = ?", record.ID).Updates(updates)
		if res.Error != nil {
			return fmt.Errorf("更新会议纪要失败: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("更新会议纪要失败: 记录已变更 id=%d", record.ID)
		}
		return nil
	})
}

// DeleteMeetingMinutes 删除记录（软删；在途任务会在领取时发现记录已删而作废）。
func (s *MeetingMinutesService) DeleteMeetingMinutes(ctx context.Context, id, userID, orgID uint) error {
	res := global.GVA_DB.WithContext(ctx).Scopes(ownedScope(userID, orgID)).
		Where("id = ?", id).Delete(&model.MeetingMinutes{})
	if res.Error != nil {
		return fmt.Errorf("删除会议纪要失败: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("会议纪要不存在或无权操作: id=%d", id)
	}
	return nil
}

// GenerateMeetingMinutes 发起纪要生成：transcribing/generating 进行中时拒绝，其余状态均可（重新）生成。
func (s *MeetingMinutesService) GenerateMeetingMinutes(ctx context.Context, id, userID, orgID uint) error {
	var record model.MeetingMinutes
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Scopes(ownedScope(userID, orgID)).
			Where("id = ?", id).First(&record).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("会议纪要不存在或无权操作: id=%d", id)
			}
			return fmt.Errorf("锁定会议纪要记录失败: %w", err)
		}
		if record.Status == model.StatusTranscribing || record.Status == model.StatusGenerating {
			return fmt.Errorf("当前正在转写或生成中，请等待完成后再试")
		}
		if strings.TrimSpace(record.Transcript) == "" {
			return fmt.Errorf("转写内容为空，无法生成纪要")
		}
		return applyGeneratingTransition(tx, &record)
	})
	if err != nil {
		return err
	}
	if err := enqueueMinutesTask(GenerateTaskType, &record); err != nil {
		markMinutesFailed(&record, model.StatusGenerateFailed, err)
		return fmt.Errorf("生成任务入队失败: %w", err)
	}
	return nil
}

// RetryTranscribeMeeting 转写重试：transcribe_failed 可重试；transcribing 也放行（卡死兜底，
// 递增 queue_version 后旧投递会在领取时因版本不匹配作废）。
func (s *MeetingMinutesService) RetryTranscribeMeeting(ctx context.Context, id, userID, orgID uint) error {
	var record model.MeetingMinutes
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Scopes(ownedScope(userID, orgID)).
			Where("id = ?", id).First(&record).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("会议纪要不存在或无权操作: id=%d", id)
			}
			return fmt.Errorf("锁定会议纪要记录失败: %w", err)
		}
		if record.Status != model.StatusTranscribeFailed && record.Status != model.StatusTranscribing {
			return fmt.Errorf("当前状态不支持重试转写: status=%s", record.Status)
		}
		// 冷却门槛：transcribing 只允许在任务超时窗口过后强制重发——旧任务可能仍在跑，
		// 立刻重发会并行转写同一录音、重复扣费（旧投递会因版本递增在领取时作废，但已在途的不行）。
		if record.Status == model.StatusTranscribing && time.Since(record.UpdatedAt) < asynqTaskTimeout {
			return fmt.Errorf("转写仍在进行中，请稍后再试")
		}
		if record.SourceType == model.SourceTypePaste || strings.TrimSpace(record.SourceFileURL) == "" {
			return fmt.Errorf("该记录没有可转写的源文件")
		}
		res := tx.Model(&model.MeetingMinutes{}).
			Where("id = ? AND queue_version = ?", record.ID, record.QueueVersion).
			Updates(map[string]any{
				"status": model.StatusTranscribing, "error_message": "", "queue_version": record.QueueVersion + 1,
			})
		if res.Error != nil {
			return fmt.Errorf("更新会议纪要为转写中失败: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("更新会议纪要为转写中失败: 记录已变更 id=%d", record.ID)
		}
		record.Status = model.StatusTranscribing
		record.ErrorMessage = ""
		record.QueueVersion++
		return nil
	})
	if err != nil {
		return err
	}
	if err := enqueueMinutesTask(PrepareTaskType, &record); err != nil {
		markMinutesFailed(&record, model.StatusTranscribeFailed, err)
		return fmt.Errorf("转写任务入队失败: %w", err)
	}
	return nil
}

// MarkMeetingMinutesImported 知识库导入完成后的回写：仅 completed/imported 状态允许（imported 支持重复导入覆盖）。
func (s *MeetingMinutesService) MarkMeetingMinutesImported(ctx context.Context, req request.MarkImportedRequest, userID, orgID uint) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var record model.MeetingMinutes
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Scopes(ownedScope(userID, orgID)).
			Where("id = ?", req.ID).First(&record).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("会议纪要不存在或无权操作: id=%d", req.ID)
			}
			return fmt.Errorf("锁定会议纪要记录失败: %w", err)
		}
		if record.Status != model.StatusCompleted && record.Status != model.StatusImported {
			return fmt.Errorf("仅已完成的纪要可标记导入: status=%s", record.Status)
		}
		res := tx.Model(&model.MeetingMinutes{}).Where("id = ?", record.ID).
			Updates(map[string]any{
				"knowledge_base_id":  req.KnowledgeBaseID,
				"imported_doc_title": trimText(req.DocumentTitle, 255),
				"status":             model.StatusImported,
			})
		if res.Error != nil {
			return fmt.Errorf("回写知识库导入状态失败: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("回写知识库导入状态失败: 记录已变更 id=%d", record.ID)
		}
		return nil
	})
}
