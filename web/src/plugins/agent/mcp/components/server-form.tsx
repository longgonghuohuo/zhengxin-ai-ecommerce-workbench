import React, { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Label } from '@/components/ui/label'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  Upload,
  Link,
  Settings,
  User,
  Lock,
  Eye,
  Zap,
  Globe,
  Plus,
  Trash2,
  Key,
  ChevronsUpDown,
} from 'lucide-react'
import type { McpServer, CreateMcpServerRequest, UpdateMcpServerRequest } from '../types'
import { AvatarUpload } from '@/components/avatar-upload'

// 表单验证schema
const formSchema = z.object({
  name: z.string().min(2, '服务器名称至少2个字符').max(50, '服务器名称最多50个字符'),
  endpoint_url: z.string().url('请输入有效的URL地址').min(1, '请输入服务访问地址'),
  description: z.string().optional(),
  type: z.string().min(1, '请选择服务功能类型'),
  connectionType: z.enum(['sse', 'streamableHttp']),
  visibilityScope: z.enum(['private', 'organization']).default('organization'),
  riskLevel: z.enum(['low', 'medium', 'high']).default('medium'),
  headers: z
    .array(
      z.object({
        key: z.string().min(1, '请输入请求头名称'),
        value: z.string().min(1, '请输入请求头值'),
      })
    )
    .optional(),
  avatar: z.string().optional(),
})

type FormData = z.infer<typeof formSchema>

interface ServerFormProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  mode: 'create' | 'edit'
  initialData?: McpServer | null
  mcpTypes: string[]
  onSubmit: (data: CreateMcpServerRequest | UpdateMcpServerRequest) => void
  loading?: boolean
}

