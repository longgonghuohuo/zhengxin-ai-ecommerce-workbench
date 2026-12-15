package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model"
	"gorm.io/datatypes"
)

func testPNG(t *testing.T, size int, shade uint8) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			im.Set(x, y, color.RGBA{shade, 100, 200, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func pipelineDB(t *testing.T) {
	t.Helper()
	db := testDB(t)
	if err := db.AutoMigrate(&mediaModel.MediaAsset{}, &mmModel.ModelProvider{}, &mmModel.Model{}, &mmModel.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	oldConfig, oldClient := global.GVA_CONFIG, global.GVA_ASYNQ_CLIENT
	global.GVA_CONFIG.System.OssType = "local"
	global.GVA_CONFIG.Local.StorePath = filepath.Join(t.TempDir(), "sku-media")
	global.GVA_CONFIG.Local.Path = "sku-media"
	global.GVA_ASYNQ_CLIENT = asynq.NewClient(asynq.RedisClientOpt{Addr: "127.0.0.1:1"})
	t.Cleanup(func() {
		if err := global.GVA_ASYNQ_CLIENT.Close(); err != nil {
			t.Error(err)
		}
		global.GVA_CONFIG = oldConfig
		global.GVA_ASYNQ_CLIENT = oldClient
	})
}
func seedImage(t *testing.T, content []byte, name string) uint {
	t.Helper()
	owner, org := uint(1), uint(10)
	dir := global.GVA_CONFIG.Local.StorePath
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
		t.Fatal(err)
	}
	sha := sha256.Sum256(content)
	cfg, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	asset := mediaModel.MediaAsset{OrgID: &org, OwnerID: owner, Name: name, OriginalFilename: name, MIMEType: "image/png", FileSize: int64(len(content)), Width: cfg.Width, Height: cfg.Height, StoragePath: name, StorageProvider: "local", ContentHash: hex.EncodeToString(sha[:]), AnalysisImage: name, ProcessingStatus: mediaModel.ProcessingStatusReady}
	if err := global.GVA_DB.Create(&asset).Error; err != nil {
		t.Fatal(err)
	}
	if err := grantAsset(context.Background(), asset.ID, owner, org); err != nil {
		t.Fatal(err)
	}
	return asset.ID
}
func seedModels(t *testing.T, url string) (uint, uint) {
	t.Helper()
	yes := true
	provider := mmModel.ModelProvider{Name: "SKU test provider", Type: "openai", BaseUrl: url, ApiKey: "test-only-key", Status: &yes}
	if err := global.GVA_DB.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	vision := mmModel.Model{Name: "sku-test-vision", ModelType: "llm", ProviderId: provider.ID, Status: &yes, Vision: &yes}
	img := mmModel.Model{Name: "sku-test-image", ModelType: "image", ProviderId: provider.ID, Status: &yes}
	for _, m := range []*mmModel.Model{&vision, &img} {
		if err := global.GVA_DB.Create(m).Error; err != nil {
			t.Fatal(err)
		}
	}
	return vision.ID, img.ID
}
func TestPipelinePassesEveryOriginalAndProducesOneResult(t *testing.T) {
	pipelineDB(t)
	inputs := [][]byte{testPNG(t, 16, 40), testPNG(t, 16, 60), testPNG(t, 16, 80)}
	output := testPNG(t, 1024, 100)
	ids := make([]uint, 0)
	for i, b := range inputs {
		ids = append(ids, seedImage(t, b, fmt.Sprintf("input-%d.png", i)))
	}
	outputID := seedImage(t, output, "output.png") // Exercise duplicate asset reuse without a Redis server.
	visionCalls, imageCalls := 0, 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/images/edits" {
			imageCalls++
			if err := r.ParseMultipartForm(2 << 20); err != nil {
				t.Error(err)
				return
			}
			defer func() {
				if err := r.MultipartForm.RemoveAll(); err != nil {
					t.Error(err)
				}
			}()
			files := r.MultipartForm.File["image[]"]
			if len(files) != 3 || r.FormValue("n") != "1" {
				t.Errorf("images=%d n=%s", len(files), r.FormValue("n"))
			}
			for i, f := range files {
				file, err := f.Open()
				if err != nil {
					t.Error(err)
					continue
				}
				raw, err := io.ReadAll(file)
				if err != nil {
					t.Error(err)
				}
				if err := file.Close(); err != nil {
					t.Error(err)
				}
				if !bytes.Equal(raw, inputs[i]) {
					t.Errorf("input %d modified or missing", i)
				}
			}
			if !strings.Contains(r.FormValue("prompt"), "禁止增加任何标题") {
				t.Error("no-text rule missing")
			}
			if err := json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]string{"b64_json": base64.StdEncoding.EncodeToString(output)}}}); err != nil {
				t.Error(err)
			}
			return
		}
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			w.WriteHeader(404)
			return
		}
		visionCalls++
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		expected := 3
		if visionCalls == 2 {
			expected = 4
		}
		if strings.Count(string(raw), "data:image/png;base64,") != expected {
			t.Errorf("vision %d lost images", visionCalls)
		}
		content := `{"summary":"三件组合","composition":"并列","background":"纯白","title":"三件组合","subtitle":"","observations":[{"position":1,"description":"A","unknown":[]},{"position":2,"description":"B","unknown":[]},{"position":3,"description":"C","unknown":[]}]}`
		if visionCalls == 2 {
			content = `{"summary":"容量无法确认","items":[{"key":"composition","status":"passed","detail":"三件可见"},{"key":"appearance","status":"passed","detail":"外观一致"},{"key":"text","status":"passed","detail":"未加标题"},{"key":"specification","status":"needs_review","detail":"无容量依据"}]}`
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"id": "test", "object": "chat.completion", "choices": []any{map[string]any{"index": 0, "finish_reason": "stop", "message": map[string]string{"role": "assistant", "content": content}}}}); err != nil {
			t.Error(err)
		}
	}))
	defer upstream.Close()
	visionID, imageID := seedModels(t, upstream.URL)
	task := seedTask(t, 1, 10, "pipeline-test")
	no := false
	in := model.Input{Components: []Component{{AssetID: ids[0]}, {AssetID: ids[1]}, {AssetID: ids[2]}}, IncludeText: &no}
	in, err := normalizeInput(in)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	task.Input = datatypes.JSON(raw)
	task.Status = "queued"
	task.VisionModelID = &visionID
	task.ImageModelID = &imageID
	if err := global.GVA_DB.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]uint{"id": task.ID})
	if err != nil {
		t.Fatal(err)
	}
	job := asynq.NewTask(TaskType, payload)
	if err := Service.Task.HandleTask(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	if err := Service.Task.HandleTask(context.Background(), job); err != nil {
		t.Fatal(err)
	} // Redelivery must not pay twice.
	got, err := Service.Task.GetTaskDetail(context.Background(), task.ID, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "succeeded" || got.ResultAssetID == nil || *got.ResultAssetID != outputID {
		t.Fatalf("pipeline did not persist image: status=%s asset=%v", got.Status, got.ResultAssetID)
	}
	if imageCalls != 1 || visionCalls != 2 {
		t.Fatalf("duplicate execution: image=%d vision=%d", imageCalls, visionCalls)
	}
	var check model.Check
	if err := json.Unmarshal(got.Check, &check); err != nil {
		t.Fatal(err)
	}
	if check.Status != "needs_review" {
		t.Fatal("uncertain specification incorrectly passed")
	}
	delivered, err := Service.Task.GetAsset(context.Background(), outputID, 1, 10)
	if err != nil || !bytes.Equal(delivered.Content, output) {
		t.Fatalf("download failed: %v", err)
	}
	if _, err := Service.Task.GetAsset(context.Background(), outputID, 2, 10); err == nil {
		t.Fatal("another user downloaded result")
	}
}

func TestSKUAcceptsPlatformGPTImage25ProviderAlias(t *testing.T) {
	pipelineDB(t)
	_, imageID := seedModels(t, "https://example.com/v1")
	if err := global.GVA_DB.Model(&mmModel.ModelProvider{}).Where("name = ?", "SKU test provider").Update("type", "google").Error; err != nil {
		t.Fatal(err)
	}
	if err := global.GVA_DB.Model(&mmModel.Model{}).Where("id = ?", imageID).Update("name", "gpt-image-2.5-sunburst").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := mm.ResolveImageModel(context.Background(), &imageID); err != nil {
		t.Fatalf("platform GPT Image 2.5 alias rejected: %v", err)
	}
	if err := global.GVA_DB.Model(&mmModel.Model{}).Where("id = ?", imageID).Update("name", "gemini-native-image").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := mm.ResolveImageModel(context.Background(), &imageID); err == nil {
		t.Fatal("native Google model must not use OpenAI edit protocol")
	}
}
