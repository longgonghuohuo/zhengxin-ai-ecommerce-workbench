import type { CapabilityAssetSearch, CapabilityFilterOption } from '../types'

export const createInitialCapabilityFilters = (): CapabilityAssetSearch => ({
  page: 1,
  pageSize: 18,
  keyword: '',
  matchMode: 'prescription',
  customerProfiles: [],
  businessModules: [],
  scenes: [],
  platforms: [],
  primaryCategories: [],
  secondaryCategories: [],
  products: [],
})

export interface CapabilityCustomerProfile {
  id: string
  label: string
  description: string
  recommendedModules: string[]
  basis: string
}

export interface CapabilityModulePresentation {
  label: string
  description: string
}

export const CAPABILITY_CUSTOMER_PROFILES: CapabilityCustomerProfile[] = [
  {
    id: 'shelf-ecommerce',
    label: '货架电商',
    description: '淘宝、天猫、京东、拼多多',
    recommendedModules: ['视觉设计', '运营增长', 'IP与内容', '选品与竞品'],
    basis: '首次场景会聚合高频事项',
  },
  {
    id: 'short-video',
    label: '短视频电商',
    description: '抖音、视频号、素材投流',
    recommendedModules: ['短视频与直播', 'IP与内容', '视觉设计'],
    basis: '首次场景会聚合高频事项',
  },
  {
    id: 'live-commerce',
    label: '直播电商',
    description: '直播间、主播、成交话术',
    recommendedModules: ['短视频与直播', 'IP与内容', '老板与经营', '视觉设计'],
    basis: '首次场景会聚合高频事项',
  },
  {
    id: 'xiaohongshu',
    label: '小红书内容电商',
    description: '笔记、标题、图文、评论运营',
    recommendedModules: ['产品开发', 'IP与内容', '视觉设计', '运营增长'],
    basis: '小红书女装陪跑场景与首次场景会',
  },
  {
    id: 'cross-border',
    label: '跨境电商',
    description: '亚马逊、独立站、TikTok',
    recommendedModules: ['跨境电商', '视觉设计', '运营增长', '选品与竞品'],
    basis: '业务必选项与首次场景会聚合',
  },
  {
    id: 'knowledge-ip',
    label: 'IP / 知识付费',
    description: '课程、社群、个人品牌',
    recommendedModules: ['IP与内容', '短视频与直播', '视觉设计', '运营增长'],
    basis: '首次场景会聚合高频事项',
  },
  {
    id: 'b2b-sales',
    label: 'ToB 专业销售',
    description: '线索、跟单、方案成交',
    recommendedModules: ['销售与客服', '运营增长', '视觉设计', '短视频与直播'],
    basis: '内部业务规则与小样本趋势',
  },
  {
    id: 'private-domain',
    label: '私域经营',
    description: '社群、会员、复购与转介绍',
    recommendedModules: ['运营增长', '销售与客服', 'IP与内容'],
    basis: '内部业务流程与首次场景会',
  },
  {
    id: 'product-driven',
    label: '产品研发驱动',
    description: '研发、上新、产品矩阵与卖点',
    recommendedModules: ['产品开发', '选品与竞品', '视觉设计', '运营增长'],
    basis: '小红书女装陪跑场景与首次场景会',
  },
]

const MODULE_PRESENTATIONS: Record<string, CapabilityModulePresentation> = {
  IP与内容: { label: '做内容 / IP', description: '选题、文案、课程与个人品牌' },
  产品开发: { label: '做产品开发', description: '需求、定位、卖点与新品' },
  人事与组织: { label: '招人 / 管团队', description: '招聘、培训、绩效与组织' },
  短视频与直播: { label: '做短视频 / 直播', description: '脚本、分镜、直播与投流素材' },
  老板与经营: { label: '做经营决策', description: '战略、复盘、决策与管理' },
  视觉设计: { label: '做主图 / 详情页', description: '主图、详情页、海报与视觉' },
  财务与投放: { label: '算利润 / 做投放', description: '成本、利润、预算与 ROI' },
  跨境电商: { label: '做跨境业务', description: '亚马逊、独立站与海外平台' },
  运营增长: { label: '做运营增长', description: '活动、转化、复购与数据分析' },
  选品与竞品: { label: '选品 / 看竞品', description: '市场、趋势、竞品与机会' },
  销售与客服: { label: '做销售 / 客服', description: '线索、话术、成交与售后' },
}

export const getCapabilityModulePresentation = (module: string): CapabilityModulePresentation =>
  MODULE_PRESENTATIONS[module] ?? { label: module, description: '查看该事项下的可用能力' }

export const sortCapabilityModuleOptions = (
  options: CapabilityFilterOption[],
  profiles: CapabilityCustomerProfile[] = []
) => {
  if (profiles.length === 0) return options
  const recommendedModules = [...new Set(profiles.flatMap((profile) => profile.recommendedModules))]
  const recommendedOrder = new Map(recommendedModules.map((module, index) => [module, index]))
  return [...options].sort((left, right) => {
    const leftOrder = recommendedOrder.get(left.value)
    const rightOrder = recommendedOrder.get(right.value)
    if (leftOrder != null && rightOrder != null) return leftOrder - rightOrder
    if (leftOrder != null) return -1
    if (rightOrder != null) return 1
    if (left.count !== right.count) return right.count - left.count
    return left.value.localeCompare(right.value, 'zh-CN')
  })
}
