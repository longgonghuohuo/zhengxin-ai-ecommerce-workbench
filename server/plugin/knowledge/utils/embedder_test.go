package utils

import (
	"context"
	"errors"
	"testing"
)

func TestEmbeddingDimensions(t *testing.T) {
	tests := []struct {
		name       string
		model      string
		configured int
		want       int
		wantNil    bool
	}{
		{
			name:  "openai small matches knowledge vector schema",
			model: "text-embedding-3-small",
			want:  1024,
		},
		{
			name:  "openai large matches knowledge vector schema",
			model: "text-embedding-3-large",
			want:  1024,
		},
		{
			name:  "volcengine large matches knowledge vector schema",
			model: "doubao-embedding-large-text-250515",
			want:  1024,
		},
		{
			name:  "volcengine vision matches knowledge vector schema",
			model: "doubao-embedding-vision-251215",
			want:  1024,
		},
		{
			name:       "explicit deployment dimension wins",
			model:      "text-embedding-3-small",
			configured: 768,
			want:       768,
		},
		{
			name:    "fixed dimension models omit the request field",
			model:   "BAAI/bge-m3",
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := embeddingDimensions(tt.model, tt.configured)
			if tt.wantNil {
				if got != nil {
					t.Fatalf("expected nil dimensions, got %d", *got)
				}
				return
			}
			if got == nil {
				t.Fatal("expected dimensions, got nil")
			}
			if *got != tt.want {
				t.Fatalf("expected dimensions %d, got %d", tt.want, *got)
			}
		})
	}
}

func TestUseVolcengineMultimodalEmbedding(t *testing.T) {
	tests := []struct {
		name         string
		providerType string
		modelName    string
		want         bool
	}{
		{
			name:         "volcengine vision model",
			providerType: "volcengine",
			modelName:    "doubao-embedding-vision-251215",
			want:         true,
		},
		{
			name:         "config fallback vision model uses guarded client",
			providerType: "",
			modelName:    "doubao-embedding-vision-251215",
			want:         true,
		},
		{
			name:         "custom provider with same model name stays compatible",
			providerType: "custom",
			modelName:    "doubao-embedding-vision-251215",
			want:         false,
		},
		{
			name:         "volcengine text embedding stays OpenAI compatible",
			providerType: "volcengine",
			modelName:    "doubao-embedding-large-text-250515",
			want:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := useVolcengineMultimodalEmbedding(tt.providerType, tt.modelName); got != tt.want {
				t.Fatalf("useVolcengineMultimodalEmbedding(%q, %q) = %v, want %v",
					tt.providerType, tt.modelName, got, tt.want)
			}
		})
	}
}

func TestGetEmbedderManagerDoesNotCacheInitializationFailure(t *testing.T) {
	previousFactory := newEmbedderManager
	t.Cleanup(func() {
		newEmbedderManager = previousFactory
	})

	attempts := 0
	newEmbedderManager = func(context.Context) (*EmbedderManager, error) {
		attempts++
		if attempts == 1 {
			return nil, errors.New("temporary missing configuration")
		}
		return &EmbedderManager{}, nil
	}

	if _, err := GetEmbedderManager(context.Background()); err == nil {
		t.Fatal("expected first initialization to fail")
	}
	if _, err := GetEmbedderManager(context.Background()); err != nil {
		t.Fatalf("expected second initialization to recover, got %v", err)
	}
	if attempts != 2 {
		t.Fatalf("expected two independent initialization attempts, got %d", attempts)
	}
}
