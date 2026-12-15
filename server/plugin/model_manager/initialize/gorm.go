package initialize

import (
	"context"
	stderrors "errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	pkgerrors "github.com/pkg/errors"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 仅为明确支持 OpenAI 兼容 chat/completions 的服务商提供默认 BaseUrl；
// 其余平台保留为空，避免写入误导性的官方地址。
var systemProviderBaseURLs = map[string]string{
	"muskloveai":        "https://api.muskloveai.com/v1",
	"openai":            "https://api.openai.com/v1",
	"deepseek":          "https://api.deepseek.com",
	"zhipu":             "https://open.bigmodel.cn/api/paas/v4",
	"doubao":            "https://ark.cn-beijing.volces.com/api/v3",
	"minimax":           "https://api.minimaxi.com/v1",
	"metaso_h3":         "https://metaso.cn/api/minimax",
	"volcengine":        "https://ark.cn-beijing.volces.com/api/v3",
	"ollama":            "http://localhost:11434/v1",
	"groq":              "https://api.groq.com/openai/v1",
	"grok":              "https://api.x.ai/v1",
	"openrouter":        "https://openrouter.ai/api/v1",
	"siliconflow":       "https://api.siliconflow.cn/v1",
	"moonshot":          "https://api.moonshot.cn/v1",
	"yi":                "https://api.lingyiwanwu.com/v1",
	"kie":               "https://api.kie.ai",
	"suno":              "https://api.wike.cc/api/suno",
	"volcengine_asr":    "https://openspeech.bytedance.com",
	"volcengine_rerank": "https://api-knowledgebase.mlp.cn-beijing.volces.com",
	"skyhuman":          "https://skyhumanapi.pilihu.vip",
	// AI 搜索（联网搜索引擎）：供 agent web_search 工具按启用项分发，base_url 为各家 API 根地址
	"zhihu":  "https://developer.zhihu.com",
	"bocha":  "https://api.bocha.cn",
	"brave":  "https://api.search.brave.com",
	"tavily": "https://api.tavily.com",
	// 文档解析（PDF/扫描件转 Markdown）：知识库导入用，按每页计费。
	// 三家协议互不兼容(火山 V4 签名 / 阿里云 AK 签名 / TextIn 双 header)，各作一个服务商。
	"volcengine_docparse": "https://operator.las.cn-shanghai.volces.com",
	"aliyun_docmind":      "https://docmind-api.cn-hangzhou.aliyuncs.com",
	"textin":              "https://api.textin.com",
}

// 预置搜索服务商的默认密钥。
// 纯净版留空：密钥属于部署方，装好后由管理员在「模型管理 → 搜索服务商」里各自填入。
const (
	seedZhihuSearchSecret = ""
	seedBochaSearchKey    = ""
	seedTavilySearchKey   = ""
)

var legacySystemProviderBaseURLs = map[string]string{
	"openai":      "https://api.openai.com/v1",
	"anthropic":   "https://api.anthropic.com/v1",
	"google":      "https://generativelanguage.googleapis.com/v1beta",
	"deepseek":    "https://api.deepseek.com",
	"zhipu":       "https://open.bigmodel.cn/api/paas/v4",
	"doubao":      "https://ark.cn-beijing.volces.com/api/v3",
	"minimax":     "https://api.minimax.chat/v1",
	"baidu":       "https://aip.baidubce.com/rpc/2.0/ai_custom/v1/wenxinworkshop",
	"volcengine":  "https://ark.cn-beijing.volces.com/api/v3",
	"ollama":      "http://localhost:11434/v1",
	"groq":        "https://api.groq.com/openai/v1",
	"grok":        "https://api.x.ai/v1",
	"openrouter":  "https://openrouter.ai/api/v1",
	"siliconflow": "https://api.siliconflow.cn/v1",
	"moonshot":    "https://api.moonshot.cn/v1",
	"yi":          "https://api.lingyiwanwu.com/v1",
}

func systemProviderBaseURL(providerType string) string {
	return systemProviderBaseURLs[providerType]
}

// 预设服务商配置
var systemProviders = []model.ModelProvider{
	{Name: "OpenAI", Type: "openai", BaseUrl: systemProviderBaseURL("openai"), Status: boolPtr(false), IsSystem: true},
	{Name: "Anthropic", Type: "anthropic", BaseUrl: systemProviderBaseURL("anthropic"), Status: boolPtr(false), IsSystem: true},
	{Name: "Google", Type: "google", BaseUrl: systemProviderBaseURL("google"), Status: boolPtr(false), IsSystem: true},
	{Name: "DeepSeek", Type: "deepseek", BaseUrl: systemProviderBaseURL("deepseek"), Status: boolPtr(false), IsSystem: true},
	{Name: "智谱 AI", Type: "zhipu", BaseUrl: systemProviderBaseURL("zhipu"), Status: boolPtr(false), IsSystem: true},
	// 豆包与火山引擎同为火山方舟(ark)接入,合并为「火山引擎」一个服务商,不再单列「豆包」
	{Name: "MiniMax", Type: "minimax", BaseUrl: systemProviderBaseURL("minimax"), Status: boolPtr(false), IsSystem: true},
	{Name: "秘塔 MiniMax H3", Type: "metaso_h3", BaseUrl: systemProviderBaseURL("metaso_h3"), Status: boolPtr(false), IsSystem: true},
	{Name: "百度云", Type: "baidu", BaseUrl: systemProviderBaseURL("baidu"), Status: boolPtr(false), IsSystem: true},
	{Name: "火山引擎", Type: "volcengine", BaseUrl: systemProviderBaseURL("volcengine"), Status: boolPtr(false), IsSystem: true},
	{Name: "Ollama", Type: "ollama", BaseUrl: systemProviderBaseURL("ollama"), Status: boolPtr(false), IsSystem: true},
	{Name: "Groq", Type: "groq", BaseUrl: systemProviderBaseURL("groq"), Status: boolPtr(false), IsSystem: true},
	{Name: "Grok", Type: "grok", BaseUrl: systemProviderBaseURL("grok"), Status: boolPtr(false), IsSystem: true},
	{Name: "OpenRouter", Type: "openrouter", BaseUrl: systemProviderBaseURL("openrouter"), Status: boolPtr(false), IsSystem: true},
	{Name: "SiliconFlow", Type: "siliconflow", BaseUrl: systemProviderBaseURL("siliconflow"), Status: boolPtr(false), IsSystem: true},
	{Name: "Moonshot", Type: "moonshot", BaseUrl: systemProviderBaseURL("moonshot"), Status: boolPtr(false), IsSystem: true},
	{Name: "零一万物", Type: "yi", BaseUrl: systemProviderBaseURL("yi"), Status: boolPtr(false), IsSystem: true},
	// 媒体生成平台（图片/视频/音乐聚合）
	{Name: "KIE", Type: "kie", BaseUrl: systemProviderBaseURL("kie"), Status: boolPtr(false), IsSystem: true},
	{Name: "Suno", Type: "suno", BaseUrl: systemProviderBaseURL("suno"), Status: boolPtr(false), IsSystem: true},
	// 语音识别（火山，独立 provider，AppID:Token 组合凭证，与 Ark LLM key 隔离）
	{Name: "火山语音识别", Type: "volcengine_asr", BaseUrl: systemProviderBaseURL("volcengine_asr"), Status: boolPtr(false), IsSystem: true},
	// VikingDB 重排使用账号级 AK/SK + HMAC-SHA256，与方舟 Bearer API Key 不兼容。
	{Name: "火山重排", Type: "volcengine_rerank", BaseUrl: systemProviderBaseURL("volcengine_rerank"), Status: boolPtr(false), IsSystem: true},
	// 数字人（独立能力，非媒体/音乐）：当前供应商为飞天(skyhuman 协议)，故 type=skyhuman；
	// 显示名用能力名「数字人」，飞天只是其中一个提供方。仅作凭证管理供 digital_human 插件读取，无 LLM 模型。
	{Name: "数字人", Type: "skyhuman", BaseUrl: systemProviderBaseURL("skyhuman"), Status: boolPtr(false), IsSystem: true},
	// AI 搜索（联网搜索引擎）：知乎和博查分别预置，密钥留空，
	// 具体「用哪个引擎」由其名下 search 模型的启用状态决定(见 initSearchModels)。
	{Name: "知乎", Type: "zhihu", BaseUrl: systemProviderBaseURL("zhihu"), ApiKey: seedZhihuSearchSecret, Status: boolPtr(false), IsSystem: true}, // 填入密钥后再启用
	{Name: "博查", Type: "bocha", BaseUrl: systemProviderBaseURL("bocha"), ApiKey: seedBochaSearchKey, Status: boolPtr(false), IsSystem: true},    // 填入密钥后再启用
	// Brave 无预置密钥（需管理员自备 API Key，https://api-dashboard.search.brave.com 申请），默认停用
	{Name: "Brave Search", Type: "brave", BaseUrl: systemProviderBaseURL("brave"), Status: boolPtr(false), IsSystem: true},
	{Name: "Tavily", Type: "tavily", BaseUrl: systemProviderBaseURL("tavily"), ApiKey: seedTavilySearchKey, Status: boolPtr(false), IsSystem: true}, // 填入密钥后再启用
	// 文档解析：ApiKey 存 AK/AccessKeyId/AppID，ApiSecret 存 SK/AccessKeySecret/AppSecret。
	// 默认停用，管理员填完凭证后启用；具体用哪家由「默认文档解析服务」决定。
	{Name: "火山文档解析", Type: "volcengine_docparse", BaseUrl: systemProviderBaseURL("volcengine_docparse"), Status: boolPtr(false), IsSystem: true},
	{Name: "阿里云文档智能", Type: "aliyun_docmind", BaseUrl: systemProviderBaseURL("aliyun_docmind"), Status: boolPtr(false), IsSystem: true},
	{Name: "TextIn 合合信息", Type: "textin", BaseUrl: systemProviderBaseURL("textin"), Status: boolPtr(false), IsSystem: true},
	// 新安装的首选 OpenAI 兼容服务商。管理员自行填写专用密钥并添加支持的模型。
	{Name: defaultZhengxinProviderName, Type: model.ProviderTypeMuskLoveAI.String(), BaseUrl: systemProviderBaseURL("muskloveai"), Status: boolPtr(false), IsSystem: true},
}

func boolPtr(b bool) *bool {
	return &b
}

func Gorm(ctx context.Context) {
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(model.ModelProvider{})
	if err != nil {
		err = pkgerrors.Wrap(err, "注册 ModelProvider 表失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}

	err = global.GVA_DB.WithContext(ctx).AutoMigrate(model.Model{})
	if err != nil {
		err = pkgerrors.Wrap(err, "注册 Model 表失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}

	err = global.GVA_DB.WithContext(ctx).AutoMigrate(model.ModelDefault{})
	if err != nil {
		err = pkgerrors.Wrap(err, "注册 ModelDefault 表失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}

	// 初始化预设服务商
	initSystemProviders(ctx)

	// 合并历史上独立的「豆包」服务商到「火山引擎」
	mergeDoubaoIntoVolcengine(ctx)

	// 初始化预设模型目录（新服务器开箱即有完整模型；密钥/启用仍需管理员配置）
	initSystemModels(ctx)

	// 初始化 AI 搜索引擎目录（知乎默认启用、博查默认停用；agent web_search 按启用项分发）
	initSearchModels(ctx)

	// 初始化文档解析服务目录（火山默认启用，阿里云/TextIn 建好待切换）
	initDocParseModels(ctx)

	// 回填存量模型的计费单价（只补价全为 0 的，不覆盖管理员已调整的）
	backfillModelPrices(ctx)

	// Seedance 视频计费语义迁移：一口价/秒 → 720p 基准价 × 分辨率倍率
	migrateSeedanceVideoBasePrices(ctx)

	// 仅显式提供 NUWA_ZHENGXIN_API_KEY 时，在启动时配置 MuskLove AI。
	// 密钥只进本地数据库，不写入源码或 config.example.yaml。
	if err := bootstrapZhengxinFromEnv(ctx); err != nil {
		zap.L().Error("从环境变量初始化 MuskLove AI 模型失败", zap.Error(err))
	}
	// 可选千问引导：密钥仅从部署环境读取，不进入源码。
	if err := bootstrapDashScopeFromEnv(ctx); err != nil {
		zap.L().Error("从环境变量初始化千问模型失败", zap.Error(err))
	}

	// 初始化剩余默认模型配置。放在显式部署引导之后，让 fresh DB 可以
	// 优先使用明确配置的模型，保留管理员后续手动选择的默认项。
	initSystemDefaults(ctx)
}

// backfillModelPrices 给已存在的预置模型回填真实单价。
// 只更新「输入/输出/每小时价全为 0」的行——尊重管理员后续手动调整，幂等可重复。
func backfillModelPrices(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)
	updated := 0
	for name, p := range modelPrices {
		// 网关同名模型不继承其他服务商的价格。
		res := db.Model(&model.Model{}).
			Where("provider_id NOT IN (?)", db.Model(&model.ModelProvider{}).Select("id").Where("type = ?", model.ProviderTypeMuskLoveAI.String())).
			Where("name = ? AND input_price = 0 AND output_price = 0 AND hour_price = 0 AND image_price = 0 AND second_price = 0", name).
			Updates(map[string]any{
				"input_price": p.Input, "output_price": p.Output, "hour_price": p.Hour,
				"image_price": p.Image, "second_price": p.Second,
			})
		if res.Error == nil {
			updated += int(res.RowsAffected)
		}
	}
	// 旧版本曾把 Doubao Vision Embedding 预置为 0.5 元/百万 token。
	// 只迁移这个精确旧值，避免覆盖管理员已经调整过的价格。
	var volcengineProviderIDs []uint
	if err := db.Model(&model.ModelProvider{}).
		Where("type = ? AND is_system = ?", "volcengine", true).
		Pluck("id", &volcengineProviderIDs).Error; err != nil {
		zap.L().Error("查询火山服务商失败，跳过 Vision Embedding 单价迁移", zap.Error(err))
	} else if len(volcengineProviderIDs) > 0 {
		visionPriceResult := db.Model(&model.Model{}).
			Where(
				"provider_id IN ? AND name = ? AND input_price = ?",
				volcengineProviderIDs,
				"doubao-embedding-vision-251215",
				0.5,
			).
			Update("input_price", modelPrices["doubao-embedding-vision-251215"].Input)
		if visionPriceResult.Error != nil {
			zap.L().Error("迁移 Vision Embedding 单价失败", zap.Error(visionPriceResult.Error))
		} else {
			updated += int(visionPriceResult.RowsAffected)
		}
	}
	if updated > 0 {
		zap.L().Info(fmt.Sprintf("预置模型单价回填：更新 %d 个模型", updated))
	}
}

// seedanceLegacySecondPrices Seedance 视频行的「已知历史一口价」→「720p 基准价(官网 720p 价 ×2)」。
// 本版本起视频计费语义变为 SecondPrice(720p 基准) × 分辨率倍率，旧行保持一口价会导致
// 1080p/4K 档被放大成天价、480p 档错扣。legacy 记录旧版本的默认价格。
// 不在 legacy 列表中的值视为管理员有意自定价，不迁移。
var seedanceLegacySecondPrices = map[string]struct {
	legacy []float64
	target float64
}{
	"doubao-seedance-2-5-260628":      {legacy: []float64{2.0}, target: 3.024},
	"doubao-seedance-2-0-260128":      {legacy: []float64{1.5, 0.99, 2.0}, target: 1.988},
	"doubao-seedance-2-0-fast-260128": {legacy: []float64{0.7, 0.6, 2.0}, target: 1.198},
	"doubao-seedance-2-0-mini-260615": {legacy: []float64{1.0, 2.0}, target: 0.398},
}

// migrateSeedanceVideoBasePrices 仿照 Vision Embedding 单价迁移的先例：只迁移精确命中
// 已知历史值的火山 Seedance 视频行，幂等可重复（迁移后值不再命中 legacy 集合）。
func migrateSeedanceVideoBasePrices(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)
	var volcengineProviderIDs []uint
	if err := db.Model(&model.ModelProvider{}).
		Where("type = ?", "volcengine").
		Pluck("id", &volcengineProviderIDs).Error; err != nil {
		zap.L().Error("查询火山服务商失败，跳过 Seedance 视频基准价迁移", zap.Error(err))
		return
	}
	if len(volcengineProviderIDs) == 0 {
		return
	}
	migrated := 0
	for name, m := range seedanceLegacySecondPrices {
		res := db.Model(&model.Model{}).
			Where("provider_id IN ? AND name = ? AND model_type = ? AND second_price IN ?",
				volcengineProviderIDs, name, "video", m.legacy).
			Update("second_price", m.target)
		if res.Error != nil {
			zap.L().Error("迁移 Seedance 视频基准价失败", zap.String("model", name), zap.Error(res.Error))
			continue
		}
		migrated += int(res.RowsAffected)
	}
	if migrated > 0 {
		zap.L().Info(fmt.Sprintf("Seedance 视频基准价迁移：更新 %d 个模型为 720p 基准价", migrated))
	}
}

// mergeDoubaoIntoVolcengine 将历史安装中独立的「豆包(doubao)」服务商合并进「火山引擎(volcengine)」。
// 二者同为火山方舟(ark)接入、base_url 一致，没有单列两个服务商的必要。
func mergeDoubaoIntoVolcengine(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)

	var doubao model.ModelProvider
	if err := db.Where("type = ?", "doubao").First(&doubao).Error; err != nil {
		// 不存在(全新安装或已合并)，直接跳过
		return
	}

	var volc model.ModelProvider
	if err := db.Where("type = ?", "volcengine").First(&volc).Error; err != nil {
		// 火山引擎不存在则把豆包就地改名为火山引擎，避免丢数据
		if err := db.Model(&doubao).Updates(map[string]interface{}{"name": "火山引擎", "type": "volcengine"}).Error; err != nil {
			zap.L().Error(fmt.Sprintf("迁移豆包服务商为火山引擎失败: %v", err))
		} else {
			zap.L().Info("已将豆包服务商就地迁移为火山引擎")
		}
		return
	}

	// 把豆包下的模型迁移到火山引擎(同名模型则丢弃豆包侧重复项)
	var models []model.Model
	db.Where("provider_id = ?", doubao.ID).Find(&models)
	for _, m := range models {
		var cnt int64
		db.Model(&model.Model{}).Where("provider_id = ? AND name = ?", volc.ID, m.Name).Count(&cnt)
		if cnt > 0 {
			db.Delete(&model.Model{}, m.ID)
			continue
		}
		db.Model(&model.Model{}).Where("id = ?", m.ID).Update("provider_id", volc.ID)
	}

	// 火山引擎若未配置密钥/未启用，沿用豆包的(同为 ark key)
	updates := map[string]interface{}{}
	if volc.ApiKey == "" && doubao.ApiKey != "" {
		updates["api_key"] = doubao.ApiKey
	}
	if (volc.Status == nil || !*volc.Status) && doubao.Status != nil && *doubao.Status {
		updates["status"] = true
	}
	if len(updates) > 0 {
		if err := db.Model(&volc).Updates(updates).Error; err != nil {
			zap.L().Error(fmt.Sprintf("合并豆包密钥/状态到火山引擎失败: %v", err))
		}
	}

	// 删除历史豆包服务商
	if err := db.Delete(&model.ModelProvider{}, doubao.ID).Error; err != nil {
		zap.L().Error(fmt.Sprintf("删除历史豆包服务商失败: %v", err))
	} else {
		zap.L().Info("已合并豆包服务商到火山引擎")
	}
}

// initSystemProviders 初始化系统预设服务商
func initSystemProviders(ctx context.Context) {
	// 仅在服务商表完全为空时添加首选网关，升级时保留既有服务商、凭证和路由。
	var count int64
	err := global.GVA_DB.WithContext(ctx).Unscoped().Model(&model.ModelProvider{}).Count(&count).Error
	if err != nil {
		zap.L().Error("无法判断是否首次安装，跳过 MuskLove AI 预置", zap.Error(err))
	}
	for _, provider := range systemProviders {
		if provider.Type == model.ProviderTypeMuskLoveAI.String() && (err != nil || count != 0) {
			continue
		}
		var existing model.ModelProvider
		// 按 type 查找，如果不存在则创建
		result := global.GVA_DB.WithContext(ctx).Where("type = ?", provider.Type).First(&existing)
		if result.Error != nil {
			if !stderrors.Is(result.Error, gorm.ErrRecordNotFound) {
				zap.L().Error(fmt.Sprintf("查询预设服务商 %s 失败: %v", provider.Name, result.Error))
				continue
			}
			// 不存在，创建新的
			if err := global.GVA_DB.WithContext(ctx).Create(&provider).Error; err != nil {
				zap.L().Error(fmt.Sprintf("创建预设服务商 %s 失败: %v", provider.Name, err))
			} else {
				zap.L().Info(fmt.Sprintf("创建预设服务商: %s", provider.Name))
			}
			continue
		}

		updates := map[string]interface{}{}
		if !existing.IsSystem {
			updates["is_system"] = true
		}

		if legacyBaseURL, ok := legacySystemProviderBaseURLs[provider.Type]; ok &&
			existing.BaseUrl == legacyBaseURL &&
			existing.BaseUrl != provider.BaseUrl {
			updates["base_url"] = provider.BaseUrl
		}

		if len(updates) > 0 {
			if err := global.GVA_DB.WithContext(ctx).Model(&existing).Updates(updates).Error; err != nil {
				zap.L().Error(fmt.Sprintf("更新预设服务商 %s 失败: %v", provider.Name, err))
			}
		}
	}
}

// initSearchModels 初始化「AI 搜索」引擎目录：知乎/博查各一条 search 类型模型。
// 用户诉求「只默认开启一个，开启知乎」→ 知乎模型 status=true、博查 status=false；
// agent 的 web_search 工具按 model_type=search 且 status=true 的模型(取最早创建的)选定当前引擎。
// 已存在(含软删)则尊重现状不重建，避免覆盖管理员在 UI 的启停调整。
func initSearchModels(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)
	searchSeeds := []struct {
		ProviderType string
		Name         string
		DisplayName  string
		Enabled      bool
	}{
		{"zhihu", "zhihu-search", "知乎搜索", true},
		{"bocha", "bocha-web-search", "博查 Web Search", true},
		// Brave 模型启用，但其 provider 无预置密钥——填了 Key 才会被 resolveSearchEngine 选中(engineFromModel 校验密钥)
		{"brave", "brave-web-search", "Brave Search", true},
		{"tavily", "tavily-search", "Tavily Search", true},
	}
	created := 0
	for _, sm := range searchSeeds {
		var provider model.ModelProvider
		if err := db.Where("type = ?", sm.ProviderType).First(&provider).Error; err != nil {
			continue // 对应服务商不存在则跳过
		}
		var cnt int64
		db.Unscoped().Model(&model.Model{}).
			Where("provider_id = ? AND name = ?", provider.ID, sm.Name).Count(&cnt)
		if cnt > 0 {
			continue // 已存在(含软删)：尊重现状，不重建
		}
		m := model.Model{
			ProviderId:   provider.ID,
			Name:         sm.Name,
			DisplayName:  sm.DisplayName,
			ModelType:    "search",
			Status:       boolPtr(sm.Enabled),
			Vision:       boolPtr(false),
			WebSearch:    boolPtr(false),
			FunctionCall: boolPtr(false),
			Reasoning:    boolPtr(false),
		}
		if err := db.Create(&m).Error; err != nil {
			zap.L().Error(fmt.Sprintf("创建搜索引擎 %s 失败: %v", sm.Name, err))
			continue
		}
		created++
	}
	if created > 0 {
		zap.L().Info(fmt.Sprintf("AI 搜索引擎目录初始化：新建 %d 个引擎", created))
	}
}

// initDocParseModels 初始化文档解析服务目录（知识库 PDF/扫描件转 Markdown）。
//
// 三家同为「每页计费」，PagePrice 填各家官方成本价（元/页），
// 实际向用户收多少 = PagePrice × 服务商 BillingMultiplier（默认 2 倍）。
// 默认启用火山（成本最低且直出 Markdown），另两家建好但停用，随时可在「模型管理」切换。
func initDocParseModels(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)
	seeds := []struct {
		ProviderType string
		Name         string
		DisplayName  string
		PagePrice    float64
		Enabled      bool
	}{
		// 火山 LAS「PDF文档解析(豆包)」：normal 0.02 元/页，detail(深度思考) 0.04 元/页
		{"volcengine_docparse", "las_pdf_parse_doubao", "火山 PDF 解析(豆包)", 0.02, true},
		{"volcengine_docparse", "las_pdf_parse_doubao_detail", "火山 PDF 解析(豆包·深度)", 0.04, false},
		// 阿里云文档智能「大模型版」：基础链路 0.02 元/页，增强链路 0.04 元/页
		{"aliyun_docmind", "docmind-llm-basic", "阿里云文档智能(基础链路)", 0.02, false},
		{"aliyun_docmind", "docmind-llm-enhanced", "阿里云文档智能(增强链路)", 0.04, false},
		// TextIn：套餐价约 0.042~0.05 元/页，取 0.045
		{"textin", "pdf_to_markdown", "TextIn PDF 转 Markdown", 0.045, false},
	}
	created := 0
	for _, sm := range seeds {
		var provider model.ModelProvider
		if err := db.Where("type = ?", sm.ProviderType).First(&provider).Error; err != nil {
			continue // 对应服务商不存在则跳过
		}
		var cnt int64
		db.Unscoped().Model(&model.Model{}).
			Where("provider_id = ? AND name = ?", provider.ID, sm.Name).Count(&cnt)
		if cnt > 0 {
			continue // 已存在(含软删)：尊重现状，不重建
		}
		m := model.Model{
			ProviderId:   provider.ID,
			Name:         sm.Name,
			DisplayName:  sm.DisplayName,
			ModelType:    "doc_parse",
			PagePrice:    sm.PagePrice,
			Status:       boolPtr(sm.Enabled),
			Vision:       boolPtr(false),
			WebSearch:    boolPtr(false),
			FunctionCall: boolPtr(false),
			Reasoning:    boolPtr(false),
		}
		if err := db.Create(&m).Error; err != nil {
			zap.L().Error(fmt.Sprintf("创建文档解析服务 %s 失败: %v", sm.Name, err))
			continue
		}
		created++
	}
	if created > 0 {
		zap.L().Info(fmt.Sprintf("文档解析服务目录初始化：新建 %d 个服务", created))
	}
}

// seedModel 预设模型目录条目（按服务商 type 关联）
type seedModel struct {
	ProviderType string
	Name         string
	DisplayName  string
	ModelType    string
	Vision       bool
	FunctionCall bool
	Reasoning    bool
}

// systemModels 预设模型目录（截至 2026-06 的当前阵容）。
// 仅作目录种子——api_key / 启用状态 / 是否走聚合网关由管理员在「模型管理」按环境配置。
var systemModels = []seedModel{
	// ===== 大语言模型 =====
	{"anthropic", "claude-opus-4-8", "Claude Opus 4.8", "llm", true, true, false},
	{"anthropic", "claude-opus-4-7", "Claude Opus 4.7", "llm", true, true, false},
	{"anthropic", "claude-sonnet-4-6", "Claude Sonnet 4.6", "llm", true, true, false},
	{"anthropic", "claude-haiku-4-5-20251001", "Claude Haiku 4.5", "llm", true, true, false},
	{"openai", "gpt-5.5", "GPT-5.5", "llm", true, true, false},
	{"openai", "gpt-5.2", "GPT-5.2", "llm", true, true, false},
	{"openai", "gpt-5-mini", "GPT-5 Mini", "llm", true, true, false},
	{"google", "gemini-3.1-pro-preview", "Gemini 3.1 Pro", "llm", true, true, false},
	{"google", "gemini-3.5-flash", "Gemini 3.5 Flash", "llm", true, true, false},
	{"deepseek", "deepseek-v4-pro", "DeepSeek V4 Pro", "llm", false, true, true},
	{"deepseek", "deepseek-v4-flash", "DeepSeek V4 Flash", "llm", false, true, true},
	{"minimax", "MiniMax-M3", "M3", "llm", true, true, false},
	{"minimax", "MiniMax-M2.7", "M2.7", "llm", true, true, false},
	// MiniMax 语音合成(TTS)模型，供「语音生成」页展示/管理
	{"minimax", "speech-2.8-hd", "旗舰·推荐", "voice", false, false, false},
	{"minimax", "speech-2.8-turbo", "旗舰·极速", "voice", false, false, false},
	{"minimax", "speech-2.6-hd", "高清·稳定", "voice", false, false, false},
	{"minimax", "speech-02-hd", "经典高清", "voice", false, false, false},
	{"zhipu", "glm-5", "GLM-5", "llm", false, true, false},
	{"zhipu", "glm-4.7", "GLM-4.7", "llm", false, true, false},
	{"volcengine", "doubao-seed-2-0-pro-260215", "doubao-2.0", "llm", true, true, true},
	{"volcengine", "doubao-1-5-pro-32k-250115", "doubao-1.5", "llm", false, true, true},
	{"volcengine", "doubao-seed-2-0-lite-260215", "doubao-2.0 Lite", "llm", true, true, false},
	{"volcengine", "doubao-seed-2-0-mini-260215", "doubao-2.0 Mini", "llm", true, true, false},
	{"volcengine", "doubao-seed-2-0-code-preview-260215", "doubao-2.0 Code", "llm", true, true, false},
	// ===== 图片 =====
	{"openai", "gpt-image-2", "GPT Image 2", "image", false, false, false},
	{"google", "gemini-3-pro-image-preview", "Nano Banana (Gemini 3 Pro Image)", "image", false, false, false},
	{"volcengine", "doubao-seedream-4-0-250828", "Seedream 4.0", "image", false, false, false},
	// ===== 视频 =====
	// Seedance 2.x(火山方舟视频模型)：原生支持首尾帧(role=first_frame/last_frame)、4-15s 可控时长；
	// 2.5 为音画一体新档(与 2.0 同一套 contents/generations/tasks 协议)。
	{"volcengine", "doubao-seedance-2-5-260628", "Seedance 2.5", "video", false, false, false},
	{"volcengine", "doubao-seedance-2-0-260128", "Seedance 2.0", "video", false, false, false},
	{"volcengine", "doubao-seedance-2-0-fast-260128", "Seedance 2.0 Fast", "video", false, false, false},
	{"volcengine", "doubao-seedance-2-0-mini-260615", "Seedance 2.0 Mini", "video", false, false, false},
	{"volcengine", "doubao-seedance-1-0-pro-250528", "Seedance 1.0 Pro", "video", false, false, false},
	{"metaso_h3", "MiniMax-H3", "MiniMax H3", "video", false, false, false},
	{"kie", "veo3", "Veo 3", "video", false, false, false},
	{"kie", "sora-2", "Sora 2", "video", false, false, false},
	// Grok Imagine(xAI 官方视频格式)：grok-imagine-video 文生/图生都行；
	// 1.5-preview 只做图生视频，不带参考图会被网关直接拒绝。
	{"grok", "grok-imagine-video", "Grok Imagine Video", "video", false, false, false},
	{"grok", "grok-imagine-video-1.5-preview", "Grok Imagine Video 1.5 (图生视频)", "video", false, false, false},
	// ===== 音乐 =====
	{"suno", "chirp-v5-5", "Suno v5.5", "music", false, false, false},
	{"suno", "chirp-v5", "Suno v5", "music", false, false, false},
	{"suno", "chirp-v4-5", "Suno v4.5", "music", false, false, false},
	// ===== 嵌入 =====
	{"openai", "text-embedding-3-small", "Embedding 3 Small", "embedding", false, false, false},
	{"openai", "text-embedding-3-large", "Embedding 3 Large", "embedding", false, false, false},
	{"zhipu", "embedding-3", "Embedding-3", "embedding", false, false, false},
	{"volcengine", "doubao-embedding-large-text-250515", "Doubao Embedding Large", "embedding", false, false, false},
	{"volcengine", "doubao-embedding-vision-251215", "Doubao Vision Embedding (多模态)", "embedding", false, false, false},
	{"siliconflow", "BAAI/bge-m3", "BGE-M3", "embedding", false, false, false},
	{"siliconflow", "Qwen/Qwen3-Embedding-8B", "Qwen3 Embedding 8B", "embedding", false, false, false},
	// ===== 重排 (rerank) =====
	{"volcengine_rerank", "doubao-seed-rerank", "Doubao Seed Rerank", "rerank", false, false, false},
	{"siliconflow", "BAAI/bge-reranker-v2-m3", "BGE Reranker v2 M3", "rerank", false, false, false},
	{"siliconflow", "Qwen/Qwen3-Reranker-8B", "Qwen3 Reranker 8B", "rerank", false, false, false},
	// ===== 语音识别 =====
	{"volcengine_asr", "seed-asr", "豆包语音识别 (Seed-ASR)", "asr", false, false, false},
	// ===== 图片识别 / OCR =====
	// DeepSeek-OCR：走 OpenAI 兼容 chat/completions + image_url，中英混排/表格/版面还原都稳。
	// 注意它只做「转写」，被问图片语义会胡编，所以归 ocr 类型而非 llm，不进对话模型选择器。
	{"siliconflow", "deepseek-ai/DeepSeek-OCR", "DeepSeek-OCR (识图转写)", "ocr", true, false, false},
}

var disabledSystemModelSeeds = map[string]struct{}{
	"MiniMax-H3": {},
}

func defaultSystemModelEnabled(name string) bool {
	_, disabled := disabledSystemModelSeeds[name]
	return !disabled
}

// multimodalEmbeddings 支持图片模态的嵌入模型(其余嵌入默认仅文本)
var multimodalEmbeddings = map[string]bool{
	"doubao-embedding-vision-251215": true,
}

// modelPrice 计费单价：Input/Output 元/百万token(llm/embedding)，Hour 元/小时(asr)，
// Image 元/张(文生图/图生图)，Second 元/秒(视频)。
type modelPrice struct {
	Input  float64
	Output float64
	Hour   float64
	Image  float64
	Second float64
}

// modelPrices 预置模型真实档位单价（元）。来源：各家官方报价，USD 按约 7.2 折算成人民币。
//   - 名称为本项目前瞻命名，按其对应「真实档位」定价（如 claude-opus-4-8 用 Claude Opus 档）。
//   - 仅作初始化/回填默认值；管理员可在「模型管理」按实际渠道(中转/官方)调整。
//   - 图片/视频/音乐/重排 不按 token 计费，价留 0。
var modelPrices = map[string]modelPrice{
	// 字段顺序：{输入, 输出, 每小时, 每张, 每秒}。USD 价按 ~7.2 折算，已于 2026-06 核对官方报价。
	// 大语言模型（元/百万token：输入, 输出）
	"claude-opus-4-8":                     {36, 180, 0, 0, 0},   // Opus 4.8 $5/$25
	"claude-opus-4-7":                     {36, 180, 0, 0, 0},   // Opus 4.7 $5/$25
	"claude-sonnet-4-6":                   {21.6, 108, 0, 0, 0}, // Sonnet 4.6 $3/$15
	"claude-haiku-4-5-20251001":           {7.2, 36, 0, 0, 0},   // Haiku 4.5 $1/$5
	"gpt-5.5":                             {9, 72, 0, 0, 0},     // GPT-5 档 $1.25/$10
	"gpt-5.2":                             {9, 72, 0, 0, 0},
	"gpt-5-mini":                          {1.8, 14.4, 0, 0, 0}, // GPT-5 mini $0.25/$2
	"gemini-3.1-pro-preview":              {9, 72, 0, 0, 0},     // Gemini Pro 档 $1.25/$10
	"gemini-3.5-flash":                    {2.2, 18, 0, 0, 0},   // Flash 档 $0.30/$2.5
	"deepseek-v4-pro":                     {12.5, 25, 0, 0, 0},  // DeepSeek V4 Pro $1.74/$3.48(标准价)
	"deepseek-v4-flash":                   {1.0, 2.0, 0, 0, 0},  // DeepSeek V4 Flash $0.14/$0.28
	"MiniMax-M3":                          {2.2, 8.6, 0, 0, 0},  // MiniMax M3 $0.30/$1.20
	"MiniMax-M2.7":                        {1, 4, 0, 0, 0},
	"glm-5":                               {5, 18, 0, 0, 0}, // 智谱 GLM 旗舰档(2026 连续涨价后)
	"glm-4.7":                             {3, 10, 0, 0, 0},
	"doubao-seed-2-0-pro-260215":          {4, 16, 0, 0, 0},  // 豆包 Seed Pro 旗舰档(参考 2.1 Pro 6/30)
	"doubao-1-5-pro-32k-250115":           {0.8, 2, 0, 0, 0}, // 豆包 1.5-pro-32k 实价
	"doubao-seed-2-0-lite-260215":         {0.8, 2, 0, 0, 0},
	"doubao-seed-2-0-mini-260215":         {0.3, 0.6, 0, 0, 0},
	"doubao-seed-2-0-code-preview-260215": {1.2, 8, 0, 0, 0}, // 豆包 Seed Code 档 1.2/8
	// 嵌入（元/百万token：仅输入）
	"text-embedding-3-small":             {0.14, 0, 0, 0, 0}, // $0.02
	"text-embedding-3-large":             {0.94, 0, 0, 0, 0}, // $0.13
	"embedding-3":                        {0.5, 0, 0, 0, 0},
	"doubao-embedding-large-text-250515": {0.7, 0, 0, 0, 0},
	"doubao-embedding-vision-251215":     {0.7, 0, 0, 0, 0},
	"BAAI/bge-m3":                        {0, 0, 0, 0, 0}, // 硅基流动 bge-m3 免费
	"Qwen/Qwen3-Embedding-8B":            {0.5, 0, 0, 0, 0},
	// 语音识别（元/小时）
	"seed-asr": {0, 0, 1.2, 0, 0},
	// 图片识别 / OCR（元/百万token：输入, 输出）
	"deepseek-ai/DeepSeek-OCR": {0, 0, 0, 0, 0}, // 硅基流动 DeepSeek-OCR 当前免费；若上游转收费，管理员在「图片识别」页按实价改
	// 文生图/图生图（元/张）
	"doubao-seedream-4-0-250828": {0, 0, 0, 0.2, 0}, // Seedream 4.0 官方 0.2元/张
	"gpt-image-2":                {0, 0, 0, 0.3, 0}, // GPT Image 2 约 $0.04/张
	"gemini-3-pro-image-preview": {0, 0, 0, 0.5, 0}, // Nano Banana Pro 约 $0.067/张
	// 视频生成（元/秒）。Seedance 为 720p 基准售价 = 已确认官方 720p 单价 ×2；其他档位在 billing.go 折算。
	"doubao-seedance-2-5-260628":      {0, 0, 0, 0, 3.024}, // 1.512×2
	"doubao-seedance-2-0-mini-260615": {0, 0, 0, 0, 0.398}, // 0.199×2
	"doubao-seedance-2-0-260128":      {0, 0, 0, 0, 1.988}, // 0.994×2
	"doubao-seedance-2-0-fast-260128": {0, 0, 0, 0, 1.198}, // 0.599×2
	"doubao-seedance-1-0-pro-250528":  {0, 0, 0, 0, 1.0},   // Seedance 约 1元/秒
	"MiniMax-H3":                      {0, 0, 0, 0, 0.2},   // 企业官网统一售价 0.20 元/秒
	"veo3":                            {0, 0, 0, 0, 3.0},   // Veo 3 $0.40/秒
	"sora-2":                          {0, 0, 0, 0, 1.5},   // Sora 2 storyboard
	// Grok Imagine 按秒计费，实测 720p 约 $0.07/秒(480p 约 $0.05)；走中转还要叠渠道倍率，管理员按账单校准。
	"grok-imagine-video":             {0, 0, 0, 0, 0.5},
	"grok-imagine-video-1.5-preview": {0, 0, 0, 0, 0.5},
}

// initSystemModels 幂等初始化预设模型目录。
// 用 Unscoped 计数判重：已存在或已被软删的模型都不会被重建，避免覆盖管理员的删除/调整。
func initSystemModels(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)
	created := 0
	for _, sm := range systemModels {
		var provider model.ModelProvider
		if err := db.Where("type = ?", sm.ProviderType).First(&provider).Error; err != nil {
			continue // 对应服务商不存在则跳过
		}
		var cnt int64
		db.Unscoped().Model(&model.Model{}).
			Where("provider_id = ? AND name = ?", provider.ID, sm.Name).Count(&cnt)
		if cnt > 0 {
			continue // 已存在(含软删)：尊重现状，不重建
		}
		// 嵌入模型标注模态：默认仅文本，多模态(支持图片)模型单列
		modalities := ""
		if sm.ModelType == "embedding" {
			modalities = "text"
			if multimodalEmbeddings[sm.Name] {
				modalities = "text,image"
			}
		}
		m := model.Model{
			ProviderId:   provider.ID,
			Name:         sm.Name,
			DisplayName:  sm.DisplayName,
			ModelType:    sm.ModelType,
			Status:       boolPtr(defaultSystemModelEnabled(sm.Name)),
			Vision:       boolPtr(sm.Vision),
			WebSearch:    boolPtr(false),
			FunctionCall: boolPtr(sm.FunctionCall),
			Reasoning:    boolPtr(sm.Reasoning),
			Modalities:   modalities,
		}
		if p, ok := modelPrices[sm.Name]; ok {
			m.InputPrice, m.OutputPrice, m.HourPrice = p.Input, p.Output, p.Hour
			m.ImagePrice, m.SecondPrice = p.Image, p.Second
		}
		if err := db.Create(&m).Error; err != nil {
			zap.L().Error(fmt.Sprintf("创建预设模型 %s 失败: %v", sm.Name, err))
			continue
		}
		created++
	}
	if created > 0 {
		zap.L().Info(fmt.Sprintf("预设模型目录初始化：新建 %d 个模型", created))
	}
}

// initSystemDefaults 幂等初始化默认模型配置。
// 新安装在启用首个 MuskLove AI 模型时补齐对话与快速模型，旧库保留原有默认逻辑。
func initSystemDefaults(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)
	defaults := []struct {
		Key       string
		ModelName string
	}{
		{model.DefaultKeyLLM, "deepseek-v4-pro"},
		{model.DefaultKeyFast, "deepseek-v4-flash"},
		{model.DefaultKeySearch, "zhihu-search"}, // 默认搜索引擎=知乎(agent web_search)
		// 默认文档解析=火山(0.02元/页，三家里最便宜且直出 Markdown)
		{model.DefaultKeyDocParse, "las_pdf_parse_doubao"},
	}
	var preferred int64
	if err := db.Model(&model.ModelProvider{}).
		Where("type = ? AND is_system = ?", model.ProviderTypeMuskLoveAI.String(), true).
		Count(&preferred).Error; err != nil {
		zap.L().Error("查询预置服务商失败", zap.Error(err))
		return
	}
	for _, d := range defaults {
		if preferred > 0 && (d.Key == model.DefaultKeyLLM || d.Key == model.DefaultKeyFast) {
			continue
		}
		var cnt int64
		db.Model(&model.ModelDefault{}).Where("\"key\" = ?", d.Key).Count(&cnt)
		if cnt > 0 {
			continue // 已配置则不覆盖
		}
		var m model.Model
		if err := db.Where("name = ?", d.ModelName).First(&m).Error; err != nil {
			continue // 模型不存在(理论上 initSystemModels 已建)则跳过
		}
		// 软删行仍占着唯一索引 idx_mm_default_key，裸 INSERT 会永远 duplicate key
		var ghost model.ModelDefault
		if err := db.Unscoped().Where("\"key\" = ?", d.Key).First(&ghost).Error; err == nil {
			if err := db.Unscoped().Model(&model.ModelDefault{}).Where("id = ?", ghost.ID).
				Updates(map[string]any{"deleted_at": nil, "model_id": m.ID}).Error; err != nil {
				zap.L().Error(fmt.Sprintf("恢复默认模型(%s)失败: %v", d.Key, err))
				continue
			}
			zap.L().Info(fmt.Sprintf("已恢复被删除的默认模型 %s = %s", d.Key, d.ModelName))
			continue
		}
		if err := db.Create(&model.ModelDefault{Key: d.Key, ModelId: m.ID}).Error; err != nil {
			zap.L().Error(fmt.Sprintf("初始化默认模型(%s)失败: %v", d.Key, err))
			continue
		}
		zap.L().Info(fmt.Sprintf("已设默认模型 %s = %s", d.Key, d.ModelName))
	}
}
