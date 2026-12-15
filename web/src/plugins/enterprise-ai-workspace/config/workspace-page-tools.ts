import {
  Clapperboard,
  Images,
  LayoutTemplate,
  MousePointerClick,
  Palette,
  WandSparkles,
  type LucideIcon,
} from 'lucide-react'
import type { MenuResponse } from '@/features/menu/types'
import { flattenMenuNamePaths } from '@/plugins/agent/config/workbench-tools'

/**
 * 能力中心「页面工具」注册表。
 *
 * 页面工具 = 已安装业务插件的页面型能力（与智能体 / Skill 并列的第三种载体）。
 * 权限过滤复用 workbench-tools 的机制：按 menuName 匹配用户动态菜单树，
 * 匹配不到（未装插件 / 无权限）就不渲染，因此这里只登记、不判断。
 */
export interface WorkspacePageTool {
  key: string
  label: string
  description: string
  icon: LucideIcon
  /** 归属业务模块，与能力库 businessModule 同一口径，用于模块筛选 */
  businessModule: string
  /** 后端菜单 name（sys_base_menus.name），用于权限过滤 + 解析完整路径 */
  menuName: string
}

export interface ResolvedWorkspacePageTool extends WorkspacePageTool {
  /** 从用户菜单树解析出的完整可达路径 */
  resolvedPath: string
}

export const WORKSPACE_PAGE_TOOLS: WorkspacePageTool[] = [
  {
    key: 'detail-page-generator',
    label: '详情页生成器',
    description: '按详情页节奏生成整套商品详情图，支持批量导出。',
    icon: LayoutTemplate,
    businessModule: '电商作图',
    menuName: 'DetailPageGenerator',
  },
  {
    key: 'amazon-listing-7',
    label: '亚马逊 Listing 7图',
    description: '按亚马逊 Listing 规范生成 7 张主图与场景图。',
    icon: Images,
    businessModule: '电商作图',
    menuName: 'AmazonMainImageGenerate',
  },
  {
    key: 'main-image-replicator',
    label: '主图视觉复刻',
    description: '从参考图快速产出同结构的主图测试图。',
    icon: WandSparkles,
    businessModule: '电商作图',
    menuName: 'MainImageReplicatorGenerate',
  },
  {
    key: 'main-image-fission',
    label: '爆款主图裂变',
    description: '把一张主图裂变成多个可测试的视觉方向。',
    icon: WandSparkles,
    businessModule: '电商作图',
    menuName: 'MainImageFission',
  },
  {
    key: 'main-image-ctr',
    label: '主图点击率预测',
    description: '评估商品主图的点击潜力，定位视觉与信息层级问题。',
    icon: MousePointerClick,
    businessModule: '电商经营',
    menuName: 'MainImageCTR',
  },
  {
    key: 'viral-video-replicator',
    label: '爆款短视频复刻',
    description: '从选题到分镜脚本的短视频复刻工作台。',
    icon: Clapperboard,
    businessModule: '内容营销',
    menuName: 'ViralVideoReplicatorWorkbench',
  },
  {
    key: 'ai-creation-studio',
    label: 'AI 创作台',
    description: '自由画布式的 AI 图像创作与编辑空间。',
    icon: Palette,
    businessModule: '通用创作',
    menuName: 'AiCreationStudio',
  },
]

/** 按用户菜单树过滤并解析可达路径；无权限的工具直接剔除。 */
export function resolveWorkspacePageTools(menus: MenuResponse[]): ResolvedWorkspacePageTool[] {
  const namePaths = flattenMenuNamePaths(menus ?? [])
  return WORKSPACE_PAGE_TOOLS.flatMap((tool) => {
    const resolvedPath = namePaths.get(tool.menuName)
    return resolvedPath ? [{ ...tool, resolvedPath }] : []
  })
}
