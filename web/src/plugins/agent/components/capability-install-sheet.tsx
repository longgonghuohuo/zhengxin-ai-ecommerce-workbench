import { useEffect, useMemo, useState } from 'react'
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Check, Download, Loader2, Package, Search, Sparkles } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  getCapabilityInstallCatalog,
  getCapabilityInstallModules,
  installCapabilityAsset,
  type CapabilityCatalogItem,
} from '../api/capability-install'

const PAGE_SIZE = 24

const TYPE_OPTIONS = [
  { key: '', label: '全部' },
  { key: 'agent', label: '智能体' },
  { key: 'skill', label: '技能' },
] as const

interface CapabilityInstallSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

/**
 * 「从能力库安装」面板：浏览脱敏公共货架，单个或多选批量安装到当前组织——
 * agent 型 → 企业智能体（组织可见），skill 型 → 团队共享技能。
 * 目录接口由后端保证不含母版正文与内部备注（spec 2026-08-25-capability-install-center）；
 * 目录/安装请求均静默化，错误由内联态与统一 toast 承接（防拦截器 toast 风暴）。
 */
export function CapabilityInstallSheet({ open, onOpenChange }: CapabilityInstallSheetProps) {
  const queryClient = useQueryClient()
  const [keyword, setKeyword] = useState('')
  const [debouncedKeyword, setDebouncedKeyword] = useState('')
  const [assetType, setAssetType] = useState<'' | 'agent' | 'skill'>('')
  const [businessModule, setBusinessModule] = useState('')
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [batchInstalling, setBatchInstalling] = useState(false)

  // 搜索防抖：避免逐键触发目录请求
  useEffect(() => {
    const timer = setTimeout(() => setDebouncedKeyword(keyword.trim()), 300)
    return () => clearTimeout(timer)
  }, [keyword])

  const { data: modules } = useQuery({
    queryKey: ['capabilityInstallModules'],
    queryFn: getCapabilityInstallModules,
    enabled: open,
    staleTime: 5 * 60 * 1000,
    retry: false,
  })

  const {
    data,
    isLoading,
    isError,
    error,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
  } = useInfiniteQuery({
    queryKey: ['capabilityInstallCatalog', debouncedKeyword, assetType, businessModule],
    enabled: open,
    retry: false,
    initialPageParam: 1,
    queryFn: ({ pageParam }) =>
      getCapabilityInstallCatalog({
        page: pageParam,
        pageSize: PAGE_SIZE,
        keyword: debouncedKeyword || undefined,
        assetType: assetType || undefined,
        businessModule: businessModule || undefined,
      }),
    getNextPageParam: (lastPage, pages) => {
      const loaded = pages.reduce((sum, p) => sum + (p.list?.length ?? 0), 0)
      return loaded < (lastPage.total ?? 0) ? pages.length + 1 : undefined
    },
  })

  const items = useMemo(() => (data?.pages ?? []).flatMap((p) => p.list ?? []), [data])
  const total = data?.pages?.[0]?.total ?? 0

  const invalidateAfterInstall = (hasSkill: boolean) => {
    void queryClient.invalidateQueries({ queryKey: ['capabilityInstallCatalog'] })
    void queryClient.invalidateQueries({ queryKey: ['agentWorkbench'] })
    void queryClient.invalidateQueries({ queryKey: ['agents'] })
    void queryClient.invalidateQueries({ queryKey: ['agentCategoryGroups'] })
    if (hasSkill) {
      // 技能侧缓存（技能库列表/详情/聊天输入框技能选择器）
      void queryClient.invalidateQueries({ queryKey: ['agentSkillList'] })
      void queryClient.invalidateQueries({ queryKey: ['agentSkillCatalog'] })
      void queryClient.invalidateQueries({ queryKey: ['agentSkills'] })
      void queryClient.invalidateQueries({ queryKey: ['agentSkill'] })
    }
  }

  const installMutation = useMutation({
    mutationFn: installCapabilityAsset,
    retry: 0,
    onSuccess: (result) => {
      if (result.assetType === 'skill') {
        toast.success(`技能「${result.skillName ?? ''}」已安装为团队共享`)
      } else {
        toast.success('已安装为企业智能体')
      }
      invalidateAfterInstall(result.assetType === 'skill')
    },
    onError: (err: Error) => toast.error(err?.message || '安装失败'),
  })

  const toggleSelect = (assetUUID: string) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(assetUUID)) next.delete(assetUUID)
      else next.add(assetUUID)
      return next
    })
  }

  // 批量安装：逐项串行调用，逐项归集结果；单项失败不影响其它项
  const handleBatchInstall = async () => {
    const targets = items.filter((it) => selected.has(it.assetUUID) && !it.installed)
    if (targets.length === 0) return
    setBatchInstalling(true)
    let ok = 0
    const failures: string[] = []
    let hasSkill = false
    for (const it of targets) {
      try {
        const result = await installCapabilityAsset(it.assetUUID)
        ok += 1
        if (result.assetType === 'skill') hasSkill = true
      } catch (err) {
        console.warn('批量安装单项失败', it.name, err)
        failures.push(`${it.name}：${err instanceof Error ? err.message : '安装失败'}`)
      }
    }
    setBatchInstalling(false)
    setSelected(new Set())
    invalidateAfterInstall(hasSkill)
    if (failures.length === 0) {
      toast.success(`已安装 ${ok} 项到本组织`)
    } else {
      toast.warning(`成功 ${ok} 项，失败 ${failures.length} 项`, {
        description: failures.slice(0, 3).join('；') + (failures.length > 3 ? '…' : ''),
      })
    }
  }

  const selectedCount = useMemo(
    () => items.filter((it) => selected.has(it.assetUUID) && !it.installed).length,
    [items, selected]
  )

  const renderCard = (item: CapabilityCatalogItem) => {
    const installing =
      installMutation.isPending && installMutation.variables === item.assetUUID
    return (
      <div
        key={item.assetUUID}
        className="flex items-start gap-3 rounded-xl border bg-card p-3 shadow-sm"
      >
        <div className="flex items-center gap-2 self-center">
          <Checkbox
            checked={selected.has(item.assetUUID) && !item.installed}
            disabled={item.installed || batchInstalling}
            onCheckedChange={() => toggleSelect(item.assetUUID)}
            aria-label={`选择 ${item.name}`}
          />
          <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
            {item.assetType === 'skill' ? <Package className="size-4" /> : <Sparkles className="size-4" />}
          </div>
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <span className="truncate text-sm font-semibold text-foreground">{item.name}</span>
            <Badge variant="outline" className="shrink-0 px-1.5 py-0 text-[11px] font-normal">
              {item.assetType === 'skill' ? '技能' : '智能体'}
            </Badge>
          </div>
          <div className="mt-0.5 truncate text-[11px] text-muted-foreground">
            {[item.businessModule, item.scene].filter(Boolean).join(' · ')}
          </div>
          {(item.problem || item.description) && (
            <div className="mt-1 line-clamp-2 text-xs leading-5 text-muted-foreground">
              {item.problem || item.description}
            </div>
          )}
        </div>
        <div className="shrink-0 self-center">
          {item.installed ? (
            <Button variant="outline" size="sm" disabled className="gap-1.5">
              <Check className="size-3.5" />
              已安装
            </Button>
          ) : (
            <Button
              size="sm"
              className="gap-1.5"
              disabled={installMutation.isPending || batchInstalling}
              onClick={() => installMutation.mutate(item.assetUUID)}
            >
              {installing ? <Loader2 className="size-3.5 animate-spin" /> : <Download className="size-3.5" />}
              安装
            </Button>
          )}
        </div>
      </div>
    )
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent side="right" className="flex w-full flex-col gap-0 sm:max-w-xl">
        <SheetHeader className="px-4 pt-4">
          <SheetTitle>从能力库安装</SheetTitle>
          <SheetDescription>
            浏览公共能力货架，勾选后批量安装到本组织：智能体进入「企业智能体」，技能进入团队技能库。
          </SheetDescription>
        </SheetHeader>

        <div className="space-y-3 px-4 pt-3">
          <div className="relative">
            <Search className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              placeholder="搜索能力名称、要解决的问题…"
              className="pl-9"
            />
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {TYPE_OPTIONS.map((opt) => (
              <button
                key={opt.key}
                type="button"
                onClick={() => setAssetType(opt.key)}
                className={cn(
                  'rounded-full border px-3 py-1 text-xs transition-colors',
                  assetType === opt.key
                    ? 'border-primary bg-primary text-primary-foreground'
                    : 'bg-card text-muted-foreground hover:bg-accent hover:text-foreground'
                )}
              >
                {opt.label}
              </button>
            ))}
            <select
              value={businessModule}
              onChange={(e) => setBusinessModule(e.target.value)}
              className="h-7 rounded-full border bg-card px-2 text-xs text-muted-foreground focus:outline-none"
            >
              <option value="">全部模块</option>
              {(modules ?? []).map((m) => (
                <option key={m} value={m}>
                  {m}
                </option>
              ))}
            </select>
            <span className="ml-auto text-xs text-muted-foreground">共 {total} 项</span>
          </div>
        </div>

        <div className="mt-3 flex-1 space-y-2 overflow-y-auto px-4 pb-6">
          {isLoading && (
            <div className="flex items-center justify-center gap-2 py-10 text-sm text-muted-foreground">
              <Loader2 className="size-4 animate-spin" />
              加载中…
            </div>
          )}
          {isError && (
            <div className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
              {(error as Error)?.message?.includes('权限')
                ? '当前角色没有能力库货架的访问权限，请联系管理员在角色管理中开通「能力库货架」接口组'
                : `目录加载失败：${(error as Error)?.message || '请稍后重试'}`}
            </div>
          )}
          {!isLoading && !isError && items.length === 0 && (
            <div className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
              没有匹配的能力
            </div>
          )}
          {items.map(renderCard)}
          {hasNextPage && (
            <Button
              variant="outline"
              className="w-full"
              disabled={isFetchingNextPage}
              onClick={() => void fetchNextPage()}
            >
              {isFetchingNextPage ? <Loader2 className="mr-1.5 size-4 animate-spin" /> : null}
              加载更多
            </Button>
          )}
        </div>

        {selectedCount > 0 && (
          <div className="flex items-center justify-between gap-3 border-t bg-card px-4 py-3">
            <span className="text-sm text-muted-foreground">已选 {selectedCount} 项</span>
            <div className="flex items-center gap-2">
              <Button
                variant="ghost"
                size="sm"
                disabled={batchInstalling}
                onClick={() => setSelected(new Set())}
              >
                清空
              </Button>
              <Button size="sm" className="gap-1.5" disabled={batchInstalling} onClick={() => void handleBatchInstall()}>
                {batchInstalling ? (
                  <Loader2 className="size-3.5 animate-spin" />
                ) : (
                  <Download className="size-3.5" />
                )}
                安装所选 {selectedCount} 项
              </Button>
            </div>
          </div>
        )}
      </SheetContent>
    </Sheet>
  )
}
