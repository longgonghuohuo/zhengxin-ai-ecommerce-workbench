import { useDeferredValue, useState } from 'react'
import { Download, FileUp, LibraryBig, Plus, Stethoscope } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { PageHeader } from '@/components/ui/page-header'
import { Skeleton } from '@/components/ui/skeleton'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { getAllCapabilityAssetsForExport } from '../api'
import {
  CapabilityCard,
  CapabilityDetailSheet,
  CapabilityFilterBar,
  CapabilityFormSheet,
  ClientPlanFormSheet,
  ImportCapabilitySheet,
} from '../components'
import {
  useCapabilityAssets,
  useCapabilityFilters,
  useCreateCapabilityAsset,
  useCreateClientPlan,
  useDeleteCapabilityAsset,
  useImportCapabilityAssets,
  useUpdateCapabilityAsset,
} from '../hooks'
import {
  createInitialCapabilityFilters,
  downloadTextFile,
  exportCapabilityJSON,
  toCapabilityInput,
} from '../lib'
import type {
  CapabilityAsset,
  CapabilityAssetInput,
  CapabilityAssetSearch,
  CapabilityMatchGroup,
  ClientPlanMatchContext,
  ClientPlanInput,
} from '../types'

const MATCH_GROUPS: { value: CapabilityMatchGroup; label: string; description: string }[] = [
  { value: 'primary-scene', label: 'S 级首战', description: '直接服务当前第一落地场景' },
  {
    value: 'category-product',
    label: '品类 / 产品增强',
    description: '对客户品类或产品对象有明确适配',
  },
  { value: 'channel', label: '渠道协同', description: '适配客户正在经营的平台与渠道' },
  { value: 'general', label: '通用支撑', description: '可跨品类复用的问题解决能力' },
]

