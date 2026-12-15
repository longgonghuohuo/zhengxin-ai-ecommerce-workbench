package external_api

// VideoGenerateRequest 视频生成请求
type VideoGenerateRequest struct {
	Model         string   `json:"model"`         // 模型名称
	Action        string   `json:"action"`        // 操作类型(generate/edit)
	Prompt        string   `json:"prompt"`        // 提示词
	AspectRatio   string   `json:"aspectRatio"`   // 宽高比
	Orientation   string   `json:"orientation"`   // 方向(landscape/portrait)
	DurationSec   int      `json:"durationSec"`   // 时长(秒)
	Resolution    string   `json:"resolution"`    // 分辨率(Seedance:480p/720p/1080p/4K；H3:768P/2K)
	ImageUrls     []string `json:"imageUrls"`     // 原始图片URL列表(参考图，veo/sora 等)
	FirstFrameUrl string   `json:"firstFrameUrl"` // 首帧图(图生视频/首尾帧，Seedance/H3)
	LastFrameUrl  string   `json:"lastFrameUrl"`  // 尾帧图(首尾帧，Seedance/H3)

	// ReferenceImageUrls 参考图：锁主体/元素/场景，不当首帧用(Seedance 2.0，最多 9 张)。
	// 与 FirstFrameUrl 的区别——首帧是「视频第 0 帧长这样」，参考图是「视频里的东西长这样」。
	ReferenceImageUrls []string `json:"referenceImageUrls"`
	// ReferenceVideoUrls 参考视频：抄它的镜头语言/运镜/复杂动作(Seedance 2.0，最多 3 段)。
	// 这是「我的产品图 + 别家那几秒动作 → 同款动作换成我的产品」的直连入口，无需先把动作翻译成提示词。
	ReferenceVideoUrls []string `json:"referenceVideoUrls"`
}

// VideoGenerateResponse 视频生成响应
type VideoGenerateResponse struct {
	TaskID      string   `json:"taskId"`      // 任务ID
	Videos      []string `json:"videos"`      // 生成的视频URL列表
	DurationSec int      `json:"durationSec"` // 实际使用的时长(秒)
}

// VideoGenerator 视频生成器接口
type VideoGenerator interface {
	// Generate 生成视频
	Generate(req *VideoGenerateRequest) (*VideoGenerateResponse, error)
	// GetModelName 获取模型名称
	GetModelName() string
}

// VideoGeneratorFactory 视频生成器工厂
type VideoGeneratorFactory struct {
	generators map[string]VideoGenerator
	aliases    map[string]string
}

// NewVideoGeneratorFactory 创建视频生成器工厂
func NewVideoGeneratorFactory() *VideoGeneratorFactory {
	return &VideoGeneratorFactory{
		generators: make(map[string]VideoGenerator),
		aliases:    make(map[string]string),
	}
}

// Register 注册生成器
func (f *VideoGeneratorFactory) Register(generator VideoGenerator) {
	f.generators[generator.GetModelName()] = generator
}

// Reset 清空已注册的生成器与别名(供按 DB 重建)
func (f *VideoGeneratorFactory) Reset() {
	f.generators = make(map[string]VideoGenerator)
	f.aliases = make(map[string]string)
}

// RegisterAlias 注册模型别名
func (f *VideoGeneratorFactory) RegisterAlias(alias string, target string) {
	if alias == "" || target == "" || alias == target {
		return
	}
	f.aliases[alias] = target
}

// GetGenerator 获取生成器
func (f *VideoGeneratorFactory) GetGenerator(model string) (VideoGenerator, bool) {
	if generator, ok := f.generators[model]; ok {
		return generator, true
	}

	target, ok := f.aliases[model]
	if !ok {
		return nil, false
	}

	generator, ok := f.generators[target]
	return generator, ok
}

// GetAllGenerators 获取所有生成器
func (f *VideoGeneratorFactory) GetAllGenerators() map[string]VideoGenerator {
	return f.generators
}
