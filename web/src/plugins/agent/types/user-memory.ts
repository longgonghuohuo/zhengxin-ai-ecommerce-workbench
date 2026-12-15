/** 用户全局记忆（类 Claude Memory）：每位用户一篇跨会话的私有记忆文档 */
export interface UserMemory {
  ID: number
  content: string
  /** 来源：manual 手动编辑 / auto 自动沉淀 */
  source?: string | null
  /** 记忆开关：关闭后不注入对话、也不再自动沉淀 */
  enabled?: boolean | null
  CreatedAt?: string
  UpdatedAt?: string
}

/** 保存用户全局记忆请求（字段为 undefined 表示不修改） */
export interface SaveUserMemoryRequest {
  content?: string
  enabled?: boolean
}
