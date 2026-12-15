/**
 * 第三方接口按次计费配置（平台级，仅超管）
 *
 * 每调用一次第三方接口按 scene 扣费。scene 由各插件在 initialize 里登记（形如 <plugin>_<action>）。
 * 每个 scene 一行：配「每次调用单价(元)」+ 开关。未启用或单价为 0 则不扣。
 * 「同步接口目录」把代码里已登记但表里还没有的场景一键补进来（停用+0价）。
 */
import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Plus, RefreshCw, Loader2, Trash2, Save, Wand2 } from 'lucide-react'
import { PageHeader } from '@/components/ui/page-header'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  getApiCallPriceList,
  upsertApiCallPrice,
  deleteApiCallPrice,
  syncApiCallCatalog,
  type ApiCallPrice,
} from '../api/api-call-price'

/** scene 形如 <plugin>_<action>，取第一段当分组标签 */
const groupOf = (scene: string): string => {
  const i = scene.indexOf('_')
  return i > 0 ? scene.slice(0, i) : '其他'
}

const yuanToCents = (v: string): number => Math.max(0, Math.round((parseFloat(v) || 0) * 100))

export const ApiCallPricePage = () => {
  const qc = useQueryClient()
  const { data: rows = [], isLoading } = useQuery({
    queryKey: ['api-call-price-list'],
    queryFn: getApiCallPriceList,
  })

  // 行内编辑缓冲：scene -> { priceYuan }
  const [draftPrice, setDraftPrice] = useState<Record<string, string>>({})
  const [deleting, setDeleting] = useState<ApiCallPrice | null>(null)
  const [addOpen, setAddOpen] = useState(false)
  const [bulkOpen, setBulkOpen] = useState(false)

  const invalidate = () => qc.invalidateQueries({ queryKey: ['api-call-price-list'] })

  const upsertMut = useMutation({
    mutationFn: upsertApiCallPrice,
    onSuccess: () => {
      invalidate()
    },
    onError: (e: unknown) => toast.error(`保存失败：${(e as Error)?.message ?? ''}`),
  })

  const deleteMut = useMutation({
    mutationFn: deleteApiCallPrice,
    onSuccess: () => {
      toast.success('已删除')
      invalidate()
    },
    onError: (e: unknown) => toast.error(`删除失败：${(e as Error)?.message ?? ''}`),
  })

  const syncMut = useMutation({
    mutationFn: syncApiCallCatalog,
    onSuccess: (r) => {
      toast.success(r.added > 0 ? `已同步 ${r.added} 个新接口` : '接口目录已是最新')
      invalidate()
    },
    onError: (e: unknown) => toast.error(`同步失败：${(e as Error)?.message ?? ''}`),
  })

  const priceOf = (row: ApiCallPrice) =>
    draftPrice[row.scene] ?? (row.priceCents / 100).toFixed(2)

  const isDirty = (row: ApiCallPrice) =>
    draftPrice[row.scene] !== undefined &&
    yuanToCents(draftPrice[row.scene]) !== row.priceCents

  const savePrice = (row: ApiCallPrice) => {
    const cents = yuanToCents(priceOf(row))
    upsertMut.mutate(
      { id: row.id, scene: row.scene, name: row.name, priceCents: cents, enabled: row.enabled },
      {
        onSuccess: () => {
          toast.success('单价已保存')
          setDraftPrice((p) => {
            const next = { ...p }
            delete next[row.scene]
            return next
          })
          invalidate()
        },
      }
    )
  }

  const toggleEnabled = (row: ApiCallPrice, enabled: boolean) => {
    // 开关立即保存，带上当前(可能已编辑但未保存的)单价
    upsertMut.mutate({
      id: row.id,
      scene: row.scene,
      name: row.name,
      priceCents: yuanToCents(priceOf(row)),
      enabled,
    })
  }

  const enabledCount = useMemo(() => rows.filter((r) => r.enabled).length, [rows])

  return (
    <div className="w-full space-y-4">
      <PageHeader
        title="接口计费配置"
        description="每调用一次第三方接口按下方单价扣费。未启用或单价为 0 的接口不扣费。"
      >
        <Button
          variant="outline"
          onClick={() => syncMut.mutate()}
          disabled={syncMut.isPending}
        >
          {syncMut.isPending ? (
            <Loader2 className="mr-2 h-4 w-4 animate-spin" />
          ) : (
            <RefreshCw className="mr-2 h-4 w-4" />
          )}
          同步接口目录
        </Button>
        <Button
          variant="outline"
          onClick={() => setBulkOpen(true)}
          disabled={rows.length === 0}
        >
          <Wand2 className="mr-2 h-4 w-4" />
          批量填价
        </Button>
        <Button onClick={() => setAddOpen(true)}>
          <Plus className="mr-2 h-4 w-4" />
          新增接口
        </Button>
      </PageHeader>

      <Card>
        <CardContent className="p-0">
          <div className="flex items-center justify-between border-b px-4 py-3 text-sm text-muted-foreground">
            <span>
              共 {rows.length} 个接口，已启用计费{' '}
              <span className="font-medium text-foreground">{enabledCount}</span> 个
            </span>
            <span>单价单位：元 / 次</span>
          </div>
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-[110px]">平台</TableHead>
                  <TableHead>接口场景 (scene)</TableHead>
                  <TableHead>名称</TableHead>
                  <TableHead className="w-[200px]">单价（元/次）</TableHead>
                  <TableHead className="w-[120px]">计费开关</TableHead>
                  <TableHead className="w-[80px] text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {isLoading ? (
                  <TableRow>
                    <TableCell colSpan={6} className="h-24 text-center text-muted-foreground">
                      <Loader2 className="mx-auto h-5 w-5 animate-spin" />
                    </TableCell>
                  </TableRow>
                ) : rows.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={6} className="h-32 text-center text-muted-foreground">
                      还没有任何接口。点「同步接口目录」把代码里已接入计费的接口一键导入，或「新增接口」手动添加。
                    </TableCell>
                  </TableRow>
                ) : (
                  rows.map((row) => {
                    const plat = { label: groupOf(row.scene), className: 'bg-muted text-muted-foreground' }
                    const dirty = isDirty(row)
                    return (
                      <TableRow key={row.scene}>
                        <TableCell>
                          <Badge variant="secondary" className={plat.className}>
                            {plat.label}
                          </Badge>
                        </TableCell>
                        <TableCell>
                          <code className="rounded bg-muted px-1.5 py-0.5 text-xs">
                            {row.scene}
                          </code>
                        </TableCell>
                        <TableCell className="text-sm">{row.name || '—'}</TableCell>
                        <TableCell>
                          <div className="flex items-center gap-2">
                            <span className="text-muted-foreground">¥</span>
                            <Input
                              type="number"
                              min={0}
                              step="0.01"
                              className="h-8 w-28"
                              value={priceOf(row)}
                              onChange={(e) =>
                                setDraftPrice((p) => ({ ...p, [row.scene]: e.target.value }))
                              }
                            />
                            {dirty && (
                              <Button
                                size="sm"
                                variant="ghost"
                                className="h-8 px-2"
                                onClick={() => savePrice(row)}
                                disabled={upsertMut.isPending}
                              >
                                <Save className="mr-1 h-3.5 w-3.5" />
                                保存
                              </Button>
                            )}
                          </div>
                        </TableCell>
                        <TableCell>
                          <Switch
                            checked={row.enabled}
                            onCheckedChange={(v) => toggleEnabled(row, v)}
                          />
                        </TableCell>
                        <TableCell className="text-right">
                          <Button
                            size="icon"
                            variant="ghost"
                            className="h-8 w-8 text-muted-foreground hover:text-destructive"
                            onClick={() => setDeleting(row)}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </TableCell>
                      </TableRow>
                    )
                  })
                )}
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <AddApiCallPriceSheet
        open={addOpen}
        onOpenChange={setAddOpen}
        onSaved={() => {
          setAddOpen(false)
          invalidate()
        }}
      />

      <BulkFillSheet
        open={bulkOpen}
        onOpenChange={setBulkOpen}
        rows={rows}
        onDone={() => {
          setBulkOpen(false)
          setDraftPrice({})
          invalidate()
        }}
      />

      <AlertDialog open={!!deleting} onOpenChange={(o) => !o && setDeleting(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除接口计价？</AlertDialogTitle>
            <AlertDialogDescription>
              将删除「{deleting?.name || deleting?.scene}」的计费配置。删除后该接口不再扣费，可随时重新「同步接口目录」补回。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (deleting) deleteMut.mutate(deleting.id)
                setDeleting(null)
              }}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

