package service

import (
	"context"
	"errors"
	"image"
	"strings"
	"testing"

	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestLayoutReviewFlagsInventedPerson(t *testing.T) {
	r := validLayoutReview()
	r.Elements = append(r.Elements, layoutElement{Kind: "person", X: 20, Y: 300, W: 400, H: 650})
	if err := validateLayoutReview(r); !errors.Is(err, errExtraPerson) {
		t.Fatalf("person accepted or misreported: %v", err)
	}
}

func TestLocateAndComposeNeverFallsBackOnInventedPerson(t *testing.T) {
	previous := reviewProductLayoutForPlacement
	defer func() { reviewProductLayoutForPlacement = previous }()
	calls := 0
	reviewProductLayoutForPlacement = func(context.Context, mm.Model, []byte, string, bool, []string) (layoutReview, error) {
		calls++
		return layoutReview{}, errExtraPerson
	}
	layers := &lockedLayers{portrait: image.NewNRGBA(image.Rect(0, 0, 1403, 2108)), signature: image.NewNRGBA(image.Rect(0, 0, 428, 853))}
	_, err := locateAndCompose(context.Background(), mm.Model{}, squarePNG(t, 64), "image/png", decideEndorsementLayout(nil), nil, layers, nil, nil)
	if !errors.Is(err, errExtraPerson) {
		t.Fatalf("invented person was composited over: %v", err)
	}
	if calls != 1 {
		t.Fatalf("locator calls=%d, want 1 (person is not a retryable locator failure)", calls)
	}
}

func TestGenerateDirectImageRegeneratesOnceWhenPersonFound(t *testing.T) {
	var prompts []string
	generate := func(_ context.Context, _ mm.Model, _ []imageInput, prompt, _ string) ([]byte, string, error) {
		prompts = append(prompts, prompt)
		return squarePNG(t, 32), "image/png", nil
	}
	locateCalls := 0
	locate := func(context.Context, mm.Model, []byte, string, endorsementLayout, *referenceLayout, *lockedLayers, *referenceGroup, []string) (layoutGenerationResult, error) {
		locateCalls++
		if locateCalls == 1 {
			return layoutGenerationResult{}, errExtraPerson
		}
		return layoutGenerationResult{Content: []byte("ok"), MIMEType: "image/png", Metadata: map[string]any{"pipeline": "direct-v2"}}, nil
	}
	result, err := generateDirectImage(context.Background(), mm.Model{}, nil, "base prompt", true, mm.Model{}, endorsementLayout{}, nil, nil, nil, nil, generate, locate)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 2 || locateCalls != 2 {
		t.Fatalf("image calls=%d locate calls=%d, want 2/2", len(prompts), locateCalls)
	}
	if prompts[0] != "base prompt" || !strings.HasPrefix(prompts[1], extraPersonRetryBlock) || !strings.HasSuffix(prompts[1], "base prompt") {
		t.Fatalf("retry prompt not hardened: %q", prompts[1])
	}
	extra, _ := result.Metadata["extraPerson"].(map[string]any)
	if extra["detected"] != 1 || extra["regenerated"] != true {
		t.Fatalf("metadata=%v", result.Metadata)
	}
}

func TestGenerateDirectImageStopsAfterSecondPersonWithoutCompositing(t *testing.T) {
	imageCalls := 0
	generate := func(context.Context, mm.Model, []imageInput, string, string) ([]byte, string, error) {
		imageCalls++
		return squarePNG(t, 32), "image/png", nil
	}
	locate := func(context.Context, mm.Model, []byte, string, endorsementLayout, *referenceLayout, *lockedLayers, *referenceGroup, []string) (layoutGenerationResult, error) {
		return layoutGenerationResult{}, errExtraPerson
	}
	result, err := generateDirectImage(context.Background(), mm.Model{}, nil, "base prompt", true, mm.Model{}, endorsementLayout{}, nil, nil, nil, nil, generate, locate)
	if err == nil || !strings.Contains(err.Error(), "额外人物") || len(result.Content) != 0 {
		t.Fatalf("second person not rejected: err=%v content=%d", err, len(result.Content))
	}
	if imageCalls != maxExtraPersonAttempts {
		t.Fatalf("image calls=%d, want %d (bounded paid retries)", imageCalls, maxExtraPersonAttempts)
	}
}

func TestGenerateDirectImageDoesNotRetryOtherLocatorErrors(t *testing.T) {
	imageCalls := 0
	generate := func(context.Context, mm.Model, []imageInput, string, string) ([]byte, string, error) {
		imageCalls++
		return squarePNG(t, 32), "image/png", nil
	}
	locate := func(context.Context, mm.Model, []byte, string, endorsementLayout, *referenceLayout, *lockedLayers, *referenceGroup, []string) (layoutGenerationResult, error) {
		return layoutGenerationResult{}, errors.New("compose failed")
	}
	if _, err := generateDirectImage(context.Background(), mm.Model{}, nil, "p", true, mm.Model{}, endorsementLayout{}, nil, nil, nil, nil, generate, locate); err == nil || imageCalls != 1 {
		t.Fatalf("err=%v image calls=%d, want error after 1 call", err, imageCalls)
	}
}

func TestSpokespersonPreambleBansPeopleAcrossWholeImage(t *testing.T) {
	got := referencePreamble(true)
	for _, text := range []string{"【全图禁止人物】", "不得出现任何人物", "手臂或身体局部", "参考图中的人物区域已遮蔽"} {
		if !strings.Contains(got, text) {
			t.Errorf("spokesperson preamble missing %q", text)
		}
	}
	if strings.Contains(referencePreamble(false), "【全图禁止人物】") {
		t.Error("no-spokesperson preamble changed")
	}
}
