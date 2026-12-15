/**
 * Provider 配置数据
 *
 * 设计原则：
 * 1. Provider 基础信息（Logo、API 地址）- 相对稳定，硬编码
 * 2. 推荐模型 - 仅作为参考/快速选择，用户可输入任意模型名
 * 3. 帮助链接 - 方便用户获取 API Key 和查看文档
 */

// ==================== 类型定义 ====================

export type ProviderId =
  | 'muskloveai'
  | 'openai'
  | 'anthropic'
  | 'google'
  | 'deepseek'
  | 'zhipu'
  | 'minimax'
  | 'metaso_h3'
  | 'baidu'
  | 'volcengine'
  | 'ollama'
  | 'groq'
  | 'grok'
  | 'openrouter'
  | 'siliconflow'
  | 'moonshot'
  | 'yi'
  | 'kie'
  | 'suno'
  | 'volcengine_asr'
  | 'volcengine_rerank'
  | 'skyhuman'
  | 'custom'

export type ModelType = 'llm' | 'embedding' | 'rerank' | 'image' | 'video' | 'music' | 'asr'

export interface RecommendedModel {
  /** 模型 ID，用于 API 调用 */
  id: string
  /** 展示名称 */
  name: string
  /** 模型类型 */
  type: ModelType
  /** 视觉能力 */
  vision?: boolean
  /** 联网搜索 */
  webSearch?: boolean
  /** 工具调用/函数调用 */
  functionCall?: boolean
  /** 推理能力 (如 o1, DeepSeek R1) */
  reasoning?: boolean
}

export interface ProviderWebsites {
  /** 官方网站 */
  official?: string
  /** API Key 获取页面 */
  apiKey?: string
  /** 文档地址 */
  docs?: string
  /** 模型列表页面 */
  models?: string
  /** 定价页面 */
  pricing?: string
}

export interface ProviderConfig {
  /** Provider ID */
  id: ProviderId
  /** 显示名称 */
  name: string
  /** 简短描述 */
  description: string
  /** 默认 API 地址 */
  apiHost: string
  /** API 凭证字段名，未配置时显示通用名称 */
  apiKeyLabel?: string
  /** API 凭证输入提示 */
  apiKeyPlaceholder?: string
  /** API 凭证格式说明 */
  apiKeyHint?: string
  /** 是否系统预置 */
  isSystem: boolean
  /** 相关链接 */
  websites?: ProviderWebsites
  /** 推荐模型（仅作参考） */
  models?: RecommendedModel[]
}

// ==================== Provider 配置数据 ====================

const VOLCENGINE_IAM_KEY_MANAGEMENT_URL = 'https://console.volcengine.com/iam/keymanage/'

