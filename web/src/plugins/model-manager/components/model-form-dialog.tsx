/**
 * 模型表单弹窗 (新版)
 * 用于添加/编辑单个模型
 * 支持设置模型能力：视觉、联网、工具调用、推理
 */
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
  FormDescription,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import { Eye, Wrench, Sparkles } from 'lucide-react'
import { createModel, updateModel } from '../api'
import type { ModelProvider, Model, ModelType } from '../types'
import { MODEL_TYPE_OPTIONS } from '../types'

// 表单验证 schema
const formSchema = z.object({
  name: z.string().min(1, '模型名称不能为空').max(100, '模型名称最多100个字符'),
  displayName: z.string().max(100, '展示名称最多100个字符').optional(),
  modelType: z.enum([
    'llm',
    'embedding',
    'rerank',
    'image',
    'video',
    'music',
    'asr',
    'voice',
    'digital_human',
    'search',
    'doc_parse',
    'ocr',
  ]),
  groupName: z.string().max(50, '分组名称最多50个字符').optional(),
  status: z.boolean(),
  // 模型能力
  vision: z.boolean(),
  webSearch: z.boolean(),
  functionCall: z.boolean(),
  reasoning: z.boolean(),
  // 嵌入模型支持的模态(逗号分隔: text,image,video)
  modalities: z.string(),
  // 上下文窗口(最大token)：用于对话历史按 token 预算压缩；0=自动(按模型名兜底)
  contextWindow: z.coerce.number().min(0),
  // 计费单价(用于 AI 计费扣费；0=不计费)
  inputPrice: z.coerce.number().min(0),
  outputPrice: z.coerce.number().min(0),
  // 缓存命中输入价倍率(llm)：如 0.1 = 命中部分按输入价 1 折；<=0 视为 1 不打折
  cachedInputRatio: z.coerce.number().min(0),
  hourPrice: z.coerce.number().min(0),
  imagePrice: z.coerce.number().min(0),
  secondPrice: z.coerce.number().min(0),
  pagePrice: z.coerce.number().min(0),
})

type FormData = z.infer<typeof formSchema>

interface ModelFormDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  provider: ModelProvider
  model?: Model | null
  /** 锁定模型类型(图片/视频/音乐/嵌入页新增时固定类型) */
  defaultModelType?: ModelType
}

