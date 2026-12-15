package utils

import (
	"context"
	"errors"
	"testing"
)

func TestGetVectorStoreDoesNotCacheInitializationFailure(t *testing.T) {
	previousFactory := newVectorStore
	t.Cleanup(func() {
		newVectorStore = previousFactory
	})

	attempts := 0
	newVectorStore = func(context.Context) (*VectorStore, error) {
		attempts++
		if attempts == 1 {
			return nil, errors.New("temporary missing configuration")
		}
		return &VectorStore{}, nil
	}

	if _, err := GetVectorStore(context.Background()); err == nil {
		t.Fatal("expected first initialization to fail")
	}
	if _, err := GetVectorStore(context.Background()); err != nil {
		t.Fatalf("expected second initialization to recover, got %v", err)
	}
	if attempts != 2 {
		t.Fatalf("expected two independent initialization attempts, got %d", attempts)
	}
}
