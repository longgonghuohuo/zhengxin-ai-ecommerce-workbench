import { startTransition, useState, type ReactNode } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import dayjs from 'dayjs'
import {
  CheckCircle2,
  Clock3,
  History,
  Images,
  LoaderCircle,
  Plus,
  Sparkles,
  WandSparkles,
} from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { PageHeader } from '@/components/ui/page-header'
import { Textarea } from '@/components/ui/textarea'
import { AssetSelector, ResultGallery } from '../components'
import {
  useAmazonMainImageConfig,
  useAmazonMainImageTask,
  useAmazonMainImageTasks,
  useCreateAmazonMainImageTask,
  useRetryAmazonMainImageResult,
  useRetryAmazonMainImageTask,
} from '../hooks'
import type { AmazonMainImageAssetSummary } from '../types'
import { AMAZON_MAIN_IMAGE_OUTPUT_COUNT, TASK_STATUS_META } from '../utils'

const fallbackLimits = { maxProductImages: 5, maxReferenceImages: 5 }

interface ProductForm {
  productName: string
  amazonCategory: string
  productFacts: string
  targetAudience: string
  useScenarios: string
  styleInstruction: string
}

const emptyForm: ProductForm = {
  productName: '',
  amazonCategory: '',
  productFacts: '',
  targetAudience: '',
  useScenarios: '',
  styleInstruction: '',
}

