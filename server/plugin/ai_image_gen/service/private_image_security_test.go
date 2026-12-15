package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	aiImageModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type privateImageTestGenerator struct{}

func (privateImageTestGenerator) GetModelName() string { return "private-image-test" }

func (privateImageTestGenerator) Generate(*external_api.ImageGenerateRequest) (*external_api.ImageGenerateResponse, error) {
	return &external_api.ImageGenerateResponse{Images: []string{"https://cdn.example.invalid/result.png"}}, nil
}

type privateImageCaptureGenerator struct {
	prompt string
	err    error
	calls  int
}

func (g *privateImageCaptureGenerator) GetModelName() string { return "private-image-capture" }

func (g *privateImageCaptureGenerator) Generate(req *external_api.ImageGenerateRequest) (*external_api.ImageGenerateResponse, error) {
	g.calls++
	g.prompt = req.Prompt
	if g.err != nil {
		return nil, g.err
	}
	return &external_api.ImageGenerateResponse{Images: []string{"https://cdn.example.invalid/result.png"}}, nil
}

func TestGenerateImageDoesNotReplayPaidProviderForProcessingTask(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&aiImageModel.AiImage{}); err != nil {
		t.Fatalf("migrate ai image: %v", err)
	}
	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() { global.GVA_DB, global.GVA_LOG = previousDB, previousLog })

	task := aiImageModel.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 99}, Model: "paid-model", Action: aiImageModel.ActionGenerate,
		AspectRatio: aiImageModel.AspectRatio1_1, Status: aiImageModel.StatusProcessing,
		BillingStatus: aiImageModel.BillingPending,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatalf("create task: %v", err)
	}
	generator := &privateImageCaptureGenerator{}
	if err := (&AiImageService{}).generateImage(&task, generator, &request.CreateAiImageRequest{
		Model: "paid-model", Action: aiImageModel.ActionGenerate, Prompt: "must not be replayed",
		AspectRatio: aiImageModel.AspectRatio1_1,
	}); err != nil {
		t.Fatalf("duplicate processing task returned error: %v", err)
	}
	if generator.calls != 0 {
		t.Fatalf("processing task replayed paid provider: calls=%d", generator.calls)
	}
}

func TestPrivateImageMetadataAndOperationalErrorsAreRedacted(t *testing.T) {
	prompt := "private launch copy"
	providerDetail := "provider rejected private launch copy with api-key=secret"
	task := &aiImageModel.AiImage{Prompt: prompt, PrivateContent: true}

	for name, value := range map[string]string{
		"success notification": imageNotificationContent(task, true, ""),
		"failure notification": imageNotificationContent(task, false, providerDetail),
		"billing remarks":      imageBillingRemarks(task),
		"stored error":         privateImageStoredError(task, providerDetail),
	} {
		if containsPrivateImageRawText(value, prompt, providerDetail, "api-key=secret") {
			t.Fatalf("%s leaked private content: %q", name, value)
		}
	}

	raw := fmt.Errorf("%s", providerDetail)
	redacted := privateImageOperationalError(task, raw)
	if !isPrivateImageOperationalError(redacted) || !errors.Is(redacted, raw) {
		t.Fatalf("private operational error lost type or cause: %v", redacted)
	}
	if containsPrivateImageRawText(redacted.Error(), providerDetail, prompt, "api-key=secret") {
		t.Fatalf("private operational error leaked raw detail: %q", redacted.Error())
	}
}

func TestRegularImageMetadataKeepsExistingBehavior(t *testing.T) {
	prompt := "regular prompt"
	providerDetail := "regular provider detail"
	task := &aiImageModel.AiImage{Prompt: prompt}

	if got := imageNotificationContent(task, true, ""); got != prompt {
		t.Fatalf("success notification=%q want %q", got, prompt)
	}
	if got := imageNotificationContent(task, false, providerDetail); got != providerDetail {
		t.Fatalf("failure notification=%q want %q", got, providerDetail)
	}
	if got := imageBillingRemarks(task); got != prompt {
		t.Fatalf("billing remarks=%q want %q", got, prompt)
	}
	if got := privateImageStoredError(task, providerDetail); got != providerDetail {
		t.Fatalf("stored error=%q want %q", got, providerDetail)
	}
}

func TestClientControlledBizRefCannotEnablePrivateMode(t *testing.T) {
	spoofed := &request.CreateAiImageRequest{
		Prompt: "must remain auditable",
		BizRef: "privatetask:spoofed:1",
	}
	if isPrivateImageRequest(spoofed) {
		t.Fatal("client-controlled bizRef enabled private mode")
	}

	trusted := *spoofed
	trusted.PrivateContent = true
	if !isPrivateImageRequest(&trusted) {
		t.Fatal("trusted server-only flag did not enable private mode")
	}

	var bound request.CreateAiImageRequest
	if err := json.Unmarshal([]byte(`{"bizRef":"privatetask:spoofed:2","privateContent":true}`), &bound); err != nil {
		t.Fatalf("bind client request: %v", err)
	}
	if bound.PrivateContent || isPrivateImageRequest(&bound) {
		t.Fatal("client JSON enabled the server-only private capability")
	}
}

