/**
 * Provider 表单弹窗
 * 用于添加自定义服务商或编辑现有服务商
 */
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { ProviderAvatar } from './provider-avatar'
import type {
  ModelProvider,
  CreateProviderRequest,
  UpdateProviderRequest,
} from '../types'

const formSchema = z.object({
  name: z.string().min(1, '服务商名称不能为空').max(100, '服务商名称最多100个字符'),
  apiKey: z.string().optional(),
  apiSecret: z.string().optional(),
  baseUrl: z.string().min(1, 'API 地址不能为空'),
  status: z.boolean(),
  billingMultiplier: z.coerce.number().min(0),
})

type FormData = z.infer<typeof formSchema>

interface ProviderFormDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  mode: 'create' | 'edit'
  initialData?: ModelProvider | null
  onSubmit: (data: CreateProviderRequest | UpdateProviderRequest) => void
  loading?: boolean
}

export function ProviderFormDialog({
  open,
  onOpenChange,
  mode,
  initialData,
  onSubmit,
  loading = false,
  }: ProviderFormDialogProps) {
  const form = useForm<FormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      apiKey: '',
      apiSecret: '',
      baseUrl: '',
      status: true,
      billingMultiplier: 1,
    },
  })

  // 初始化表单数据
  useEffect(() => {
    if (open) {
      if (initialData && mode === 'edit') {
        form.reset({
          name: initialData.name,
          apiKey: initialData.apiKey || '',
          apiSecret: initialData.apiSecret || '',
          baseUrl: initialData.baseUrl,
          status: initialData.status,
          billingMultiplier: initialData.billingMultiplier ?? 1,
        })
      } else {
        form.reset({
          name: '',
          apiKey: '',
          apiSecret: '',
          baseUrl: '',
          status: true,
          billingMultiplier: 1,
        })
      }
    }
  }, [open, initialData, mode, form])

  const handleSubmit = (data: FormData) => {
    if (mode === 'edit' && initialData) {
      // 编辑模式：保留原有类型
      const payload: UpdateProviderRequest = {
        ...data,
        type: initialData.type,
        ID: initialData.ID,
      }
      if (!data.apiKey) {
        delete payload.apiKey
      }
      // 同 apiKey：留空表示保持原值，不要把已配置的 SK 清成空串
      if (!data.apiSecret) {
        delete payload.apiSecret
      }
      onSubmit(payload)
    } else {
      // 创建模式：只能创建自定义类型
      const payload: CreateProviderRequest = {
        ...data,
        type: 'custom',
      }
      if (!data.apiKey) {
        delete payload.apiKey
      }
      // 同 apiKey：留空表示保持原值，不要把已配置的 SK 清成空串
      if (!data.apiSecret) {
        delete payload.apiSecret
      }
      onSubmit(payload)
    }
  }

  // 编辑系统预置服务商时，名称不可修改
  const isSystemProvider = mode === 'edit' && initialData?.isSystem

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {mode === 'create' ? '添加自定义服务商' : '编辑服务商'}
          </DialogTitle>
          {mode === 'create' && (
            <DialogDescription>
              创建一个兼容 OpenAI API 格式的自定义服务商
            </DialogDescription>
          )}
        </DialogHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-4">
            {/* 预览头像 */}
            <div className="flex justify-center py-4">
              <ProviderAvatar
                provider={mode === 'edit' && initialData ? initialData.type : 'custom'}
                size="xl"
              />
            </div>

            {/* 服务商名称 */}
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>服务商名称</FormLabel>
                  <FormControl>
                    <Input
                      placeholder="例如 My Provider"
                      {...field}
                      disabled={isSystemProvider}
                    />
                  </FormControl>
                  {isSystemProvider && (
                    <p className="text-xs text-muted-foreground">
                      系统预置服务商名称不可修改
                    </p>
                  )}
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* API 地址 */}
            <FormField
              control={form.control}
              name="baseUrl"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>API 地址</FormLabel>
                  <FormControl>
                    <Input placeholder="https://api.example.com/v1" {...field} />
                  </FormControl>
                  <p className="text-xs text-muted-foreground">
                    OpenAI 兼容 API 需要包含 /v1 路径
                  </p>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* API Key */}
	            <FormField
	              control={form.control}
	              name="apiKey"
	              render={({ field }) => (
	                <FormItem>
	                  <FormLabel>API 密钥</FormLabel>
	                  <FormControl>
	                    <Input
	                      type="password"
	                      placeholder={
	                        mode === 'edit' && initialData?.hasApiKey
	                          ? '已配置密钥，留空则保持不变'
	                          : 'sk-...'
	                      }
	                      {...field}
	                    />
	                  </FormControl>
	                  {mode === 'edit' && initialData?.hasApiKey && (
	                    <p className="text-xs text-muted-foreground">
	                      出于安全考虑不回显已有密钥；如需替换，请输入新的密钥
	                    </p>
	                  )}
	                  <FormMessage />
	                </FormItem>
	              )}
	            />

            {/* 第二凭证(SK)：仅阿里云/TextIn 这类成对凭证的服务商需要(火山文档解析只用单 AK) */}
            {initialData?.needsApiSecret && (
              <FormField
                control={form.control}
                name="apiSecret"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>API 密钥 (SK)</FormLabel>
                    <FormControl>
                      <Input
                        type="password"
                        placeholder={
                          mode === 'edit' && initialData?.hasApiSecret
                            ? '已配置密钥，留空则保持不变'
                            : 'AccessKeySecret / AppSecret'
                        }
                        {...field}
                      />
                    </FormControl>
                    <p className="text-xs text-muted-foreground">
                      该服务商需要成对凭证：上面填 AccessKeyId / AppID，这里填对应的 Secret
                    </p>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {/* 计费倍率 */}
            <FormField
              control={form.control}
              name="billingMultiplier"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>计费倍率</FormLabel>
                  <FormControl>
                    <Input type="number" step="0.1" min="0" placeholder="1.0" {...field} />
                  </FormControl>
                  <p className="text-xs text-muted-foreground">
                    该服务商所有模型计费在模型单价基础上 ×倍率（默认 1.0；加价/不同渠道可调）
                  </p>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* 按钮 */}
            <div className="flex justify-end gap-2 pt-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={loading}
              >
                取消
              </Button>
              <Button type="submit" disabled={loading}>
                {loading ? '保存中...' : '确定'}
              </Button>
            </div>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
