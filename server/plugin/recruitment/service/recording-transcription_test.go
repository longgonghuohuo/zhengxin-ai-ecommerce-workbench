package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
)

type fakeRecordingTranscriber struct {
	url     string
	modelID uint
	err     error
}

func (f *fakeRecordingTranscriber) TranscribeURL(_ context.Context, modelID uint, audioURL string) (recordingTranscriptResult, string, error) {
	f.url = audioURL
	f.modelID = modelID
	if f.err != nil {
		return recordingTranscriptResult{}, "seed-asr", f.err
	}
	speaker0, speaker1 := 0, 1
	return recordingTranscriptResult{
		Text: "面试官追问验收依据。候选人说明了个人责任和交付结果。",
		Segments: []model.TranscriptSegment{
			{SpeakerID: &speaker0, StartMS: 0, EndMS: 1200, Text: "面试官追问验收依据。"},
			{SpeakerID: &speaker1, StartMS: 1300, EndMS: 3300, Text: "候选人说明了个人责任和交付结果。"},
		},
	}, "seed-asr", nil
}

func TestTranscribeRecordingArchivesTranscriptWithoutBlockingStageDecision(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE", RawJD: "负责 AI 交付",
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "交付结果"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{JobID: job.ID, CandidateName: "张三"})
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeContextStore{}
	svc.SetFileStore(store)
	transcriber := &fakeRecordingTranscriber{}
	svc.SetRecordingTranscriber(transcriber)
	previousKey := global.GVA_CONFIG.JWT.SigningKey
	global.GVA_CONFIG.JWT.SigningKey = "recruitment-transcription-test-key"
	t.Cleanup(func() { global.GVA_CONFIG.JWT.SigningKey = previousKey })

	result, err := svc.TranscribeRecording(ctx, 10, 101, request.TranscribeRecordingRequest{
		ApplicationID: task.Application.ID, Round: string(model.StageHRInterview), ModelID: 77, Authorized: true, BillingConfirmed: true,
	}, contextFileHeader(t, "HR一面.m4a", "audio/mp4", []byte("fake m4a audio")), "https://vip.example.com/api")
	if err != nil {
		t.Fatalf("TranscribeRecording() error: %v", err)
	}
	if result.Asset == nil || result.Asset.Transcript == "" || result.Asset.ProcessingStatus != "transcribed" {
		t.Fatalf("transcribed asset was not archived: %#v", result.Asset)
	}
	if len(result.Segments) != 2 || result.Segments[1].SpeakerID == nil || *result.Segments[1].SpeakerID != 1 {
		t.Fatalf("speaker segments = %#v", result.Segments)
	}
	var storedSegments []model.TranscriptSegment
	if err := json.Unmarshal(result.Asset.TranscriptSegments, &storedSegments); err != nil || len(storedSegments) != 2 {
		t.Fatalf("stored speaker segments = %#v error=%v", storedSegments, err)
	}
	if result.ModelID != 77 || transcriber.modelID != 77 || result.ModelName != "seed-asr" || !strings.Contains(transcriber.url, "/recruitment/public/recording-source?token=") {
		t.Fatalf("model/url = %d / %q / %q", transcriber.modelID, result.ModelName, transcriber.url)
	}
	if store.uploads != 1 || store.deletes != 0 {
		t.Fatalf("archived recording store writes = uploads %d deletes %d", store.uploads, store.deletes)
	}
}

func TestTranscribeRecordingArchivesModelFailureForRetry(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE", RawJD: "负责 AI 交付",
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "交付结果"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{JobID: job.ID, CandidateName: "李四"})
	if err != nil {
		t.Fatal(err)
	}
	svc.SetFileStore(&fakeContextStore{})
	svc.SetRecordingTranscriber(&fakeRecordingTranscriber{err: errors.New("model unavailable")})
	previousKey := global.GVA_CONFIG.JWT.SigningKey
	global.GVA_CONFIG.JWT.SigningKey = "recruitment-transcription-test-key"
	t.Cleanup(func() { global.GVA_CONFIG.JWT.SigningKey = previousKey })

	_, err = svc.TranscribeRecording(ctx, 10, 101, request.TranscribeRecordingRequest{
		ApplicationID: task.Application.ID, Round: string(model.StageHRInterview), ModelID: 88, Authorized: true, BillingConfirmed: true,
	}, contextFileHeader(t, "HR一面.wav", "audio/wav", []byte("fake wav audio")), "https://vip.example.com/api")
	if err == nil || !strings.Contains(err.Error(), "model unavailable") {
		t.Fatalf("TranscribeRecording() error = %v", err)
	}
	var asset model.ContextAsset
	if err := svc.db.Where("application_id = ? AND type = ?", task.Application.ID, model.AssetRecording).First(&asset).Error; err != nil {
		t.Fatal(err)
	}
	if asset.ProcessingStatus != "transcription_failed" || !strings.Contains(asset.TranscriptionError, "model unavailable") {
		t.Fatalf("failed asset state = %#v", asset)
	}
	if asset.TranscriptionModelID != 88 {
		t.Fatalf("failed asset model id = %d", asset.TranscriptionModelID)
	}
}

func TestTranscribeRecordingRequiresExplicitModelAndBillingConfirmation(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	file := contextFileHeader(t, "HR一面.wav", "audio/wav", []byte("fake wav audio"))
	_, err := svc.TranscribeRecording(context.Background(), 10, 101, request.TranscribeRecordingRequest{
		Authorized: true, BillingConfirmed: true,
	}, file, "https://vip.example.com/api")
	if err == nil || !strings.Contains(err.Error(), "请选择语音识别模型") {
		t.Fatalf("missing model error = %v", err)
	}
	_, err = svc.TranscribeRecording(context.Background(), 10, 101, request.TranscribeRecordingRequest{
		ModelID: 77, Authorized: true,
	}, file, "https://vip.example.com/api")
	if err == nil || !strings.Contains(err.Error(), "组织积分费用") {
		t.Fatalf("missing billing confirmation error = %v", err)
	}
}