export function ModelFormDialog({
  open,
  onOpenChange,
  provider,
  model,
  defaultModelType,
}: ModelFormDialogProps) {
  const queryClient = useQueryClient()
  const isEditing = !!model

  const form = useForm<FormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      displayName: '',
      modelType: defaultModelType ?? 'llm',
      groupName: '',
      status: true,
      vision: false,
      webSearch: false,
      functionCall: false,
      reasoning: false,
      modalities: 'text',
      contextWindow: 0,
      inputPrice: 0,
      outputPrice: 0,
      cachedInputRatio: 1,
      hourPrice: 0,
      imagePrice: 0,
      secondPrice: 0,
      pagePrice: 0,
    },
  })

  // 初始化表单数据
  useEffect(() => {
    if (model && open) {
      form.reset({
        name: model.name,
        displayName: model.displayName || '',
        modelType: model.modelType as ModelType,
        groupName: model.groupName || '',
        status: model.status ?? true,
        vision: model.vision ?? false,
        webSearch: model.webSearch ?? false,
        functionCall: model.functionCall ?? false,
        reasoning: model.reasoning ?? false,
        modalities: model.modalities || 'text',
        contextWindow: model.contextWindow ?? 0,
        inputPrice: model.inputPrice ?? 0,
        outputPrice: model.outputPrice ?? 0,
        cachedInputRatio: model.cachedInputRatio ?? 1,
        hourPrice: model.hourPrice ?? 0,
        imagePrice: model.imagePrice ?? 0,
        secondPrice: model.secondPrice ?? 0,
        pagePrice: model.pagePrice ?? 0,
      })
    } else if (!model && open) {
      form.reset({
        name: '',
        displayName: '',
        modelType: defaultModelType ?? 'llm',
        groupName: '',
        status: true,
        vision: false,
        webSearch: false,
        functionCall: false,
        reasoning: false,
        modalities: 'text',
        contextWindow: 0,
        inputPrice: 0,
        outputPrice: 0,
        cachedInputRatio: 1,
        hourPrice: 0,
        imagePrice: 0,
        secondPrice: 0,
        pagePrice: 0,
      })
    }
  }, [model, open, form])

  // 创建模型
  const createMutation = useMutation({
    mutationFn: createModel,
    onSuccess: () => {
      toast.success('添加成功')
      queryClient.invalidateQueries({ queryKey: ['models', provider.ID] })
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      onOpenChange(false)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '添加失败')
    },
  })

  // 更新模型
  const updateMutation = useMutation({
    mutationFn: updateModel,
    onSuccess: () => {
      toast.success('保存成功')
      queryClient.invalidateQueries({ queryKey: ['models', provider.ID] })
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      onOpenChange(false)
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '保存失败')
    },
  })

  const handleSubmit = (data: FormData) => {
    if (isEditing && model) {
      updateMutation.mutate({
        ID: model.ID,
        providerId: provider.ID,
        name: data.name,
        displayName: data.displayName || undefined,
        modelType: data.modelType,
        groupName: data.groupName || undefined,
        status: data.status,
        vision: data.vision,
        webSearch: data.webSearch,
        functionCall: data.functionCall,
        reasoning: data.reasoning,
        modalities: data.modelType === 'embedding' ? data.modalities : undefined,
        contextWindow: data.modelType === 'llm' ? data.contextWindow : 0,
        // ocr 同样按 token 计费（走 OpenAI 兼容 chat/completions），输入/输出价都要保留
        inputPrice:
          data.modelType === 'llm' || data.modelType === 'embedding' || data.modelType === 'ocr'
            ? data.inputPrice
            : 0,
        outputPrice: data.modelType === 'llm' || data.modelType === 'ocr' ? data.outputPrice : 0,
        cachedInputRatio: data.modelType === 'llm' ? data.cachedInputRatio : 1,
        hourPrice: data.modelType === 'asr' ? data.hourPrice : 0,
        imagePrice: data.modelType === 'image' ? data.imagePrice : 0,
        secondPrice:
          data.modelType === 'video' || data.modelType === 'digital_human' ? data.secondPrice : 0,
        pagePrice: data.modelType === 'doc_parse' ? data.pagePrice : 0,
      })
    } else {
      createMutation.mutate({
        providerId: provider.ID,
        name: data.name,
        displayName: data.displayName || undefined,
        modelType: data.modelType,
        groupName: data.groupName || undefined,
        status: data.status,
        vision: data.vision,
        webSearch: data.webSearch,
        functionCall: data.functionCall,
        reasoning: data.reasoning,
        modalities: data.modelType === 'embedding' ? data.modalities : undefined,
        contextWindow: data.modelType === 'llm' ? data.contextWindow : 0,
        // ocr 同样按 token 计费（走 OpenAI 兼容 chat/completions），输入/输出价都要保留
        inputPrice:
          data.modelType === 'llm' || data.modelType === 'embedding' || data.modelType === 'ocr'
            ? data.inputPrice
            : 0,
        outputPrice: data.modelType === 'llm' || data.modelType === 'ocr' ? data.outputPrice : 0,
        cachedInputRatio: data.modelType === 'llm' ? data.cachedInputRatio : 1,
        hourPrice: data.modelType === 'asr' ? data.hourPrice : 0,
        imagePrice: data.modelType === 'image' ? data.imagePrice : 0,
        secondPrice:
          data.modelType === 'video' || data.modelType === 'digital_human' ? data.secondPrice : 0,
        pagePrice: data.modelType === 'doc_parse' ? data.pagePrice : 0,
      })
    }
  }

  const isLoading = createMutation.isPending || updateMutation.isPending
  // 能力(视觉/联网/工具/推理)仅对话(LLM)模型适用；图片/视频/音乐/嵌入/语音识别不显示
  const watchedType = form.watch('modelType')
  const showCapabilities = watchedType === 'llm'
  const showModalities = watchedType === 'embedding'

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {isEditing ? '编辑模型' : '添加模型'} - {provider.name}
          </DialogTitle>
        </DialogHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
            {/* 模型名称 */}
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>模型名称 *</FormLabel>
                  <FormControl>
                    <Input placeholder="如 gpt-4o, deepseek-chat" {...field} />
                  </FormControl>
                  <FormDescription>用于 API 调用的模型标识符</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* 展示名称 (+ 模型类型, 仅在未锁定类型时显示) */}
            <div className={defaultModelType ? '' : 'grid grid-cols-2 gap-4'}>
              <FormField
                control={form.control}
                name="displayName"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>展示名称</FormLabel>
                    <FormControl>
                      <Input placeholder="用户可见的名称" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {/* 模态页(传入 defaultModelType)类型由页面决定，隐藏类型选择 */}
              {!defaultModelType && (
                <FormField
                  control={form.control}
                  name="modelType"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>模型类型</FormLabel>
                      <Select onValueChange={field.onChange} value={field.value}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          {MODEL_TYPE_OPTIONS.map((opt) => (
                            <SelectItem key={opt.value} value={opt.value}>
                              {opt.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}
            </div>

            {/* 分组名称 */}
            <FormField
              control={form.control}
              name="groupName"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>分组名称</FormLabel>
                  <FormControl>
                    <Input placeholder="如：推理模型、通用对话" {...field} />
                  </FormControl>
                  <FormDescription>用于在模型列表中分组显示</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {showCapabilities && (
            <>
            <Separator />

            {/* 模型能力 */}
            <div className="space-y-3">
              <p className="text-sm font-medium">模型能力</p>

              <div className="grid grid-cols-2 gap-3">
                <FormField
                  control={form.control}
                  name="vision"
                  render={({ field }) => (
                    <FormItem className="flex items-center justify-between rounded-lg border p-3">
                      <div className="flex items-center gap-2">
                        <Eye className="h-4 w-4 text-primary" />
                        <FormLabel className="text-sm font-normal cursor-pointer">
                          视觉
                        </FormLabel>
                      </div>
                      <FormControl>
                        <Switch checked={field.value} onCheckedChange={field.onChange} />
                      </FormControl>
                    </FormItem>
                  )}
                />

                {/* 联网(webSearch)能力暂未在后端 BuildChatModel 接通，先不开放，避免设了 no-op 开关 */}

                <FormField
                  control={form.control}
                  name="functionCall"
                  render={({ field }) => (
                    <FormItem className="flex items-center justify-between rounded-lg border p-3">
                      <div className="flex items-center gap-2">
                        <Wrench className="h-4 w-4 text-orange-500" />
                        <FormLabel className="text-sm font-normal cursor-pointer">
                          工具调用
                        </FormLabel>
                      </div>
                      <FormControl>
                        <Switch checked={field.value} onCheckedChange={field.onChange} />
                      </FormControl>
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="reasoning"
                  render={({ field }) => (
                    <FormItem className="flex items-center justify-between rounded-lg border p-3">
                      <div className="flex items-center gap-2">
                        <Sparkles className="h-4 w-4 text-primary" />
                        <FormLabel className="text-sm font-normal cursor-pointer">
                          推理
                        </FormLabel>
                      </div>
                      <FormControl>
                        <Switch checked={field.value} onCheckedChange={field.onChange} />
                      </FormControl>
                    </FormItem>
                  )}
                />
              </div>
            </div>

            <Separator />
            </>
            )}

            {/* 嵌入模型：支持模态 */}
            {showModalities && (
              <>
                <Separator />
                <FormField
                  control={form.control}
                  name="modalities"
                  render={({ field }) => {
                    const set = new Set(
                      (field.value || '').split(',').map((s) => s.trim()).filter(Boolean)
                    )
                    const toggle = (m: string, on: boolean) => {
                      const next = new Set(set)
                      if (on) next.add(m)
                      else next.delete(m)
                      next.add('text') // 文本始终保留
                      field.onChange(['text', 'image', 'video'].filter((x) => next.has(x)).join(','))
                    }
                    return (
                      <FormItem className="space-y-3">
                        <FormLabel className="text-sm font-medium">支持模态</FormLabel>
                        <div className="grid grid-cols-3 gap-3">
                          {[
                            { k: 'text', label: '文本' },
                            { k: 'image', label: '图片' },
                            { k: 'video', label: '视频' },
                          ].map(({ k, label }) => (
                            <div key={k} className="flex items-center justify-between rounded-lg border p-3">
                              <span className="text-sm">{label}</span>
                              <Switch
                                checked={set.has(k)}
                                disabled={k === 'text'}
                                onCheckedChange={(v) => toggle(k, v)}
                              />
                            </div>
                          ))}
                        </div>
                        <p className="text-xs text-muted-foreground">
                          文本嵌入默认仅勾「文本」；多模态嵌入(如豆包)再勾「图片/视频」。是否支持图片决定它能否作为「默认图片嵌入」。
                        </p>
                      </FormItem>
                    )
                  }}
                />
              </>
            )}

            {/* 上下文窗口(对话历史按 token 预算压缩用) */}
            {showCapabilities && (
              <>
                <Separator />
                <FormField
                  control={form.control}
                  name="contextWindow"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>上下文窗口（最大 token）</FormLabel>
                      <FormControl>
                        <Input
                          type="number"
                          step="1000"
                          min="0"
                          placeholder="0 = 自动（按模型名推断）"
                          {...field}
                        />
                      </FormControl>
                      <p className="text-xs text-muted-foreground">
                        用于对话历史按 token 预算压缩。0 = 自动：DeepSeek≈64k/128k、GPT‑4o≈128k、Claude≈200k、Gemini≈1M；填具体值可覆盖。
                      </p>
                    </FormItem>
                  )}
                />
              </>
            )}

            {/* 计费单价(用于 AI 计费扣费；0=不计费) */}
            {(watchedType === 'llm' ||
              watchedType === 'embedding' ||
              watchedType === 'asr' ||
              watchedType === 'image' ||
              watchedType === 'video' ||
              watchedType === 'digital_human' ||
              watchedType === 'doc_parse' ||
              watchedType === 'ocr') && (
              <>
                <Separator />
                <div className="space-y-3">
                  <p className="text-sm font-medium">计费单价（0 = 不计费）</p>
                  {watchedType === 'asr' ? (
                    <FormField
                      control={form.control}
                      name="hourPrice"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>每小时价（元/小时）</FormLabel>
                          <FormControl>
                            <Input type="number" step="0.01" min="0" placeholder="如 1.2" {...field} />
                          </FormControl>
                          <FormDescription>按音频时长计费，如上游 1.2 元/小时</FormDescription>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  ) : watchedType === 'image' ? (
                    <FormField
                      control={form.control}
                      name="imagePrice"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>每张价（元/张）</FormLabel>
                          <FormControl>
                            <Input type="number" step="0.01" min="0" placeholder="如 0.2" {...field} />
                          </FormControl>
                          <FormDescription>文生图/图生图按生成张数计费，如 Seedream 0.2 元/张</FormDescription>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  ) : watchedType === 'doc_parse' ? (
                    <FormField
                      control={form.control}
                      name="pagePrice"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>每页价（元/页）</FormLabel>
                          <FormControl>
                            <Input type="number" step="0.001" min="0" placeholder="如 0.02" {...field} />
                          </FormControl>
                          <FormDescription>
                            文档解析按页计费，填服务商成本价（火山/阿里云 0.02、TextIn 0.045）；
                            用户实际扣费 = 此价 × 服务商计费倍率
                          </FormDescription>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  ) : watchedType === 'video' || watchedType === 'digital_human' ? (
                    <FormField
                      control={form.control}
                      name="secondPrice"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>每秒价（元/秒）</FormLabel>
                          <FormControl>
                            <Input type="number" step="0.01" min="0" placeholder="如 1" {...field} />
                          </FormControl>
                          <FormDescription>视频按秒计费；Seedance 2.x 此处填 720p 基准价，480p/1080p/4K 档按 ×0.45/×2.25/×9 自动折算</FormDescription>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  ) : (
                    <div className="grid grid-cols-2 gap-4">
                      <FormField
                        control={form.control}
                        name="inputPrice"
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>输入价（元/百万token）</FormLabel>
                            <FormControl>
                              <Input type="number" step="0.01" min="0" placeholder="如 1" {...field} />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                      {(watchedType === 'llm' || watchedType === 'ocr') && (
                        <FormField
                          control={form.control}
                          name="outputPrice"
                          render={({ field }) => (
                            <FormItem>
                              <FormLabel>输出价（元/百万token）</FormLabel>
                              <FormControl>
                                <Input type="number" step="0.01" min="0" placeholder="如 2" {...field} />
                              </FormControl>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                      )}
                      {watchedType === 'llm' && (
                        <FormField
                          control={form.control}
                          name="cachedInputRatio"
                          render={({ field }) => (
                            <FormItem>
                              <FormLabel>缓存命中折扣（×输入价）</FormLabel>
                              <FormControl>
                                <Input type="number" step="0.01" min="0" placeholder="如 0.1" {...field} />
                              </FormControl>
                              <FormDescription>
                                提示词缓存命中部分按此倍率计价：Anthropic 0.1 / OpenAI 0.5 / DeepSeek 0.1；1 = 不打折
                              </FormDescription>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                      )}
                    </div>
                  )}
                  <p className="text-xs text-muted-foreground">
                    实际扣费 = 用量 × 单价 × 服务商计费倍率（元）
                  </p>
                </div>
                <Separator />
              </>
            )}

            {/* 启用状态 */}
            <FormField
              control={form.control}
              name="status"
              render={({ field }) => (
                <FormItem className="flex items-center justify-between">
                  <FormLabel>启用状态</FormLabel>
                  <FormControl>
                    <Switch checked={field.value} onCheckedChange={field.onChange} />
                  </FormControl>
                </FormItem>
              )}
            />

            <DialogFooter className="pt-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={isLoading}
              >
                取消
              </Button>
              <Button type="submit" disabled={isLoading}>
                {isLoading ? '保存中...' : isEditing ? '保存' : '添加'}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
