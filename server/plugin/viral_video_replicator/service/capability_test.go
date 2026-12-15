package service

import (
	"context"
	"reflect"
	"sort"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	aiConfig "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	aiService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestGetConfigExposesEveryRegisteredReplicationDriver(t *testing.T) {
	previousDB := global.GVA_DB
	previousLogger := global.GVA_LOG
	db, err := gorm.Open(sqlite.Open("file:viral-video-capabilities?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	t.Cleanup(func() {
		aiService.InitializeGeneratorFactory()
		global.GVA_DB = previousDB
		global.GVA_LOG = previousLogger
	})
	if err := db.AutoMigrate(&mmModel.ModelProvider{}, &mmModel.Model{}); err != nil {
		t.Fatal(err)
	}

	enabled := true
	providers := []mmModel.ModelProvider{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "Ark test", Type: "volcengine", BaseUrl: "https://ark.example.com", ApiKey: "test", Status: &enabled},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "KIE test", Type: "kie", BaseUrl: "https://kie.example.com", ApiKey: "test", Status: &enabled},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, Name: "xAI test", Type: "grok", BaseUrl: "https://xai.example.com", ApiKey: "test", Status: &enabled},
		{GVA_MODEL: global.GVA_MODEL{ID: 4}, Name: "NewAPI test", Type: "newapi", BaseUrl: "https://newapi.example.com", ApiKey: "test", Status: &enabled},
	}
	for index := range providers {
		if err := db.Create(&providers[index]).Error; err != nil {
			t.Fatal(err)
		}
	}
	models := []mmModel.Model{
		{GVA_MODEL: global.GVA_MODEL{ID: 11}, ProviderId: providers[0].ID, Name: "doubao-seedance-2-0-260128", ModelType: "video", Status: &enabled},
		{GVA_MODEL: global.GVA_MODEL{ID: 12}, ProviderId: providers[0].ID, Name: "doubao-seedance-1-0-pro-250528", ModelType: "video", Status: &enabled},
		{GVA_MODEL: global.GVA_MODEL{ID: 13}, ProviderId: providers[1].ID, Name: "veo3_fast", ModelType: "video", Status: &enabled},
		{GVA_MODEL: global.GVA_MODEL{ID: 14}, ProviderId: providers[1].ID, Name: "sora-2", ModelType: "video", Status: &enabled},
		{GVA_MODEL: global.GVA_MODEL{ID: 15}, ProviderId: providers[2].ID, Name: "grok-imagine-video", ModelType: "video", Status: &enabled},
		{GVA_MODEL: global.GVA_MODEL{ID: 16}, ProviderId: providers[3].ID, Name: "gateway-video-model", ModelType: "video", Status: &enabled},
	}
	for index := range models {
		if err := db.Create(&models[index]).Error; err != nil {
			t.Fatal(err)
		}
	}

	aiService.InitializeGeneratorFactory()
	aiService.ServiceGroupApp.MediaDriverService.RegisterEnabledVideoModels()
	registered := aiService.ServiceGroupApp.AiVideoService.ListVideoModels()
	if len(registered) == 0 {
		var rows []mmModel.Model
		if err := db.Preload("Provider").Find(&rows).Error; err != nil {
			t.Fatal(err)
		}
		t.Fatalf("test setup registered no video generators; model rows=%#v", rows)
	}
	config, err := (&TaskService{}).GetConfig(context.Background(), Actor{UserID: 1, SourceOrgID: 1, CompanyID: 1})
	if err != nil {
		t.Fatal(err)
	}

	got := append([]string(nil), config.Models...)
	sort.Strings(got)
	want := []string{
		"doubao-seedance-1-0-pro-250528",
		"doubao-seedance-2-0-260128",
		"gateway-video-model",
		"grok-imagine-video",
		"sora-2",
		"veo3_fast",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetConfig().Models = %v, want every registered video driver %v", got, want)
	}
}

