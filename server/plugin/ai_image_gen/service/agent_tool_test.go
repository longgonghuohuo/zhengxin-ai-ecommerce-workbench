package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestBuildConfiguredAgentImageToolsCarriesSelectedModel(t *testing.T) {
	tools := BuildConfiguredAgentImageTools(context.Background(), "session-1", 7, 9, 42)
	if len(tools) != 1 {
		t.Fatalf("tool count = %d, want 1", len(tools))
	}
	imageTool, ok := tools[0].(*AgentImageTool)
	if !ok {
		t.Fatalf("tool type = %T, want *AgentImageTool", tools[0])
	}
	if imageTool.modelID == nil || *imageTool.modelID != 42 {
		t.Fatalf("tool model ID = %v, want 42", imageTool.modelID)
	}
	if imageTool.sessionID != "session-1" || imageTool.userID != 7 || imageTool.orgID != 9 {
		t.Fatalf("tool identity = (%q, %d, %d), want (%q, %d, %d)",
			imageTool.sessionID, imageTool.userID, imageTool.orgID, "session-1", 7, 9)
	}
}

func TestBuildAgentImageToolsKeepsDefaultModelBehavior(t *testing.T) {
	tools := BuildAgentImageTools(context.Background(), "session-1", 7, 9)
	imageTool, ok := tools[0].(*AgentImageTool)
	if !ok {
		t.Fatalf("tool type = %T, want *AgentImageTool", tools[0])
	}
	if imageTool.modelID != nil {
		t.Fatalf("default tool model ID = %v, want nil", imageTool.modelID)
	}
}

func TestResolveAgentImageModelUsesConfiguredModel(t *testing.T) {
	enabled := true
	defaultModel := mmModel.Model{
		Name:      "gpt-image-2",
		ModelType: "image",
		Status:    &enabled,
		Provider:  mmModel.ModelProvider{Status: &enabled},
	}
	defaultModel.ID = 1
	configuredModel := mmModel.Model{
		Name:      "doubao-seedream-4-0-250828",
		ModelType: "image",
		Status:    &enabled,
		Provider:  mmModel.ModelProvider{Status: &enabled},
	}
	configuredModel.ID = 2
	var defaultCalls, configuredCalls int

	got, err := resolveAgentImageModelWith(
		context.Background(),
		&configuredModel.ID,
		func(context.Context) (mmModel.Model, error) {
			defaultCalls++
			return defaultModel, nil
		},
		func(_ context.Context, id uint) (mmModel.Model, error) {
			configuredCalls++
			if id != configuredModel.ID {
				t.Fatalf("configured lookup ID = %d, want %d", id, configuredModel.ID)
			}
			return configuredModel, nil
		},
	)
	if err != nil {
		t.Fatalf("resolve configured image model: %v", err)
	}
	if got.ID != configuredModel.ID {
		t.Fatalf("resolved model ID = %d, want configured model ID %d", got.ID, configuredModel.ID)
	}
	if got.Name != configuredModel.Name {
		t.Fatalf("resolved model name = %q, want %q", got.Name, configuredModel.Name)
	}
	if configuredCalls != 1 || defaultCalls != 0 {
		t.Fatalf("lookup calls = configured:%d default:%d, want configured:1 default:0", configuredCalls, defaultCalls)
	}
}

func TestResolveAgentImageModelUsesDefaultWithoutConfiguration(t *testing.T) {
	enabled := true
	want := mmModel.Model{Name: "gpt-image-2", ModelType: "image", Status: &enabled}
	want.ID = 1
	var defaultCalls, configuredCalls int

	got, err := resolveAgentImageModelWith(
		context.Background(),
		nil,
		func(context.Context) (mmModel.Model, error) {
			defaultCalls++
			return want, nil
		},
		func(context.Context, uint) (mmModel.Model, error) {
			configuredCalls++
			return mmModel.Model{}, nil
		},
	)
	if err != nil {
		t.Fatalf("resolve default image model: %v", err)
	}
	if got.ID != want.ID || defaultCalls != 1 || configuredCalls != 0 {
		t.Fatalf("resolved ID/calls = %d/%d/%d, want %d/1/0", got.ID, defaultCalls, configuredCalls, want.ID)
	}
}

func TestResolveAgentImageModelRejectsInvalidConfiguredModel(t *testing.T) {
	enabled := true
	disabled := false
	tests := []struct {
		name      string
		lookupErr error
		model     mmModel.Model
		wantError string
	}{
		{
			name:      "lookup failure",
			lookupErr: errors.New("record not found"),
			wantError: "查询模型 42 失败",
		},
		{
			name: "wrong model type",
			model: mmModel.Model{
				ModelType: "llm",
				Status:    &enabled,
				Provider:  mmModel.ModelProvider{Status: &enabled},
			},
			wantError: "不是图片生成模型",
		},
		{
			name: "disabled model",
			model: mmModel.Model{
				ModelType: "image",
				Status:    &disabled,
				Provider:  mmModel.ModelProvider{Status: &enabled},
			},
			wantError: "图片模型 42 未启用",
		},
		{
			name: "disabled provider",
			model: mmModel.Model{
				ModelType: "image",
				Status:    &enabled,
				Provider:  mmModel.ModelProvider{Status: &disabled},
			},
			wantError: "服务商未启用",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modelID := uint(42)
			_, err := resolveAgentImageModelWith(
				context.Background(),
				&modelID,
				func(context.Context) (mmModel.Model, error) {
					t.Fatal("default lookup must not be called for a configured model")
					return mmModel.Model{}, nil
				},
				func(context.Context, uint) (mmModel.Model, error) {
					return tt.model, tt.lookupErr
				},
			)
			if err == nil {
				t.Fatalf("resolve invalid configured model: want error containing %q, got nil", tt.wantError)
			}
			if !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("resolve error = %q, want substring %q", err.Error(), tt.wantError)
			}
		})
	}
}
