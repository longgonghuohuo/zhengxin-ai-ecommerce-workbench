package service

import (
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	videoModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	reqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
)

type successfulH3VideoGenerator struct {
	calls int
}

func (g *successfulH3VideoGenerator) GetModelName() string { return "MiniMax-H3" }

func (g *successfulH3VideoGenerator) Generate(*external_api.VideoGenerateRequest) (*external_api.VideoGenerateResponse, error) {
	g.calls++
	return &external_api.VideoGenerateResponse{
		TaskID:      "provider-task-1",
		Videos:      []string{"https://example.com/video.mp4"},
		DurationSec: 5,
	}, nil
}

func TestNormalizeVideoRequestForMetasoH3UsesBillableDuration(t *testing.T) {
	t.Parallel()

	generator := external_api.NewMetasoH3VideoGenerator(external_api.MetasoH3VideoConfig{
		Host: "https://metaso.cn/api/minimax",
		Key:  "test-key",
	}, "MiniMax-H3", nil)

	tests := []struct {
		name       string
		duration   int
		resolution string
		want       int
	}{
		{name: "omitted defaults to five", duration: 0, resolution: "", want: 5},
		{name: "too short clamps to four", duration: 1, resolution: "768p", want: 4},
		{name: "too long clamps to fifteen", duration: 300, resolution: "2k", want: 15},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			req := &reqModel.CreateAiVideoRequest{Model: "MiniMax-H3", DurationSec: test.duration, Resolution: test.resolution}
			if err := normalizeVideoRequestForGenerator(req, generator); err != nil {
				t.Fatalf("normalizeVideoRequestForGenerator() error = %v", err)
			}
			if req.DurationSec != test.want {
				t.Fatalf("duration = %d, want %d", req.DurationSec, test.want)
			}
			if req.Resolution != "768P" && req.Resolution != "2K" {
				t.Fatalf("resolution = %q", req.Resolution)
			}
		})
	}
}

func TestRunVideoGenerationUsesCompanyBalanceAndChargesCompany(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&videoModel.AiVideo{},
		&orgModel.Organizational{},
		&orgModel.PointTransaction{},
		&mmModel.ModelProvider{},
		&mmModel.Model{},
	); err != nil {
		t.Fatalf("migrate billing fixtures: %v", err)
	}
	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })

	companyType, departmentType, status := 1, 2, 1
	companyName, departmentName := "funded company", "video team"
	company := orgModel.Organizational{Name: &companyName, Type: &companyType, Status: &status, PointsBalance: 1000}
	company.ID = 1
	department := orgModel.Organizational{Name: &departmentName, Type: &departmentType, Status: &status, ParentID: company.ID}
	department.ID = 2
	if err := db.Create(&company).Error; err != nil {
		t.Fatalf("create company: %v", err)
	}
	if err := db.Create(&department).Error; err != nil {
		t.Fatalf("create department: %v", err)
	}

	enabled := true
	provider := mmModel.ModelProvider{Name: "metaso", Type: "custom", Status: &enabled, BillingMultiplier: 1}
	provider.ID = 1
	if err := db.Create(&provider).Error; err != nil {
		t.Fatalf("create provider: %v", err)
	}
	mediaModel := mmModel.Model{ProviderId: provider.ID, Name: "MiniMax-H3", ModelType: "video", Status: &enabled, SecondPrice: 0.2}
	if err := db.Create(&mediaModel).Error; err != nil {
		t.Fatalf("create model: %v", err)
	}

	video := videoModel.AiVideo{
		Model:       "MiniMax-H3",
		Action:      "generate",
		Prompt:      "a dog",
		DurationSec: 5,
		Resolution:  "768P",
		Status:      videoModel.StatusPending,
		OrgID:       &department.ID,
	}
	if err := db.Create(&video).Error; err != nil {
		t.Fatalf("create video: %v", err)
	}

	generator := &successfulH3VideoGenerator{}
	factory := external_api.NewVideoGeneratorFactory()
	factory.Register(generator)
	service := AiVideoService{videoFactory: factory}
	req := reqModel.CreateAiVideoRequest{Model: "MiniMax-H3", Action: "generate", Prompt: "a dog", DurationSec: 5, Resolution: "768P"}
	if err := service.runVideoGeneration(video.ID, req); err != nil {
		t.Fatalf("funded company was rejected: %v", err)
	}
	if generator.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", generator.calls)
	}

	if err := db.First(&company, company.ID).Error; err != nil {
		t.Fatalf("reload company: %v", err)
	}
	if company.PointsBalance != 900 {
		t.Fatalf("company balance = %d, want 900", company.PointsBalance)
	}
	if err := db.First(&department, department.ID).Error; err != nil {
		t.Fatalf("reload department: %v", err)
	}
	if department.PointsBalance != 0 {
		t.Fatalf("department balance = %d, want 0", department.PointsBalance)
	}
}
