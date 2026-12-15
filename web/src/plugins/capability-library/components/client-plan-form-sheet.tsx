import { useEffect, useState } from 'react'
import { Bot, Star, Trash2, Wrench } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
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
import { TagInput } from '@/components/ui/tag-input'
import { Textarea } from '@/components/ui/textarea'
import { CAPABILITY_CUSTOMER_PROFILES } from '../lib'
import type {
  CapabilityAsset,
  CapabilityAssetType,
  ClientPlan,
  ClientPlanInput,
  ClientPlanMatchContext,
  ClientPlanPriority,
} from '../types'

interface PlanItemDraft {
  assetID: number
  assetName: string
  assetType: CapabilityAssetType
  businessModule: string
  scene: string
  primaryCategory: string
  secondaryCategory: string
  priority: ClientPlanPriority
  reason: string
  adaptedContent: string
  note: string
  sortOrder: number
}

interface ClientPlanFormSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  assets?: CapabilityAsset[]
  plan?: ClientPlan | null
  matchContext?: ClientPlanMatchContext
  isSaving?: boolean
  onSave: (data: ClientPlanInput) => void
}

const PLAN_PRIORITIES: ClientPlanPriority[] = ['S级首战', '并行试点', '第二阶段', '长期储备']
const EMPTY_CAPABILITY_ASSETS: CapabilityAsset[] = []

const emptyMatchContext = (): ClientPlanMatchContext => ({
  customerProfiles: [],
  platforms: [],
  businessModules: [],
  scenes: [],
  primaryScene: '',
  primaryCategories: [],
  secondaryCategories: [],
  products: [],
  currentStage: 'pilot',
  owner: '',
  successMetric: '',
  availableMaterials: '',
})

const normalizePriority = (
  value: string | undefined,
  fallback: ClientPlanPriority = '第二阶段'
): ClientPlanPriority => {
  if (PLAN_PRIORITIES.includes(value as ClientPlanPriority)) return value as ClientPlanPriority
  if (value === '首批落地') return '并行试点'
  if (value === '后续补充') return '第二阶段'
  return fallback
}

const defaultPriority = (
  asset: CapabilityAsset,
  context: ClientPlanMatchContext
): ClientPlanPriority => {
  if (
    asset.matchGroup === 'primary-scene' ||
    (context.primaryScene && asset.scene === context.primaryScene)
  ) {
    return 'S级首战'
  }
  if (asset.matchGroup === 'category-product' || asset.matchGroup === 'channel') {
    return '并行试点'
  }
  return '第二阶段'
}

