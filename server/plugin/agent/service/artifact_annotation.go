package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
)

// CreateAnnotationInput 新建批注入参。
type CreateAnnotationInput struct {
	SessionID     string
	ArtifactID    string
	AnchorVersion int
	Quote         string
	Note          string
}

// CreateAnnotation 在某 artifact 上新建一条个人批注。
func (s *artifactService) CreateAnnotation(ctx context.Context, createdBy *uint, in CreateAnnotationInput) (*model.AgentArtifactAnnotation, error) {
	aid, err := uuid.Parse(strings.TrimSpace(in.ArtifactID))
	if err != nil {
		return nil, fmt.Errorf("非法 artifactID: %w", err)
	}
	if strings.TrimSpace(in.Quote) == "" {
		return nil, errors.New("批注需要选中一段原文(quote 不能为空)")
	}
	var sessPtr *uuid.UUID
	if strings.TrimSpace(in.SessionID) != "" {
		su, perr := agentuuid.Parse(in.SessionID, "sessionID")
		if perr != nil {
			return nil, perr
		}
		sessPtr = &su
	}
	row := &model.AgentArtifactAnnotation{
		ID:            uuid.New(),
		ArtifactID:    aid,
		SessionID:     sessPtr,
		AnchorVersion: in.AnchorVersion,
		Quote:         in.Quote,
		Note:          in.Note,
		Status:        "open",
		CreatedBy:     createdBy,
	}
	if err := global.GVA_DB.WithContext(ctx).Create(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}

// ListAnnotations 列出某 artifact 的全部批注(按创建时间升序)。
func (s *artifactService) ListAnnotations(ctx context.Context, artifactID string) ([]model.AgentArtifactAnnotation, error) {
	aid, err := uuid.Parse(strings.TrimSpace(artifactID))
	if err != nil {
		return nil, fmt.Errorf("非法 artifactID: %w", err)
	}
	rows := make([]model.AgentArtifactAnnotation, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("artifact_id = ?", aid).
		Order("created_at ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// GetAnnotation 按 ID 取单条(供 API 层做归属鉴权)。
func (s *artifactService) GetAnnotation(ctx context.Context, id string) (*model.AgentArtifactAnnotation, error) {
	aid, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, fmt.Errorf("非法 id: %w", err)
	}
	var row model.AgentArtifactAnnotation
	if err := global.GVA_DB.WithContext(ctx).Where("id = ?", aid).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateAnnotation 更新批注内容 / 状态(open|resolved)。传 nil 的字段不改。
func (s *artifactService) UpdateAnnotation(ctx context.Context, id string, note *string, status *string) (*model.AgentArtifactAnnotation, error) {
	aid, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, fmt.Errorf("非法 id: %w", err)
	}
	updates := map[string]interface{}{}
	if note != nil {
		updates["note"] = *note
	}
	if status != nil {
		st := strings.TrimSpace(*status)
		if st != "open" && st != "resolved" {
			return nil, fmt.Errorf("非法状态 %q(仅 open/resolved)", st)
		}
		updates["status"] = st
	}
	if len(updates) == 0 {
		return s.GetAnnotation(ctx, id)
	}
	if err := global.GVA_DB.WithContext(ctx).Model(&model.AgentArtifactAnnotation{}).
		Where("id = ?", aid).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetAnnotation(ctx, id)
}

// DeleteAnnotation 软删除一条批注。
func (s *artifactService) DeleteAnnotation(ctx context.Context, id string) error {
	aid, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return fmt.Errorf("非法 id: %w", err)
	}
	return global.GVA_DB.WithContext(ctx).Where("id = ?", aid).Delete(&model.AgentArtifactAnnotation{}).Error
}
