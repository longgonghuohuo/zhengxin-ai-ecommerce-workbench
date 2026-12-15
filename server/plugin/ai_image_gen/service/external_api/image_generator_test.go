package external_api

import (
	"errors"
	"net/http"
	"testing"
)

type namedImageGenerator struct {
	name     string
	err      error
	response *ImageGenerateResponse
	calls    int
}

func (g *namedImageGenerator) Generate(*ImageGenerateRequest) (*ImageGenerateResponse, error) {
	g.calls++
	if g.err != nil {
		return nil, g.err
	}
	if g.response != nil {
		return g.response, nil
	}
	return &ImageGenerateResponse{}, nil
}

func (g *namedImageGenerator) GetModelName() string { return g.name }

func TestImageGeneratorFactoryDuplicateNameDoesNotSilentlyOverwrite(t *testing.T) {
	factory := NewImageGeneratorFactory()
	first := &namedImageGenerator{name: "first-provider"}
	second := &namedImageGenerator{name: "second-provider"}

	factory.RegisterAs("gpt-image-2", first)
	factory.RegisterAs("gpt-image-2", second)

	got, ok := factory.GetGenerator("gpt-image-2")
	if !ok {
		t.Fatal("GetGenerator() did not find registered model")
	}
	if got != first {
		t.Fatalf("duplicate model name silently replaced the first provider: got %T(%s), want first provider", got, got.GetModelName())
	}
}

func TestImageGeneratorFactoryFallsBackAcrossProvidersForSameModel(t *testing.T) {
	factory := NewImageGeneratorFactory()
	openAI := &namedImageGenerator{
		name: "gpt-image-2",
		err:  errors.New("GPT Image 2 暂无可用认证通道，请管理员检查图片模型服务商的账号池、额度和权限"),
	}
	muskLoveAI := &namedImageGenerator{
		name:     "gpt-image-2",
		response: &ImageGenerateResponse{Images: []string{"https://cdn.example/fallback.png"}},
	}

	factory.RegisterModel(25, "gpt-image-2", openAI)
	factory.RegisterModel(261, "gpt-image-2", muskLoveAI)

	got, ok := factory.GetGeneratorFor(25, "gpt-image-2")
	if !ok {
		t.Fatal("GetGeneratorFor() did not find primary model")
	}
	response, err := got.Generate(&ImageGenerateRequest{Prompt: "test"})
	if err != nil {
		t.Fatalf("主 Provider 不可用时应切换备用 Provider，实际错误: %v", err)
	}
	if len(response.Images) != 1 || response.Images[0] != "https://cdn.example/fallback.png" {
		t.Fatalf("备用 Provider 返回结果不正确: %+v", response)
	}
	if response.ModelID != 261 {
		t.Fatalf("实际使用模型 ID = %d，期望备用 Provider 模型 ID 261", response.ModelID)
	}
	if openAI.calls != 1 || muskLoveAI.calls != 1 {
		t.Fatalf("调用次数 primary=%d fallback=%d，期望均为 1", openAI.calls, muskLoveAI.calls)
	}
}

func TestPrivateImageGenerationDoesNotFallbackAcrossProviders(t *testing.T) {
	factory := NewImageGeneratorFactory()
	primaryErr := errors.New("GPT Image 2 服务暂时不可用，请稍后再试")
	primary := &namedImageGenerator{name: "gpt-image-2", err: primaryErr}
	fallback := &namedImageGenerator{
		name:     "gpt-image-2",
		response: &ImageGenerateResponse{Images: []string{"https://cdn.example/duplicate.png"}},
	}

	factory.RegisterModel(25, "gpt-image-2", primary)
	factory.RegisterModel(261, "gpt-image-2", fallback)

	generator, ok := factory.GetGeneratorFor(25, "gpt-image-2")
	if !ok {
		t.Fatal("GetGeneratorFor() did not find primary model")
	}
	_, err := generator.Generate(&ImageGenerateRequest{Prompt: "private", PrivateContent: true})
	if !errors.Is(err, primaryErr) {
		t.Fatalf("私密任务应原样返回主 Provider 错误，实际: %v", err)
	}
	if primary.calls != 1 || fallback.calls != 0 {
		t.Fatalf("私密任务不得切换 Provider: primary=%d fallback=%d", primary.calls, fallback.calls)
	}
}

func TestShouldFallbackImageProviderDoesNotRetryAmbiguousNetworkFailure(t *testing.T) {
	for _, err := range []error{
		errors.New("网络连接失败: context deadline exceeded"),
		errors.New("request failed: connection reset by peer"),
		errors.New("provider timed out waiting for response"),
		gptImageProviderError(http.StatusBadGateway, []byte(`{"error":{"message":"bad gateway"}}`)),
		gptImageProviderError(http.StatusGatewayTimeout, []byte(`{"error":{"message":"upstream timeout"}}`)),
	} {
		if ShouldFallbackImageProvider(err) {
			t.Fatalf("可能已送达上游的错误不应切换 Provider: %v", err)
		}
	}
}
