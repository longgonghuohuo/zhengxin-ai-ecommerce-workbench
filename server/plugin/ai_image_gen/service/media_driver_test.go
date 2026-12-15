package service

import (
	"strings"
	"testing"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestBuildVideoGeneratorRequiresKieProviderCredentials(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		baseURL  string
		apiKey   string
		wantPart string
	}{
		{name: "missing base url", apiKey: "test-key", wantPart: "base_url"},
		{name: "missing api key", baseURL: "https://api.kie.ai", wantPart: "api_key"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := &mmModel.Model{
				Name: "veo3",
				Provider: mmModel.ModelProvider{
					Type:    "kie",
					BaseUrl: tt.baseURL,
					ApiKey:  tt.apiKey,
				},
			}

			_, err := buildVideoGenerator(input)
			if err == nil {
				t.Fatalf("buildVideoGenerator() error = nil, want missing %s error", tt.wantPart)
			}
			if !strings.Contains(err.Error(), tt.wantPart) {
				t.Fatalf("buildVideoGenerator() error = %q, want it to contain %q", err, tt.wantPart)
			}
		})
	}
}

func TestBuildVideoGeneratorRoutesMetasoH3Provider(t *testing.T) {
	t.Parallel()

	input := &mmModel.Model{
		Name: "MiniMax-H3",
		Provider: mmModel.ModelProvider{
			Name:    "秘塔 MiniMax H3",
			Type:    "metaso_h3",
			BaseUrl: "https://metaso.cn/api/minimax",
			ApiKey:  "test-key",
		},
	}

	generator, err := buildVideoGenerator(input)
	if err != nil {
		t.Fatalf("buildVideoGenerator() error = %v", err)
	}
	if generator.GetModelName() != "MiniMax-H3" {
		t.Fatalf("generator model = %q, want MiniMax-H3", generator.GetModelName())
	}
}

func TestBuildVideoGeneratorRequiresMetasoH3Credentials(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		baseURL  string
		apiKey   string
		wantPart string
	}{
		{name: "missing base url", apiKey: "test-key", wantPart: "base_url"},
		{name: "missing api key", baseURL: "https://metaso.cn/api/minimax", wantPart: "api_key"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := &mmModel.Model{
				Name: "MiniMax-H3",
				Provider: mmModel.ModelProvider{
					Name:    "秘塔 MiniMax H3",
					Type:    "metaso_h3",
					BaseUrl: tt.baseURL,
					ApiKey:  tt.apiKey,
				},
			}

			_, err := buildVideoGenerator(input)
			if err == nil {
				t.Fatalf("buildVideoGenerator() error = nil, want missing %s error", tt.wantPart)
			}
			if !strings.Contains(err.Error(), tt.wantPart) {
				t.Fatalf("buildVideoGenerator() error = %q, want it to contain %q", err, tt.wantPart)
			}
		})
	}
}
