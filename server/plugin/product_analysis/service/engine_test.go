package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	modelManagerModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/gorm"
)

func TestAnalyzeMultipartSupportsFetchFormData(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node is required for the Fetch multipart interoperability test")
	}
	for _, filename := range []string{"market.txt", "市场资料.txt", `quote"name.txt`, `back\slash.txt`} {
		t.Run(filename, func(t *testing.T) {
			form := parsedMultipartForm(t, []byte("synthetic fixture"), `[]`)
			defer form.RemoveAll()
			form.File["targetFiles"][0].Filename = filename
			body, contentType, err := rebuildMultipart(form, "")
			if err != nil {
				t.Fatal(err)
			}
			input, err := json.Marshal(map[string]any{"body": body, "contentType": contentType, "filename": filename})
			if err != nil {
				t.Fatal(err)
			}
			command := exec.Command(node, "--input-type=module", "-e", `
import fs from 'node:fs';
const input = JSON.parse(fs.readFileSync(0, 'utf8'));
const form = await new Response(Buffer.from(input.body, 'base64'), {
  headers: { 'Content-Type': input.contentType },
}).formData();
if (form.get('targetFiles')?.name !== input.filename || await form.get('targetFiles').text() !== 'synthetic fixture') {
  throw new Error('uploaded file did not survive Fetch parsing');
}
`)
			command.Stdin = bytes.NewReader(input)
			if output, err := command.CombinedOutput(); err != nil {
				t.Fatalf("Fetch parser rejected rebuilt multipart: %v\n%s", err, output)
			}
		})
	}
}

func TestAnalyzeMultipartRejectsHeaderInjection(t *testing.T) {
	for _, test := range []struct{ field, filename string }{
		{"targetFiles\r\nX-Injected: yes", "safe.txt"},
		{"targetFiles", "unsafe\r\nX-Injected: yes.txt"},
	} {
		form := parsedMultipartForm(t, []byte("synthetic fixture"), `[]`)
		defer form.RemoveAll()
		files := form.File["targetFiles"]
		delete(form.File, "targetFiles")
		files[0].Filename = test.filename
		form.File[test.field] = files
		if _, _, err := rebuildMultipart(form, ""); err == nil {
			t.Fatalf("accepted a multipart header with a newline")
		}
	}
}

