package service

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
)

type fakeContextStore struct {
	uploads int
	deletes int
}

func (s *fakeContextStore) UploadFile(_ *multipart.FileHeader, _ ...string) (string, string, error) {
	s.uploads++
	return "/uploads/interview.mp3", "interview.mp3", nil
}

func (s *fakeContextStore) DeleteFile(_ string) error {
	s.deletes++
	return nil
}

func (s *fakeContextStore) OpenFile(_ string) (*os.File, error) {
	return nil, errors.New("not implemented in upload validation test")
}

func contextFileHeader(t *testing.T, filename, contentType string, content []byte) *multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	partHeader.Set("Content-Type", contentType)
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		t.Fatalf("CreatePart: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatalf("ParseMultipartForm: %v", err)
	}
	_, header, err := req.FormFile("file")
	if err != nil {
		t.Fatalf("FormFile: %v", err)
	}
	return header
}

func TestUploadContextAssetRequiresAuthorizationAndAllowedType(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "产品经理", RawJD: "JD", Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "项目经验"}},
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

	audio := contextFileHeader(t, "业务二面.mp3", "audio/mpeg", []byte("ID3 interview audio"))
	asset, err := svc.UploadContextAsset(ctx, 10, 101, request.UploadContextRequest{
		ApplicationID: task.Application.ID, Type: model.AssetRecording, Round: "business_interview", Authorized: true,
	}, audio)
	if err != nil {
		t.Fatalf("UploadContextAsset() error: %v", err)
	}
	if asset.ApplicationID != task.Application.ID || asset.Type != model.AssetRecording || !asset.Authorized {
		t.Fatalf("unexpected asset: %#v", asset)
	}
	if store.uploads != 1 {
		t.Fatalf("store uploads = %d, want 1", store.uploads)
	}
	refreshed, err := svc.GetCandidateTask(ctx, 10, task.Application.ID)
	if err != nil {
		t.Fatalf("GetCandidateTask() after upload error: %v", err)
	}
	if len(refreshed.Assets) != 1 || refreshed.Assets[0].ID != asset.ID {
		t.Fatalf("uploaded asset not readable after refresh: %#v", refreshed.Assets)
	}
	if _, _, err := svc.OpenContextAsset(ctx, 11, asset.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant OpenContextAsset() error = %v, want ErrNotFound", err)
	}

	unauthorized := contextFileHeader(t, "未授权.mp3", "audio/mpeg", []byte("ID3"))
	if _, err := svc.UploadContextAsset(ctx, 10, 101, request.UploadContextRequest{
		ApplicationID: task.Application.ID, Type: model.AssetRecording, Authorized: false,
	}, unauthorized); err == nil {
		t.Fatal("unauthorized upload error = nil")
	}
	if store.uploads != 1 {
		t.Fatalf("unauthorized upload reached storage, uploads = %d", store.uploads)
	}

	textFile := contextFileHeader(t, "notes.txt", "text/plain", []byte("not a recruiting asset"))
	if _, err := svc.UploadContextAsset(ctx, 10, 101, request.UploadContextRequest{
		ApplicationID: task.Application.ID, Type: model.AssetOther, Authorized: true,
	}, textFile); err == nil {
		t.Fatal("unsupported upload error = nil")
	}
	if store.uploads != 1 {
		t.Fatalf("unsupported upload reached storage, uploads = %d", store.uploads)
	}
}
