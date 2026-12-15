export interface ChatMessagePart {
  type: 'text' | 'image_url' | 'audio_url' | 'video_url' | 'file_url'
  text?: string
  url?: string
  name?: string
  image_url?: { URL: string }
  audio_url?: { URL: string }
  video_url?: { URL: string }
  file_url?: { URL: string }
}

export interface ChatRequest {
  sessionID?: string
  content: ChatMessagePart[] | string
  agentUUID: string
  reasoningMode?: 'off' | 'standard' | 'deep' | 'low' | 'medium' | 'high' | 'xhigh' | 'max'
  isNew?: boolean
  isDebug?: boolean // 是否为调试会话
  /** @专家：本轮强制由该专家(子agent)回答，传 agent 名或 uuid；空=不指定，行为不变 */
  targetAgent?: string
  /** 模型 override：用户在输入框切换了模型(>0)，覆盖默认模型；空或 0 = 用默认 */
  llmID?: number
  /** 开场变量值(key→填写值)：新会话首条消息携带，后端持久化到会话并渲染提示词 {{key}} */
  variables?: Record<string, string>
  /** 创作模式：空/'agent'=默认编排；其余各模态引导模型本轮直接调对应生成工具，
   *  后端按 creationMode 追加系统引导(image→image_generator / video→video_generator /
   *  music→music_generator / voice→voice_generator / digital_human→digital_human_generator)。 */
  creationMode?: 'agent' | 'image' | 'video' | 'music' | 'voice' | 'digital_human'
  /** 会话级临时启用的技能名(「+」菜单勾选)：叠加到 agent 配置之上，仅本会话生效 */
  sessionSkillNames?: string[]
  /** 会话级临时启用的连接器(MCP)ID：叠加到 agent 配置之上 */
  sessionMcpIDs?: number[]
  /** 联网搜索开关：省略/true=开启(默认)；false=本轮关闭，不挂 web_search 工具 */
  webSearch?: boolean
  /** 代码沙箱开关：省略=跟随 agent 默认；true/false=本会话显式开/关(code_interpreter/shell/file 工具) */
  sandbox?: boolean
  /** 浏览器开关：省略=跟随 agent 默认；true/false=本会话显式开/关(browser_navigate/click/type 等工具) */
  browser?: boolean
}

/** @专家：本会话当前可 @ 的专家(子agent) */
export interface SessionExpert {
  uuid: string
  name: string
  avatar: string
}

/**
 * 生成式 UI(A2UI) 节点 —— render_ui 工具下发的 UI-JSON 组件树。
 * 由 ChatUIView 用 shadcn 原生组件递归渲染，未知 type 安全跳过。
 */
export interface ChatUINode {
  type:
    | 'card'
    | 'column'
    | 'row'
    | 'text'
    | 'badge'
    | 'table'
    | 'keyValue'
    | 'button'
    | 'divider'
    | 'image'
    | 'question'
    | string
  // text
  text?: string
  variant?: string
  // card
  title?: string
  // table
  columns?: string[]
  rows?: Array<Array<string | number>>
  // keyValue
  items?: Array<{ key: string; value: string | number }>
  // button
  label?: string
  action?: string
  // question（AI 向用户提问：单选点击即回复；multiple=true 为多选 checkbox）
  question?: string
  options?: Array<string | { label?: string; value?: string; text?: string; action?: string }>
  multiple?: boolean
  // image
  src?: string
  alt?: string
  // 容器子节点
  children?: ChatUINode[]
  [key: string]: unknown
}

export interface ChatResponse {
  id: string
  text: string
  artifacts?: Array<{
    type: string
    content: string
  }>
  streamComplete?: boolean
}

export interface ChatSSEEvent {
  type:
    | 'data'
    | 'error'
    | 'tool_start'
    | 'tool_end'
    | 'tool_output'
    | 'tool_error'
    | 'tool_progress'
    | 'final_message'
    | 'session_info'
  payload: any
}

export interface ChatCallbacks {
  onOpen?: () => void
  onMessage: (event: ChatSSEEvent) => void
  onError: (error: any) => void
  onClose?: () => void
}