func TestNewEngineFromEnvUsesPinnedAnalysisModel(t *testing.T) {
	status := true
	db, err := gorm.Open(sqlite.Open("file:product-analysis-model-runtime?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&modelManagerModel.ModelProvider{},
		&modelManagerModel.Model{},
		&modelManagerModel.ModelDefault{},
	); err != nil {
		t.Fatalf("migrate model manager tables: %v", err)
	}
	providers := []modelManagerModel.ModelProvider{
		{GVA_MODEL: global.GVA_MODEL{ID: 101}, Name: "site-llm", Type: "openai", ApiKey: "site-llm-key", BaseUrl: "https://llm.example.com/v1", Status: &status},
		{GVA_MODEL: global.GVA_MODEL{ID: 102}, Name: "anthropic", Type: "anthropic", ApiKey: "claude-key", BaseUrl: "https://claude.example.com/v1", Status: &status},
	}
	if err := db.Create(&providers).Error; err != nil {
		t.Fatalf("seed providers: %v", err)
	}
	models := []modelManagerModel.Model{
		{GVA_MODEL: global.GVA_MODEL{ID: 201}, ProviderId: 101, Name: "gpt-site", ModelType: "llm", Status: &status},
		{GVA_MODEL: global.GVA_MODEL{ID: 202}, ProviderId: 102, Name: "claude-opus-4-7", ModelType: "llm", Vision: &status, Status: &status},
	}
	if err := db.Create(&models).Error; err != nil {
		t.Fatalf("seed models: %v", err)
	}
	defaults := []modelManagerModel.ModelDefault{
		{GVA_MODEL: global.GVA_MODEL{ID: 301}, Key: modelManagerModel.DefaultKeyLLM, ModelId: 201},
		{GVA_MODEL: global.GVA_MODEL{ID: 302}, Key: modelManagerModel.DefaultKeyVision, ModelId: 202},
	}
	if err := db.Create(&defaults).Error; err != nil {
		t.Fatalf("seed defaults: %v", err)
	}

	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wantHeaders := map[string]string{
			// 站点默认模型是 gpt-site，但本板块固定走 claude-opus-4-7（对话与看图共用）。
			"X-Nuwa-Model-Api-Key":        "claude-key",
			"X-Nuwa-Model-Base-Url":       "https://claude.example.com/v1",
			"X-Nuwa-Model-Name":           "claude-opus-4-7",
			"X-Nuwa-Model-Provider-Type":  "anthropic",
			"X-Nuwa-Vision-Api-Key":       "claude-key",
			"X-Nuwa-Vision-Base-Url":      "https://claude.example.com/v1",
			"X-Nuwa-Vision-Model-Name":    "claude-opus-4-7",
			"X-Nuwa-Vision-Provider-Type": "anthropic",
		}
		for name, want := range wantHeaders {
			if got := r.Header.Get(name); got != want {
				t.Errorf("header %s = %q, want %q", name, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"module":"market","result":"ok"}`)
	}))
	defer server.Close()
	t.Setenv("PRODUCT_ANALYSIS_ENGINE_URL", server.URL)
	t.Setenv("PRODUCT_ANALYSIS_ENGINE_TOKEN", "proxy-token")

	engine, err := NewEngineFromEnv()
	if err != nil {
		t.Fatalf("NewEngineFromEnv: %v", err)
	}
	form := parsedMultipartForm(t, []byte("market observation"), `[]`)
	defer form.RemoveAll()
	_, statusCode, err := engine.Analyze(context.Background(), form, "")
	if err != nil || statusCode != http.StatusOK {
		t.Fatalf("Analyze failed: status=%d err=%v", statusCode, err)
	}
}

func TestNewEngineRejectsUnsafeURLs(t *testing.T) {
	t.Parallel()
	for _, rawURL := range []string{
		"http://example.com",
		"ftp://example.com",
		"https://user:pass@example.com",
		"https://example.com?token=secret",
		"https://example.com/#fragment",
		"https://10.0.0.8",
		"https://169.254.169.254",
	} {
		if _, err := NewEngine(rawURL, "proxy-token", http.DefaultClient); err == nil {
			t.Fatalf("expected unsafe URL %q to be rejected", rawURL)
		}
	}

	if _, err := NewEngine("http://127.0.0.1:3000", "proxy-token", http.DefaultClient); err != nil {
		t.Fatalf("localhost HTTP must remain available for local development: %v", err)
	}
}

func TestBuildKnowledgeContextIsBoundedAndDeterministic(t *testing.T) {
	t.Parallel()
	hits := []KnowledgeHit{
		{KnowledgeBaseName: "品牌资料", Score: 0.91, Title: "定位", Content: strings.Repeat("甲", 8_000)},
		{KnowledgeBaseName: "问答库", Score: 0.88, Title: "适用人群", Content: strings.Repeat("乙", 8_000)},
	}

	contextText := BuildKnowledgeContext(hits)
	if len([]rune(contextText)) > MaxKnowledgeContextChars {
		t.Fatalf("context exceeds limit: %d", len([]rune(contextText)))
	}
	if !strings.Contains(contextText, "知识库：品牌资料") || !strings.Contains(contextText, "适用人群") {
		t.Fatalf("context lost auditable source labels: %s", contextText)
	}
	if strings.Contains(contextText, "Bearer") {
		t.Fatal("context must never contain transport credentials")
	}
}

func TestAnalyzeNeigongPreservesStrictPayloadAndUsesProtectedRoute(t *testing.T) {
	t.Parallel()
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get(proxyTokenHeader); got != "proxy-token" {
			t.Fatalf("unexpected proxy token: %q", got)
		}
		if r.URL.Path != "/api/nuwa/neigong/analyze" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode upstream body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"result":{"labels":[]}}`)
	}))
	defer server.Close()

	engine, err := NewEngine(server.URL, "proxy-token", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	result, status, err := engine.AnalyzeNeigong(
		context.Background(),
		json.RawMessage(`{"task":"review-taxonomy","requestId":"r1","productId":"self","input":{"rows":[]}}`),
	)
	if err != nil || status != http.StatusOK {
		t.Fatalf("AnalyzeNeigong failed: status=%d err=%v", status, err)
	}
	if len(result) == 0 || captured["task"] != "review-taxonomy" {
		t.Fatalf("strict task was not preserved: %#v", captured)
	}
	if _, exists := captured["knowledgeBaseIDs"]; exists {
		t.Fatal("authorization control fields must not be forwarded upstream")
	}
	if _, exists := captured["knowledgeContext"]; exists {
		t.Fatal("dynamic knowledge must never be injected into inner diagnosis")
	}
}

