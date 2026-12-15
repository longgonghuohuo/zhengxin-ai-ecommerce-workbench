import { useState } from 'react'
import {
  AlertCircle,
  Bot,
  BriefcaseBusiness,
  ChevronDown,
  CircleDollarSign,
  Compass,
  FileImage,
  Filter,
  Globe2,
  Lightbulb,
  Megaphone,
  PackageSearch,
  Radio,
  RefreshCw,
  Search,
  Sparkles,
  Star,
  Store,
  UsersRound,
  Video,
  Wrench,
  X,
  type LucideIcon,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Combobox } from '@/components/ui/combobox'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { MultiSelect } from '@/components/ui/multi-select'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { TagInput } from '@/components/ui/tag-input'
import { cn } from '@/lib/utils'
import {
  CAPABILITY_CUSTOMER_PROFILES,
  getCapabilityModulePresentation,
  sortCapabilityModuleOptions,
} from '../lib'
import type {
  CapabilityAssetSearch,
  CapabilityFilterOption,
  CapabilityFilterOptions,
} from '../types'

interface CapabilityFilterBarProps {
  filters: CapabilityAssetSearch
  options?: CapabilityFilterOptions
  optionsLoading?: boolean
  optionsError?: boolean
  resultCount: number
  onChange: (patch: Partial<CapabilityAssetSearch>) => void
  onReset: () => void
  onRetryOptions?: () => void
}

const MODULE_ICONS: Record<string, LucideIcon> = {
  IP与内容: Megaphone,
  产品开发: Lightbulb,
  人事与组织: UsersRound,
  短视频与直播: Video,
  老板与经营: Compass,
  视觉设计: FileImage,
  财务与投放: CircleDollarSign,
  跨境电商: Globe2,
  运营增长: Sparkles,
  选品与竞品: PackageSearch,
  销售与客服: BriefcaseBusiness,
}

const PROFILE_ICONS: Record<string, LucideIcon> = {
  'shelf-ecommerce': Store,
  'short-video': Video,
  'live-commerce': Radio,
  xiaohongshu: Megaphone,
  'cross-border': Globe2,
  'knowledge-ip': Sparkles,
  'b2b-sales': BriefcaseBusiness,
  'private-domain': UsersRound,
  'product-driven': Lightbulb,
}

const asStrings = (values: (string | number)[]) => values.map(String)

const toggleValue = (values: string[] | undefined, value: string) => {
  const current = values ?? []
  return current.includes(value) ? current.filter((item) => item !== value) : [...current, value]
}

const getModuleOptions = (options?: CapabilityFilterOptions): CapabilityFilterOption[] =>
  options?.moduleOptions?.length
    ? options.moduleOptions
    : (options?.businessModules ?? []).map((value) => ({ value, count: 0 }))

const getSceneOptions = (
  modules: string[],
  options?: CapabilityFilterOptions
): CapabilityFilterOption[] => {
  const counts = new Map<string, number>()
  modules.forEach((module) => {
    const scoped = options?.sceneGroups?.[module] ?? []
    scoped.forEach((option) =>
      counts.set(option.value, (counts.get(option.value) ?? 0) + option.count)
    )
  })
  if (counts.size === 0 && modules.length > 0 && !options?.sceneGroups) {
    ;(options?.scenes ?? []).forEach((value) => counts.set(value, 0))
  }
  return [...counts.entries()]
    .map(([value, count]) => ({ value, count }))
    .sort(
      (left, right) => right.count - left.count || left.value.localeCompare(right.value, 'zh-CN')
    )
}

const selectedCount = (filters: CapabilityAssetSearch) =>
  (filters.customerProfiles?.length ?? 0) +
  (filters.platforms?.length ?? 0) +
  (filters.businessModules?.length ?? 0) +
  (filters.scenes?.length ?? 0) +
  (filters.primaryCategories?.length ?? 0) +
  (filters.secondaryCategories?.length ?? 0) +
  (filters.products?.length ?? 0) +
  [filters.keyword, filters.assetType, filters.tag, filters.status].filter(
    (value) => value != null && value !== ''
  ).length

