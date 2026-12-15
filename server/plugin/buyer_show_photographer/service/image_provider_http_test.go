package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

// pngBytes 是一段最小的合法 PNG 头，足以让 http.DetectContentType 判成 image/png。
func pngBytes() []byte {
	return []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52}
}

func testImageModel(baseURL string) mmModel.Model {
	m := mmModel.Model{Name: "gpt-image-2.5-sunburst", ModelType: mmModel.DefaultKeyImage}
	m.Provider.Type = "openai"
	m.Provider.BaseUrl = baseURL
	m.Provider.ApiKey = "test-key"
	return m
}

func testInputs(count int) []imageInput {
	inputs := make([]imageInput, 0, count)
	for index := 0; index < count; index++ {
		inputs = append(inputs, imageInput{
			Content:  []byte(fmt.Sprintf("product-%d", index+1)),
			MIMEType: "image/png",
			Filename: fmt.Sprintf("product-%d.png", index+1),
		})
	}
	return inputs
}

// TestGenerateImageEditRoundTrip 走一次真实 HTTP 往返，覆盖此前只在函数级验证过的
// 「拼 multipart -> 打 /images/edits -> 解 b64_json」整条链路。
func TestGenerateImageEditRoundTrip(t *testing.T) {
	var (
		gotPath       string
		gotAuth       string
		gotImageParts int
		gotFields     = map[string]string{}
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")

		_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Errorf("解析 Content-Type 失败: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		reader := multipart.NewReader(r.Body, params["boundary"])
		for {
			part, partErr := reader.NextPart()
			if partErr == io.EOF {
				break
			}
			if partErr != nil {
				t.Errorf("读取 multipart 分段失败: %v", partErr)
				break
			}
			content, readErr := io.ReadAll(part)
			if readErr != nil {
				t.Errorf("读取分段内容失败: %v", readErr)
				break
			}
			if part.FormName() == "image[]" {
				gotImageParts++
				continue
			}
			gotFields[part.FormName()] = string(content)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(pngBytes())}},
		})
	}))
	defer server.Close()

	content, mimeType, err := generateImageEdit(context.Background(), testImageModel(server.URL), testInputs(3), "生成买家秀")
	if err != nil {
		t.Fatalf("generateImageEdit() 返回错误: %v", err)
	}
	if !bytes.Equal(content, pngBytes()) || mimeType != "image/png" {
		t.Fatalf("返回内容不符: len=%d mime=%q", len(content), mimeType)
	}
	if gotPath != "/images/edits" {
		t.Fatalf("请求路径 = %q, want /images/edits", gotPath)
	}
	if gotAuth != "Bearer test-key" {
		t.Fatalf("Authorization = %q, want Bearer test-key", gotAuth)
	}
	if gotImageParts != 3 {
		t.Fatalf("上送图片数 = %d, want 3", gotImageParts)
	}
	if gotFields["model"] != "gpt-image-2.5-sunburst" || gotFields["prompt"] != "生成买家秀" || gotFields["n"] != "1" {
		t.Fatalf("请求字段不符: %#v", gotFields)
	}
	if want := fmt.Sprintf("%dx%d", model.OutputWidth, model.OutputHeight); gotFields["size"] != want {
		t.Fatalf("size = %q, want %q", gotFields["size"], want)
	}
}

func TestGenerateImageEditSurfacesProviderFailures(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantErrHas string
	}{
		{
			name: "http 500 带回响应体便于定位", status: http.StatusInternalServerError,
			body: `{"detail":"upstream exploded"}`, wantErrHas: "upstream exploded",
		},
		{
			name: "业务错误字段", status: http.StatusOK,
			body: `{"error":{"message":"insufficient quota"}}`, wantErrHas: "insufficient quota",
		},
		{
			name: "只给远程 URL 不接受", status: http.StatusOK,
			body: `{"data":[{"url":"https://example.com/a.png"}]}`, wantErrHas: "b64_json",
		},
		{
			name: "空 data", status: http.StatusOK,
			body: `{"data":[]}`, wantErrHas: "b64_json",
		},
		{
			name: "非 JSON 响应", status: http.StatusOK,
			body: `<html>gateway</html>`, wantErrHas: "解析图片模型响应失败",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			_, _, err := generateImageEdit(context.Background(), testImageModel(server.URL), testInputs(1), "生成买家秀")
			if err == nil {
				t.Fatalf("generateImageEdit() 应当报错")
			}
			if !strings.Contains(err.Error(), tt.wantErrHas) {
				t.Fatalf("错误信息 = %q，应包含 %q", err.Error(), tt.wantErrHas)
			}
		})
	}
}

// TestValidateImageEditModelGuards 覆盖用户在后台最容易踩到的几种未配置状态。
// 这些分支决定 getConfig 是否把提交按钮禁掉，且必须早于任何模型调用。
func TestValidateImageEditModelGuards(t *testing.T) {
	build := func(mutate func(*mmModel.Model)) mmModel.Model {
		m := testImageModel("https://example.com/v1")
		mutate(&m)
		return m
	}
	tests := []struct {
		name       string
		imageModel mmModel.Model
		wantErrHas string
	}{
		{name: "合法配置", imageModel: build(func(*mmModel.Model) {})},
		{name: "模型名为空", imageModel: build(func(m *mmModel.Model) { m.Name = " " }), wantErrHas: "名称为空"},
		{name: "模型类型不是 image", imageModel: build(func(m *mmModel.Model) { m.ModelType = "llm" }), wantErrHas: "必须为 image"},
		{name: "供应商不支持", imageModel: build(func(m *mmModel.Model) { m.Provider.Type = "anthropic" }), wantErrHas: "不支持图片编辑协议"},
		{name: "缺 BaseURL", imageModel: build(func(m *mmModel.Model) { m.Provider.BaseUrl = "" }), wantErrHas: "BaseURL 或 API Key 未配置"},
		{name: "缺 API Key", imageModel: build(func(m *mmModel.Model) { m.Provider.ApiKey = "" }), wantErrHas: "BaseURL 或 API Key 未配置"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateImageEditModel(tt.imageModel)
			if tt.wantErrHas == "" {
				if err != nil {
					t.Fatalf("validateImageEditModel() 意外报错: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateImageEditModel() 应当报错")
			}
			if !strings.Contains(err.Error(), tt.wantErrHas) {
				t.Fatalf("错误信息 = %q，应包含 %q", err.Error(), tt.wantErrHas)
			}
		})
	}
}