func TestDescribeVideoModelBuildsCapabilityAwareRoutes(t *testing.T) {
	tests := []struct {
		name                 string
		generator            external_api.VideoGenerator
		wantMode             string
		wantFidelity         string
		wantNativeVideo      bool
		wantMaxDuration      int
		wantResolutionOption string
	}{
		{
			name:      "doubao-seedance-2-0-260128",
			generator: external_api.NewSeedanceVideoGenerator(aiConfig.Config{}, "doubao-seedance-2-0-260128", nil),
			wantMode:  model.GenerationModeReferenceVideo, wantFidelity: "high", wantNativeVideo: true,
			wantMaxDuration: 15, wantResolutionOption: "4K",
		},
		{
			name:      "doubao-seedance-1-0-pro-250528",
			generator: external_api.NewSeedanceVideoGenerator(aiConfig.Config{}, "doubao-seedance-1-0-pro-250528", nil),
			wantMode:  model.GenerationModeKeyframe, wantFidelity: "medium", wantMaxDuration: 10,
			wantResolutionOption: "auto",
		},
		{
			name:      "gateway-video-model",
			generator: external_api.NewNewApiVideoGenerator(external_api.NewApiVideoConfig{}, "gateway-video-model", "", nil),
			wantMode:  model.GenerationModeReferenceVideo, wantFidelity: "high", wantNativeVideo: true,
			wantMaxDuration: 12, wantResolutionOption: "auto",
		},
		{
			name:      "sora-2",
			generator: external_api.NewKieStoryboardVideoGenerator(external_api.KieVideoConfig{}, "sora-2", "", nil),
			wantMode:  model.GenerationModeStoryboard, wantFidelity: "medium", wantMaxDuration: 15,
			wantResolutionOption: "auto",
		},
		{
			name:      "veo3_fast",
			generator: external_api.NewKieVeoVideoGenerator(external_api.KieVideoConfig{}, "veo3_fast", "", nil),
			wantMode:  model.GenerationModeStoryboard, wantFidelity: "medium", wantMaxDuration: 8,
			wantResolutionOption: "auto",
		},
		{
			name:      "grok-imagine-video",
			generator: external_api.NewXaiVideoGenerator(external_api.XaiVideoConfig{}, "grok-imagine-video", "", nil),
			wantMode:  model.GenerationModeKeyframe, wantFidelity: "limited", wantMaxDuration: 15,
			wantResolutionOption: "auto",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			capability, ok := describeVideoModel(test.name, test.generator)
			if !ok {
				t.Fatalf("describeVideoModel(%q) reported unsupported", test.name)
			}
			if capability.Mode != test.wantMode || capability.Fidelity != test.wantFidelity || capability.NativeReferenceVideo != test.wantNativeVideo {
				t.Fatalf("unexpected route for %s: %#v", test.name, capability)
			}
			if capability.MaxDuration != test.wantMaxDuration || !containsString(capability.AllowedResolutions, test.wantResolutionOption) {
				t.Fatalf("unexpected limits for %s: %#v", test.name, capability)
			}
		})
	}
}

func TestBuildChildVideoRequestUsesTheDeclaredInputMode(t *testing.T) {
	task := &model.Task{
		SourceVideoURL: "https://cdn.example.com/source.mp4",
		SourceWidth:    720, SourceHeight: 1280, Model: "test", Resolution: "auto", TargetDuration: 8,
	}
	refs := []string{"https://cdn.example.com/target-a.png", "https://cdn.example.com/target-b.png"}
	frames := []string{
		"https://cdn.example.com/frame-1.jpg", "https://cdn.example.com/frame-2.jpg",
		"https://cdn.example.com/frame-3.jpg", "https://cdn.example.com/frame-4.jpg",
	}

	native := buildChildVideoRequest(task, "prompt", refs, frames, model.ModelCapability{
		Mode: model.GenerationModeReferenceVideo, MaxReferenceImages: 1,
	})
	if !reflect.DeepEqual(native.ReferenceImageUrls, refs[:1]) || !reflect.DeepEqual(native.ReferenceVideoUrls, []string{task.SourceVideoURL}) {
		t.Fatalf("native reference-video request lost its media roles: %#v", native)
	}

	storyboard := buildChildVideoRequest(task, "prompt", refs, frames, model.ModelCapability{
		Mode: model.GenerationModeStoryboard, MaxStoryboardFrames: 3,
	})
	wantStoryboard := []string{refs[0], frames[0], frames[len(frames)-1]}
	if !reflect.DeepEqual(storyboard.ImageUrls, wantStoryboard) || len(storyboard.ReferenceVideoUrls) != 0 {
		t.Fatalf("storyboard request = %v, want %v", storyboard.ImageUrls, wantStoryboard)
	}

	seedance1 := buildChildVideoRequest(task, "prompt", refs, frames, model.ModelCapability{
		Mode: model.GenerationModeKeyframe, Driver: "volcengine-ark",
	})
	if seedance1.FirstFrameUrl != refs[0] || seedance1.LastFrameUrl != frames[len(frames)-1] {
		t.Fatalf("Seedance 1.x keyframe request has wrong anchors: %#v", seedance1)
	}

	grok := buildChildVideoRequest(task, "prompt", refs, frames, model.ModelCapability{
		Mode: model.GenerationModeKeyframe, Driver: "xai",
	})
	if !reflect.DeepEqual(grok.ReferenceImageUrls, refs[:1]) || len(grok.ReferenceVideoUrls) != 0 {
		t.Fatalf("Grok request should use one target image and no fake reference video: %#v", grok)
	}
}

func TestNormalizedTargetDurationMatchesDriverContracts(t *testing.T) {
	tests := []struct {
		name       string
		capability model.ModelCapability
		source     float64
		want       int
	}{
		{name: "Seedance2 clamps to 15", capability: model.ModelCapability{MinDuration: 4, MaxDuration: 15}, source: 15.5, want: 15},
		{name: "NewAPI clamps to 12", capability: model.ModelCapability{MinDuration: 4, MaxDuration: 12}, source: 15.1, want: 12},
		{name: "Veo selects 8", capability: model.ModelCapability{MinDuration: 4, MaxDuration: 8, OutputDurations: []int{5, 8}}, source: 7.6, want: 8},
		{name: "Seedance1 selects 10", capability: model.ModelCapability{MinDuration: 4, MaxDuration: 10, OutputDurations: []int{5, 10}}, source: 9.6, want: 10},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := normalizedTargetDuration(test.capability, test.source); got != test.want {
				t.Fatalf("normalizedTargetDuration() = %d, want %d", got, test.want)
			}
		})
	}
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