/** 新增接口计价（手动补一个 scene） */
const AddApiCallPriceSheet = ({
  open,
  onOpenChange,
  onSaved,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  onSaved: () => void
}) => {
  const [scene, setScene] = useState('')
  const [name, setName] = useState('')
  const [priceYuan, setPriceYuan] = useState('')
  const [enabled, setEnabled] = useState(true)

  const mut = useMutation({
    mutationFn: upsertApiCallPrice,
    onSuccess: () => {
      toast.success('已添加')
      setScene('')
      setName('')
      setPriceYuan('')
      setEnabled(true)
      onSaved()
    },
    onError: (e: unknown) => toast.error(`添加失败：${(e as Error)?.message ?? ''}`),
  })

  const submit = () => {
    const s = scene.trim()
    if (!s) {
      toast.error('请填写接口场景标识（scene）')
      return
    }
    mut.mutate({
      scene: s,
      name: name.trim(),
      priceCents: yuanToCents(priceYuan),
      enabled,
    })
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>新增接口计价</SheetTitle>
          <SheetDescription>
            手动添加一个接口场景。一般用「同步接口目录」自动导入即可，这里用于补充自定义场景。
          </SheetDescription>
        </SheetHeader>
        <div className="space-y-4 px-4 py-4">
          <div className="space-y-1.5">
            <label className="text-sm font-medium">接口场景标识 (scene)</label>
            <Input
              placeholder="如 weather_query"
              value={scene}
              onChange={(e) => setScene(e.target.value)}
            />
            <p className="text-xs text-muted-foreground">
              须与代码里计费点的 scene 完全一致，否则不会命中扣费。
            </p>
          </div>
          <div className="space-y-1.5">
            <label className="text-sm font-medium">名称</label>
            <Input
              placeholder="如 天气查询"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>
          <div className="space-y-1.5">
            <label className="text-sm font-medium">单价（元 / 次）</label>
            <Input
              type="number"
              min={0}
              step="0.01"
              placeholder="0.10"
              value={priceYuan}
              onChange={(e) => setPriceYuan(e.target.value)}
            />
          </div>
          <div className="flex items-center justify-between rounded-md border px-3 py-2.5">
            <span className="text-sm font-medium">立即启用计费</span>
            <Switch checked={enabled} onCheckedChange={setEnabled} />
          </div>
        </div>
        <SheetFooter className="px-4">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={submit} disabled={mut.isPending}>
            {mut.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            添加
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}

/** 按插件分组一键统一填价 + 开关 */
const BulkFillSheet = ({
  open,
  onOpenChange,
  rows,
  onDone,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  rows: ApiCallPrice[]
  onDone: () => void
}) => {
  const [scope, setScope] = useState('all')

  // 分组来自数据本身（scene 的第一段），不写死任何业务平台
  const scopes = useMemo(
    () => ['all', ...Array.from(new Set(rows.map((r) => groupOf(r.scene)))).sort()],
    [rows]
  )
  const [priceYuan, setPriceYuan] = useState('')
  const [enabled, setEnabled] = useState(true)

  const targets = useMemo(
    () => rows.filter((r) => scope === 'all' || r.scene.startsWith(`${scope}_`)),
    [rows, scope]
  )

  const mut = useMutation({
    mutationFn: async (payload: { priceCents: number; enabled: boolean }) => {
      await Promise.all(
        targets.map((r) =>
          upsertApiCallPrice({
            id: r.id,
            scene: r.scene,
            name: r.name,
            priceCents: payload.priceCents,
            enabled: payload.enabled,
          })
        )
      )
      return targets.length
    },
    onSuccess: (n) => {
      toast.success(`已批量设置 ${n} 个接口`)
      setPriceYuan('')
      onDone()
    },
    onError: (e: unknown) => toast.error(`批量设置失败：${(e as Error)?.message ?? ''}`),
  })

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>批量填价</SheetTitle>
          <SheetDescription>
            把所选分组的全部接口一次性设为同一单价与开关状态。会覆盖这些接口当前的单价和开关。
          </SheetDescription>
        </SheetHeader>
        <div className="space-y-4 px-4 py-4">
          <div className="space-y-1.5">
            <label className="text-sm font-medium">应用范围</label>
            <div className="flex gap-2">
              {scopes.map((s) => (
                <Button
                  key={s}
                  type="button"
                  variant={scope === s ? 'default' : 'outline'}
                  size="sm"
                  onClick={() => setScope(s)}
                >
                  {s === 'all' ? '全部' : s}
                </Button>
              ))}
            </div>
            <p className="text-xs text-muted-foreground">
              将影响 <span className="font-medium text-foreground">{targets.length}</span> 个接口。
            </p>
          </div>
          <div className="space-y-1.5">
            <label className="text-sm font-medium">统一单价（元 / 次）</label>
            <Input
              type="number"
              min={0}
              step="0.01"
              placeholder="0.10"
              value={priceYuan}
              onChange={(e) => setPriceYuan(e.target.value)}
            />
          </div>
          <div className="flex items-center justify-between rounded-md border px-3 py-2.5">
            <span className="text-sm font-medium">同时启用计费</span>
            <Switch checked={enabled} onCheckedChange={setEnabled} />
          </div>
        </div>
        <SheetFooter className="px-4">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button
            onClick={() => mut.mutate({ priceCents: yuanToCents(priceYuan), enabled })}
            disabled={mut.isPending || targets.length === 0}
          >
            {mut.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            应用到 {targets.length} 个接口
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}

export default ApiCallPricePage
