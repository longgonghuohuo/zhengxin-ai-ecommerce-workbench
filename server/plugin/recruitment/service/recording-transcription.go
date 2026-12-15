package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	modelmanagerrequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	modelmanagerservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	modelmanagerexternal "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
	recruitmentmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const maxTranscriptionFileSize int64 = 25 << 20

type recordingTranscriber interface {
	TranscribeURL(ctx context.Context, modelID uint, audioURL string) (result recordingTranscriptResult, modelName string, err error)
}

type recordingTranscriptResult struct {
	Text     string
	Segments []recruitmentmodel.TranscriptSegment
}

type modelManagerRecordingTranscriber struct{}

func (modelManagerRecordingTranscriber) TranscribeURL(ctx context.Context, modelID uint, audioURL string) (recordingTranscriptResult, string, error) {
	configured, err := modelmanagerservice.Service.AsrService.ValidateModel(ctx, modelID)
	if err != nil {
		return recordingTranscriptResult{}, "", err
	}
	detailed, err := modelmanagerservice.Service.AsrService.TranscribeURLDetailedWithModel(ctx, modelID, audioURL)
	if err != nil {
		return recordingTranscriptResult{}, configured.Name, err
	}
	return recordingTranscriptResult{
		Text: strings.TrimSpace(detailed.Text), Segments: transcriptSegments(detailed),
	}, configured.Name, nil
}

func transcriptSegments(result *modelmanagerexternal.TranscribeResult) []recruitmentmodel.TranscriptSegment {
	segments := make([]recruitmentmodel.TranscriptSegment, 0)
	if result == nil {
		return segments
	}
	for _, utterance := range result.Utterances {
		text := strings.TrimSpace(utterance.Text)
		if text == "" {
			continue
		}
		segment := recruitmentmodel.TranscriptSegment{
			StartMS: utterance.StartTime, EndMS: utterance.EndTime, Text: text,
		}
		if utterance.SpeakerID != nil {
			speakerID := *utterance.SpeakerID
			segment.SpeakerID = &speakerID
		}
		segments = append(segments, segment)
	}
	return segments
}

func (s *RecruitmentService) GetTranscriptionModels(ctx context.Context) ([]pluginresponse.TranscriptionModelOption, error) {
	models, err := modelmanagerservice.Service.ModelService.GetAllModels(ctx, modelmanagerrequest.AllModelSearch{ModelType: model.DefaultKeyASR})
	if err != nil {
		return nil, fmt.Errorf("读取语音识别模型失败: %w", err)
	}
	options := make([]pluginresponse.TranscriptionModelOption, 0, len(models))
	for _, item := range models {
		displayName := strings.TrimSpace(item.DisplayName)
		if displayName == "" {
			displayName = item.Name
		}
		option := pluginresponse.TranscriptionModelOption{
			ModelID: item.ID, Name: item.Name, DisplayName: displayName, ProviderName: item.ProviderName,
		}
		if _, validateErr := modelmanagerservice.Service.AsrService.ValidateModel(ctx, item.ID); validateErr != nil {
			option.UnavailableReason = validateErr.Error()
		} else if points, quoteErr := modelmanagerservice.ASRPointsForModel(ctx, item.ID, 3600); quoteErr != nil {
			option.UnavailableReason = fmt.Sprintf("计费配置不可用: %v", quoteErr)
		} else {
			option.Available = true
			option.PointsPerHour = points
		}
		options = append(options, option)
	}
	return options, nil
}

type recordingSourceToken struct {
	AssetID    uint   `json:"assetId,omitempty"`
	OrgID      uint   `json:"orgId"`
	StorageKey string `json:"storageKey,omitempty"`
	Name       string `json:"name,omitempty"`
	MIMEType   string `json:"mimeType,omitempty"`
	Expires    int64  `json:"expires"`
}

func recordingSigningKey() ([]byte, error) {
	key := strings.TrimSpace(global.GVA_CONFIG.JWT.SigningKey)
	if key == "" {
		return nil, fmt.Errorf("系统签名密钥未配置，无法安全转写录音")
	}
	return []byte("recruitment-recording-transcription-v1\x00" + key), nil
}

func signRecordingSourceToken(payload recordingSourceToken) (string, error) {
	key, err := recordingSigningKey()
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("编码录音转写凭证失败: %w", err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(encoded))
	return encoded + "." + hex.EncodeToString(mac.Sum(nil)), nil
}