export function ClientPlanFormSheet({
  open,
  onOpenChange,
  assets = EMPTY_CAPABILITY_ASSETS,
  plan,
  matchContext,
  isSaving,
  onSave,
}: ClientPlanFormSheetProps) {
  const [customerName, setCustomerName] = useState('')
  const [customerContext, setCustomerContext] = useState('')
  const [diagnosis, setDiagnosis] = useState('')
  const [status, setStatus] = useState<'draft' | 'ready'>('draft')
  const [context, setContext] = useState<ClientPlanMatchContext>(emptyMatchContext)
  const [items, setItems] = useState<PlanItemDraft[]>([])

  useEffect(() => {
    if (!open) return
    const initialContext = {
      ...emptyMatchContext(),
      ...(plan?.matchContext ?? matchContext ?? {}),
    }
    setCustomerName(plan?.customerName ?? '')
    setCustomerContext(plan?.customerContext ?? '')
    setDiagnosis(plan?.diagnosis ?? '')
    setStatus(plan?.status ?? 'draft')
    setContext(initialContext)
    setItems(
      plan
        ? plan.items.map((item, index) => ({
            assetID: item.assetID ?? 0,
            assetName: item.assetName,
            assetType: item.assetType,
            businessModule: item.businessModule,
            scene: item.scene,
            primaryCategory: item.primaryCategory,
            secondaryCategory: item.secondaryCategory,
            priority: normalizePriority(item.priority),
            reason: item.reason,
            adaptedContent: item.adaptedContent,
            note: item.note,
            sortOrder: index,
          }))
        : assets.map((asset, index) => ({
            assetID: asset.ID,
            assetName: asset.name,
            assetType: asset.assetType,
            businessModule: asset.businessModule,
            scene: asset.scene,
            primaryCategory: asset.primaryCategory,
            secondaryCategory: asset.secondaryCategory,
            priority: defaultPriority(asset, initialContext),
            reason: (asset.matchReasons ?? []).join('；'),
            adaptedContent: asset.masterContent,
            note: '',
            sortOrder: index,
          }))
    )
  }, [assets, matchContext, open, plan])

  const updateItem = (index: number, patch: Partial<PlanItemDraft>) =>
    setItems((current) =>
      current.map((item, itemIndex) => (itemIndex === index ? { ...item, ...patch } : item))
    )

  const handleSubmit = () => {
    if (!customerName.trim()) return toast.error('请输入客户或项目名称')
    if (context.scenes.length > 0 && !context.primaryScene)
      return toast.error('请选择 S 级首战场景')
    if (context.primaryScene && !context.scenes.includes(context.primaryScene)) {
      return toast.error('S 级首战场景必须来自已选场景')
    }
    if (items.some((item) => !item.assetID)) {
      return toast.error('方案中存在已失效的能力资产，请删除后再保存')
    }
    onSave({
      customerName: customerName.trim(),
      customerContext,
      diagnosis,
      matchContext: context,
      status,
      items: items.map((item, index) => ({
        assetID: item.assetID,
        priority: item.priority,
        reason: item.reason,
        adaptedContent: item.adaptedContent,
        note: item.note,
        sortOrder: index,
      })),
    })
  }

  const profileLabels = context.customerProfiles.map(
    (profileID) =>
      CAPABILITY_CUSTOMER_PROFILES.find((profile) => profile.id === profileID)?.label ?? profileID
  )

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[960px] sm:max-w-[960px]">
        <SheetHeader>
          <SheetTitle>{plan ? '编辑多智能体客户方案' : '生成多智能体客户方案'}</SheetTitle>
          <SheetDescription>
            保留第一次场景会诊断快照，明确一个 S 级首战，再安排并行试点和后续阶段。
          </SheetDescription>
        </SheetHeader>
        <div className="space-y-6 px-4 py-2">
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label>客户/项目名称</Label>
              <Input
                aria-label="客户/项目名称"
                value={customerName}
                onChange={(event) => setCustomerName(event.target.value)}
              />
            </div>
            <div className="space-y-2">
              <Label>方案状态</Label>
              <Select
                value={status}
                onValueChange={(value) => setStatus(value as 'draft' | 'ready')}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="draft">草稿</SelectItem>
                  <SelectItem value="ready">可交付</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <section className="space-y-4 rounded-xl border bg-muted/25 p-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h3 className="font-medium">第一次场景会诊断快照</h3>
                <p className="text-sm text-muted-foreground">
                  这些条件随方案保存，后续可复盘为什么这样开方。
                </p>
              </div>
              {context.primaryScene && (
                <Badge className="gap-1 bg-amber-500 text-white hover:bg-amber-500">
                  <Star className="size-3 fill-current" />
                  S级首战：{context.primaryScene}
                </Badge>
              )}
            </div>
            <div className="grid gap-3 text-sm sm:grid-cols-2">
              <div>
                <p className="text-xs text-muted-foreground">客户类型 / 渠道</p>
                <div className="mt-1 flex flex-wrap gap-1">
                  {[...profileLabels, ...context.platforms].map((value) => (
                    <Badge key={value} variant="outline" className="font-normal">
                      {value}
                    </Badge>
                  ))}
                  {profileLabels.length + context.platforms.length === 0 && <span>待补充</span>}
                </div>
              </div>
              <div>
                <p className="text-xs text-muted-foreground">问题模块 / 场景</p>
                <div className="mt-1 flex flex-wrap gap-1">
                  {[...context.businessModules, ...context.scenes].map((value) => (
                    <Badge key={value} variant="outline" className="font-normal">
                      {value}
                    </Badge>
                  ))}
                  {context.businessModules.length + context.scenes.length === 0 && (
                    <span>待补充</span>
                  )}
                </div>
              </div>
              <div>
                <p className="text-xs text-muted-foreground">客户品类</p>
                <p className="mt-1">
                  {[...context.primaryCategories, ...context.secondaryCategories].join(' / ') ||
                    '待补充'}
                </p>
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="plan-products">产品对象</Label>
                <TagInput
                  id="plan-products"
                  value={context.products}
                  onChange={(products) => setContext((current) => ({ ...current, products }))}
                  placeholder="输入产品后按回车"
                />
              </div>
            </div>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              <div className="space-y-1.5">
                <Label>当前阶段</Label>
                <Select
                  value={context.currentStage}
                  onValueChange={(currentStage) =>
                    setContext((current) => ({
                      ...current,
                      currentStage: currentStage as ClientPlanMatchContext['currentStage'],
                    }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="diagnosis">诊断中</SelectItem>
                    <SelectItem value="pilot">首战试点</SelectItem>
                    <SelectItem value="iteration">迭代扩展</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>陪跑负责人</Label>
                <Input
                  aria-label="陪跑负责人"
                  value={context.owner}
                  onChange={(event) =>
                    setContext((current) => ({ ...current, owner: event.target.value }))
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label>首战成功指标</Label>
                <Input
                  aria-label="首战成功指标"
                  value={context.successMetric}
                  onChange={(event) =>
                    setContext((current) => ({ ...current, successMetric: event.target.value }))
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label>现有资料</Label>
                <Input
                  aria-label="现有资料"
                  value={context.availableMaterials}
                  onChange={(event) =>
                    setContext((current) => ({
                      ...current,
                      availableMaterials: event.target.value,
                    }))
                  }
                />
              </div>
            </div>
          </section>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label>客户情况</Label>
              <Textarea
                aria-label="客户情况"
                value={customerContext}
                onChange={(event) => setCustomerContext(event.target.value)}
                rows={4}
              />
            </div>
            <div className="space-y-2">
              <Label>专家诊断</Label>
              <Textarea
                aria-label="专家诊断"
                value={diagnosis}
                onChange={(event) => setDiagnosis(event.target.value)}
                rows={4}
              />
            </div>
          </div>

          <div className="space-y-3">
            <div>
              <h3 className="font-medium">阶段化能力处方</h3>
              <p className="text-sm text-muted-foreground">
                客户适配稿是公共母版的独立副本，修改不会回写能力库。
              </p>
            </div>
            {items.length === 0 ? (
              <div className="rounded-lg border border-dashed py-10 text-center text-sm text-muted-foreground">
                尚未选择能力，请从能力库勾选后生成方案。
              </div>
            ) : (
              items.map((item, index) => {
                const Icon = item.assetType === 'agent' ? Bot : Wrench
                return (
                  <div key={`${item.assetID}-${index}`} className="space-y-4 rounded-xl border p-4">
                    <div className="flex items-start gap-3">
                      <Icon className="mt-0.5 size-5 text-muted-foreground" />
                      <div className="min-w-0 flex-1">
                        <p className="font-medium">{item.assetName}</p>
                        <div className="mt-1 flex flex-wrap gap-1">
                          <Badge variant="secondary">
                            {item.assetType === 'agent' ? 'Agent' : 'Skill'}
                          </Badge>
                          <Badge variant="outline">
                            {item.businessModule} / {item.scene}
                          </Badge>
                          {item.primaryCategory && (
                            <Badge variant="outline">
                              {[item.primaryCategory, item.secondaryCategory]
                                .filter(Boolean)
                                .join(' / ')}
                            </Badge>
                          )}
                        </div>
                      </div>
                      <Button
                        type="button"
                        size="icon"
                        variant="ghost"
                        aria-label={`移除${item.assetName}`}
                        onClick={() =>
                          setItems((current) =>
                            current.filter((_, itemIndex) => itemIndex !== index)
                          )
                        }
                      >
                        <Trash2 className="size-4" />
                      </Button>
                    </div>
                    <div className="grid gap-4 sm:grid-cols-[180px_1fr]">
                      <div className="space-y-2">
                        <Label>落地阶段</Label>
                        <Select
                          value={item.priority}
                          onValueChange={(priority) =>
                            updateItem(index, { priority: priority as ClientPlanPriority })
                          }
                        >
                          <SelectTrigger>
                            <span className="sr-only">落地阶段 {item.assetName}</span>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            {PLAN_PRIORITIES.map((priority) => (
                              <SelectItem key={priority} value={priority}>
                                {priority}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </div>
                      <div className="space-y-2">
                        <Label>推荐理由</Label>
                        <Input
                          value={item.reason}
                          onChange={(event) => updateItem(index, { reason: event.target.value })}
                        />
                      </div>
                    </div>
                    <div className="space-y-2">
                      <Label>客户适配稿</Label>
                      <Textarea
                        aria-label={`客户适配稿 ${item.assetName}`}
                        value={item.adaptedContent}
                        onChange={(event) =>
                          updateItem(index, { adaptedContent: event.target.value })
                        }
                        rows={12}
                        className="font-mono text-xs leading-relaxed"
                      />
                    </div>
                    <div className="space-y-2">
                      <Label>陪跑备注</Label>
                      <Textarea
                        aria-label={`陪跑备注 ${item.assetName}`}
                        value={item.note}
                        onChange={(event) => updateItem(index, { note: event.target.value })}
                        rows={2}
                      />
                    </div>
                  </div>
                )
              })
            )}
          </div>
        </div>
        <SheetFooter className="border-t">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type="button" onClick={handleSubmit} disabled={isSaving || items.length === 0}>
            {isSaving ? '保存中…' : '保存多智能体方案'}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
