export interface MessageToolCall {
  id: string
  type: string
  function?: {
    name: string
    arguments: string
  }
  name?: string
  arguments?: string
  output?: string
}

/**
 * MessageStep 是「执行时间线」的一步：一段推理文本，或一次工具调用，按发生顺序排列。
 * 与后端 agent_message.steps(jsonb) 一一对应（{type, text?, name?, arguments?, output?}），
 * 流式时前端按 reasoning / tool_start / tool_end 事件自建，历史接口落库后直接返回。
 */
export type MessageStep =
  | {
      type: 'reasoning'
      text: string
      /** 快速模型生成的动作名摘要(思考中异步生成)；空则前端回退首句启发式 */
      summary?: string
    }
  | {
      /** 正文片段：与工具/推理按真实发生顺序穿插(模型「先说一句再调工具」时保序演示) */
      type: 'text'
      text: string
    }
  | {
      type: 'tool'
      name: string
      arguments?: string
      output?: string
      /** 仅流式自建时用于按 tool_start/tool_end 回填 output 定位，落库后不一定有 */
      id?: string
    }
  | {
      /** artifact 步：把 artifact 产出作为执行时间线的一步内联展示(类 Claude 交错流) */
      type: 'artifact'
      artifactId: string
      artifactVersion?: number
      artifactTitle?: string
      artifactType?: string
    }

export interface AgentMessage {
  /**
   * 前端运行时标识：后端 agent_message 的主键是 messageID(uuid)，没有数值 ID；
   * 该字段由前端乐观更新时用 Date.now() 拼装（流式增量按它定位气泡、列表 key 兜底），非后端字段。
   */
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  messageID?: string
  sessionID: string
  role: "user" | "assistant" | "system" | "tool"
  content?: string | null
  reasoningContent?: string | null
  reasoning_content?: string | null
  multi_content?: {
    type: string
    text?: string
    [key: string]: any
  }[] | null
  toolCalls?: MessageToolCall[] | null
  tool_calls?: MessageToolCall[] | null
  /** 执行时间线有序步骤（推理/工具按发生顺序），历史接口返回；流式自建在 extra.steps */
  steps?: MessageStep[] | null
  isStreaming?: boolean
  tokens?: {
    prompt?: number
    completion?: number
    total?: number
  } | null
  parentMessageID?: string | null
  childMessageIDs?: string[]
  metadata?: any
  extra?: Record<string, any>
  isToolLoadingPlaceholder?: boolean
  /** 多 agent：产生该消息的发言 agent 名（单 agent 历史为空） */
  agentName?: string
  /** 多 agent：该条为「主管→专家」交接标记消息（历史还原交接胶囊用） */
  isTransferNotice?: boolean
  /** 多 agent：交接 from/to（仅交接标记消息有值） */
  transfer?: { from: string; to: string }
  /** 生成式 UI(A2UI)：本条为 render_ui 产出的 UI 消息 */
  isUI?: boolean
  /** 生成式 UI(A2UI)：解析后的 UI-JSON 组件树（后端历史平铺 ui 字段；也可能是原始字符串兜底） */
  ui?: unknown
}

export interface CreateMessageRequest {
  sessionID: string
  role: "user" | "assistant" | "system" | "tool"
  content?: string
  multi_content?: {
    type: string
    text?: string
    [key: string]: any
  }[]
  toolCalls?: MessageToolCall[]
}

export interface UpdateMessageRequest {
  messageID: string
  content?: string
  toolCalls?: MessageToolCall[]
}

export interface MessageSearch {
  page: number
  pageSize: number
  sessionID?: string
  role?: "user" | "assistant" | "system" | "tool"
  startCreatedAt?: string
  endCreatedAt?: string
}

export type MessageResponse = AgentMessage
