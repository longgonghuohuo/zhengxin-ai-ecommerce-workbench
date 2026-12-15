import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import {
  Activity,
  ArrowLeft,
  BarChart3,
  Check,
  ClipboardList,
  FileUp,
  ImagePlus,
  Pencil,
  Play,
  Rocket,
  Trash2,
} from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { PageHeader } from '@/components/ui/page-header'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { AuthImage } from '@/plugins/media-library/components'
import {
  AssetVersionSheet,
  MetricImportSheet,
  ProductFormSheet,
  ProductSettingsPanel,
  PublicationSheet,
} from '../components'
import {
  useAssetVersions,
  useClosedLoop,
  useDeleteAssetVersion,
  useProductDetail,
  usePublications,
  useSetAssetVersionStatus,
} from '../hooks'
import type { AssetVersionItem } from '../types'
import { formatGMV, formatPercent, rankConclusion, VERSION_STATUS_LABELS } from '../utils'

export const ProductDetailPage = () => {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const rawId = Number(searchParams.get('id'))
  const productId = Number.isFinite(rawId) && rawId > 0 ? rawId : null
  const { data: detail, isLoading, isError } = useProductDetail(productId)
  const { data: versionsData } = useAssetVersions(
    { page: 1, pageSize: 200, productId: productId ?? 0 },
    productId !== null
  )
  const { data: closedLoop } = useClosedLoop(productId)
  const { data: publications } = usePublications(productId)
  const versions = versionsData?.list ?? []
  const mainVersions = versions.filter((item) => item.assetType === 'main')
  const [selectedVersionIds, setSelectedVersionIds] = useState<number[]>([])
  const [assetSheetOpen, setAssetSheetOpen] = useState(false)
  const [publicationOpen, setPublicationOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [editingProduct, setEditingProduct] = useState(false)
  const setStatus = useSetAssetVersionStatus()
  const deleteVersion = useDeleteAssetVersion()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  if (isLoading)
    return (
      <div className="w-full space-y-4">
        <Skeleton className="h-28 rounded-3xl" />
        <Skeleton className="h-[520px] rounded-3xl" />
      </div>
    )
  if (isError || !detail || !productId)
    return (
      <div className="flex min-h-72 flex-col items-center justify-center gap-3 rounded-3xl border">
        <p className="font-semibold">商品不存在或当前账号无权访问</p>
        <Button variant="outline" asChild>
          <Link to="/visual-assets/products">返回商品资产库</Link>
        </Button>
      </div>
    )

  const toggleVersion = (id: number) =>
    setSelectedVersionIds((current) =>
      current.includes(id) ? current.filter((item) => item !== id) : [...current, id]
    )

  const startCTR = () => {
    const ids = selectedVersionIds.length
      ? selectedVersionIds
      : mainVersions
          .filter((item) => item.status !== 'archived')
          .slice(0, 10)
          .map((item) => item.ID)
    const params = new URLSearchParams({
      productId: String(productId),
      assetVersionIds: ids.join(','),
    })
    navigate(`/visual-assets/main-image-ctr/workspace?${params}`)
  }

  const changeVersionStatus = async (version: AssetVersionItem, status: 'active' | 'archived') => {
    try {
      await setStatus.mutateAsync({ id: version.ID, status })
    } catch (error) {
      console.warn('[visual-asset-center] set version status rejected:', error)
    }
  }

  const removeVersion = async (version: AssetVersionItem) => {
    if (
      !(await confirm({
        title: '删除素材版本',
        description: `确定删除 V${version.version} 吗？当前启用或已有业务记录的版本不能删除。`,
        variant: 'destructive',
      }))
    )
      return
    try {
      await deleteVersion.mutateAsync(version.ID)
    } catch (error) {
      console.warn('[visual-asset-center] delete version rejected:', error)
    }
  }

  return (
    <div className="w-full space-y-5">
      <section className="relative overflow-hidden rounded-[28px] border bg-[linear-gradient(125deg,#102c24_0%,#17493b_58%,#b96b3d_160%)] p-5 text-white sm:p-7">
        <div className="absolute top-0 right-0 h-full w-1/3 bg-[radial-gradient(circle_at_center,rgba(255,213,145,.22),transparent_62%)]" />
        <div className="relative">
          <Button
            variant="ghost"
            className="mb-4 -ml-3 text-white hover:bg-white/10 hover:text-white"
            asChild
          >
            <Link to="/visual-assets/products">
              <ArrowLeft className="mr-2 h-4 w-4" />
              返回商品资产库
            </Link>
          </Button>
          <PageHeader
            title={detail.product.name}
            description={
              [detail.product.brand, detail.product.category, detail.product.code]
                .filter(Boolean)
                .join(' · ') || '商品视觉资产档案'
            }
          >
            <Button variant="secondary" onClick={() => setEditingProduct(true)}>
              <Pencil className="mr-2 h-4 w-4" />
              编辑商品
            </Button>
          </PageHeader>
          <div className="mt-6 flex flex-wrap gap-2 text-xs">
            <span className="rounded-full bg-white/10 px-3 py-1.5">
              主图版本 {mainVersions.length}
            </span>
            <span className="rounded-full bg-white/10 px-3 py-1.5">
              投放记录 {publications?.length ?? 0}
            </span>
          </div>
        </div>
      </section>

      <Tabs defaultValue="main" className="w-full">
        <TabsList className="grid h-auto w-full grid-cols-2 rounded-2xl p-1 sm:w-fit">
          <TabsTrigger value="main" className="px-5 py-2.5">
            <Activity className="mr-2 h-4 w-4" />
            主图闭环
          </TabsTrigger>
          <TabsTrigger value="settings" className="px-5 py-2.5">
            <ClipboardList className="mr-2 h-4 w-4" />
            商品设置
          </TabsTrigger>
        </TabsList>

        <TabsContent value="main" className="mt-4 space-y-4">
          <div className="flex flex-wrap gap-2">
            <Button onClick={() => setAssetSheetOpen(true)}>
              <ImagePlus className="mr-2 h-4 w-4" />
              新增主图版本
            </Button>
            <Button variant="outline" onClick={startCTR} disabled={!mainVersions.length}>
              <BarChart3 className="mr-2 h-4 w-4" />
              诊断所选版本
            </Button>
            <Button
              variant="outline"
              onClick={() => setPublicationOpen(true)}
              disabled={!mainVersions.length}
            >
              <Rocket className="mr-2 h-4 w-4" />
              记录上线
            </Button>
            <Button variant="outline" onClick={() => setImportOpen(true)}>
              <FileUp className="mr-2 h-4 w-4" />
              导入真实数据
            </Button>
          </div>
          <Card>
            <CardHeader>
              <CardTitle className="text-base">主图版本工作台</CardTitle>
            </CardHeader>
            <CardContent>
              {mainVersions.length ? (
                <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
                  {mainVersions.map((version) => (
                    <VersionCard
                      key={version.ID}
                      version={version}
                      selected={selectedVersionIds.includes(version.ID)}
                      onToggle={() => toggleVersion(version.ID)}
                      onActivate={() => void changeVersionStatus(version, 'active')}
                      onArchive={() => void changeVersionStatus(version, 'archived')}
                      onDelete={() => void removeVersion(version)}
                    />
                  ))}
                </div>
              ) : (
                <EmptyState
                  icon={ImagePlus}
                  title="还没有主图版本"
                  description="上传或从公司素材库选择图片，形成第一批可追踪版本。"
                />
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <div>
                <CardTitle className="text-base">预测 × 真实结果</CardTitle>
                <p className="text-muted-foreground mt-1 text-sm">
                  AI 分数只表示点击潜力；真实 CTR 来自导入的曝光和点击数据。
                </p>
              </div>
              <Button size="sm" variant="ghost" onClick={() => setImportOpen(true)}>
                更新数据
              </Button>
            </CardHeader>
            <CardContent>
              {closedLoop?.versions.length ? (
                <div className="space-y-3">
                  {closedLoop.versions.map((row) => (
                    <div
                      key={row.ID}
                      className="grid gap-4 rounded-2xl border p-4 lg:grid-cols-[72px_minmax(170px,1fr)_repeat(4,minmax(86px,auto))]"
                    >
                      <AuthImage
                        assetId={row.mediaAssetId}
                        alt={row.title || row.asset.name}
                        className="h-16 w-16 rounded-xl object-cover"
                      />
                      <div className="min-w-0">
                        <p className="truncate font-semibold">
                          V{row.version} · {row.title || row.asset.name}
                        </p>
                        <p className="text-muted-foreground mt-1 text-xs">
                          {rankConclusion(row.predictionRank, row.actualCtrRank)}
                        </p>
                      </div>
                      <Metric
                        label="AI 点击潜力"
                        value={row.prediction ? `${row.prediction.score} 分` : '待诊断'}
                        note={row.predictionRank ? `预测第 ${row.predictionRank}` : undefined}
                      />
                      <Metric
                        label="真实 CTR"
                        value={row.impressions > 0 ? formatPercent(row.actualCtr) : '待导入'}
                        note={row.actualCtrRank ? `实际第 ${row.actualCtrRank}` : undefined}
                      />
                      <Metric label="曝光 / 点击" value={`${row.impressions} / ${row.clicks}`} />
                      <Metric
                        label="订单 / GMV"
                        value={`${row.orders} / ${formatGMV(row.gmvCents)}`}
                      />
                    </div>
                  ))}
                </div>
              ) : (
                <EmptyState
                  icon={BarChart3}
                  title="闭环还差两步"
                  description="先进行 AI 点击潜力诊断，再记录上线并导入真实曝光/点击数据。"
                />
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-base">上线记录</CardTitle>
            </CardHeader>
            <CardContent>
              {publications?.length ? (
                <div className="grid gap-2 md:grid-cols-2">
                  {publications.map((item) => (
                    <div key={item.ID} className="rounded-xl border p-3">
                      <div className="flex items-center justify-between">
                        <p className="font-medium">
                          {item.platform} · {item.placement}
                        </p>
                        <Badge variant="outline">版本 #{item.assetVersionId}</Badge>
                      </div>
                      <p className="text-muted-foreground mt-1 text-xs">
                        {item.storeName || '未填店铺'} ·{' '}
                        {new Date(item.startedAt).toLocaleString('zh-CN')}
                      </p>
                    </div>
                  ))}
                </div>
              ) : (
                <p className="text-muted-foreground py-6 text-center text-sm">还没有素材上线记录</p>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="settings" className="mt-4">
          <ProductSettingsPanel productId={productId} skus={detail.skus} />
        </TabsContent>
      </Tabs>

      <AssetVersionSheet
        open={assetSheetOpen}
        onOpenChange={setAssetSheetOpen}
        productId={productId}
        assetType="main"
        title="新增主图版本"
      />
      <PublicationSheet
        open={publicationOpen}
        onOpenChange={setPublicationOpen}
        product={detail.product}
        versions={mainVersions}
        initialVersionId={selectedVersionIds[0]}
      />
      <MetricImportSheet open={importOpen} onOpenChange={setImportOpen} />
      <ProductFormSheet
        open={editingProduct}
        onOpenChange={setEditingProduct}
        product={detail.product}
      />
      <ConfirmDialog />
    </div>
  )
}

const VersionCard = ({
  version,
  selected,
  onToggle,
  onActivate,
  onArchive,
  onDelete,
}: {
  version: AssetVersionItem
  selected?: boolean
  onToggle?: () => void
  onActivate: () => void
  onArchive: () => void
  onDelete: () => void
}) => (
  <Card className={`overflow-hidden ${selected ? 'ring-primary ring-2' : ''}`}>
    <div className="relative">
      <AuthImage
        assetId={version.mediaAssetId}
        alt={version.title || version.asset.name}
        className="aspect-[4/3] w-full object-cover"
      />
      {onToggle && (
        <button
          type="button"
          onClick={onToggle}
          className={`absolute top-2 left-2 grid h-8 w-8 place-items-center rounded-full border shadow ${selected ? 'bg-primary text-primary-foreground' : 'bg-background/90'}`}
          aria-label="选择版本"
        >
          {selected && <Check className="h-4 w-4" />}
        </button>
      )}
      <Badge
        className="absolute top-2 right-2"
        variant={version.status === 'active' ? 'default' : 'secondary'}
      >
        {VERSION_STATUS_LABELS[version.status]}
      </Badge>
    </div>
    <CardContent className="space-y-3 p-3">
      <div>
        <p className="line-clamp-1 text-sm font-semibold">
          V{version.version} · {version.title || version.asset.name}
        </p>
        <p className="text-muted-foreground mt-1 text-xs">
          {version.source === 'ai-generated' ? 'AI 生成' : '人工上传'} ·{' '}
          {new Date(version.CreatedAt).toLocaleDateString('zh-CN')}
        </p>
      </div>
      <div className="flex flex-wrap gap-1">
        {version.status !== 'active' && (
          <Button size="sm" variant="outline" onClick={onActivate}>
            <Play className="mr-1 h-3.5 w-3.5" />
            启用
          </Button>
        )}
        {version.status !== 'archived' && (
          <Button size="sm" variant="ghost" onClick={onArchive}>
            归档
          </Button>
        )}
        <Button size="icon" variant="ghost" className="ml-auto" onClick={onDelete}>
          <Trash2 className="text-destructive h-4 w-4" />
        </Button>
      </div>
    </CardContent>
  </Card>
)

const Metric = ({ label, value, note }: { label: string; value: string; note?: string }) => (
  <div>
    <p className="text-muted-foreground text-xs">{label}</p>
    <p className="mt-1 font-semibold tabular-nums">{value}</p>
    {note && <p className="text-muted-foreground text-xs">{note}</p>}
  </div>
)

const EmptyState = ({
  icon: Icon,
  title,
  description,
}: {
  icon: typeof ImagePlus
  title: string
  description: string
}) => (
  <div className="flex min-h-40 flex-col items-center justify-center py-6 text-center">
    <Icon className="text-muted-foreground mb-3 h-8 w-8" />
    <p className="font-semibold">{title}</p>
    <p className="text-muted-foreground mt-1 max-w-md text-sm">{description}</p>
  </div>
)