func verifyRecordingSourceToken(token string) (recordingSourceToken, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 2 {
		return recordingSourceToken{}, fmt.Errorf("录音转写凭证无效")
	}
	key, err := recordingSigningKey()
	if err != nil {
		return recordingSourceToken{}, err
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(parts[0]))
	if !hmac.Equal([]byte(parts[1]), []byte(hex.EncodeToString(mac.Sum(nil)))) {
		return recordingSourceToken{}, fmt.Errorf("录音转写凭证签名无效")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return recordingSourceToken{}, fmt.Errorf("录音转写凭证无效")
	}
	var payload recordingSourceToken
	if err := json.Unmarshal(raw, &payload); err != nil || payload.OrgID == 0 || (payload.AssetID == 0 && payload.StorageKey == "") {
		return recordingSourceToken{}, fmt.Errorf("录音转写凭证无效")
	}
	if time.Now().Unix() > payload.Expires {
		return recordingSourceToken{}, fmt.Errorf("录音转写凭证已过期")
	}
	return payload, nil
}

func signedRecordingSourceURL(publicBaseURL string, payload recordingSourceToken) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	if base == "" {
		return "", fmt.Errorf("录音转写公网地址为空")
	}
	// Qwen recorded-file recognition is asynchronous. Keep the private source
	// URL valid long enough for queueing and model-side download while retaining
	// a narrow, signed access window.
	payload.Expires = time.Now().Add(90 * time.Minute).Unix()
	token, err := signRecordingSourceToken(payload)
	if err != nil {
		return "", err
	}
	return base + "/recruitment/public/recording-source?token=" + url.QueryEscape(token), nil
}

func validateTranscriptionFile(file *multipart.FileHeader) error {
	if file == nil || file.Size <= 0 || file.Size > maxTranscriptionFileSize {
		return fmt.Errorf("%w: 转写录音不能为空或超过 25MB", ErrInvalid)
	}
	ext := strings.ToLower(filepath.Ext(filepath.Base(file.Filename)))
	if _, ok := contextAssetExtensions[recruitmentmodel.AssetRecording][ext]; !ok {
		return fmt.Errorf("%w: 录音转写只支持 MP3、MP4、MPEG、MPGA、M4A、WAV 和 WEBM", ErrInvalid)
	}
	if !validContextMIME(recruitmentmodel.AssetRecording, strings.ToLower(strings.TrimSpace(file.Header.Get("Content-Type")))) {
		return fmt.Errorf("%w: 录音文件类型不匹配", ErrInvalid)
	}
	return nil
}

func (s *RecruitmentService) TranscribeRecording(ctx context.Context, orgID, userID uint, input request.TranscribeRecordingRequest, file *multipart.FileHeader, publicBaseURL string) (pluginresponse.RecordingTranscription, error) {
	if orgID == 0 || userID == 0 || !input.Authorized {
		return pluginresponse.RecordingTranscription{}, fmt.Errorf("%w: 转写前必须确认已获得录音用于招聘评估的授权", ErrInvalid)
	}
	if input.ModelID == 0 {
		return pluginresponse.RecordingTranscription{}, fmt.Errorf("%w: 请选择语音识别模型", ErrInvalid)
	}
	if !input.BillingConfirmed {
		return pluginresponse.RecordingTranscription{}, fmt.Errorf("%w: 转写会产生组织积分费用，请确认后再继续", ErrInvalid)
	}
	if err := validateTranscriptionFile(file); err != nil {
		return pluginresponse.RecordingTranscription{}, err
	}
	if s.store == nil {
		s.store = newPrivateContextStore()
	}

	var asset *recruitmentmodel.ContextAsset
	var temporaryKey string
	if input.ApplicationID != 0 {
		uploaded, err := s.UploadContextAsset(ctx, orgID, userID, request.UploadContextRequest{
			ApplicationID: input.ApplicationID, Type: recruitmentmodel.AssetRecording,
			Round: strings.TrimSpace(input.Round), Authorized: true,
		}, file)
		if err != nil {
			return pluginresponse.RecordingTranscription{}, err
		}
		asset = &uploaded
	} else {
		_, key, err := s.store.UploadFile(file, fmt.Sprintf("recruitment/%d/transcription-temp", orgID))
		if err != nil {
			return pluginresponse.RecordingTranscription{}, fmt.Errorf("保存待转写录音失败: %w", err)
		}
		temporaryKey = key
		defer func() { _ = s.store.DeleteFile(temporaryKey) }()
	}

	payload := recordingSourceToken{OrgID: orgID}
	if asset != nil {
		payload.AssetID = asset.ID
		if err := s.updateTranscriptionState(ctx, orgID, asset.ID, "transcribing", "", nil, input.ModelID, "", "", nil); err != nil {
			return pluginresponse.RecordingTranscription{}, err
		}
	} else {
		payload.StorageKey = temporaryKey
		payload.Name = strings.TrimSpace(filepath.Base(file.Filename))
		payload.MIMEType = strings.ToLower(strings.TrimSpace(file.Header.Get("Content-Type")))
	}
	sourceURL, err := signedRecordingSourceURL(publicBaseURL, payload)
	if err != nil {
		return pluginresponse.RecordingTranscription{}, err
	}
	if s.transcriber == nil {
		s.transcriber = modelManagerRecordingTranscriber{}
	}
	billingCtx := modelmanagerservice.WithASRBilling(ctx, orgID, userID, 0, fmt.Sprintf("招聘面试录音转写 applicationID=%d modelID=%d", input.ApplicationID, input.ModelID))
	transcription, modelName, err := s.transcriber.TranscribeURL(billingCtx, input.ModelID, sourceURL)
	if err != nil || strings.TrimSpace(transcription.Text) == "" {
		if err == nil {
			err = fmt.Errorf("语音识别模型返回空文字")
		}
		if asset != nil {
			if updateErr := s.updateTranscriptionState(ctx, orgID, asset.ID, "transcription_failed", "", nil, input.ModelID, modelName, err.Error(), nil); updateErr != nil && global.GVA_LOG != nil {
				global.GVA_LOG.Warn("记录招聘录音转写失败状态失败", zap.Uint("assetId", asset.ID), zap.Error(updateErr))
			}
		}
		return pluginresponse.RecordingTranscription{}, fmt.Errorf("录音转写失败: %w", err)
	}
	now := time.Now()
	if asset != nil {
		if err := s.updateTranscriptionState(ctx, orgID, asset.ID, "transcribed", transcription.Text, transcription.Segments, input.ModelID, modelName, "", &now); err != nil {
			return pluginresponse.RecordingTranscription{}, err
		}
		db, err := s.database()
		if err != nil {
			return pluginresponse.RecordingTranscription{}, err
		}
		if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", asset.ID, orgID).First(asset).Error; err != nil {
			return pluginresponse.RecordingTranscription{}, recordLookupError("录音材料", err)
		}
		if auditErr := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return appendAuditEvent(tx, orgID, userID, nil, &asset.ApplicationID, "recording_transcribed", map[string]any{"assetId": asset.ID, "modelId": input.ModelID, "modelName": modelName})
		}); auditErr != nil && global.GVA_LOG != nil {
			global.GVA_LOG.Warn("记录招聘录音转写审计事件失败", zap.Uint("assetId", asset.ID), zap.Error(auditErr))
		}
	}
	return pluginresponse.RecordingTranscription{Transcript: strings.TrimSpace(transcription.Text), Segments: transcription.Segments, ModelID: input.ModelID, ModelName: modelName, Asset: asset}, nil
}