export function CapabilityFilterBar({
  filters,
  options,
  optionsLoading = false,
  optionsError = false,
  resultCount,
  onChange,
  onReset,
  onRetryOptions,
}: CapabilityFilterBarProps) {
  const [advancedOpen, setAdvancedOpen] = useState(false)
  const customerProfiles = filters.customerProfiles ?? []
  const businessModules = filters.businessModules ?? []
  const scenes = filters.scenes ?? []
  const selectedProfiles = CAPABILITY_CUSTOMER_PROFILES.filter((profile) =>
    customerProfiles.includes(profile.id)
  )
  const recommendedModules = new Set(
    selectedProfiles.flatMap((profile) => profile.recommendedModules)
  )
  const moduleOptions = sortCapabilityModuleOptions(getModuleOptions(options), selectedProfiles)
  const sceneOptions = getSceneOptions(businessModules, options)
  const primaryCategories = filters.primaryCategories ?? []
  const secondaryOptions = [
    ...new Set(
      (options?.categoryTree ?? [])
        .filter((category) => primaryCategories.includes(category.primaryCategory))
        .flatMap((category) => category.secondaryCategories)
    ),
  ]
  const totalCount = (options?.agentCount ?? 0) + (options?.skillCount ?? 0)
  const activeCount = selectedCount(filters)

  const updateModules = (module: string) => {
    const nextModules = toggleValue(businessModules, module)
    const allowedScenes = new Set(
      getSceneOptions(nextModules, options).map((option) => option.value)
    )
    const nextScenes = scenes.filter((scene) => allowedScenes.has(scene))
    const nextPrimary = nextScenes.includes(filters.primaryScene ?? '')
      ? filters.primaryScene
      : nextScenes[0]
    onChange({
      businessModules: nextModules,
      scenes: nextScenes,
      primaryScene: nextPrimary,
      page: 1,
    })
  }

  const updateScenes = (scene: string) => {
    const nextScenes = toggleValue(scenes, scene)
    const nextPrimary = nextScenes.includes(filters.primaryScene ?? '')
      ? filters.primaryScene
      : nextScenes[0]
    onChange({ scenes: nextScenes, primaryScene: nextPrimary, page: 1 })
  }

  const resetFilters = () => {
    setAdvancedOpen(false)
    onReset()
  }

  return (
    <section className="overflow-hidden rounded-2xl border bg-gradient-to-br from-card via-card to-muted/50 shadow-sm">
      <div className="border-b bg-[radial-gradient(circle_at_top_right,hsl(var(--primary)/0.10),transparent_45%)] p-4 sm:p-5">
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <p className="text-sm font-semibold">先描述问题，再组合客户真实经营条件</p>
            <p className="mt-0.5 text-xs text-muted-foreground">
              多选条件用于排序而不是硬交集，通用能力不会因为缺少品类标签而消失。
            </p>
          </div>
          <p className="text-sm text-muted-foreground" aria-live="polite">
            匹配 <span className="font-semibold tabular-nums text-foreground">{resultCount}</span>{' '}
            项<span className="mx-2 text-border">/</span>能力库 {totalCount} 项 ·{' '}
            {options?.agentCount ?? 0} Agent · {options?.skillCount ?? 0} Skill
          </p>
        </div>
        <div className="relative mt-3">
          <label htmlFor="capability-library-search" className="sr-only">
            搜索客户问题或能力
          </label>
          <Search className="absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            id="capability-library-search"
            value={filters.keyword ?? ''}
            onChange={(event) => onChange({ keyword: event.target.value, page: 1 })}
            placeholder="例如：小红书内衣新品需要找到卖点并生成首批笔记"
            className="h-11 bg-background pl-10 text-base shadow-xs md:text-sm"
          />
        </div>
      </div>

      <div className="space-y-6 p-4 sm:p-5">
        <div>
          <div className="mb-2.5 flex flex-wrap items-center gap-2">
            <span className="flex size-5 items-center justify-center rounded-full bg-primary text-[11px] font-semibold text-primary-foreground">
              1
            </span>
            <h2 className="text-sm font-medium">客户经营类型</h2>
            <Badge variant="outline" className="font-normal text-muted-foreground">
              可多选，多渠道客户不用二选一
            </Badge>
          </div>
          <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-5 2xl:grid-cols-9">
            {CAPABILITY_CUSTOMER_PROFILES.map((profile) => {
              const Icon = PROFILE_ICONS[profile.id] ?? Store
              const active = customerProfiles.includes(profile.id)
              return (
                <button
                  key={profile.id}
                  type="button"
                  aria-pressed={active}
                  onClick={() =>
                    onChange({
                      customerProfiles: toggleValue(customerProfiles, profile.id),
                      page: 1,
                    })
                  }
                  className={cn(
                    'flex min-h-20 items-start gap-2 rounded-xl border bg-background px-3 py-2.5 text-left transition-all hover:-translate-y-0.5 hover:border-foreground/25 hover:shadow-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                    active && 'border-primary bg-primary/5 ring-1 ring-primary/25'
                  )}
                >
                  <Icon
                    className={cn(
                      'mt-0.5 size-4 shrink-0 text-muted-foreground',
                      active && 'text-primary'
                    )}
                  />
                  <span className="min-w-0">
                    <span className="block text-sm font-medium leading-5">{profile.label}</span>
                    <span className="mt-0.5 line-clamp-2 block text-[11px] leading-4 text-muted-foreground">
                      {profile.description}
                    </span>
                  </span>
                </button>
              )
            })}
          </div>
        </div>

        <div>
          <div className="mb-2.5 flex flex-wrap items-center gap-2">
            <span className="flex size-5 items-center justify-center rounded-full bg-primary text-[11px] font-semibold text-primary-foreground">
              2
            </span>
            <h2 className="text-sm font-medium">要解决的问题 / 功能模块</h2>
            <span className="text-xs text-muted-foreground">
              可跨模块并行选择；客户类型只影响推荐顺序
            </span>
          </div>
          {optionsError ? (
            <div
              role="alert"
              className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-destructive/30 bg-destructive/5 p-4"
            >
              <span className="flex items-center gap-2 text-sm text-destructive">
                <AlertCircle className="size-4" />
                事项与场景加载失败，仍可用关键词查找。
              </span>
              <Button type="button" size="sm" variant="outline" onClick={onRetryOptions}>
                <RefreshCw className="size-4" />
                重新加载
              </Button>
            </div>
          ) : optionsLoading ? (
            <div
              aria-label="事项加载中"
              className="grid grid-cols-2 gap-2 sm:grid-cols-3 xl:grid-cols-6"
            >
              {Array.from({ length: 6 }, (_, index) => (
                <div key={index} className="h-20 animate-pulse rounded-lg border bg-muted/60" />
              ))}
            </div>
          ) : (
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4 2xl:grid-cols-6">
              {moduleOptions.map((option) => {
                const presentation = getCapabilityModulePresentation(option.value)
                const Icon = MODULE_ICONS[option.value] ?? Wrench
                const active = businessModules.includes(option.value)
                const recommended = recommendedModules.has(option.value)
                return (
                  <button
                    key={option.value}
                    type="button"
                    aria-pressed={active}
                    onClick={() => updateModules(option.value)}
                    className={cn(
                      'group relative min-h-20 rounded-xl border bg-background p-3 text-left transition-all hover:-translate-y-0.5 hover:border-foreground/25 hover:shadow-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                      active && 'border-primary bg-primary text-primary-foreground shadow-sm'
                    )}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <Icon
                        className={cn(
                          'size-4 text-muted-foreground',
                          active && 'text-primary-foreground'
                        )}
                      />
                      <span
                        className={cn(
                          'text-[11px] tabular-nums text-muted-foreground',
                          active && 'text-primary-foreground/75'
                        )}
                      >
                        {option.count}项
                      </span>
                    </div>
                    <p className="mt-2 text-sm font-medium leading-5">{presentation.label}</p>
                    <p
                      className={cn(
                        'mt-0.5 line-clamp-1 text-[11px] text-muted-foreground',
                        active && 'text-primary-foreground/75'
                      )}
                    >
                      {presentation.description}
                    </p>
                    {recommended && (
                      <span
                        className={cn(
                          'absolute right-2 top-7 text-[10px] font-medium text-primary',
                          active && 'text-primary-foreground'
                        )}
                      >
                        常见
                      </span>
                    )}
                  </button>
                )
              })}
            </div>
          )}
        </div>

        {businessModules.length > 0 && (
          <div className="rounded-xl border bg-background/70 p-3 sm:p-4">
            <div className="mb-2.5 flex flex-wrap items-center gap-2">
              <span className="flex size-5 items-center justify-center rounded-full bg-primary text-[11px] font-semibold text-primary-foreground">
                3
              </span>
              <h2 className="text-sm font-medium">细分场景与 S 级首战</h2>
              <span className="text-xs text-muted-foreground">场景来自所有已选模块的并集</span>
            </div>
            <div className="flex flex-wrap gap-2">
              {sceneOptions.map((option) => {
                const active = scenes.includes(option.value)
                const primary = filters.primaryScene === option.value
                return (
                  <Button
                    key={option.value}
                    type="button"
                    size="sm"
                    variant={active ? 'default' : 'outline'}
                    aria-label={`${option.value} ${option.count}项`}
                    aria-pressed={active}
                    onClick={() => updateScenes(option.value)}
                    className="h-auto min-h-9 max-w-full shrink whitespace-normal py-1.5 text-left"
                  >
                    {primary && <Star className="size-3.5 fill-current" />}
                    <span className="min-w-0 break-words">{option.value}</span>
                    <span
                      className={cn(
                        'text-xs tabular-nums text-muted-foreground',
                        active && 'text-primary-foreground/75'
                      )}
                    >
                      {option.count}
                    </span>
                  </Button>
                )
              })}
              {sceneOptions.length === 0 && (
                <p className="text-sm text-muted-foreground">已选事项下暂时没有可用场景。</p>
              )}
            </div>
            {scenes.length > 0 && (
              <div className="mt-3 grid gap-2 rounded-lg border border-amber-500/30 bg-amber-500/5 p-3 sm:grid-cols-[180px_1fr] sm:items-center">
                <div>
                  <p className="flex items-center gap-1.5 text-sm font-medium">
                    <Star className="size-4 fill-amber-500 text-amber-500" />S 级首战场景
                  </p>
                  <p className="mt-0.5 text-xs text-muted-foreground">只能选一个，决定首批排序</p>
                </div>
                <Select
                  value={filters.primaryScene ?? scenes[0]}
                  onValueChange={(primaryScene) => onChange({ primaryScene, page: 1 })}
                >
                  <SelectTrigger aria-label="S级首战场景" className="bg-background">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {scenes.map((scene) => (
                      <SelectItem key={scene} value={scene}>
                        {scene}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}
          </div>
        )}

        <div>
          <div className="mb-2.5 flex flex-wrap items-center gap-2">
            <span className="flex size-5 items-center justify-center rounded-full bg-muted text-[11px] font-semibold">
              4
            </span>
            <h2 className="text-sm font-medium">渠道、品类与产品对象</h2>
            <span className="text-xs text-muted-foreground">
              精确命中会加分，不会把通用能力直接排除
            </span>
          </div>
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
            <div className="space-y-1.5">
              <Label>渠道平台</Label>
              <MultiSelect
                ariaLabel="渠道平台"
                value={filters.platforms ?? []}
                options={(options?.platforms ?? []).map((value) => ({ value, label: value }))}
                onValueChange={(value) => onChange({ platforms: asStrings(value), page: 1 })}
                placeholder="选择多个平台"
              />
            </div>
            <div className="space-y-1.5">
              <Label>一级品类</Label>
              <MultiSelect
                ariaLabel="一级品类"
                value={primaryCategories}
                options={(options?.categoryTree ?? []).map((option) => ({
                  value: option.primaryCategory,
                  label: option.primaryCategory,
                }))}
                onValueChange={(value) => {
                  const nextPrimary = asStrings(value)
                  const allowedSecondary = new Set(
                    (options?.categoryTree ?? [])
                      .filter((category) => nextPrimary.includes(category.primaryCategory))
                      .flatMap((category) => category.secondaryCategories)
                  )
                  onChange({
                    primaryCategories: nextPrimary,
                    secondaryCategories: (filters.secondaryCategories ?? []).filter((category) =>
                      allowedSecondary.has(category)
                    ),
                    page: 1,
                  })
                }}
                placeholder="选择多个一级品类"
              />
            </div>
            <div className="space-y-1.5">
              <Label>二级品类</Label>
              <MultiSelect
                ariaLabel="二级品类"
                value={filters.secondaryCategories ?? []}
                options={secondaryOptions.map((value) => ({ value, label: value }))}
                onValueChange={(value) =>
                  onChange({ secondaryCategories: asStrings(value), page: 1 })
                }
                placeholder={primaryCategories.length ? '选择多个二级品类' : '先选一级品类'}
                disabled={primaryCategories.length === 0}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="capability-products">产品对象</Label>
              <TagInput
                id="capability-products"
                aria-label="产品对象"
                value={filters.products ?? []}
                onChange={(products) => onChange({ products, page: 1 })}
                maxTags={12}
                placeholder="输入产品后按回车，如无痕内衣"
              />
            </div>
          </div>
        </div>

        <Collapsible open={advancedOpen} onOpenChange={setAdvancedOpen}>
          <div className="flex flex-wrap items-center justify-between gap-2 border-t pt-4">
            <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
              <CollapsibleTrigger asChild>
                <Button type="button" variant="ghost" size="sm" className="px-2">
                  <Filter className="size-4" />
                  更多筛选
                  <ChevronDown
                    className={cn('size-4 transition-transform', advancedOpen && 'rotate-180')}
                  />
                </Button>
              </CollapsibleTrigger>
              {activeCount > 0 && <Badge variant="secondary">已选 {activeCount} 个诊断条件</Badge>}
              {filters.primaryScene && (
                <Badge className="gap-1 bg-amber-500 text-white hover:bg-amber-500">
                  <Star className="size-3 fill-current" />
                  首战：{filters.primaryScene}
                </Badge>
              )}
            </div>
            {activeCount > 0 && (
              <Button type="button" variant="ghost" size="sm" onClick={resetFilters}>
                <X className="size-4" />
                清空全部
              </Button>
            )}
          </div>
          <CollapsibleContent>
            <div className="mt-3 grid gap-3 rounded-lg border bg-muted/30 p-3 sm:grid-cols-3">
              <Select
                value={filters.assetType ?? 'all'}
                onValueChange={(value) =>
                  onChange({
                    assetType: value === 'all' ? undefined : (value as 'agent' | 'skill'),
                    page: 1,
                  })
                }
              >
                <SelectTrigger aria-label="能力类型">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">全部类型</SelectItem>
                  <SelectItem value="agent">
                    <Bot className="size-4" />
                    Agent
                  </SelectItem>
                  <SelectItem value="skill">
                    <Wrench className="size-4" />
                    Skill
                  </SelectItem>
                </SelectContent>
              </Select>
              <Select
                value={filters.status == null ? 'all' : String(filters.status)}
                onValueChange={(value) =>
                  onChange({ status: value === 'all' ? undefined : Number(value), page: 1 })
                }
              >
                <SelectTrigger aria-label="状态">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">全部状态</SelectItem>
                  <SelectItem value="1">启用</SelectItem>
                  <SelectItem value="0">停用</SelectItem>
                </SelectContent>
              </Select>
              <Combobox
                value={filters.tag}
                options={(options?.tags ?? []).map((value) => ({ value, label: value }))}
                onValueChange={(value) => onChange({ tag: value || undefined, page: 1 })}
                placeholder="全部标签"
                ariaLabel="标签"
                searchPlaceholder="搜索标签..."
                emptyText="未找到标签"
                allowCustomValue={false}
                className="w-full min-w-0"
              />
            </div>
          </CollapsibleContent>
        </Collapsible>
      </div>
    </section>
  )
}