func TestEngineDoesNotFollowRedirectsOrLeakProxyToken(t *testing.T) {
	t.Parallel()
	attackerCalls := 0
	attacker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attackerCalls++
		if r.Header.Get(proxyTokenHeader) != "" {
			t.Fatal("proxy token leaked to redirect target")
		}
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer attacker.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, attacker.URL, http.StatusFound)
	}))
	defer origin.Close()
	engine, err := NewEngine(origin.URL, "proxy-token", origin.Client())
	if err != nil {
		t.Fatal(err)
	}
	form := parsedMultipartForm(t, []byte("small file"), `[]`)
	defer form.RemoveAll()
	_, status, err := engine.Analyze(context.Background(), form, "")
	if err == nil || attackerCalls != 0 {
		t.Fatalf("redirect was followed or accepted: status=%d err=%v attackerCalls=%d", status, err, attackerCalls)
	}
}

func TestAnalyzeMultipartStripsControlFieldsAndEnforcesUploadBudget(t *testing.T) {
	t.Parallel()
	var capturedKnowledge string
	var capturedIDs string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/nuwa/analyze" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if err := r.ParseMultipartForm(MaxAnalyzeRequestBytes); err != nil {
			t.Fatalf("parse upstream form: %v", err)
		}
		capturedKnowledge = r.FormValue("knowledgeContext")
		capturedIDs = r.FormValue("knowledgeBaseIDs")
		_, _ = io.WriteString(w, `{"module":"market","result":"ok"}`)
	}))
	defer server.Close()
	engine, err := NewEngine(server.URL, "proxy-token", server.Client())
	if err != nil {
		t.Fatal(err)
	}

	form := parsedMultipartForm(t, []byte("small file"), `[1,2]`)
	defer form.RemoveAll()
	_, status, err := engine.Analyze(context.Background(), form, "authorized fact")
	if err != nil || status != http.StatusOK {
		t.Fatalf("Analyze failed: status=%d err=%v", status, err)
	}
	if capturedKnowledge != "authorized fact" || capturedIDs != "" {
		t.Fatalf("control fields leaked or knowledge missing: knowledge=%q ids=%q", capturedKnowledge, capturedIDs)
	}

	previousBudget := uploadBudget
	uploadBudget = 1024
	t.Cleanup(func() { uploadBudget = previousBudget })
	oversized := parsedMultipartForm(t, bytes.Repeat([]byte("x"), 1025), `[1]`)
	defer oversized.RemoveAll()
	if _, _, err := engine.Analyze(context.Background(), oversized, ""); err == nil || !strings.Contains(err.Error(), "200MB") {
		t.Fatalf("expected upload budget error, got %v", err)
	}
}

func parsedMultipartForm(t *testing.T, fileBytes []byte, knowledgeIDs string) *multipart.Form {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("module", "market")
	_ = writer.WriteField("knowledgeBaseIDs", knowledgeIDs)
	part, err := writer.CreateFormFile("targetFiles", "market.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(fileBytes); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(MaxAnalyzeRequestBytes + int64(len(fileBytes))); err != nil {
		t.Fatal(err)
	}
	return request.MultipartForm
}