func (s *RecruitmentService) updateTranscriptionState(ctx context.Context, orgID, assetID uint, status, transcript string, segments []recruitmentmodel.TranscriptSegment, modelID uint, modelName, errorMessage string, transcribedAt *time.Time) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	updates := map[string]any{"processing_status": status, "transcription_error": strings.TrimSpace(errorMessage)}
	if transcript != "" {
		updates["transcript"] = strings.TrimSpace(transcript)
		encodedSegments, err := json.Marshal(segments)
		if err != nil {
			return fmt.Errorf("编码录音转写分段失败: %w", err)
		}
		updates["transcript_segments"] = encodedSegments
	}
	if modelName != "" {
		updates["transcription_model"] = modelName
	}
	if modelID != 0 {
		updates["transcription_model_id"] = modelID
	}
	if transcribedAt != nil {
		updates["transcribed_at"] = transcribedAt
	}
	result := db.WithContext(ctx).Model(&recruitmentmodel.ContextAsset{}).Where("id = ? AND org_id = ?", assetID, orgID).Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("更新录音转写状态失败: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("%w: 录音材料不存在或无权操作", ErrNotFound)
	}
	return nil
}

func (s *RecruitmentService) OpenRecordingForTranscription(ctx context.Context, token string) (string, string, time.Time, *os.File, error) {
	payload, err := verifyRecordingSourceToken(token)
	if err != nil {
		return "", "", time.Time{}, nil, err
	}
	if s.store == nil {
		s.store = newPrivateContextStore()
	}
	if payload.AssetID == 0 {
		file, err := s.store.OpenFile(payload.StorageKey)
		return payload.Name, payload.MIMEType, time.Now(), file, err
	}
	db, err := s.database()
	if err != nil {
		return "", "", time.Time{}, nil, err
	}
	var asset recruitmentmodel.ContextAsset
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", payload.AssetID, payload.OrgID).First(&asset).Error; err != nil {
		return "", "", time.Time{}, nil, recordLookupError("录音材料", err)
	}
	if asset.Type != recruitmentmodel.AssetRecording || !asset.Authorized || asset.ProcessingStatus != "transcribing" {
		return "", "", time.Time{}, nil, fmt.Errorf("录音不在授权转写期")
	}
	file, err := s.store.OpenFile(asset.StorageKey)
	return asset.Name, asset.MIMEType, asset.CreatedAt, file, err
}
