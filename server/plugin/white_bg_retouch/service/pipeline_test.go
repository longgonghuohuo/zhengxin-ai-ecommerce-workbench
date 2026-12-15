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
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/white_bg_retouch/model"
	"gorm.io/datatypes"
)

// canvas 画一张 size×size 的图：背景色 bg，中间放一个 productRatio 比例的深色方块。
func canvas(t *testing.T, size int, bg uint8, productRatio float64) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, size, size))
	half := int(float64(size) * productRatio / 2)
	c := size / 2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if x >= c-half && x < c+half && y >= c-half && y < c+half {
				im.Set(x, y, color.RGBA{40, 60, 90, 255})
			} else {
				im.Set(x, y, color.RGBA{bg, bg, bg, 255})
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestWhiteBorderRatioDistinguishesWhiteGreyAndEdgeTouching(t *testing.T) {
	decode := func(raw []byte) image.Image {
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	if r := whiteBorderRatio(decode(canvas(t, 200, 255, 0.6))); r < whiteMinRatio {
		t.Fatalf("pure white border scored %.3f", r)
	}
	if r := whiteBorderRatio(decode(canvas(t, 200, 235, 0.6))); r >= whiteMinRatio {
		t.Fatalf("grey border scored %.3f, must fail", r)
	}
	if r := whiteBorderRatio(decode(canvas(t, 200, 255, 1.0))); r >= whiteMinRatio {
		t.Fatalf("product touching every edge scored %.3f, must fail", r)
	}
	if r := whiteBorderRatio(decode(canvas(t, 200, 255, 0.98))); r >= whiteMinRatio {
		t.Fatalf("product bleeding into the 3%% band scored %.3f, must fail", r)
	}
}

func pipelineDB(t *testing.T) {
	t.Helper()
	testDB(t)
	if err := global.GVA_DB.AutoMigrate(&mmModel.ModelProvider{}, &mmModel.Model{}, &mmModel.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	oldConfig, oldClient := global.GVA_CONFIG, global.GVA_ASYNQ_CLIENT
	global.GVA_CONFIG.System.OssType = "local"
	global.GVA_CONFIG.Local.StorePath = filepath.Join(t.TempDir(), "white-bg-media")
	global.GVA_CONFIG.Local.Path = "white-bg-media"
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
	provider := mmModel.ModelProvider{Name: "white-bg test provider", Type: "openai", BaseUrl: url, ApiKey: "test-only-key", Status: &yes}
	if err := global.GVA_DB.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	vision := mmModel.Model{Name: "white-bg-test-vision", ModelType: "llm", ProviderId: provider.ID, Status: &yes, Vision: &yes}
	img := mmModel.Model{Name: "white-bg-test-image", ModelType: "image", ProviderId: provider.ID, Status: &yes}
	for _, m := range []*mmModel.Model{&vision, &img} {
		if err := global.GVA_DB.Create(m).Error; err != nil {
			t.Fatal(err)
		}
	}
	return vision.ID, img.ID
}

// runPipeline 用假网关跑完整管线，返回最终任务；output 决定 background 判定结果。
func runPipeline(t *testing.T, output []byte) (model.Task, int, int) {
	t.Helper()
	pipelineDB(t)
	inputs := [][]byte{canvas(t, 16, 120, 0.5), canvas(t, 16, 130, 0.5)}
	ids := make([]uint, 0)
	for i, b := range inputs {
		ids = append(ids, seedImage(t, b, fmt.Sprintf("input-%d.png", i)))
	}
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
			if files := r.MultipartForm.File["image[]"]; len(files) != 2 {
				t.Errorf("reference images=%d want 2", len(files))
			}
			prompt := r.FormValue("prompt")
			for _, want := range []string{"#FFFFFF", "正面品牌 Logo", "美妆产品的精修照片", "指纹"} {
				if !strings.Contains(prompt, want) {
					t.Errorf("prompt lost %q", want)
				}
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
		expected := 2
		if visionCalls == 2 {
			expected = 3
		}
		if strings.Count(string(raw), "data:image/png;base64,") != expected {
			t.Errorf("vision call %d lost images", visionCalls)
		}
		content := `{"category":"jewelry","product":"白色瓶身洁面乳","angle":"正面平视","mustKeep":["正面品牌 Logo"],"defects":["瓶身指纹"],"unknown":[]}`
		if visionCalls == 2 {
			content = `{"summary":"外观一致","items":[{"key":"fidelity","status":"passed","detail":"造型颜色一致"},{"key":"cleanliness","status":"passed","detail":"指纹已清除"},{"key":"text","status":"passed","detail":"Logo 清晰"}]}`
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"id": "test", "object": "chat.completion", "choices": []any{map[string]any{"index": 0, "finish_reason": "stop", "message": map[string]string{"role": "assistant", "content": content}}}}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(upstream.Close)
	visionID, imageID := seedModels(t, upstream.URL)
	task := seedTask(t, 1, 10, "pipeline-test")
	in, err := normalizeInput(model.Input{AssetIDs: ids, Category: "beauty"}) // 用户指定美妆，模型猜珠宝必须被覆盖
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
	for i := 0; i < 2; i++ { // 重投不能二次付费
		if err := Service.Task.HandleTask(context.Background(), job); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Service.Task.GetTaskDetail(context.Background(), task.ID, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	return *got, visionCalls, imageCalls
}

func TestPipelineProducesWhiteResultAndPassesBackgroundCheck(t *testing.T) {
	output := canvas(t, 1024, 255, 0.6)
	got, visionCalls, imageCalls := runPipeline(t, output)
	if got.Status != "succeeded" || got.ResultAssetID == nil {
		t.Fatalf("pipeline did not persist image: status=%s err=%s", got.Status, got.ErrorMessage)
	}
	if imageCalls != 1 || visionCalls != 2 {
		t.Fatalf("duplicate execution: image=%d vision=%d", imageCalls, visionCalls)
	}
	var analysis model.Analysis
	if err := json.Unmarshal(got.Analysis, &analysis); err != nil || analysis.Category != "beauty" {
		t.Fatalf("user category not enforced: %+v %v", analysis, err)
	}
	var check model.Check
	if err := json.Unmarshal(got.Check, &check); err != nil {
		t.Fatal(err)
	}
	if check.Status != "passed" || len(check.Items) != 4 || check.Items[0].Key != backgroundCheck || check.Items[0].Status != "passed" {
		t.Fatalf("white output must pass all four checks: %+v", check)
	}
	delivered, err := Service.Task.GetAsset(context.Background(), *got.ResultAssetID, 1, 10)
	if err != nil || !bytes.Equal(delivered.Content, output) {
		t.Fatalf("download failed: %v", err)
	}
	if _, err := Service.Task.GetAsset(context.Background(), *got.ResultAssetID, 2, 10); err == nil {
		t.Fatal("another user downloaded result")
	}
}

func TestPipelineFlagsGreyBackgroundEvenWhenVisionPasses(t *testing.T) {
	got, _, _ := runPipeline(t, canvas(t, 1024, 240, 0.6))
	if got.Status != "succeeded" || got.ResultAssetID == nil {
		t.Fatalf("grey result must still be kept for the user: status=%s err=%s", got.Status, got.ErrorMessage)
	}
	var check model.Check
	if err := json.Unmarshal(got.Check, &check); err != nil {
		t.Fatal(err)
	}
	if check.Status != "failed" || check.Items[0].Key != backgroundCheck || check.Items[0].Status != "failed" {
		t.Fatalf("programmatic background check must override vision verdict: %+v", check)
	}
}