export function CapabilityLibraryPage() {
  const navigate = useNavigate()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const [filters, setFilters] = useState<CapabilityAssetSearch>(createInitialCapabilityFilters)
  const deferredKeyword = useDeferredValue(filters.keyword ?? '')
  const queryFilters = { ...filters, keyword: deferredKeyword }
  const listQuery = useCapabilityAssets(queryFilters)
  const filterQuery = useCapabilityFilters()
  const createMutation = useCreateCapabilityAsset()
  const updateMutation = useUpdateCapabilityAsset()
  const deleteMutation = useDeleteCapabilityAsset()
  const importMutation = useImportCapabilityAssets()
  const createPlanMutation = useCreateClientPlan()
  const [selected, setSelected] = useState<Record<number, CapabilityAsset>>({})
  const [detailAsset, setDetailAsset] = useState<CapabilityAsset | null>(null)
  const [editingAsset, setEditingAsset] = useState<CapabilityAsset | null>(null)
  const [formOpen, setFormOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [planOpen, setPlanOpen] = useState(false)
  const [isExporting, setIsExporting] = useState(false)

  const list = listQuery.data?.list ?? []
  const total = listQuery.data?.total ?? 0
  const selectedAssets = Object.values(selected)
  const hasActiveFilters = Boolean(
    filters.keyword ||
    filters.assetType ||
    filters.customerProfiles?.length ||
    filters.businessModules?.length ||
    filters.scenes?.length ||
    filters.primaryCategories?.length ||
    filters.secondaryCategories?.length ||
    filters.platforms?.length ||
    filters.products?.length ||
    filters.tag ||
    filters.status != null
  )
  const matchContext: ClientPlanMatchContext = {
    customerProfiles: filters.customerProfiles ?? [],
    platforms: filters.platforms ?? [],
    businessModules: filters.businessModules ?? [],
    scenes: filters.scenes ?? [],
    primaryScene: filters.primaryScene ?? '',
    primaryCategories: filters.primaryCategories ?? [],
    secondaryCategories: filters.secondaryCategories ?? [],
    products: filters.products ?? [],
    currentStage: 'pilot',
    owner: '',
    successMetric: '',
    availableMaterials: '',
  }
  const groupedList = MATCH_GROUPS.map((group) => ({
    ...group,
    assets: list.filter((asset) => asset.matchGroup === group.value),
  })).filter((group) => group.assets.length > 0)
  const hasMatchGroups = groupedList.length > 0

  const patchFilters = (patch: Partial<CapabilityAssetSearch>) =>
    setFilters((current) => ({ ...current, ...patch }))

  const saveAsset = (data: CapabilityAssetInput) => {
    if (editingAsset) {
      updateMutation.mutate(
        { ...data, id: editingAsset.ID },
        {
          onSuccess: (asset) => {
            setFormOpen(false)
            setDetailAsset(asset)
          },
        }
      )
    } else {
      createMutation.mutate(data, { onSuccess: () => setFormOpen(false) })
    }
  }

  const deleteAsset = async () => {
    if (!detailAsset) return
    const approved = await confirm({
      title: '确认删除能力资产',
      description: `删除「${detailAsset.name}」后，已有客户方案仍保留快照，但不能再加入新方案。`,
      variant: 'destructive',
    })
    if (!approved) return
    deleteMutation.mutate(detailAsset.ID, {
      onSuccess: () => {
        setDetailAsset(null)
        setSelected((current) => {
          const next = { ...current }
          delete next[detailAsset.ID]
          return next
        })
      },
    })
  }

  const exportFiltered = async () => {
    setIsExporting(true)
    try {
      const assets = await getAllCapabilityAssetsForExport(queryFilters)
      downloadTextFile(
        '智能体能力库.json',
        exportCapabilityJSON(assets.map(toCapabilityInput)),
        'application/json;charset=utf-8'
      )
      toast.success(`已导出 ${assets.length} 项能力`)
    } catch (error) {
      console.warn('[capability-library] 批量导出失败:', error)
      toast.error('能力库导出失败')
    } finally {
      setIsExporting(false)
    }
  }

  const savePlan = (data: ClientPlanInput) => {
    createPlanMutation.mutate(data, {
      onSuccess: () => {
        setPlanOpen(false)
        setSelected({})
        navigate('/capabilityLibrary/plans')
      },
    })
  }

  return (
    <div className="w-full space-y-5">
      <PageHeader
        title="智能体能力库"
        description="内部诊断、筛选和客户能力开方工作台。公共母版与客户适配稿相互隔离。"
      >
        <Button variant="outline" onClick={() => setImportOpen(true)}>
          <FileUp className="mr-1 size-4" />
          导入
        </Button>
        <Button variant="outline" onClick={() => void exportFiltered()} disabled={isExporting}>
          <Download className="mr-1 size-4" />
          {isExporting ? '导出中…' : '导出 JSON'}
        </Button>
        <Button variant="outline" onClick={() => navigate('/capabilityLibrary/plans')}>
          客户方案
        </Button>
        <Button
          onClick={() => {
            setEditingAsset(null)
            setFormOpen(true)
          }}
        >
          <Plus className="mr-1 size-4" />
          新建能力
        </Button>
      </PageHeader>

      <CapabilityFilterBar
        filters={filters}
        options={filterQuery.data}
        optionsLoading={filterQuery.isLoading}
        optionsError={filterQuery.isError}
        resultCount={total}
        onChange={patchFilters}
        onReset={() => setFilters(createInitialCapabilityFilters())}
        onRetryOptions={() => void filterQuery.refetch()}
      />

      {selectedAssets.length > 0 && (
        <div className="flex flex-col gap-3 rounded-lg border bg-muted/50 p-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2">
            <Stethoscope className="size-4" />
            <span className="text-sm">多智能体处方已选择 {selectedAssets.length} 项能力</span>
            <Button size="sm" variant="ghost" onClick={() => setSelected({})}>
              清空
            </Button>
          </div>
          <Button size="sm" onClick={() => setPlanOpen(true)}>
            生成阶段化客户方案
          </Button>
        </div>
      )}

      {listQuery.isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <Skeleton key={index} className="h-[290px] rounded-lg" />
          ))}
        </div>
      ) : listQuery.isError ? (
        <div className="rounded-lg border py-16 text-center">
          <p className="font-medium">能力库加载失败</p>
          <p className="mt-1 text-sm text-muted-foreground">
            {listQuery.error instanceof Error ? listQuery.error.message : '请稍后重试'}
          </p>
          <Button
            variant="outline"
            size="sm"
            className="mt-4"
            onClick={() => void listQuery.refetch()}
          >
            重试
          </Button>
        </div>
      ) : total === 0 && !hasActiveFilters ? (
        <div className="flex flex-col items-center justify-center gap-3 rounded-lg border border-dashed py-20 text-center">
          <LibraryBig className="size-10 text-muted-foreground/50" />
          <div>
            <p className="font-medium">能力库尚未初始化</p>
            <p className="mt-1 text-sm text-muted-foreground">
              重启后端导入内置资产，或从 Markdown/JSON 导入。
            </p>
          </div>
          <Button onClick={() => setImportOpen(true)}>导入第一项能力</Button>
        </div>
      ) : total === 0 ? (
        <div className="rounded-lg border py-16 text-center">
          <p className="text-sm text-muted-foreground">没有符合条件的能力</p>
          <Button
            variant="ghost"
            size="sm"
            className="mt-2"
            onClick={() => setFilters(createInitialCapabilityFilters())}
          >
            清空筛选条件
          </Button>
        </div>
      ) : (
        <>
          <div className="space-y-7">
            {(hasMatchGroups
              ? groupedList
              : [
                  {
                    value: 'general' as const,
                    label: '全部能力',
                    description: '按模块与场景浏览能力库',
                    assets: list,
                  },
                ]
            ).map((group) => (
              <section key={group.value}>
                <div className="mb-3 flex flex-wrap items-baseline gap-x-3 gap-y-1">
                  <h2 className="font-semibold">{group.label}</h2>
                  <span className="text-xs text-muted-foreground">
                    {group.description} · {group.assets.length} 项
                  </span>
                </div>
                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                  {group.assets.map((asset) => (
                    <CapabilityCard
                      key={asset.ID}
                      asset={asset}
                      selected={Boolean(selected[asset.ID])}
                      onSelect={(checked) =>
                        setSelected((current) => {
                          const next = { ...current }
                          if (checked) next[asset.ID] = asset
                          else delete next[asset.ID]
                          return next
                        })
                      }
                      onView={() => setDetailAsset(asset)}
                    />
                  ))}
                </div>
              </section>
            ))}
          </div>
          <CustomPagination
            current={filters.page}
            pageSize={filters.pageSize}
            total={total}
            pageSizeOptions={[18, 36, 72]}
            onChange={(page, pageSize) => patchFilters({ page, pageSize })}
          />
        </>
      )}

      <CapabilityDetailSheet
        open={Boolean(detailAsset)}
        onOpenChange={(open) => !open && setDetailAsset(null)}
        asset={detailAsset}
        onEdit={() => {
          setEditingAsset(detailAsset)
          setFormOpen(true)
        }}
        onDelete={() => void deleteAsset()}
      />
      <CapabilityFormSheet
        open={formOpen}
        onOpenChange={setFormOpen}
        asset={editingAsset}
        categoryTree={filterQuery.data?.categoryTree ?? []}
        isSaving={createMutation.isPending || updateMutation.isPending}
        onSave={saveAsset}
      />
      <ImportCapabilitySheet
        open={importOpen}
        onOpenChange={setImportOpen}
        isImporting={importMutation.isPending}
        onImport={(data) => importMutation.mutate(data, { onSuccess: () => setImportOpen(false) })}
      />
      <ClientPlanFormSheet
        open={planOpen}
        onOpenChange={setPlanOpen}
        assets={selectedAssets}
        matchContext={matchContext}
        isSaving={createPlanMutation.isPending}
        onSave={savePlan}
      />
      <ConfirmDialog />
    </div>
  )
}

export default CapabilityLibraryPage
