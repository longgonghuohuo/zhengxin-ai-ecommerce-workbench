package external_api

import (
	"fmt"
	"strings"
)

// ImageGenerateRequest 图片生成请求
type ImageGenerateRequest struct {
	Model       string   `json:"model"`       // 模型名称
	Action      string   `json:"action"`      // 操作类型(generate/edit)
	Prompt      string   `json:"prompt"`      // 提示词
	AspectRatio string   `json:"aspectRatio"` // 宽高比
	ImageUrls   []string `json:"imageUrls"`   // 原始图片URL列表
	MaskBase64  string   `json:"maskBase64"`  // 局部编辑遮罩(base64)
	// PrivateContent 仅由可信服务端调用方设置；Provider 仍收到 Prompt，但日志不得记录响应正文、URL 或原始错误。
	PrivateContent bool `json:"-"`
	// MarkProviderAttempt persists the paid-call boundary after net/http confirms
	// a complete provider request write (or an HTTP response proves receipt).
	// Pre-connect/TLS failures must never invoke it.
	MarkProviderAttempt func() error `json:"-"`
}

func MarkImageProviderAttempt(req *ImageGenerateRequest) error {
	if req == nil || req.MarkProviderAttempt == nil {
		return nil
	}
	return req.MarkProviderAttempt()
}

// ImageGenerateResponse 图片生成响应
type ImageGenerateResponse struct {
	TaskID  string   `json:"taskId"` // 任务ID
	Images  []string `json:"images"` // 生成的图片URL列表
	ModelID uint     `json:"-"`      // 实际使用的 model_manager 模型 ID（备用 Provider 路由审计）
}

// ImageGenerator 图片生成器接口
type ImageGenerator interface {
	// Generate 生成图片
	Generate(req *ImageGenerateRequest) (*ImageGenerateResponse, error)
	// GetModelName 获取模型名称
	GetModelName() string
}

// ImageGeneratorFactory 图片生成器工厂
type ImageGeneratorFactory struct {
	generators       map[string]ImageGenerator
	generatorsByID   map[uint]ImageGenerator
	modelNamesByID   map[uint]string
	providersByModel map[string][]registeredImageGenerator
}

type registeredImageGenerator struct {
	modelID   uint
	generator ImageGenerator
}

type fallbackImageGenerator struct {
	primaryModelID uint
	primary        ImageGenerator
	fallbacks      []registeredImageGenerator
}

func (g *fallbackImageGenerator) GetModelName() string { return g.primary.GetModelName() }

func (g *fallbackImageGenerator) Generate(req *ImageGenerateRequest) (*ImageGenerateResponse, error) {
	response, primaryErr := g.primary.Generate(req)
	if primaryErr == nil {
		if response == nil {
			return nil, fmt.Errorf("图片 Provider 返回空响应")
		}
		response.ModelID = g.primaryModelID
		return response, nil
	}
	// 私密生成任务不自动切换 Provider。上游即使返回错误，
	// 也可能已经受理并计费；自动改投备用 Provider 会造成重复出图和扣费。
	if req != nil && req.PrivateContent {
		return response, primaryErr
	}
	if !ShouldFallbackImageProvider(primaryErr) {
		return response, primaryErr
	}

	lastErr := primaryErr
	for _, fallback := range g.fallbacks {
		response, err := fallback.generator.Generate(req)
		if err == nil {
			if response == nil {
				return nil, fmt.Errorf("备用图片 Provider 返回空响应")
			}
			response.ModelID = fallback.modelID
			return response, nil
		}
		lastErr = err
		if !ShouldFallbackImageProvider(err) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("%w；备用 Provider 同样不可用: %v", primaryErr, lastErr)
}

// ShouldFallbackImageProvider 只把供应商可用性故障交给同模型的备用 Provider。
func ShouldFallbackImageProvider(err error) bool {
	if err == nil {
		return false
	}
	if IsProviderOutcomeUnknown(err) {
		return false
	}
	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"无可用认证通道",
		"认证或权限无效",
		"额度或余额不足",
		"请求繁忙",
		"服务暂时不可用",
		"服务商未配置",
	} {
		if strings.Contains(message, strings.ToLower(marker)) {
			return true
		}
	}
	return false
}

