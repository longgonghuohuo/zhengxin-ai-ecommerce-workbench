import type { Agent, AgentCategoryGroup } from './agent'
import type { AgentSkill } from './agent-skill'

/**
 * 工作台聚合（GET /agent/getWorkbench）：
 * 我的私有智能体 + 可见共享智能体按一级分类分组 + 默认通用助手。
 * 注意：AI 工具入口清单由前端静态注册表按菜单权限过滤（config/workbench-tools.ts），不出后端。
 */
export interface Workbench {
  /** 当前用户创建的私有智能体（按使用频次排序，不含通用助手） */
  myAgents: Agent[]
  /** 当前用户的个人技能（private + 已启用）；和私有智能体一起放在「我的」区块 */
  mySkills?: AgentSkill[]
  /**
   * 企业智能体：一切对我可见的共享智能体（组织可见 + 获配 + 平台公用）按一级分类分组，
   * category 为 null = 其他；每组预览最多 12 个。来源差异看每个 agent 的 visibilityScope。
   */
  groups: AgentCategoryGroup[]
  /** 通用助手 UUID（输入框直接对话的兜底） */
  defaultAgentUUID: string
}

// ---------------------------------------------------------------------------
// 「最近生成」区块：跨插件只调 URL 不 import 其它插件代码，
// 这里只声明各来源接口的最小字段子集（字段名与后端 response 模型一一对应）。
// ---------------------------------------------------------------------------

/** GET /aiImageGen/aiImage/getAiImageList 列表项子集（ai_image_gen 插件 AiImageResponse） */
export interface RecentAiImageItem {
  ID: number
  CreatedAt: string
  status: 'pending' | 'processing' | 'completed' | 'failed'
  /** 生成结果图 URL 数组（后端解析 result_images JSON 而来） */
  resultImageList?: string[] | null
}

/** GET /aiImageGen/aiVideo/getAiVideoList 列表项子集（ai_image_gen 插件 AiVideoResponse） */
export interface RecentAiVideoItem {
  ID: number
  CreatedAt: string
  status: 'pending' | 'processing' | 'completed' | 'failed'
  /** 首帧图（图生视频时存在，可当封面；文生视频可能为空） */
  firstFrameUrl?: string
  /** 生成结果视频 URL 数组 */
  resultVideoList?: string[] | null
}

/** GET /digitalHuman/video/getVideoList 列表项子集（digital_human 插件 DhVideo） */
export interface RecentDhVideoItem {
  ID: number
  CreatedAt: string
  status: string
  title?: string
  /** 封面 URL */
  coverUrl?: string
  /** 成片 URL（已转七牛永久） */
  videoUrl?: string
}

/** 三来源归一化后的「最近生成」条目 */
export interface RecentCreation {
  /** 稳定 key（来源前缀 + ID） */
  key: string
  kind: 'image' | 'video'
  /** 缩略图（图片本体 / 视频封面）；视频无封面时留空，用 videoUrl 首帧兜底渲染 */
  thumbUrl?: string
  /** 视频地址（kind=video 且无封面时用 <video> 取首帧展示） */
  videoUrl?: string
  createdAt: string
  /** 对应工作台工具注册表的 key（点击跳该工具页） */
  toolKey: string
  title?: string
}
