package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func squarePNG(t *testing.T, size int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.White)
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestGenerateDirectImageWithoutGroupCallsImageOnceAndVisionNever(t *testing.T) {
	imageCalls, locateCalls := 0, 0
	generate := func(context.Context, mm.Model, []imageInput, string, string) ([]byte, string, error) {
		imageCalls++
		return squarePNG(t, 32), "image/png", nil
	}
	locate := func(context.Context, mm.Model, []byte, string, endorsementLayout, *referenceLayout, *lockedLayers, *referenceGroup, []string) (layoutGenerationResult, error) {
		locateCalls++
		return layoutGenerationResult{}, errors.New("must not be called")
	}
	result, err := generateDirectImage(context.Background(), mm.Model{}, nil, "prompt", false, mm.Model{}, endorsementLayout{}, nil, nil, nil, nil, generate, locate)
	if err != nil {
		t.Fatal(err)
	}
	if imageCalls != 1 || locateCalls != 0 {
		t.Fatalf("image calls=%d locate calls=%d, want 1/0", imageCalls, locateCalls)
	}
	if result.Metadata["pipeline"] != "direct-v2" {
		t.Fatalf("metadata=%v", result.Metadata)
	}
}

func TestGenerateDirectImageFailureDoesNotFinalize(t *testing.T) {
	generate := func(context.Context, mm.Model, []imageInput, string, string) ([]byte, string, error) {
		return nil, "", errors.New("provider failed")
	}
	_, err := generateDirectImage(context.Background(), mm.Model{}, nil, "prompt", false, mm.Model{}, endorsementLayout{}, nil, nil, nil, nil, generate, nil)
	if err == nil {
		t.Fatal("provider failure was swallowed")
	}
}

func TestHandleGenerateAttemptMarksFailedWithoutBilling(t *testing.T) {
	status := "processing"
	deducted := false
	err := handleGenerateAttempt(func() error {
		if _, _, err := func() ([]byte, string, error) { return nil, "", errors.New("provider failed") }(); err != nil {
			return err
		}
		deducted = true
		return nil
	}, func(error) { status = "failed" })
	if err == nil || status != "failed" || deducted {
		t.Fatalf("err=%v status=%s deducted=%v", err, status, deducted)
	}
}
