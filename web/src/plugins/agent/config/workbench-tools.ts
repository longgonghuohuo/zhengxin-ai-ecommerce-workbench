import {
  AudioLines,
  Clapperboard,
  FileText,
  FolderOpen,
  ImagePlus,
  Image as ImageIcon,
  Layers,
  LineChart,
  MessageSquareText,
  MousePointerClick,
  Palette,
  Sparkles,
  type LucideIcon,
} from 'lucide-react'
import type { AgentCategoryGroup } from '../types/agent'
import type { MenuResponse } from '@/features/menu/types'

/**
 * AI 工具静态注册表（工作台落地页「AI 工具」区块）。
 *
 * 权限过滤不走后端：用 useRouterStore 的 menus（用户动态菜单树）按 menuName 匹配——
 * menuName 是后端 sys_base_menus.name（全局唯一，见各插件 initialize/menu.go），
 * 匹配不到 = 用户无该菜单权限 = 工具卡不渲染。
 *
 * path 仅作兜底：菜单 path 是父子相对拼接的（如 ai-image-gen 实际挂在 ai-gen 下，
 * 完整路径为 /ai-gen/ai-image-gen），真实可达路径以菜单树解析结果(resolvedPath)为准。
 */
export type WorkbenchToolGroup = 'image' | 'ops'

/** 工具箱分组（渲染顺序即此处顺序；组内无可见工具则整组隐藏） */
export const WORKBENCH_TOOL_GROUPS: { key: WorkbenchToolGroup; label: string }[] = [
  { key: 'image', label: '作图工具' },
  { key: 'ops', label: '运营与交付' },
]

export interface WorkbenchTool {
  key: string
  label: string
  description: string
  icon: LucideIcon
  /** 工具箱分组（作图 / 运营与交付）——仅用于「未归入任何分类」的兜底区块内分组 */
  group: WorkbenchToolGroup
  /**
   * 归入「企业智能体」分类模块的候选列表：逐个与 group.category 的 key 和 name 匹配，
   * 取第一个命中的**在场**分类（后端返回所有启用分类）。
   * 双写 key + name：seed 分类抗改名（key 稳定）；后台手工建的分类 key 代码不可知，只能按 name 匹配。
   * 全部匹配不上 → 由 buildWorkbenchShelf 并入「待分类」，永不丢失。
   */
  categories: string[]
  /** 兜底路径（菜单树解析失败时使用；真实路径以 resolveWorkbenchTools 解析为准） */
  path: string
  /** 后端菜单 name（sys_base_menus.name），用于权限过滤 + 解析完整路径 */
  menuName: string
}

export interface ResolvedWorkbenchTool extends WorkbenchTool {
  /** 从用户菜单树解析出的完整可达路径 */
  resolvedPath: string
}

const IMAGE_DESIGN = ['image-design', '图片与视觉设计']

export const WORKBENCH_TOOLS: WorkbenchTool[] = [
  // —— 作图工具 ——（menuName 对不上 = 无权限/插件未装，卡片自动不渲染）
  { key: 'main-image-replicator', label: '电商主图', description: '高点击率主图复刻与优化', icon: ImageIcon, group: 'image', categories: IMAGE_DESIGN, path: '/mainImageReplicator/generate', menuName: 'MainImageReplicatorGenerate' },
  { key: 'main-image-fission', label: '爆款主图裂变', description: '参考图一键裂变多版本', icon: Layers, group: 'image', categories: IMAGE_DESIGN, path: '/ai-gen/main-image-fission', menuName: 'MainImageFission' },
  { key: 'amazon-main-image', label: '亚马逊作图', description: '跨境 Listing 7 图批量生成', icon: ImagePlus, group: 'image', categories: IMAGE_DESIGN, path: '/amazonMainImage/generate', menuName: 'AmazonMainImageGenerate' },
  { key: 'style-clone', label: '风格复制·批量出图', description: '提取参考风格批量出图', icon: Palette, group: 'image', categories: IMAGE_DESIGN, path: '/style-clone', menuName: 'StyleClone' },
  { key: 'detail-page-generator', label: '详情页生成器', description: '从卖点到整页详情结构', icon: FileText, group: 'image', categories: IMAGE_DESIGN, path: '/visual-assets/detailPageGenerator', menuName: 'DetailPageGenerator' },
  { key: 'ai-creation-studio', label: 'AI 创作台', description: '生图、视频、配音多模态创作', icon: Sparkles, group: 'image', categories: IMAGE_DESIGN, path: '/ai-gen/ai-creation-studio', menuName: 'AiCreationStudio' },
  { key: 'main-image-ctr', label: '主图CTR诊断', description: '主图点击率 AI 诊断与建议', icon: MousePointerClick, group: 'image', categories: IMAGE_DESIGN, path: '/visual-assets/main-image-ctr/workspace', menuName: 'MainImageCTRWorkspace' },
  { key: 'visual-asset-center', label: '视觉资产中心', description: '商品素材与品牌资产管理', icon: FolderOpen, group: 'image', categories: IMAGE_DESIGN, path: '/visual-assets/products', menuName: 'VisualAssetProducts' },
  // —— 运营与交付 ——
  // 网站工具按主要任务归类，不再跨场景回退。
  { key: 'viral-video-replicator', label: '爆款短视频', description: '对标拆解与脚本量产', icon: Clapperboard, group: 'ops', categories: ['video-content', '短视频与直播'], path: '/viralVideoReplicator/workbench', menuName: 'ViralVideoReplicatorWorkbench' },
  { key: 'product-analysis', label: '产品分析助手', description: '竞品与市场机会分析', icon: LineChart, group: 'ops', categories: ['market-insight', '选品与市场洞察'], path: '/ai-gen/product-analysis', menuName: 'ProductAnalysis' },
  { key: 'annotation-agent', label: '批注式智能体', description: '在文档上圈点批注协作', icon: MessageSquareText, group: 'ops', categories: ['office-delivery', '办公协作与 AI 陪跑'], path: '/annotation-agent', menuName: 'AnnotationAgentChat' },
  { key: 'meeting-assistant', label: '会议助理', description: '转写稿/录音一键生成结构化纪要，沉淀进知识库', icon: AudioLines, group: 'ops', categories: ['office-delivery', '办公协作与 AI 陪跑'], path: '/meeting-assistant', menuName: 'MeetingAssistant' },
]