export const AmazonMainImagePage = () => {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const rawTaskID = Number(searchParams.get('taskId'))
  const taskID = Number.isFinite(rawTaskID) && rawTaskID > 0 ? rawTaskID : null
  const [products, setProducts] = useState<AmazonMainImageAssetSummary[]>([])
  const [references, setReferences] = useState<AmazonMainImageAssetSummary[]>([])
  const [form, setForm] = useState<ProductForm>(emptyForm)
  const configQuery = useAmazonMainImageConfig()
  const taskQuery = useAmazonMainImageTask(taskID)
  const recentQuery = useAmazonMainImageTasks({ page: 1, pageSize: 4 })
  const createTask = useCreateAmazonMainImageTask()
  const retryTask = useRetryAmazonMainImageTask()
  const retryResult = useRetryAmazonMainImageResult()

  const limits = configQuery.data ?? fallbackLimits
  const activeProducts = taskID ? (taskQuery.data?.products ?? []) : products
  const activeReferences = taskID ? (taskQuery.data?.references ?? []) : references
  const activeForm: ProductForm =
    taskID && taskQuery.data
      ? {
          productName: taskQuery.data.task.productName,
          amazonCategory: taskQuery.data.task.amazonCategory,
          productFacts: taskQuery.data.task.productFacts,
          targetAudience: taskQuery.data.task.targetAudience,
          useScenarios: taskQuery.data.task.useScenarios,
          styleInstruction: taskQuery.data.task.styleInstruction,
        }
      : form
  const modelsReady =
    configQuery.data?.planningAvailable === true && configQuery.data?.generationAvailable === true
  const canSubmit =
    !taskID &&
    products.length > 0 &&
    form.productName.trim().length > 0 &&
    form.amazonCategory.trim().length > 0 &&
    modelsReady &&
    !createTask.isPending

  const updateForm = (field: keyof ProductForm, value: string) => {
    setForm((current) => ({ ...current, [field]: value }))
  }

  const submit = async () => {
    if (products.length === 0) {
      toast.error('请至少选择 1 张产品图')
      return
    }
    if (!form.productName.trim() || !form.amazonCategory.trim()) {
      toast.error('请填写产品名称和 Amazon 类目')
      return
    }
    try {
      const task = await createTask.mutateAsync({
        productAssetIds: products.map((asset) => asset.ID),
        referenceAssetIds: references.map((asset) => asset.ID),
        productName: form.productName.trim(),
        amazonCategory: form.amazonCategory.trim(),
        productFacts: form.productFacts.trim(),
        targetAudience: form.targetAudience.trim(),
        useScenarios: form.useScenarios.trim(),
        styleInstruction: form.styleInstruction.trim(),
      })
      startTransition(() => setSearchParams({ taskId: String(task.ID) }))
    } catch (error) {
      console.warn('[amazon-main-image] create task rejected:', error)
    }
  }

  const resetWorkspace = () => {
    startTransition(() => setSearchParams({}))
    setProducts([])
    setReferences([])
    setForm(emptyForm)
  }

  return (
    <div className="w-full space-y-5">
      <PageHeader
        title="Amazon Listing 七图"
        description="为 Amazon 美国站生成 1 张纯白主图和 6 张英文卖点副图。"
      >
        <Button variant="outline" onClick={() => navigate('/amazonMainImage/history')}>
          <History />
          生成记录
        </Button>
        {taskID && (
          <Button onClick={resetWorkspace}>
            <Plus />
            新建任务
          </Button>
        )}
      </PageHeader>

      <section className="grid gap-px overflow-hidden rounded-lg border bg-border sm:grid-cols-3">
        {[
          ['1', '选择产品图', '1-5 张同款商品图'],
          ['2', '填写产品事实', '名称与类目必填'],
          ['3', '生成 Listing 七图', '1024 × 1024，英文副图'],
        ].map(([number, title, description]) => (
          <div key={number} className="bg-card flex items-center gap-3 p-4">
            <Badge variant="outline">{number}</Badge>
            <div>
              <p className="text-sm font-medium">{title}</p>
              <p className="text-muted-foreground mt-0.5 text-xs">{description}</p>
            </div>
          </div>
        ))}
      </section>

      {configQuery.data && !modelsReady && (
        <Alert>
          <Sparkles className="h-4 w-4" />
          <AlertTitle>生成模型尚未就绪</AlertTitle>
          <AlertDescription>
            {configQuery.data.planningUnavailableReason ||
              configQuery.data.generationUnavailableReason}
          </AlertDescription>
        </Alert>
      )}

      {configQuery.isError && (
        <Alert variant="destructive">
          <Sparkles className="h-4 w-4" />
          <AlertTitle>插件配置加载失败</AlertTitle>
          <AlertDescription>请检查角色 API 权限，或重启后端完成插件注册。</AlertDescription>
        </Alert>
      )}

      <div className="grid gap-4 xl:grid-cols-2">
        <AssetSelector
          number="A"
          title="产品图片"
          description="上传同一商品的正面、侧面和细节图，模型以这些图片为产品真实性来源。"
          badge="必选"
          assets={activeProducts}
          maxCount={limits.maxProductImages}
          disabled={taskID !== null}
          onChange={setProducts}
        />
        <AssetSelector
          number="B"
          title="视觉参考图"
          description="可选。仅参考构图、场景和信息层级，不复刻品牌、文字或受保护元素。"
          badge="可选"
          assets={activeReferences}
          maxCount={limits.maxReferenceImages}
          disabled={taskID !== null}
          onChange={setReferences}
        />
      </div>

      <section className="space-y-4 rounded-lg border bg-card p-4 sm:p-5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="text-base font-semibold">产品信息</h2>
            <p className="text-muted-foreground mt-1 text-sm">
              只填写可验证事实。未提供的参数、认证、性能和适配范围不会写入图片。
            </p>
          </div>
          <Badge variant="outline">Amazon US · en-US</Badge>
        </div>

        <div className="grid gap-4 md:grid-cols-2">
          <Field label="产品名称" required>
            <Input
              value={activeForm.productName}
              onChange={(event) => updateForm('productName', event.target.value)}
              disabled={taskID !== null}
              maxLength={200}
              placeholder="例如：Rattan Folding Lounge Chair"
            />
          </Field>
          <Field label="Amazon 类目" required>
            <Input
              value={activeForm.amazonCategory}
              onChange={(event) => updateForm('amazonCategory', event.target.value)}
              disabled={taskID !== null}
              maxLength={200}
              placeholder="例如：Patio Seating > Lounge Chairs"
            />
          </Field>
          <Field label="已验证产品事实">
            <Textarea
              value={activeForm.productFacts}
              onChange={(event) => updateForm('productFacts', event.target.value)}
              disabled={taskID !== null}
              maxLength={4000}
              placeholder="材质、结构、尺寸、包装清单、真实功能；每行一项。"
              className="min-h-28 resize-y"
            />
          </Field>
          <Field label="目标客户">
            <Textarea
              value={activeForm.targetAudience}
              onChange={(event) => updateForm('targetAudience', event.target.value)}
              disabled={taskID !== null}
              maxLength={1000}
              placeholder="例如：需要便携户外座椅的露营和庭院用户。"
              className="min-h-28 resize-y"
            />
          </Field>
          <Field label="使用场景">
            <Textarea
              value={activeForm.useScenarios}
              onChange={(event) => updateForm('useScenarios', event.target.value)}
              disabled={taskID !== null}
              maxLength={1000}
              placeholder="例如：patio、poolside、camping。"
              className="min-h-24 resize-y"
            />
          </Field>
          <Field label="补充视觉要求">
            <Textarea
              value={activeForm.styleInstruction}
              onChange={(event) => updateForm('styleInstruction', event.target.value)}
              disabled={taskID !== null}
              maxLength={1000}
              placeholder="例如：自然日光、简洁户外空间、避免夸张道具。"
              className="min-h-24 resize-y"
            />
          </Field>
        </div>

        <div className="bg-muted/30 flex flex-col gap-3 rounded-md border p-4 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex items-center gap-3">
            <span className="text-3xl font-semibold tabular-nums">7</span>
            <div>
              <p className="text-sm font-medium">固定输出</p>
              <p className="text-muted-foreground text-xs">1 张纯白主图 + 6 张英文卖点副图</p>
            </div>
          </div>
          <div className="flex flex-col items-stretch gap-2 sm:flex-row sm:items-center">
            <span className="text-muted-foreground text-xs">
              {configQuery.data
                ? `${configQuery.data.visionModel || '视觉模型'} + ${configQuery.data.imageModel || '图片模型'}`
                : '正在检查默认模型'}
            </span>
            <Button size="lg" disabled={!canSubmit} onClick={() => void submit()}>
              {createTask.isPending ? <LoaderCircle className="animate-spin" /> : <WandSparkles />}
              {taskID ? '任务已提交' : '生成 Amazon 七图'}
            </Button>
          </div>
        </div>
      </section>

      <ResultGallery
        detail={taskQuery.data}
        isLoading={taskQuery.isLoading}
        isError={taskQuery.isError}
        retryingTask={retryTask.isPending}
        retryingResultID={retryResult.isPending ? retryResult.variables : undefined}
        onRetryTask={() => taskID && retryTask.mutate(taskID)}
        onRetryResult={(resultID) => retryResult.mutate(resultID)}
      />

      <section className="space-y-3 border-t pt-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="text-lg font-semibold">最近任务</h2>
            <p className="text-muted-foreground mt-1 text-sm">仅显示当前账号提交的任务</p>
          </div>
          <Button variant="ghost" onClick={() => navigate('/amazonMainImage/history')}>
            查看全部
          </Button>
        </div>
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {(recentQuery.data?.list ?? []).map((task) => {
            const meta = TASK_STATUS_META[task.status]
            const running = ['queued', 'planning', 'generating'].includes(task.status)
            return (
              <button
                key={task.ID}
                type="button"
                onClick={() => startTransition(() => setSearchParams({ taskId: String(task.ID) }))}
                className="hover:border-primary/50 flex items-center gap-3 rounded-md border bg-card p-3 text-left transition"
              >
                <span className="bg-muted grid h-9 w-9 shrink-0 place-items-center rounded-md">
                  {task.status === 'succeeded' ? (
                    <CheckCircle2 className="h-4 w-4" />
                  ) : running ? (
                    <LoaderCircle className="h-4 w-4 animate-spin" />
                  ) : (
                    <Clock3 className="h-4 w-4" />
                  )}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium">{task.productName}</span>
                  <span className="text-muted-foreground mt-1 block text-xs">
                    {meta.label} · {task.resultCount}/{AMAZON_MAIN_IMAGE_OUTPUT_COUNT} ·{' '}
                    {dayjs(task.CreatedAt).format('MM-DD HH:mm')}
                  </span>
                </span>
                <Images className="text-muted-foreground h-4 w-4" />
              </button>
            )
          })}
          {!recentQuery.isLoading && (recentQuery.data?.list ?? []).length === 0 && (
            <div className="text-muted-foreground col-span-full flex min-h-24 items-center justify-center rounded-md border border-dashed text-sm">
              暂无生成记录
            </div>
          )}
        </div>
      </section>
    </div>
  )
}

const Field = ({
  label,
  required = false,
  children,
}: {
  label: string
  required?: boolean
  children: ReactNode
}) => (
  <label className="space-y-2">
    <span className="text-sm font-medium">
      {label}
      {required && <span className="text-destructive ml-1">*</span>}
    </span>
    {children}
  </label>
)

export default AmazonMainImagePage
