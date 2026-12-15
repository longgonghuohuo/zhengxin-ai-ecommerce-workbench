import { useMemo, useState } from 'react'
import { AlertTriangle, Info, Sparkles } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { PageHeader } from '@/components/ui/page-header'
import { getErrorMessage } from '@/lib/http-error'
import { useApparelOperations, useApparelTask, useCreateApparelTask } from '../hooks'
import type { ApparelAssetRole, ApparelOperation } from '../types'
import { AssetSlot, type SlotAsset } from './asset-slot'
import { OutputCountPicker } from './output-count-picker'
import { ResultGrid } from './result-grid'

interface OperationWorkbenchProps {
  operation: ApparelOperation
}

/**
 * 三个原子操作共用这一个工作台：上传槽的角色、数量、必填全部来自后端下发的契约，
 * 新增一个操作时这里一行都不用改。
 */
export const OperationWorkbench = ({ operation }: OperationWorkbenchProps) => {
  const catalogQuery = useApparelOperations()
  const { data: catalog, isLoading } = catalogQuery
  const [selection, setSelection] = useState<Record<string, SlotAsset[]>>({})
  const [instruction, setInstruction] = useState('')
  const [activeTaskId, setActiveTaskId] = useState<number | null>(null)
  // null 表示「还没选过」，提交时用契约默认值；这样契约改了默认值也能跟上。
  const [outputCount, setOutputCount] = useState<number | null>(null)

  const create = useCreateApparelTask()
  const { data: detail } = useApparelTask(activeTaskId)

  const spec = useMemo(
    () => catalog?.operations.find((item) => item.operation === operation),
    [catalog, operation]
  )

  const missingSlot = useMemo(() => {
    if (!spec) return null
    return spec.slots.find((slot) => (selection[slot.role] ?? []).length < slot.minCount) ?? null
  }, [spec, selection])

  const totalSelected = useMemo(
    () => Object.values(selection).reduce((sum, assets) => sum + assets.length, 0),
    [selection]
  )

  if (isLoading) {
    return (
      <div className="w-full space-y-4">
        <Skeleton className="h-8 w-64" />
        <div className="grid gap-4 lg:grid-cols-2">
          <Skeleton className="h-80 rounded-2xl" />
          <Skeleton className="h-80 rounded-2xl" />
        </div>
      </div>
    )
  }

  if (catalogQuery.isError || !spec)
    return (
      <Alert variant="destructive">
        <AlertTitle>模块配置加载失败</AlertTitle>
        <AlertDescription>
          {getErrorMessage(catalogQuery.error, '当前操作暂不可用')}
          <Button variant="outline" onClick={() => void catalogQuery.refetch()}>
            重试
          </Button>
        </AlertDescription>
      </Alert>
    )

  const generationAvailable = catalog?.availability.generationAvailable ?? false
  const aspectRatio = `${spec.outputWidth} / ${spec.outputHeight}`
  const busy = create.isPending
  const disabled = busy || !generationAvailable
  // 各槽单独看都合法时合计仍可能超上限（换装 5+5），在提交前就拦住。
  const overInputCap = totalSelected > spec.maxTotalInputs
  const requestedCount = Math.min(outputCount ?? spec.defaultOutputCount, spec.maxOutputCount)

  const handleSubmit = () => {
    if (disabled) {
      toast.error('当前模块暂不可生成，请检查开通状态')
      return
    }
    if (missingSlot) {
      toast.error(`请先提供「${missingSlot.title}」`)
      return
    }
    if (overInputCap) {
      toast.error(`所有素材合计最多 ${spec.maxTotalInputs} 张，当前 ${totalSelected} 张`)
      return
    }
    const assets = spec.slots
      .map((slot) => ({
        role: slot.role as ApparelAssetRole,
        assetIds: (selection[slot.role] ?? []).map((asset) => asset.id),
      }))
      .filter((binding) => binding.assetIds.length > 0)

    create.mutate(
      {
        operation,
        assets,
        outputCount: requestedCount,
        userInstruction: instruction.trim() || undefined,
      },
      { onSuccess: (task) => setActiveTaskId(task.ID) }
    )
  }

  return (
    <div className="w-full space-y-5">
      <PageHeader title={spec.title} description={spec.description} />

      {!generationAvailable && (
        <Alert variant="destructive">
          <AlertTriangle className="h-4 w-4" />
          <AlertTitle>暂时无法生成</AlertTitle>
          <AlertDescription>
            {catalog?.availability.unavailableReason ?? '默认图片模型未就绪'}
          </AlertDescription>
        </Alert>
      )}

      <div className="grid gap-5 lg:grid-cols-2">
        <div className="space-y-4">
          {spec.slots.map((slot, index) => (
            <AssetSlot
              key={slot.role}
              spec={slot}
              index={index}
              assets={selection[slot.role] ?? []}
              disabled={disabled}
              onChange={(assets) => setSelection((prev) => ({ ...prev, [slot.role]: assets }))}
            />
          ))}

          {overInputCap && (
            <Alert variant="destructive">
              <AlertTriangle className="h-4 w-4" />
              <AlertTitle>素材超出上限</AlertTitle>
              <AlertDescription>
                所有槽位合计最多 {spec.maxTotalInputs} 张，当前已选 {totalSelected}{' '}
                张，请先移除多余素材。
              </AlertDescription>
            </Alert>
          )}

          <section className="bg-card space-y-4 rounded-2xl border p-4">
            {spec.maxOutputCount > 1 && (
              <OutputCountPicker
                max={spec.maxOutputCount}
                value={requestedCount}
                disabled={disabled}
                onChange={setOutputCount}
              />
            )}

            <div>
              <Label htmlFor="apparel-instruction" className="text-base font-semibold">
                补充要求（可选）
              </Label>
              <Textarea
                id="apparel-instruction"
                value={instruction}
                onChange={(event) => setInstruction(event.target.value)}
                maxLength={500}
                rows={3}
                disabled={disabled}
                placeholder="例如：背景换成米色影棚、光线更柔和"
                className="mt-3"
              />
              <Collapsible className="mt-3">
                <CollapsibleTrigger asChild>
                  <Button type="button" variant="ghost" size="sm" className="px-2">
                    <Info className="mr-1.5 h-4 w-4" />
                    <span>查看系统已自动加上的约束</span>
                  </Button>
                </CollapsibleTrigger>
                <CollapsibleContent>
                  <p className="text-muted-foreground mt-2 rounded-xl border border-dashed p-3 text-xs leading-6">
                    {spec.constraintPreview}
                  </p>
                  <p className="text-muted-foreground mt-2 text-xs">
                    这些约束由系统固定下发，你的补充要求会追加在其后，不会覆盖它们。
                  </p>
                </CollapsibleContent>
              </Collapsible>
            </div>

            <Button
              type="button"
              className="w-full"
              size="lg"
              disabled={disabled || missingSlot !== null || overInputCap}
              onClick={handleSubmit}
            >
              <Sparkles className="mr-2 h-4 w-4" />
              {busy ? '提交中…' : `开始生成（${requestedCount} 张）`}
            </Button>
            {missingSlot && (
              <p className="text-muted-foreground text-center text-xs">
                还需要提供「{missingSlot.title}」
              </p>
            )}
          </section>
        </div>

        <section className="space-y-3">
          <div className="flex items-center justify-between">
            <h2 className="text-base font-semibold">生成结果</h2>
            {detail && (
              <span className="text-muted-foreground text-xs">
                任务 #{detail.task.ID} · {detail.task.resultCount}/{detail.task.outputCount} 成功
              </span>
            )}
          </div>
          <ResultGrid
            results={detail?.results ?? []}
            canManage={detail?.canManage === true}
            canRetry={generationAvailable}
            outputCount={detail?.task.outputCount ?? requestedCount}
            aspectRatio={aspectRatio}
          />
        </section>
      </div>
    </div>
  )
}
