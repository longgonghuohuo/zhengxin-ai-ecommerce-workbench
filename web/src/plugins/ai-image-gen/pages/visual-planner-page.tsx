import { useCallback, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { Separator } from '@/components/ui/separator'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { MediaModelSelector } from '@/plugins/model-manager/components'
import {
  AlertCircle,
  ImageIcon,
  Layers,
  Loader2,
  Pencil,
  Eye,
  Sparkles,
  Trash2,
  Wand2,
} from 'lucide-react'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'
import { copyText } from '@/lib/clipboard'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import {
  MaterialSlotUploader,
} from '../components/material-slot-uploader'
import {
  hasUploadingMaterial,
  toMaterialSlots,
  type MaterialSlotMap,
} from '../components/material-slot-utils'
import {
  useCreateSchemePlan,
  useDeleteSchemePlan,
  useGenerateSchemes,
  usePreviewAssembledPrompt,
  usePromptTemplates,
  useSchemePlan,
  useSchemePlans,
  useSchemeScenes,
  useUpdateScheme,
} from '../hooks'
import type { AssembledPrompt, MaterialRole, PromptTemplate, Scheme, SchemePlan } from '../types'

const ASPECT_RATIOS = ['1:1', '3:4', '4:3', '9:16', '16:9', '2:3', '3:2']

/** 不同场景需要的素材角色不一样，只展示用得上的槽，避免一屏八个空框 */
const SCENE_ROLES: Record<string, MaterialRole[]> = {
  main_image: ['product', 'reference', 'logo', 'mood'],
  detail: ['product', 'reference', 'logo', 'mood'],
  sku: ['product', 'reference', 'logo'],
  buyer_show: ['product', 'mood', 'model'],
  storyboard: ['product', 'previous', 'mood', 'model'],
}

const SCHEME_STATUS_META: Record<
  Scheme['status'],
  { label: string; className: string }
> = {
  draft: { label: '待生图', className: 'bg-muted text-muted-foreground' },
  generating: { label: '生成中', className: 'bg-blue-500/15 text-blue-600 dark:text-blue-400' },
  completed: { label: '已完成', className: 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400' },
  failed: { label: '失败', className: 'bg-destructive/15 text-destructive' },
}

export const VisualPlannerPage = () => {
  const [scene, setScene] = useState('main_image')
  const [productInfo, setProductInfo] = useState('')
  const [demand, setDemand] = useState('')
  const [count, setCount] = useState(4)
  const [templateId, setTemplateId] = useState<string>('0')
  const [genModelId, setGenModelId] = useState('')
  const [genModel, setGenModel] = useState('')
  const [aspectRatio, setAspectRatio] = useState('1:1')
  const [materials, setMaterials] = useState<MaterialSlotMap>({})
  const [preview, setPreview] = useState<AssembledPrompt | null>(null)

  // 选中的批次放 URL 而不是 useState：后台外壳在菜单/用户信息刷新时会重挂路由组件，
  // 放组件内 state 会导致「正看着方案，页面自己回到空态」。放 URL 还顺带能分享和刷新保持。
  const [searchParams, setSearchParams] = useSearchParams()
  const activePlanId = Number(searchParams.get('plan')) || undefined
  const setActivePlanId = useCallback(
    (id?: number) => {
      setSearchParams(
        (prev: URLSearchParams) => {
          const next = new URLSearchParams(prev)
          if (id) next.set('plan', String(id))
          else next.delete('plan')
          return next
        },
        { replace: true }
      )
    },
    [setSearchParams]
  )
  const [selectedIds, setSelectedIds] = useState<number[]>([])
  const [editing, setEditing] = useState<Scheme | null>(null)
  const [editForm, setEditForm] = useState({ title: '', intent: '', content: '', copy: '' })

  const { data: scenes = [] } = useSchemeScenes()
  const { data: templates = [] } = usePromptTemplates()
  const { data: planPage } = useSchemePlans({ page: 1, pageSize: 20 })
  const { data: activePlan, isFetching: planFetching } = useSchemePlan(activePlanId)
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const createPlan = useCreateSchemePlan()
  const deletePlan = useDeleteSchemePlan()
  const updateScheme = useUpdateScheme(activePlanId)
  const generate = useGenerateSchemes(activePlanId)
  const previewPrompt = usePreviewAssembledPrompt()

  const roles = SCENE_ROLES[scene] || ['product']
  const uploading = hasUploadingMaterial(materials)

  // 模板按分类分组，方便在几十条预设里找到对应场景那几条
  const groupedTemplates = useMemo(() => {
    const groups = new Map<string, PromptTemplate[]>()
    templates.forEach((item: PromptTemplate) => {
      const key = item.category || '未分类'
      groups.set(key, [...(groups.get(key) || []), item])
    })
    return [...groups.entries()]
  }, [templates])

  const schemes = activePlan?.schemes || []
  const allSelected = schemes.length > 0 && selectedIds.length === schemes.length

  const handleCreatePlan = async () => {
    if (uploading) {
      toast.error('素材还在上传，请稍候')
      return
    }
    if (!productInfo.trim() && toMaterialSlots(materials).length === 0) {
      toast.error('至少填写产品信息或上传商品素材')
      return
    }
    const plan = await createPlan.mutateAsync({
      scene,
      productInfo: productInfo.trim(),
      demand: demand.trim(),
      materials: toMaterialSlots(materials),
      templateId: Number(templateId) || 0,
      modelId: Number(genModelId) || 0,
      model: genModel,
      aspectRatio,
      count,
    })
    setActivePlanId(plan.ID)
    setSelectedIds([])
  }

  // 预览「最终会喂给生图模型的那段文本」。有勾选方案就按第一条方案预览，
  // 否则只预览模板+素材角色块，让用户在花钱前先确认变量填对了、素材角色没错位。
  const handlePreview = async (scheme?: Scheme) => {
    const vars: Record<string, string> = {
      产品信息: productInfo.trim(),
      画面比例: aspectRatio,
      画面要求: scheme
        ? [demand.trim(), scheme.content, scheme.copy && `画面文案与排版：${scheme.copy}`]
            .filter(Boolean)
            .join('\n')
        : demand.trim(),
    }
    const tplId = Number(templateId) || 0
    const result = await previewPrompt.mutateAsync({
      templateId: tplId,
      prompt: tplId > 0 ? '' : scheme?.content || '',
      vars,
      materials: toMaterialSlots(materials),
    })
    setPreview(result)
  }

  const handleGenerate = async () => {
    if (!activePlanId) return
    if (!genModel) {
      toast.error('请先选择生图模型')
      return
    }
    await generate.mutateAsync({
      planId: activePlanId,
      schemeIds: selectedIds,
      modelId: Number(genModelId),
      model: genModel,
      aspectRatio,
    })
  }

  const handleDeletePlan = async (plan: SchemePlan) => {
    const ok = await confirm({
      title: '删除策划批次',
      description: `「${plan.title}」及其全部方案将被删除，已生成的图片不受影响。`,
      confirmText: '删除',
      variant: 'destructive',
    })
    if (!ok) return
    await deletePlan.mutateAsync(plan.ID)
    if (activePlanId === plan.ID) setActivePlanId(undefined)
  }

  const openEditor = (scheme: Scheme) => {
    setEditing(scheme)
    setEditForm({
      title: scheme.title,
      intent: scheme.intent,
      content: scheme.content,
      copy: scheme.copy,
    })
  }

  const submitEdit = async () => {
    if (!editing) return
    if (!editForm.content.trim()) {
      toast.error('方案正文不能为空')
      return
    }
    await updateScheme.mutateAsync({ id: editing.ID, ...editForm })
    setEditing(null)
  }

  return (
    <div className="w-full space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold">视觉策划台</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            素材按角色分槽 → AI 产出多条可执行方案 → 勾选后批量生图
          </p>
        </div>
      </div>

      <div className="grid gap-4 lg:grid-cols-[minmax(0,420px)_minmax(0,1fr)]">
        {/* 左：策划配置 */}
        <Card className="lg:sticky lg:top-4 lg:self-start">
          <CardHeader className="pb-3">
            <CardTitle className="flex items-center gap-2 text-base">
              <Layers className="h-4 w-4" />
              策划配置
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label className="text-xs">场景</Label>
                <Select value={scene} onValueChange={(next) => { setScene(next); }}>
                  <SelectTrigger className="h-9">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {scenes.map((item) => (
                      <SelectItem key={item.value} value={item.value}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label className="text-xs">方案条数</Label>
                <Select value={String(count)} onValueChange={(v) => setCount(Number(v))}>
                  <SelectTrigger className="h-9">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {[2, 3, 4, 6, 8, 10, 12].map((n) => (
                      <SelectItem key={n} value={String(n)}>
                        {n} 条
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="space-y-1.5">
              <Label className="text-xs">素材（按角色上传，顺序由系统定）</Label>
              <MaterialSlotUploader roles={roles} value={materials} onChange={setMaterials} />
            </div>

            <div className="space-y-1.5">
              <Label className="text-xs">产品信息与卖点</Label>
              <Textarea
                value={productInfo}
                onChange={(e) => setProductInfo(e.target.value)}
                placeholder="产品名、规格、核心卖点、目标人群…… 策划只会基于这里写的事实，不编造"
                className="min-h-[80px] resize-none text-sm"
              />
            </div>

            <div className="space-y-1.5">
              <Label className="text-xs">本次画面要求（可选）</Label>
              <Textarea
                value={demand}
                onChange={(e) => setDemand(e.target.value)}
                placeholder="风格倾向、必须出现的元素、禁止项……"
                className="min-h-[60px] resize-none text-sm"
              />
            </div>

            <Separator />

            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label className="text-xs">生图提示词模板</Label>
                <Select value={templateId} onValueChange={setTemplateId}>
                  <SelectTrigger className="h-9">
                    <SelectValue placeholder="不套模板" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="0">不套模板（直接用方案正文）</SelectItem>
                    {groupedTemplates.map(([category, items]) => (
                      <div key={category}>
                        <div className="px-2 py-1.5 text-[11px] font-medium text-muted-foreground">
                          {category}
                        </div>
                        {items.map((item) => (
                          <SelectItem key={item.ID} value={String(item.ID)}>
                            {item.title}
                          </SelectItem>
                        ))}
                      </div>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label className="text-xs">画面比例</Label>
                <Select value={aspectRatio} onValueChange={setAspectRatio}>
                  <SelectTrigger className="h-9">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {ASPECT_RATIOS.map((r) => (
                      <SelectItem key={r} value={r}>
                        {r}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="space-y-1.5">
              <Label className="text-xs">生图模型</Label>
              <MediaModelSelector
                modelType="image"
                valueType="id"
                value={genModelId}
                onChange={setGenModelId}
                onSelect={(selected) => setGenModel(selected.name)}
                className="h-9 w-full"
              />
            </div>

            <div className="flex gap-2">
              <Button
                className="flex-1"
                onClick={handleCreatePlan}
                disabled={createPlan.isPending || uploading}
              >
                {createPlan.isPending ? (
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                ) : (
                  <Sparkles className="mr-2 h-4 w-4" />
                )}
                开始策划
              </Button>
              <Button
                variant="outline"
                title="预览最终喂给生图模型的提示词"
                onClick={() => handlePreview()}
                disabled={previewPrompt.isPending}
              >
                {previewPrompt.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Eye className="h-4 w-4" />
                )}
              </Button>
            </div>

            {(planPage?.list?.length ?? 0) > 0 && (
              <>
                <Separator />
                <div className="space-y-1.5">
                  <Label className="text-xs">历史批次</Label>
                  <ScrollArea className="h-[180px] rounded-md border">
                    <div className="space-y-1 p-2">
                      {planPage?.list?.map((plan) => (
                        <div
                          key={plan.ID}
                          className={cn(
                            'flex items-center gap-2 rounded-md px-2 py-1.5 text-xs hover:bg-muted/60',
                            activePlanId === plan.ID && 'bg-muted'
                          )}
                        >
                          <button
                            type="button"
                            className="min-w-0 flex-1 text-left"
                            onClick={() => {
                              setActivePlanId(plan.ID)
                              setSelectedIds([])
                            }}
                          >
                            <span className="line-clamp-1 font-medium">{plan.title}</span>
                            <span className="text-[10px] text-muted-foreground">
                              {plan.status === 'planning'
                                ? '策划中…'
                                : plan.status === 'failed'
                                  ? '策划失败'
                                  : `${plan.count} 条方案`}
                            </span>
                          </button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-6 w-6 shrink-0"
                            onClick={() => handleDeletePlan(plan)}
                          >
                            <Trash2 className="h-3 w-3 text-destructive" />
                          </Button>
                        </div>
                      ))}
                    </div>
                  </ScrollArea>
                </div>
              </>
            )}
          </CardContent>
        </Card>

        {/* 右：方案与结果 */}
        <Card className="min-h-[480px]">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="flex items-center gap-2 text-base">
              方案
              {activePlan && (
                <Badge variant="secondary" className="text-[10px]">
                  {activePlan.title}
                </Badge>
              )}
              {planFetching && <Loader2 className="h-3 w-3 animate-spin text-muted-foreground" />}
            </CardTitle>
            {schemes.length > 0 && (
              <div className="flex items-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() =>
                    setSelectedIds(allSelected ? [] : schemes.map((item) => item.ID))
                  }
                >
                  {allSelected ? '取消全选' : '全选'}
                </Button>
                <Button size="sm" onClick={handleGenerate} disabled={generate.isPending}>
                  {generate.isPending ? (
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  ) : (
                    <Wand2 className="mr-2 h-4 w-4" />
                  )}
                  生图（{selectedIds.length || schemes.length}）
                </Button>
              </div>
            )}
          </CardHeader>
          <CardContent>
            {!activePlan ? (
              <div className="flex flex-col items-center justify-center py-24 text-center text-muted-foreground">
                <Layers className="mb-3 h-10 w-10 opacity-40" />
                <p className="text-sm">左侧填好素材和产品信息，点「开始策划」</p>
                <p className="mt-1 text-xs">AI 会先出多条方案，你确认后再花钱生图</p>
              </div>
            ) : activePlan.status === 'planning' ? (
              <div className="flex flex-col items-center justify-center py-24 text-center text-muted-foreground">
                <Loader2 className="mb-3 h-8 w-8 animate-spin" />
                <p className="text-sm">正在策划 {activePlan.count} 条方案…</p>
              </div>
            ) : activePlan.status === 'failed' ? (
              <div className="flex flex-col items-center justify-center gap-2 py-24 text-center">
                <AlertCircle className="h-8 w-8 text-destructive" />
                <p className="text-sm font-medium">策划失败</p>
                <p className="max-w-md text-xs text-muted-foreground">
                  {activePlan.errorMessage || '未知错误'}
                </p>
              </div>
            ) : (
              <div className="grid gap-3 xl:grid-cols-2">
                {schemes.map((scheme) => {
                  const meta = SCHEME_STATUS_META[scheme.status]
                  const checked = selectedIds.includes(scheme.ID)
                  return (
                    <div key={scheme.ID} className="rounded-lg border p-3">
                      <div className="flex items-start gap-2">
                        <Checkbox
                          checked={checked}
                          onCheckedChange={(next) =>
                            setSelectedIds((prev) =>
                              next
                                ? [...prev, scheme.ID]
                                : prev.filter((id) => id !== scheme.ID)
                            )
                          }
                          className="mt-1"
                        />
                        <div className="min-w-0 flex-1">
                          <div className="flex items-center gap-2">
                            <span className="truncate text-sm font-medium">
                              {scheme.seq}. {scheme.title}
                            </span>
                            <Badge className={cn('shrink-0 text-[10px]', meta.className)}>
                              {meta.label}
                            </Badge>
                          </div>
                          {scheme.intent && (
                            <p className="mt-1 text-xs text-muted-foreground">{scheme.intent}</p>
                          )}
                        </div>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-7 w-7 shrink-0"
                          title="看这条方案的最终提示词"
                          onClick={() => handlePreview(scheme)}
                        >
                          <Eye className="h-3.5 w-3.5" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-7 w-7 shrink-0"
                          onClick={() => openEditor(scheme)}
                        >
                          <Pencil className="h-3.5 w-3.5" />
                        </Button>
                      </div>

                      <p className="mt-2 line-clamp-4 text-xs leading-relaxed text-muted-foreground">
                        {scheme.content}
                      </p>

                      {scheme.status === 'failed' && scheme.errorMessage && (
                        <p className="mt-2 rounded bg-destructive/10 px-2 py-1 text-[11px] text-destructive">
                          {scheme.errorMessage}
                        </p>
                      )}

                      {/* 固定最小高度：结果图走外部 CDN，加载期间容器不能塌成 0 高，否则整列卡片会跳动、
                          看起来像"生成完了却没图"。张数很少，不用 lazy，直接开始下载。 */}
                      <div className="mt-3 flex min-h-28 items-center justify-center overflow-hidden rounded-md border bg-muted/30">
                        {scheme.resultImage ? (
                          <img
                            src={scheme.resultImage}
                            alt={scheme.title}
                            className="max-h-64 w-full object-contain"
                          />
                        ) : scheme.status === 'generating' ? (
                          <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
                        ) : (
                          <ImageIcon className="h-5 w-5 text-muted-foreground opacity-40" />
                        )}
                      </div>
                    </div>
                  )
                })}
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <Sheet open={Boolean(editing)} onOpenChange={(open) => !open && setEditing(null)}>
        <SheetContent className="w-full sm:max-w-xl">
          <SheetHeader>
            <SheetTitle>编辑方案</SheetTitle>
            <SheetDescription>
              正文会直接拼进生图提示词，改完再生图
            </SheetDescription>
          </SheetHeader>
          <div className="space-y-4 overflow-y-auto px-4 py-4">
            <div className="space-y-1.5">
              <Label className="text-xs">标题</Label>
              <Input
                value={editForm.title}
                onChange={(e) => setEditForm({ ...editForm, title: e.target.value })}
              />
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs">设计意图</Label>
              <Input
                value={editForm.intent}
                onChange={(e) => setEditForm({ ...editForm, intent: e.target.value })}
              />
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs">方案正文 *</Label>
              <Textarea
                value={editForm.content}
                onChange={(e) => setEditForm({ ...editForm, content: e.target.value })}
                className="min-h-[220px] text-sm"
              />
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs">画面文案与排版</Label>
              <Textarea
                value={editForm.copy}
                onChange={(e) => setEditForm({ ...editForm, copy: e.target.value })}
                className="min-h-[100px] text-sm"
              />
            </div>
          </div>
          <SheetFooter>
            <Button variant="outline" onClick={() => setEditing(null)}>
              取消
            </Button>
            <Button onClick={submitEdit} disabled={updateScheme.isPending}>
              {updateScheme.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              保存
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>

      <Sheet open={Boolean(preview)} onOpenChange={(open) => !open && setPreview(null)}>
        <SheetContent className="w-full sm:max-w-2xl">
          <SheetHeader>
            <SheetTitle>最终提示词预览</SheetTitle>
            <SheetDescription>
              这就是会原样发给生图模型的内容，图片按下面的编号顺序一起送出
            </SheetDescription>
          </SheetHeader>
          <div className="space-y-4 overflow-y-auto px-4 py-4">
            {preview?.imageUrls?.length ? (
              <div className="space-y-1.5">
                <Label className="text-xs">随图上传顺序（{preview.imageUrls.length} 张）</Label>
                <div className="flex flex-wrap gap-2">
                  {preview.imageUrls.map((url, index) => (
                    <div key={`${url}-${index}`} className="relative">
                      <img
                        src={url}
                        alt={`图${index + 1}`}
                        className="h-16 w-16 rounded border object-cover"
                      />
                      <span className="absolute left-0 top-0 rounded-br bg-primary px-1 text-[10px] text-primary-foreground">
                        图{index + 1}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            ) : (
              <p className="text-xs text-muted-foreground">本次没有随图素材，纯文本生成。</p>
            )}
            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <Label className="text-xs">提示词全文</Label>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-6 text-xs"
                  onClick={() => {
                    void copyText(preview?.prompt || '')
                    toast.success('已复制')
                  }}
                >
                  复制
                </Button>
              </div>
              <pre className="max-h-[52vh] overflow-auto whitespace-pre-wrap rounded-md border bg-muted/30 p-3 text-xs leading-relaxed">
                {preview?.prompt}
              </pre>
            </div>
          </div>
        </SheetContent>
      </Sheet>

      <ConfirmDialog />
    </div>
  )
}

export default VisualPlannerPage
