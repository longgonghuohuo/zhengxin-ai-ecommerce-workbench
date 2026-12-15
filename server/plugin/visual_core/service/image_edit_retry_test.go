package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
)

// 模拟网关账号池耗尽时整批图片请求同时收到
// `HTTP 503 {"error":{"message":"No available compatible accounts"}}`，
// 出口一次都不重试，5 张图 0 成功，只能由人一张张点「重试这张」。
const noAvailableAccounts = `{"error":{"message":"No available compatible accounts","type":"api_error","param":"","code":null}}`

func shrinkRetryDelays(t *testing.T) {
	t.Helper()
	baseDelay, jitter := imageEditRetryBaseDelay, imageEditRetryJitter
	imageEditRetryBaseDelay, imageEditRetryJitter = time.Millisecond, time.Millisecond
	t.Cleanup(func() { imageEditRetryBaseDelay, imageEditRetryJitter = baseDelay, jitter })
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
		t.Cleanup(func() { global.GVA_LOG = nil })
	}
}

func imageEditModelAt(baseURL string) mmModel.Model {
	m := imageModel()
	m.Provider.BaseUrl = baseURL + "/v1"
	return m
}

func singleInput(t *testing.T) []ImageInput {
	t.Helper()
	return []ImageInput{{Content: pngBytes(t, 8, 8), MIMEType: "image/png", Filename: "source.png"}}
}

func TestImageEditRetriesUntilAccountPoolRecovers(t *testing.T) {
	shrinkRetryDelays(t)
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) < int32(imageEditMaxAttempts) {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(noAvailableAccounts))
			return
		}
		payload, _ := json.Marshal(map[string]any{
			"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(pngBytes(t, 24, 16))}},
		})
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	out, err := ImageEdit(context.Background(), ImageEditInput{
		Model: imageEditModelAt(server.URL), Inputs: singleInput(t), Prompt: "换姿势", Width: 1024, Height: 1024,
	})
	if err != nil {
		t.Fatalf("瞬时 503 应被重试掉: %v", err)
	}
	if out.Width != 24 || out.Height != 16 {
		t.Fatalf("重试成功后应返回生成图: %dx%d", out.Width, out.Height)
	}
	if got := atomic.LoadInt32(&calls); got != int32(imageEditMaxAttempts) {
		t.Fatalf("期望重试到第 %d 次成功，实际请求 %d 次", imageEditMaxAttempts, got)
	}
}

func TestImageEditGivesUpAfterMaxAttemptsWithReadableError(t *testing.T) {
	shrinkRetryDelays(t)
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(noAvailableAccounts))
	}))
	defer server.Close()

	_, err := ImageEdit(context.Background(), ImageEditInput{
		Model: imageEditModelAt(server.URL), Inputs: singleInput(t), Prompt: "换姿势", Width: 1024, Height: 1024,
	})
	if err == nil {
		t.Fatalf("上游持续 503 必须失败")
	}
	if got := atomic.LoadInt32(&calls); got != int32(imageEditMaxAttempts) {
		t.Fatalf("期望尝试 %d 次，实际 %d 次", imageEditMaxAttempts, got)
	}
	message := err.Error()
	// 给用户看的是人话，给运维留的是原文与重试次数，两样都不能少。
	for _, want := range []string{"暂时不可用", "503", "已重试 2 次", "No available compatible accounts"} {
		if !strings.Contains(message, want) {
			t.Fatalf("错误信息缺少 %q: %s", want, message)
		}
	}
}

// 4xx 是请求本身有问题（模型名不存在、参数非法），重发只会把同样的错再挨一遍。
func TestImageEditDoesNotRetryClientError(t *testing.T) {
	shrinkRetryDelays(t)
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid model"}}`))
	}))
	defer server.Close()

	_, err := ImageEdit(context.Background(), ImageEditInput{
		Model: imageEditModelAt(server.URL), Inputs: singleInput(t), Prompt: "换姿势", Width: 1024, Height: 1024,
	})
	if err == nil {
		t.Fatalf("400 必须失败")
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("4xx 不该重试，实际请求 %d 次", got)
	}
	if !strings.Contains(err.Error(), "invalid model") {
		t.Fatalf("错误应带上游原文: %v", err)
	}
}

// 500 可能是上游出完图之后才炸的，重发等于让客户为同一张图多付一次上游费用。
func TestImageEditDoesNotRetryInternalServerError(t *testing.T) {
	shrinkRetryDelays(t)
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"boom"}}`))
	}))
	defer server.Close()

	if _, err := ImageEdit(context.Background(), ImageEditInput{
		Model: imageEditModelAt(server.URL), Inputs: singleInput(t), Prompt: "换姿势", Width: 1024, Height: 1024,
	}); err == nil {
		t.Fatalf("500 必须失败")
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("500 不该重试，实际请求 %d 次", got)
	}
}