export function ServerForm({
  open,
  onOpenChange,
  mode,
  initialData,
  mcpTypes,
  onSubmit,
  loading = false,
}: ServerFormProps) {
  const [typeComboOpen, setTypeComboOpen] = useState(false)
  const [newTypeInput, setNewTypeInput] = useState('')

  const form = useForm<FormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: '',
      endpoint_url: '',
      description: '',
      type: '',
      connectionType: 'sse',
      visibilityScope: 'organization',
      riskLevel: 'medium',
      headers: [],
      avatar: '',
    },
  })

  // 监听头像字段的变化
  const avatarValue = form.watch('avatar')
  const typeValue = form.watch('type')
  const headersValue = form.watch('headers') || []

  // 当类型值变化时，更新输入框的值
  useEffect(() => {
    if (typeValue && !mcpTypes.includes(typeValue)) {
      setNewTypeInput(typeValue)
    } else {
      setNewTypeInput('')
    }
  }, [typeValue, mcpTypes])

  // 当初始数据变化时更新表单
  useEffect(() => {
    if (initialData && mode === 'edit') {
      // 将 headers 对象转换为数组格式
      const headersArray = initialData.headers
        ? Object.entries(initialData.headers).map(([key, value]) => ({ key, value }))
        : []

      form.reset({
        name: initialData.name,
        endpoint_url: initialData.endpointUrl,
        description: initialData.description || '',
        type: initialData.type,
        connectionType: initialData.connectionType,
        visibilityScope: initialData.visibilityScope || 'organization',
        riskLevel: initialData.riskLevel || 'medium',
        headers: headersArray,
        avatar: initialData.avatar || '',
      })
    } else if (mode === 'create') {
      form.reset({
        name: '',
        endpoint_url: '',
        description: '',
        type: '',
        connectionType: 'sse',
        visibilityScope: 'organization',
        riskLevel: 'medium',
        headers: [],
        avatar: '',
      })
    }
  }, [initialData, mode, form, mcpTypes])

  const handleSubmit = (data: FormData) => {
    // 将 headers 数组转换为对象格式
    const headersObject = data.headers?.reduce(
      (acc, header) => {
        if (header.key && header.value) {
          acc[header.key] = header.value
        }
        return acc
      },
      {} as Record<string, string>
    )

    const submitData = {
      ...data,
      headers: headersObject,
    }

    if (mode === 'edit' && initialData) {
      onSubmit({
        ...submitData,
        id: initialData.ID,
      } as UpdateMcpServerRequest)
    } else {
      onSubmit(submitData as CreateMcpServerRequest)
    }
  }

  const handleClose = () => {
    onOpenChange(false)
    form.reset()
    setTypeComboOpen(false)
    setNewTypeInput('')
  }

  // 添加请求头
  const addHeader = () => {
    const currentHeaders = form.getValues('headers') || []
    form.setValue('headers', [...currentHeaders, { key: '', value: '' }])
  }

  // 删除请求头
  const removeHeader = (index: number) => {
    const currentHeaders = form.getValues('headers') || []
    form.setValue(
      'headers',
      currentHeaders.filter((_, i) => i !== index)
    )
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full p-0 sm:max-w-2xl">
        <SheetHeader className="border-b bg-muted/20 px-6 py-5 pr-12">
          <SheetTitle className="flex items-center">
            {mode === 'create' ? (
              <>
                <Upload className="mr-2 h-5 w-5" />
                新增服务器
              </>
            ) : (
              <>
                <Settings className="mr-2 h-5 w-5" />
                编辑服务器
              </>
            )}
          </SheetTitle>
          <SheetDescription>
            {mode === 'create' ? '配置新的MCP服务器连接信息' : '请修改MCP服务器配置信息'}
          </SheetDescription>
        </SheetHeader>

        <Form {...form}>
          <form
            onSubmit={form.handleSubmit(handleSubmit)}
            className="flex min-h-0 flex-1 flex-col"
          >
            <div className="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-6">
            {/* 基本信息 */}
            <div className="space-y-4">
              {/* 头像 */}
              <div className="flex justify-center">
                <AvatarUpload
                  value={avatarValue}
                  onChange={(url) => {
                    form.setValue('avatar', url, {
                      shouldValidate: true,
                      shouldDirty: true,
                    })
                  }}
                  onRemove={() => {
                    form.setValue('avatar', '', {
                      shouldValidate: true,
                      shouldDirty: true,
                    })
                  }}
                  disabled={loading}
                  size="sm"
                  placeholder="上传服务器头像"
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>服务器名称 *</FormLabel>
                      <FormControl>
                        <Input placeholder="请输入服务器名称" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="type"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>服务类型 *</FormLabel>
                      <FormControl>
                        <Popover open={typeComboOpen} onOpenChange={setTypeComboOpen}>
                          <PopoverTrigger asChild>
                            <Button
                              variant="outline"
                              role="combobox"
                              aria-expanded={typeComboOpen}
                              className="w-full justify-between"
                            >
                              {field.value || '请选择服务功能类型'}
                              <ChevronsUpDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
                            </Button>
                          </PopoverTrigger>
                          <PopoverContent
                            className="p-0"
                            style={{ width: 'var(--radix-popover-trigger-width)' }}
                            align="start"
                          >
                            <Command>
                              <CommandInput
                                placeholder="搜索或输入新类型..."
                                value={newTypeInput}
                                onValueChange={setNewTypeInput}
                                onKeyDown={(e) => {
                                  if (e.key === 'Enter' && newTypeInput.trim()) {
                                    e.preventDefault()
                                    const trimmedInput = newTypeInput.trim()
                                    field.onChange(trimmedInput)
                                    setNewTypeInput('')
                                    setTypeComboOpen(false)
                                  }
                                }}
                              />
                              <CommandList>
                                <CommandEmpty>
                                  {newTypeInput.trim() ? (
                                    <div className="py-2 text-center">
                                      <div className="text-sm">未找到类型</div>
                                      <div className="text-xs text-muted-foreground mt-1">
                                        按 Enter 键创建 "{newTypeInput.trim()}"
                                      </div>
                                    </div>
                                  ) : (
                                    '未找到类型'
                                  )}
                                </CommandEmpty>
                                <CommandGroup>
                                  {mcpTypes.map((type) => (
                                    <CommandItem
                                      key={type}
                                      value={type}
                                      onSelect={() => {
                                        field.onChange(type)
                                        setNewTypeInput('')
                                        setTypeComboOpen(false)
                                      }}
                                    >
                                      {type}
                                    </CommandItem>
                                  ))}
                                </CommandGroup>
                              </CommandList>
                            </Command>
                          </PopoverContent>
                        </Popover>
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="visibilityScope"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>可见范围</FormLabel>
                      <Select value={field.value} onValueChange={field.onChange}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="选择可见范围" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="organization">组织内可见</SelectItem>
                          <SelectItem value="private">仅创建者可见</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="riskLevel"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>风险等级</FormLabel>
                      <Select value={field.value} onValueChange={field.onChange}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="选择风险等级" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="low">低风险</SelectItem>
                          <SelectItem value="medium">中风险</SelectItem>
                          <SelectItem value="high">高风险</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              <FormField
                control={form.control}
                name="endpoint_url"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel className="flex items-center">
                      <Link className="mr-1 h-4 w-4" />
                      访问地址 *
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="请输入服务访问地址 (例如: https://api.example.com/v1)"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="description"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>描述</FormLabel>
                    <FormControl>
                      <Textarea placeholder="请输入描述信息" rows={3} {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* 详细配置 */}
            <div className="space-y-4">
              <div className="flex items-center space-x-2 text-sm font-medium text-muted-foreground">
                <Settings className="h-4 w-4" />
                <span>详细配置</span>
              </div>

              <FormField
                control={form.control}
                name="connectionType"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>连接类型 *</FormLabel>
                    <Select onValueChange={field.onChange} value={field.value}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="请选择连接类型" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="sse">
                          <div className="flex items-center">
                            <Zap className="mr-2 h-4 w-4 text-primary" />
                            SSE (Server-Sent Events)
                          </div>
                        </SelectItem>
                        <SelectItem value="streamableHttp">
                          <div className="flex items-center">
                            <Zap className="mr-2 h-4 w-4 text-primary" />
                            流式HTTP
                          </div>
                        </SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {/* 请求头配置 */}
              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <FormLabel className="flex items-center">
                    <Key className="mr-1 h-4 w-4" />
                    请求头配置
                  </FormLabel>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={addHeader}
                    disabled={loading}
                  >
                    <Plus className="mr-1 h-4 w-4" />
                    添加请求头
                  </Button>
                </div>

                {headersValue.length > 0 && (
                  <div className="space-y-2">
                    {headersValue.map((_, index) => (
                      <div key={index} className="flex items-center space-x-2">
                        <FormField
                          control={form.control}
                          name={`headers.${index}.key`}
                          render={({ field }) => (
                            <FormItem className="flex-1">
                              <FormControl>
                                <Input placeholder="请求头名称 (如: Authorization)" {...field} />
                              </FormControl>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                        <FormField
                          control={form.control}
                          name={`headers.${index}.value`}
                          render={({ field }) => (
                            <FormItem className="flex-1">
                              <FormControl>
                                <Input placeholder="请求头值 (如: Bearer token)" {...field} />
                              </FormControl>
                              <FormMessage />
                            </FormItem>
                          )}
                        />
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          onClick={() => removeHeader(index)}
                          disabled={loading}
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    ))}
                  </div>
                )}

                {headersValue.length === 0 && (
                  <p className="text-sm text-muted-foreground">
                    暂无请求头配置，点击"添加请求头"按钮添加自定义请求头
                  </p>
                )}
              </div>
            </div>

            </div>

            <SheetFooter className="border-t bg-muted/10 px-6 py-4">
              <Button type="button" variant="outline" onClick={handleClose} disabled={loading}>
                取消
              </Button>
              <Button type="submit" disabled={loading}>
                {loading ? '提交中...' : '确定'}
              </Button>
            </SheetFooter>
          </form>
        </Form>
      </SheetContent>
    </Sheet>
  )
}