func TestPrivateImageGeneratorReceivesPromptWithoutPersistingProviderError(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&aiImageModel.AiImage{}); err != nil {
		t.Fatalf("migrate ai image: %v", err)
	}
	if err := db.Callback().Create().Before("gorm:create").Register("private-image-capture-test-id", func(tx *gorm.DB) {
		if row, ok := tx.Statement.Dest.(*aiImageModel.AiImage); ok && row.ID == 0 {
			row.ID = 1
		}
	}); err != nil {
		t.Fatalf("register sqlite id callback: %v", err)
	}

	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = previousDB, previousLog
	})

	task := aiImageModel.AiImage{
		Model:          "private-image-capture",
		Action:         aiImageModel.ActionGenerate,
		Prompt:         "",
		AspectRatio:    aiImageModel.AspectRatio1_1,
		Status:         aiImageModel.StatusPending,
		BillingStatus:  aiImageModel.BillingPending,
		PrivateContent: true,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatalf("create private task: %v", err)
	}

	secretPrompt := "confidential visual direction"
	providerDetail := "provider echoed confidential visual direction and credential=hidden"
	generator := &privateImageCaptureGenerator{err: errors.New(providerDetail)}
	err = (&AiImageService{billingGateway: &fakeImageBillingGateway{points: 9}}).generateImage(&task, generator, &request.CreateAiImageRequest{
		Prompt:      secretPrompt,
		Action:      aiImageModel.ActionGenerate,
		AspectRatio: aiImageModel.AspectRatio1_1,
	})
	if err == nil {
		t.Fatal("generateImage error=nil, want provider failure")
	}
	if !strings.Contains(generator.prompt, secretPrompt) {
		t.Fatalf("generator prompt=%q missing private prompt", generator.prompt)
	}

	var stored aiImageModel.AiImage
	if err := db.First(&stored).Error; err != nil {
		t.Fatalf("reload private task: %v", err)
	}
	if containsPrivateImageRawText(stored.Prompt, secretPrompt, providerDetail) {
		t.Fatalf("stored prompt leaked private content: %q", stored.Prompt)
	}
	if containsPrivateImageRawText(stored.ErrorMessage, secretPrompt, providerDetail, "credential=hidden") {
		t.Fatalf("stored error leaked private content: %q", stored.ErrorMessage)
	}
}

func TestPrivateImageTaskDoesNotPersistOrReturnPrompt(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&aiImageModel.AiImage{}); err != nil {
		t.Fatalf("migrate ai image: %v", err)
	}
	if err := db.Callback().Create().Before("gorm:create").Register("private-image-test-id", func(tx *gorm.DB) {
		if row, ok := tx.Statement.Dest.(*aiImageModel.AiImage); ok && row.ID == 0 {
			row.ID = 1
		}
	}); err != nil {
		t.Fatalf("register sqlite id callback: %v", err)
	}

	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = previousDB, previousLog
	})

	factory := external_api.NewImageGeneratorFactory()
	factory.Register(privateImageTestGenerator{})
	svc := AiImageService{generatorFactory: factory}
	secretPrompt := "confidential customer launch plan and unreleased product claim"
	secretSource := "https://example.com/confidential-unreleased-product.png"
	created, err := svc.CreateAiImage(&request.CreateAiImageRequest{
		Model:          "private-image-test",
		Action:         aiImageModel.ActionGenerate,
		Prompt:         secretPrompt,
		ImageUrls:      []string{secretSource},
		AspectRatio:    aiImageModel.AspectRatio1_1,
		BizRef:         "privatetask:018f173e-7fd4-7ca0-9aa3-6c245eb80411:1",
		PrivateContent: true,
	}, 1, 0)
	if err != nil {
		t.Fatalf("create private image task: %v", err)
	}
	if strings.Contains(created.Prompt, secretPrompt) {
		t.Fatalf("private image response returned the customer prompt: %q", created.Prompt)
	}
	if len(created.SourceImageList) != 0 {
		t.Fatalf("private image response returned customer source images: %v", created.SourceImageList)
	}

	deadline := time.Now().Add(2 * time.Second)
	var stored aiImageModel.AiImage
	for {
		if err := db.Where("biz_ref = ?", "privatetask:018f173e-7fd4-7ca0-9aa3-6c245eb80411:1").First(&stored).Error; err != nil {
			t.Fatalf("load private image task: %v", err)
		}
		if stored.Status == aiImageModel.StatusFailed || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	if strings.Contains(stored.Prompt, secretPrompt) {
		t.Fatalf("private image task persisted the customer prompt: %q", stored.Prompt)
	}
	if strings.Contains(stored.SourceImages, secretSource) || stored.SourceImages != "[]" {
		t.Fatalf("private image task persisted customer source images: %q", stored.SourceImages)
	}
}
