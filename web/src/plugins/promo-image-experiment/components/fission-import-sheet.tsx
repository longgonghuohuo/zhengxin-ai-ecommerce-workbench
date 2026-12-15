import { useState } from 'react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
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
import { AuthImage } from '@/plugins/media-library/components'
import { useFissionPlanOptions, useFissionTaskOptions, useImportFissionPlans } from '../hooks'
import type { ImportFissionPlanItem, PromoChangedElement } from '../types'
import { CHANGED_ELEMENT_LABELS } from '../utils/promo-image-experiment'

interface FissionImportSheetProps {
  experimentId: number
  open: boolean
  onOpenChange: (open: boolean) => void
}

type Draft = Omit<ImportFissionPlanItem, 'fixedElements'> & { fixedElements: string }

/**
 * 从「爆款主图裂变」导入候选图。
 *
 * 收敛发生在这一步：裂变的职责是发散（一个方案同时改场景、文案、层级很正常），
 * 上测试台之前必须说清这一版到底在测哪一项。说不清就不勾「只改了这一项」，
 * 记为复合变化，日后结论只能说「复合结构方向」，不能归因到单一元素。
 */
export function FissionImportSheet({ experimentId, open, onOpenChange }: FissionImportSheetProps) {
  const [taskId, setTaskId] = useState<number | null>(null)
  const [drafts, setDrafts] = useState<Record<number, Draft>>({})

  const tasks = useFissionTaskOptions()
  const plans = useFissionPlanOptions(taskId)
  const importPlans = useImportFissionPlans()

  const taskList = tasks.data ?? []
  const planList = plans.data ?? []
  const selected = Object.values(drafts)

  const toggle = (planId: number, title: string, position: number) => {
    setDrafts((previous) => {
      const next = { ...previous }
      if (next[planId]) {
        delete next[planId]
        return next
      }
      next[planId] = {
        planId,
        label: `实验组${position}`,
        role: 'challenger',
        changedElement: undefined,
        changedDetail: title,
        fixedElements: '产品颜色、结构、数量、包装、价格',
        singleVariable: false,
      }
      return next
    })
  }

  const patch = (planId: number, partial: Partial<Draft>) => {
    setDrafts((previous) => ({ ...previous, [planId]: { ...previous[planId], ...partial } }))
  }

  const incomplete = selected.some(
    (draft) => draft.role === 'challenger' && (!draft.changedElement || !draft.fixedElements.trim())
  )

  const handleImport = () => {
    importPlans.mutate(
      {
        experimentId,
        plans: selected.map((draft) => ({
          ...draft,
          fixedElements: draft.fixedElements
            .split(/[、,，\n]/)
            .map((item) => item.trim())
            .filter(Boolean),
        })),
      },
      {
        onSuccess: () => {
          setDrafts({})
          onOpenChange(false)
        },
      }
    )
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full sm:max-w-2xl">
        <SheetHeader>
          <SheetTitle>从爆款主图裂变导入候选图</SheetTitle>
          <SheetDescription>
            图在裂变插件里生成，这里只负责把它拉上测试台。每一版都要说清测的是哪一项。
          </SheetDescription>
        </SheetHeader>

        <div className="space-y-4 overflow-y-auto px-4 pb-4">
          <div className="space-y-1.5">
            <Label>裂变任务</Label>
            <Select
              value={taskId ? String(taskId) : undefined}
              onValueChange={(value) => {
                setTaskId(Number(value))
                setDrafts({})
              }}
            >
              <SelectTrigger>
                <SelectValue placeholder="选择一个已出图的裂变任务" />
              </SelectTrigger>
              <SelectContent>
                {taskList.map((task) => (
                  <SelectItem key={task.taskId} value={String(task.taskId)}>
                    #{task.taskId} {task.direction || task.rulePack} · {task.readyPlanCount} 张已出图
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {taskList.length === 0 && !tasks.isLoading ? (
              <p className="text-muted-foreground text-xs">
                还没有已出图的裂变任务。先去「爆款主图裂变」跑一轮。
              </p>
            ) : null}
          </div>

          {planList.map((plan) => {
            const draft = drafts[plan.planId]
            return (
              <div key={plan.planId} className="space-y-3 rounded-lg border p-3">
                <div className="flex items-start gap-3">
                  <Checkbox
                    checked={Boolean(draft)}
                    onCheckedChange={() => toggle(plan.planId, plan.title, plan.position)}
                    className="mt-1"
                  />
                  <AuthImage
                    assetId={plan.generatedAssetId}
                    alt={plan.title}
                    className="size-20 shrink-0 rounded object-cover"
                  />
                  <div className="min-w-0 flex-1 space-y-1">
                    <p className="text-sm font-medium">
                      <span className="line-clamp-1">{plan.title}</span>
                    </p>
                    <p className="text-muted-foreground text-xs">
                      <span className="line-clamp-2">继承：{plan.inherited || '—'}</span>
                    </p>
                    <p className="text-xs">
                      <span className="line-clamp-2">变化：{plan.changed || '—'}</span>
                    </p>
                  </div>
                </div>

                {draft ? (
                  <div className="space-y-3 border-t pt-3">
                    <div className="grid gap-3 sm:grid-cols-2">
                      <div className="space-y-1.5">
                        <Label>版本名</Label>
                        <Input
                          value={draft.label}
                          onChange={(event) => patch(plan.planId, { label: event.target.value })}
                        />
                      </div>
                      <div className="space-y-1.5">
                        <Label>本轮测的唯一变量</Label>
                        <Select
                          value={draft.changedElement}
                          onValueChange={(value) =>
                            patch(plan.planId, { changedElement: value as PromoChangedElement })
                          }
                        >
                          <SelectTrigger>
                            <SelectValue placeholder="必选" />
                          </SelectTrigger>
                          <SelectContent>
                            {Object.entries(CHANGED_ELEMENT_LABELS).map(([value, label]) => (
                              <SelectItem key={value} value={value}>
                                {label}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </div>
                    </div>

                    <div className="space-y-1.5">
                      <Label>保持不变的项（顿号分隔）</Label>
                      <Input
                        value={draft.fixedElements}
                        onChange={(event) =>
                          patch(plan.planId, { fixedElements: event.target.value })
                        }
                      />
                    </div>

                    <label className="flex items-start gap-2 text-xs">
                      <Checkbox
                        checked={draft.singleVariable}
                        onCheckedChange={(checked) =>
                          patch(plan.planId, { singleVariable: checked === true })
                        }
                        className="mt-0.5"
                      />
                      <span>
                        这一版相对对照组<strong>只</strong>改了上面那一项。
                        <span className="text-muted-foreground">
                          不勾就记为复合变化，日后结论只能说方向，不能归因到单一元素。
                        </span>
                      </span>
                    </label>
                  </div>
                ) : null}
              </div>
            )
          })}
        </div>

        <SheetFooter>
          <div className="flex w-full items-center justify-between gap-2">
            <Badge variant="outline">已选 {selected.length} 个</Badge>
            <Button
              onClick={handleImport}
              disabled={importPlans.isPending || selected.length === 0 || incomplete}
            >
              {importPlans.isPending ? '导入中…' : '导入到实验'}
            </Button>
          </div>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