export const PROVIDERS: Record<ProviderId, ProviderConfig> = {
  muskloveai: {
    id: 'muskloveai',
    name: 'MuskLove AI',
    description: 'OpenAI 兼容接口',
    apiHost: 'https://api.muskloveai.com/v1',
    apiKeyLabel: 'MuskLove AI 专用密钥',
    apiKeyPlaceholder: '输入 MuskLove AI 的 API 密钥',
    apiKeyHint: '请核对账号支持的模型和启用状态。可在「默认配置」中查看或更换模型。',
    isSystem: true,
    websites: { official: 'https://api.muskloveai.com' },
  },

  openai: {
    id: 'openai',
    name: 'OpenAI',
    description: 'GPT-5, GPT-4o, o3, o1, DALL·E',
    apiHost: 'https://api.openai.com/v1',
    isSystem: true,
    websites: {
      official: 'https://openai.com',
      apiKey: 'https://platform.openai.com/api-keys',
      docs: 'https://platform.openai.com/docs',
      models: 'https://platform.openai.com/docs/models',
      pricing: 'https://openai.com/pricing',
    },
    models: [
      // GPT-5 系列 (2025)
      { id: 'gpt-5', name: 'GPT-5', type: 'llm', vision: true, functionCall: true },
      { id: 'gpt-5-mini', name: 'GPT-5 Mini', type: 'llm', vision: true, functionCall: true },
      // GPT-4.1 系列 (2025, 1M context)
      { id: 'gpt-4.1', name: 'GPT-4.1', type: 'llm', vision: true, functionCall: true },
      { id: 'gpt-4.1-mini', name: 'GPT-4.1 Mini', type: 'llm', vision: true, functionCall: true },
      { id: 'gpt-4.1-nano', name: 'GPT-4.1 Nano', type: 'llm', functionCall: true },
      // GPT-4o 系列
      { id: 'gpt-4o', name: 'GPT-4o', type: 'llm', vision: true, functionCall: true },
      { id: 'gpt-4o-mini', name: 'GPT-4o Mini', type: 'llm', vision: true, functionCall: true },
      // o 系列推理模型
      { id: 'o3', name: 'o3', type: 'llm', vision: true, functionCall: true, reasoning: true },
      { id: 'o4-mini', name: 'o4 Mini', type: 'llm', vision: true, functionCall: true, reasoning: true },
      { id: 'o1', name: 'o1', type: 'llm', reasoning: true },
      { id: 'o1-mini', name: 'o1 Mini', type: 'llm', reasoning: true },
      // Embedding
      { id: 'text-embedding-3-large', name: 'Embedding 3 Large', type: 'embedding' },
      { id: 'text-embedding-3-small', name: 'Embedding 3 Small', type: 'embedding' },
      // Image
      { id: 'gpt-image-2', name: 'GPT Image 2', type: 'image' },
      { id: 'gpt-image-1', name: 'GPT Image 1', type: 'image' },
      { id: 'dall-e-3', name: 'DALL·E 3', type: 'image' },
    ],
  },

  anthropic: {
    id: 'anthropic',
    name: 'Anthropic',
    description: 'Claude Opus 4.5, Claude Sonnet 4.5, Claude 3.5',
    apiHost: 'https://api.anthropic.com/v1',
    isSystem: true,
    websites: {
      official: 'https://anthropic.com',
      apiKey: 'https://console.anthropic.com/settings/keys',
      docs: 'https://docs.anthropic.com',
      models: 'https://docs.anthropic.com/en/docs/about-claude/models',
      pricing: 'https://www.anthropic.com/pricing',
    },
    models: [
      // Claude 4.5 系列 (2025)
      { id: 'claude-opus-4-5-20251101', name: 'Claude Opus 4.5', type: 'llm', vision: true, functionCall: true, reasoning: true },
      { id: 'claude-sonnet-4-5-20250901', name: 'Claude Sonnet 4.5', type: 'llm', vision: true, functionCall: true },
      // Claude 4 系列
      { id: 'claude-sonnet-4-20250514', name: 'Claude Sonnet 4', type: 'llm', vision: true, functionCall: true },
      // Claude 3.5 系列
      { id: 'claude-3-5-sonnet-20241022', name: 'Claude 3.5 Sonnet', type: 'llm', vision: true, functionCall: true },
      { id: 'claude-3-5-haiku-20241022', name: 'Claude 3.5 Haiku', type: 'llm', vision: true, functionCall: true },
      // Claude 3 系列
      { id: 'claude-3-opus-20240229', name: 'Claude 3 Opus', type: 'llm', vision: true, functionCall: true },
    ],
  },

  google: {
    id: 'google',
    name: 'Google',
    description: 'Gemini 2.5, Gemini 2.0 系列',
    apiHost: 'https://generativelanguage.googleapis.com/v1beta',
    isSystem: true,
    websites: {
      official: 'https://ai.google.dev',
      apiKey: 'https://aistudio.google.com/app/apikey',
      docs: 'https://ai.google.dev/docs',
      models: 'https://ai.google.dev/gemini-api/docs/models/gemini',
      pricing: 'https://ai.google.dev/pricing',
    },
    models: [
      // Gemini 2.5 系列 (2025, thinking models)
      { id: 'gemini-2.5-pro', name: 'Gemini 2.5 Pro', type: 'llm', vision: true, functionCall: true, reasoning: true },
      { id: 'gemini-2.5-flash', name: 'Gemini 2.5 Flash', type: 'llm', vision: true, functionCall: true, reasoning: true },
      // Gemini 2.0 系列
      { id: 'gemini-2.0-flash', name: 'Gemini 2.0 Flash', type: 'llm', vision: true, functionCall: true },
      { id: 'gemini-2.0-flash-lite', name: 'Gemini 2.0 Flash Lite', type: 'llm', vision: true, functionCall: true },
      // Gemini 1.5 系列
      { id: 'gemini-1.5-pro', name: 'Gemini 1.5 Pro', type: 'llm', vision: true, functionCall: true },
      { id: 'gemini-1.5-flash', name: 'Gemini 1.5 Flash', type: 'llm', vision: true, functionCall: true },
      // Embedding
      { id: 'text-embedding-004', name: 'Text Embedding 004', type: 'embedding' },
      // Image (Nano Banana = Gemini 原生图像)
      { id: 'gemini-3-pro-image-preview', name: 'Nano Banana (Gemini 3 Pro Image)', type: 'image' },
      { id: 'gemini-2.5-flash-image-preview', name: 'Gemini 2.5 Flash Image', type: 'image' },
    ],
  },

  deepseek: {
    id: 'deepseek',
    name: 'DeepSeek',
    description: 'DeepSeek-V3.1, DeepSeek-R1, V3',
    apiHost: 'https://api.deepseek.com',
    isSystem: true,
    websites: {
      official: 'https://deepseek.com',
      apiKey: 'https://platform.deepseek.com/api_keys',
      docs: 'https://platform.deepseek.com/api-docs',
      models: 'https://platform.deepseek.com/api-docs/zh-cn/',
      pricing: 'https://platform.deepseek.com/api-docs/zh-cn/pricing',
    },
    models: [
      // V3.1 混合模型 (2025)
      { id: 'deepseek-chat', name: 'DeepSeek Chat (V3.1)', type: 'llm', functionCall: true },
      // R1 推理模型
      { id: 'deepseek-reasoner', name: 'DeepSeek Reasoner (R1)', type: 'llm', functionCall: true, reasoning: true },
    ],
  },

  zhipu: {
    id: 'zhipu',
    name: '智谱 AI',
    description: 'GLM-4.7, GLM-4.6V, CogView, CogVideo',
    apiHost: 'https://open.bigmodel.cn/api/paas/v4',
    isSystem: true,
    websites: {
      official: 'https://www.zhipuai.cn',
      apiKey: 'https://open.bigmodel.cn/usercenter/apikeys',
      docs: 'https://open.bigmodel.cn/dev/api',
      models: 'https://open.bigmodel.cn/dev/api#language',
      pricing: 'https://open.bigmodel.cn/pricing',
    },
    models: [
      // GLM-4.7 (2025 最新)
      { id: 'glm-4.7', name: 'GLM-4.7', type: 'llm', functionCall: true, webSearch: true },
      // GLM-4.6V 多模态视觉
      { id: 'glm-4.6v', name: 'GLM-4.6V', type: 'llm', vision: true, functionCall: true },
      // GLM-4 系列
      { id: 'glm-4-plus', name: 'GLM-4 Plus', type: 'llm', functionCall: true, webSearch: true },
      { id: 'glm-4-flash', name: 'GLM-4 Flash', type: 'llm', functionCall: true },
      { id: 'glm-4v-plus', name: 'GLM-4V Plus', type: 'llm', vision: true, functionCall: true },
      // Embedding & 生成
      { id: 'embedding-3', name: 'Embedding 3', type: 'embedding' },
      { id: 'cogview-3-plus', name: 'CogView 3 Plus', type: 'image' },
      { id: 'cogvideox', name: 'CogVideoX', type: 'video' },
    ],
  },

  minimax: {
    id: 'minimax',
    name: 'MiniMax',
    description: 'abab6.5 系列模型',
    apiHost: 'https://api.minimaxi.com/v1',
    isSystem: true,
    websites: {
      official: 'https://www.minimaxi.com',
      apiKey: 'https://platform.minimaxi.com/user-center/basic-information/interface-key',
      docs: 'https://platform.minimaxi.com/document/Announcement',
      models: 'https://platform.minimaxi.com/document/Models',
    },
    models: [
      { id: 'abab6.5s-chat', name: 'abab6.5s Chat', type: 'llm', functionCall: true },
      { id: 'abab6.5g-chat', name: 'abab6.5g Chat', type: 'llm', functionCall: true },
      { id: 'embo-01', name: 'Embo 01', type: 'embedding' },
    ],
  },

  metaso_h3: {
    id: 'metaso_h3',
    name: '秘塔 MiniMax H3',
    description: '秘塔 MiniMax H3 视频生成服务',
    apiHost: 'https://metaso.cn/api/minimax',
    isSystem: true,
    websites: {
      official: 'https://metaso.cn/minimax-h3',
      apiKey: 'https://metaso.cn/minimax-h3-console',
      docs: 'https://platform.minimaxi.com/docs/api-reference/video-generation-v2-create',
      models: 'https://metaso.cn/minimax-h3',
      pricing: 'https://metaso.cn/minimax-h3#pricing',
    },
    models: [{ id: 'MiniMax-H3', name: 'MiniMax H3', type: 'video' }],
  },

  baidu: {
    id: 'baidu',
    name: '百度云',
    description: '文心一言 ERNIE 系列',
    apiHost: 'https://aip.baidubce.com/rpc/2.0/ai_custom/v1/wenxinworkshop',
    isSystem: true,
    websites: {
      official: 'https://cloud.baidu.com/product/wenxinworkshop',
      apiKey: 'https://console.bce.baidu.com/qianfan/ais/console/applicationConsole/application',
      docs: 'https://cloud.baidu.com/doc/WENXINWORKSHOP/index.html',
      models: 'https://cloud.baidu.com/doc/WENXINWORKSHOP/s/Nlks5zkzu',
    },
    models: [
      { id: 'ernie-4.0-8k', name: 'ERNIE 4.0 8K', type: 'llm', functionCall: true },
      { id: 'ernie-4.0-turbo-8k', name: 'ERNIE 4.0 Turbo', type: 'llm', functionCall: true },
      { id: 'ernie-3.5-8k', name: 'ERNIE 3.5 8K', type: 'llm', functionCall: true },
      { id: 'ernie-speed-128k', name: 'ERNIE Speed 128K', type: 'llm', functionCall: true },
    ],
  },

  volcengine: {
    id: 'volcengine',
    name: '火山引擎',
    description: '火山引擎大模型服务',
    apiHost: 'https://ark.cn-beijing.volces.com/api/v3',
    isSystem: true,
    websites: {
      official: 'https://www.volcengine.com/product/ark',
      apiKey: 'https://console.volcengine.com/ark/region:ark+cn-beijing/apiKey',
      docs: 'https://www.volcengine.com/docs/82379/1099455',
    },
    models: [
      // 大语言模型 (豆包 Doubao，经火山方舟 ark 接入)
      { id: 'doubao-pro-32k', name: 'Doubao Pro 32K', type: 'llm', functionCall: true },
      { id: 'doubao-pro-128k', name: 'Doubao Pro 128K', type: 'llm', functionCall: true },
      { id: 'doubao-lite-32k', name: 'Doubao Lite 32K', type: 'llm', functionCall: true },
      // 图片 (Seedream)
      { id: 'doubao-seedream-4-0-250828', name: 'Seedream 4.0', type: 'image' },
      // 视频 (Seedance)
      { id: 'doubao-seedance-2-5-260628', name: 'Seedance 2.5', type: 'video' },
      { id: 'doubao-seedance-2-0-260128', name: 'Seedance 2.0', type: 'video' },
      { id: 'doubao-seedance-2-0-fast-260128', name: 'Seedance 2.0 Fast', type: 'video' },
      { id: 'doubao-seedance-2-0-mini-260615', name: 'Seedance 2.0 Mini', type: 'video' },
      { id: 'doubao-seedance-1-0-pro-250528', name: 'Seedance 1.0 Pro', type: 'video' },
      // 嵌入
      { id: 'doubao-embedding-large-text-250515', name: 'Doubao Embedding Large', type: 'embedding' },
      // 语音识别 (Seed-ASR)
      { id: 'seed-asr', name: '豆包语音识别 (Seed-ASR)', type: 'asr' },
    ],
  },

  ollama: {
    id: 'ollama',
    name: 'Ollama',
    description: '本地部署开源模型',
    apiHost: 'http://localhost:11434/v1',
    isSystem: true,
    websites: {
      official: 'https://ollama.com',
      docs: 'https://github.com/ollama/ollama/blob/main/docs/api.md',
      models: 'https://ollama.com/library',
    },
    models: [
      { id: 'llama3.3', name: 'Llama 3.3', type: 'llm', functionCall: true },
      { id: 'qwen2.5', name: 'Qwen 2.5', type: 'llm', functionCall: true },
      { id: 'deepseek-r1', name: 'DeepSeek R1', type: 'llm', reasoning: true },
      { id: 'llava', name: 'LLaVA', type: 'llm', vision: true },
      { id: 'nomic-embed-text', name: 'Nomic Embed Text', type: 'embedding' },
    ],
  },

  groq: {
    id: 'groq',
    name: 'Groq',
    description: '超快推理 LPU 云服务',
    apiHost: 'https://api.groq.com/openai/v1',
    isSystem: true,
    websites: {
      official: 'https://groq.com',
      apiKey: 'https://console.groq.com/keys',
      docs: 'https://console.groq.com/docs/quickstart',
      models: 'https://console.groq.com/docs/models',
    },
    models: [
      { id: 'llama-3.3-70b-versatile', name: 'Llama 3.3 70B', type: 'llm', functionCall: true },
      { id: 'llama-3.1-8b-instant', name: 'Llama 3.1 8B Instant', type: 'llm', functionCall: true },
      { id: 'mixtral-8x7b-32768', name: 'Mixtral 8x7B', type: 'llm', functionCall: true },
      { id: 'deepseek-r1-distill-llama-70b', name: 'DeepSeek R1 Distill 70B', type: 'llm', reasoning: true },
    ],
  },

  grok: {
    id: 'grok',
    name: 'Grok',
    description: 'xAI Grok 4 / Grok 2 对话，Grok Imagine 视频生成',
    apiHost: 'https://api.x.ai/v1',
    isSystem: true,
    websites: {
      official: 'https://x.ai',
      apiKey: 'https://console.x.ai',
      docs: 'https://docs.x.ai',
    },
    models: [
      // Grok 4 (2025)
      { id: 'grok-4', name: 'Grok 4', type: 'llm', vision: true, functionCall: true, webSearch: true, reasoning: true },
      { id: 'grok-4-1-fast-reasoning', name: 'Grok 4 Fast Reasoning', type: 'llm', functionCall: true, reasoning: true },
      // Grok 2
      { id: 'grok-2', name: 'Grok 2', type: 'llm', functionCall: true },
      { id: 'grok-2-vision', name: 'Grok 2 Vision', type: 'llm', vision: true, functionCall: true },
      // 视频 (Grok Imagine，走 xAI 官方视频格式；1.5-preview 仅图生视频)
      { id: 'grok-imagine-video', name: 'Grok Imagine Video', type: 'video' },
      { id: 'grok-imagine-video-1.5-preview', name: 'Grok Imagine Video 1.5 (图生视频)', type: 'video' },
    ],
  },

  openrouter: {
    id: 'openrouter',
    name: 'OpenRouter',
    description: '模型聚合平台，支持多家模型',
    apiHost: 'https://openrouter.ai/api/v1',
    isSystem: true,
    websites: {
      official: 'https://openrouter.ai',
      apiKey: 'https://openrouter.ai/settings/keys',
      docs: 'https://openrouter.ai/docs/quick-start',
      models: 'https://openrouter.ai/docs/models',
      pricing: 'https://openrouter.ai/docs/models',
    },
    models: [
      { id: 'openai/gpt-4o', name: 'GPT-4o (via OpenRouter)', type: 'llm', vision: true, functionCall: true },
      { id: 'anthropic/claude-3.5-sonnet', name: 'Claude 3.5 Sonnet (via OpenRouter)', type: 'llm', vision: true, functionCall: true },
      { id: 'google/gemini-2.0-flash', name: 'Gemini 2.0 Flash (via OpenRouter)', type: 'llm', vision: true, functionCall: true },
      { id: 'deepseek/deepseek-r1', name: 'DeepSeek R1 (via OpenRouter)', type: 'llm', reasoning: true },
    ],
  },

  siliconflow: {
    id: 'siliconflow',
    name: 'SiliconFlow',
    description: '硅基流动，国内模型聚合',
    apiHost: 'https://api.siliconflow.cn/v1',
    isSystem: true,
    websites: {
      official: 'https://siliconflow.cn',
      apiKey: 'https://cloud.siliconflow.cn/account/ak',
      docs: 'https://docs.siliconflow.cn',
      models: 'https://docs.siliconflow.cn/docs/model-names',
    },
    models: [
      { id: 'deepseek-ai/DeepSeek-V3', name: 'DeepSeek V3', type: 'llm', functionCall: true },
      { id: 'deepseek-ai/DeepSeek-R1', name: 'DeepSeek R1', type: 'llm', reasoning: true },
      { id: 'Qwen/Qwen2.5-72B-Instruct', name: 'Qwen 2.5 72B', type: 'llm', functionCall: true },
      { id: 'BAAI/bge-m3', name: 'BGE-M3', type: 'embedding' },
      { id: 'Qwen/Qwen3-Embedding-8B', name: 'Qwen3 Embedding 8B', type: 'embedding' },
      { id: 'BAAI/bge-large-zh-v1.5', name: 'BGE Large 中文', type: 'embedding' },
    ],
  },

  moonshot: {
    id: 'moonshot',
    name: 'Moonshot',
    description: 'Kimi K2 大模型',
    apiHost: 'https://api.moonshot.cn/v1',
    isSystem: true,
    websites: {
      official: 'https://www.moonshot.cn',
      apiKey: 'https://platform.moonshot.cn/console/api-keys',
      docs: 'https://platform.moonshot.cn/docs',
      models: 'https://platform.moonshot.cn/docs/intro#模型列表',
    },
    models: [
      // Kimi K2 (2025)
      { id: 'kimi-k2-instruct', name: 'Kimi K2', type: 'llm', functionCall: true },
      { id: 'kimi-k2-thinking', name: 'Kimi K2 Thinking', type: 'llm', reasoning: true },
      // Moonshot V1 系列
      { id: 'moonshot-v1-8k', name: 'Moonshot V1 8K', type: 'llm', functionCall: true },
      { id: 'moonshot-v1-32k', name: 'Moonshot V1 32K', type: 'llm', functionCall: true },
      { id: 'moonshot-v1-128k', name: 'Moonshot V1 128K', type: 'llm', functionCall: true },
    ],
  },

  yi: {
    id: 'yi',
    name: '零一万物',
    description: 'Yi 系列大模型',
    apiHost: 'https://api.lingyiwanwu.com/v1',
    isSystem: true,
    websites: {
      official: 'https://www.lingyiwanwu.com',
      apiKey: 'https://platform.lingyiwanwu.com/apikeys',
      docs: 'https://platform.lingyiwanwu.com/docs',
    },
    models: [
      { id: 'yi-large', name: 'Yi Large', type: 'llm', functionCall: true },
      { id: 'yi-medium', name: 'Yi Medium', type: 'llm', functionCall: true },
      { id: 'yi-vision', name: 'Yi Vision', type: 'llm', vision: true },
    ],
  },

  kie: {
    id: 'kie',
    name: 'KIE',
    description: 'KIE.ai 聚合 视频/图片 生成 (Veo / Sora / Flux)',
    apiHost: 'https://api.kie.ai',
    isSystem: true,
    websites: {
      official: 'https://kie.ai',
      apiKey: 'https://kie.ai/api-key',
      docs: 'https://docs.kie.ai',
    },
    models: [
      // 视频
      { id: 'veo3', name: 'Veo 3', type: 'video' },
      { id: 'veo3-fast', name: 'Veo 3 Fast', type: 'video' },
      { id: 'sora-2', name: 'Sora 2', type: 'video' },
    ],
  },

  suno: {
    id: 'suno',
    name: 'Suno',
    description: 'Suno AI 音乐 / 歌曲生成',
    apiHost: 'https://api.wike.cc/api/suno',
    isSystem: true,
    websites: {
      official: 'https://suno.com',
      docs: 'https://suno.com',
    },
    models: [
      // 音乐
      { id: 'chirp-v5-5', name: 'Suno v5.5', type: 'music' },
      { id: 'chirp-v5', name: 'Suno v5', type: 'music' },
      { id: 'chirp-v4-5', name: 'Suno v4.5', type: 'music' },
    ],
  },

  volcengine_asr: {
    id: 'volcengine_asr',
    name: '火山语音识别',
    description: '火山引擎语音识别 (Seed-ASR / 豆包语音)，需要 AppID 与 Access Token',
    apiHost: 'https://openspeech.bytedance.com',
    apiKeyLabel: 'API 凭证 (AppID:Access Token)',
    apiKeyPlaceholder: 'appid:access-token[:resource-id 或 legacy-cluster]',
    apiKeyHint: '两段式凭证默认走 v3 录音文件识别 2.0；第三段可填其他资源 ID 或旧版 cluster。',
    isSystem: true,
    websites: {
      official: 'https://www.volcengine.com/product/voice-tech',
      apiKey: 'https://console.volcengine.com/speech/app',
      docs: 'https://www.volcengine.com/docs/6561',
    },
    models: [
      { id: 'seed-asr', name: '豆包语音识别 (Seed-ASR)', type: 'asr' },
    ],
  },

  volcengine_rerank: {
    id: 'volcengine_rerank',
    name: '火山重排',
    description: 'VikingDB Doubao Seed Rerank，使用账号级 AK/SK 签名鉴权',
    apiHost: 'https://api-knowledgebase.mlp.cn-beijing.volces.com',
    apiKeyLabel: 'Access Key ID (AK)',
    apiKeyPlaceholder: '输入火山引擎 Access Key ID',
    apiKeyHint: '此处填写 AK，下方填写对应 SK；不能使用方舟 Ark API Key。',
    isSystem: true,
    websites: {
      official: 'https://www.volcengine.com/product/vikingdb',
      apiKey: VOLCENGINE_IAM_KEY_MANAGEMENT_URL,
      docs: 'https://www.volcengine.com/docs/84313/2288345',
    },
    models: [
      { id: 'doubao-seed-rerank', name: 'Doubao Seed Rerank', type: 'rerank' },
    ],
  },

  // 数字人（独立能力，非媒体/音乐）：当前供应商为飞天；仅凭证管理，无对话模型，供「数字人」插件读取
  skyhuman: {
    id: 'skyhuman',
    name: '数字人',
    description: '数字人视频合成（当前供应商：飞天），仅凭证管理，无对话模型',
    apiHost: 'https://skyhumanapi.pilihu.vip',
    isSystem: true,
    websites: {
      official: 'https://skyhumanapi.pilihu.vip',
    },
    models: [],
  },

  custom: {
    id: 'custom',
    name: '自定义',
    description: '自定义 API 服务商',
    apiHost: '',
    isSystem: false,
    models: [],
  },
}

// ==================== 工具函数 ====================

/** 获取所有系统预置的 Provider 列表 */
export function getSystemProviders(): ProviderConfig[] {
  return Object.values(PROVIDERS).filter((p) => p.isSystem)
}

/** 根据 ID 获取 Provider 配置 */
export function getProvider(id: string): ProviderConfig | undefined {
  return PROVIDERS[id as ProviderId]
}

/** 根据名称模糊匹配 Provider */
export function matchProvider(name: string): ProviderConfig | undefined {
  const lower = name.toLowerCase()
  return Object.values(PROVIDERS).find(
    (p) =>
      p.id === lower ||
      p.name.toLowerCase() === lower ||
      p.name.toLowerCase().includes(lower) ||
      lower.includes(p.id)
  )
}

/** 获取 Provider 的推荐模型（按类型过滤） */
export function getRecommendedModels(
  providerId: string,
  modelType?: ModelType
): RecommendedModel[] {
  const provider = getProvider(providerId)
  if (!provider?.models) return []
  if (!modelType) return provider.models
  return provider.models.filter((m) => m.type === modelType)
}