// NewImageGeneratorFactory 创建图片生成器工厂
func NewImageGeneratorFactory() *ImageGeneratorFactory {
	return &ImageGeneratorFactory{
		generators:       make(map[string]ImageGenerator),
		generatorsByID:   make(map[uint]ImageGenerator),
		modelNamesByID:   make(map[uint]string),
		providersByModel: make(map[string][]registeredImageGenerator),
	}
}

// Register 注册生成器
func (f *ImageGeneratorFactory) Register(generator ImageGenerator) {
	f.RegisterAs(generator.GetModelName(), generator)
}

// RegisterAs 以指定名称注册生成器(供按 DB 模型名注册)
func (f *ImageGeneratorFactory) RegisterAs(name string, generator ImageGenerator) {
	if _, exists := f.generators[name]; !exists {
		f.generators[name] = generator
	}

}

// RegisterModel 以数据库模型 ID 注册生成器，并保留首个同名模型作为旧请求的兼容别名。
func (f *ImageGeneratorFactory) RegisterModel(modelID uint, name string, generator ImageGenerator) {
	if modelID > 0 {
		if _, exists := f.generatorsByID[modelID]; !exists {
			f.providersByModel[name] = append(f.providersByModel[name], registeredImageGenerator{
				modelID: modelID, generator: generator,
			})
		}
		f.generatorsByID[modelID] = generator
		f.modelNamesByID[modelID] = name
	}
	f.RegisterAs(name, generator)
}

// Reset 清空已注册的生成器(供按 DB 重建)
func (f *ImageGeneratorFactory) Reset() {
	f.generators = make(map[string]ImageGenerator)
	f.generatorsByID = make(map[uint]ImageGenerator)
	f.modelNamesByID = make(map[uint]string)
	f.providersByModel = make(map[string][]registeredImageGenerator)
}

// GetGenerator 获取生成器。nil 接收者安全：插件被禁用时工厂未初始化，
// 跨插件调用方(agent 生图工具)应得到"不可用"而非 panic。
func (f *ImageGeneratorFactory) GetGenerator(model string) (ImageGenerator, bool) {
	if f == nil {
		return nil, false
	}
	generator, ok := f.generators[model]
	if !ok {
		return nil, false
	}
	return f.withFallbacks(0, model, generator), true
}

// GetGeneratorFor 优先按唯一模型 ID 路由。只有旧客户端未传 ID 时才按名称兼容。
func (f *ImageGeneratorFactory) GetGeneratorFor(modelID uint, model string) (ImageGenerator, bool) {
	if f == nil {
		return nil, false
	}
	if modelID > 0 {
		generator, ok := f.generatorsByID[modelID]
		if !ok {
			return nil, false
		}
		return f.withFallbacks(modelID, f.modelNamesByID[modelID], generator), true
	}
	return f.GetGenerator(model)
}

func (f *ImageGeneratorFactory) withFallbacks(modelID uint, model string, primary ImageGenerator) ImageGenerator {
	registered := f.providersByModel[model]
	if len(registered) < 2 {
		return primary
	}
	primaryModelID := modelID
	fallbacks := make([]registeredImageGenerator, 0, len(registered)-1)
	skippedPrimary := false
	for _, candidate := range registered {
		if modelID > 0 && candidate.modelID == modelID {
			continue
		}
		if modelID == 0 && !skippedPrimary {
			skippedPrimary = true
			primaryModelID = candidate.modelID
			continue
		}
		fallbacks = append(fallbacks, candidate)
	}
	if len(fallbacks) == 0 {
		return primary
	}
	return &fallbackImageGenerator{primaryModelID: primaryModelID, primary: primary, fallbacks: fallbacks}
}

// GetAllGenerators 获取所有生成器
func (f *ImageGeneratorFactory) GetAllGenerators() map[string]ImageGenerator {
	return f.generators
}