export interface ToolCategoryAssignment {
  /** category.key -> 归入该分类的工具（保持注册表顺序） */
  toolsByCategory: Map<string, ResolvedWorkbenchTool[]>
  /** 未匹配任何在场分类的工具，由货架并入「待分类」 */
  unassignedTools: ResolvedWorkbenchTool[]
}

/**
 * 把工具按 categories 候选顺序归入在场分类：逐个候选与分类的 key、name 匹配，
 * 取第一个命中的分类（候选顺序优先于分类顺序）；全部落空的工具进 unassignedTools，永不丢失。
 */
export function assignToolsToCategories(
  tools: ResolvedWorkbenchTool[],
  groups: { category?: { key: string; name: string } | null }[]
): ToolCategoryAssignment {
  const toolsByCategory = new Map<string, ResolvedWorkbenchTool[]>()
  const unassignedTools: ResolvedWorkbenchTool[] = []
  for (const tool of tools) {
    const matched = tool.categories
      .map((token) =>
        groups.find(
          (group) =>
            group.category && (group.category.key === token || group.category.name === token)
        )
      )
      .find(Boolean)
    if (matched?.category) {
      const list = toolsByCategory.get(matched.category.key) ?? []
      list.push(tool)
      toolsByCategory.set(matched.category.key, list)
    } else {
      unassignedTools.push(tool)
    }
  }
  return { toolsByCategory, unassignedTools }
}

const normalizeSegment = (path: string) => path.replace(/^\/+|\/+$/g, '')

const isRouterHolder = (component?: string) =>
  typeof component === 'string' && component.includes('components/layout/RouterHolder')

/**
 * 把用户动态菜单树展平成 menuName -> 完整可达路径 的映射。
 * 菜单 path 是相对片段，需沿父链拼接（与 router.store 的 joinRoutePath 同口径）；
 * 仅收录挂了真实组件的叶子菜单（RouterHolder 目录节点不可直达）。
 */
export function flattenMenuNamePaths(menus: MenuResponse[]): Map<string, string> {
  const result = new Map<string, string>()

  const walk = (items: MenuResponse[], parentPath: string) => {
    for (const menu of items) {
      if (!menu) continue
      const segment = typeof menu.path === 'string' ? normalizeSegment(menu.path) : ''
      const currentPath = segment
        ? parentPath
          ? `${parentPath}/${segment}`
          : segment
        : parentPath

      if (
        menu.name &&
        currentPath &&
        typeof menu.component === 'string' &&
        menu.component &&
        !isRouterHolder(menu.component)
      ) {
        result.set(menu.name, `/${currentPath}`)
      }

      if (menu.children?.length) {
        walk(menu.children, currentPath)
      }
    }
  }

  walk(menus ?? [], '')
  return result
}

/**
 * 按用户菜单权限过滤工具注册表，并解析每个工具的真实完整路径。
 * 无对应菜单（无权限 / 插件未装）的工具直接剔除。
 */
export function resolveWorkbenchTools(menus: MenuResponse[]): ResolvedWorkbenchTool[] {
  const namePaths = flattenMenuNamePaths(menus)
  return WORKBENCH_TOOLS.filter((tool) => namePaths.has(tool.menuName)).map((tool) => ({
    ...tool,
    resolvedPath: namePaths.get(tool.menuName) ?? tool.path,
  }))
}

/** Merge all three entry types before filtering, so a tools-only category survives. */
export function buildWorkbenchShelf(groups: AgentCategoryGroup[], tools: ResolvedWorkbenchTool[]) {
  const { toolsByCategory, unassignedTools } = assignToolsToCategories(tools, groups)
  const merged = [...groups]
  if (unassignedTools.length > 0) {
    toolsByCategory.set('other', unassignedTools)
    if (!merged.some((group) => !group.category)) {
      merged.push({ category: null, total: 0, agents: [], skills: [], skillTotal: 0 })
    }
  }
  return {
    toolsByCategory,
    groups: merged.filter((group) => getWorkbenchGroupTotal(group, toolsByCategory) > 0),
  }
}

export function getWorkbenchGroupTotal(
  group: AgentCategoryGroup,
  toolsByCategory: Map<string, ResolvedWorkbenchTool[]>,
): number {
  return Math.max(group.total ?? 0, group.agents?.length ?? 0)
    + Math.max(group.skillTotal ?? 0, group.skills?.length ?? 0)
    + (toolsByCategory.get(group.category?.key ?? 'other')?.length ?? 0)
}
