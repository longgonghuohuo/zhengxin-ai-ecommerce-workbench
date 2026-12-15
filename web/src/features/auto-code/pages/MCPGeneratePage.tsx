import React, { useState } from 'react'
import { useForm, useFieldArray } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Plus, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { mcp } from '../api/autoCode'
import type { MCPForm } from '../types/autoCode'

// 参数类型选项
const paramTypes = [
  { label: 'string', value: 'string' },
  { label: 'number', value: 'number' },
  { label: 'boolean', value: 'boolean' },
  { label: 'object', value: 'object' },
  { label: 'array', value: 'array' },
]

// 返回类型选项
const responseTypes = [
  { label: 'text', value: 'text' },
  { label: 'image', value: 'image' },
]

// 表单验证 schema
const mcpFormSchema = z.object({
  name: z.string().min(1, '请输入工具名称'),
  description: z.string().min(1, '请输入工具描述'),
  params: z.array(
    z.object({
      name: z.string().min(1, '请输入参数名'),
      description: z.string().min(1, '请输入参数描述'),
      type: z.string().min(1, '请选择参数类型'),
      required: z.boolean(),
      default: z.string().optional(),
    })
  ),
  response: z.array(
    z.object({
      type: z.enum(['text', 'image'], {
        required_error: '请选择返回类型',
      }),
    })
  ),
})

type MCPFormData = z.infer<typeof mcpFormSchema>

export const MCPGeneratePage: React.FC = () => {
  const [isSubmitting, setIsSubmitting] = useState(false)

  const form = useForm<MCPFormData>({
    resolver: zodResolver(mcpFormSchema),
    defaultValues: {
      name: '',
      description: '',
      params: [],
      response: [],
    },
  })

  const {
    fields: paramFields,
    append: appendParam,
    remove: removeParam,
  } = useFieldArray({
    control: form.control,
    name: 'params',
  })

  const {
    fields: responseFields,
    append: appendResponse,
    remove: removeResponse,
  } = useFieldArray({
    control: form.control,
    name: 'response',
  })

  const addParam = () => {
    appendParam({
      name: '',
      description: '',
      type: '',
      required: false,
      default: '',
    })
  }

  const addResponse = () => {
    appendResponse({
      type: 'text' as const,
    })
  }

  const onSubmit = async (data: MCPFormData) => {
    try {
      setIsSubmitting(true)

      // 验证参数完整性
      for (const param of data.params) {
        if (!param.name || !param.description || !param.type) {
          toast.error('请完善所有参数信息')
          return
        }
      }

      // 验证返回参数
      for (const response of data.response) {
        if (!response.type) {
          toast.error('请完善所有返回参数类型')
          return
        }
      }

      const mcpData: MCPForm = {
        name: data.name,
        description: data.description,
        params: data.params.map((param) => ({
          name: param.name,
          description: param.description,
          type: param.type,
          required: param.required,
          default: param.default || undefined,
        })),
        response: data.response,
      }

      await mcp(mcpData)
      toast.success('MCP 工具生成成功')
      form.reset()
    } catch (error) {
      console.error('MCP 生成失败:', error)
      toast.error('生成失败，请重试')
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader title="MCP 工具生成" description="创建 MCP (Model Context Protocol) 工具" />

      <Card>
        <CardHeader>
          <CardTitle>工具配置</CardTitle>
        </CardHeader>
        <CardContent>
          <Form {...form}>
            <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
              {/* 基本信息 */}
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>工具名称</FormLabel>
                      <FormControl>
                        <Input placeholder="例: CurrentTime" {...field} />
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
                      <FormLabel>工具描述</FormLabel>
                      <FormControl>
                        <Textarea
                          placeholder="请输入工具描述"
                          className="min-h-[80px]"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              {/* 参数列表 */}
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <h3 className="text-lg font-medium">参数列表</h3>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={addParam}
                    className="flex items-center gap-2"
                  >
                    <Plus className="h-4 w-4" />
                    添加参数
                  </Button>
                </div>

                {paramFields.length > 0 && (
                  <div className="border rounded-lg">
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead className="w-[120px]">参数名</TableHead>
                          <TableHead className="min-w-[180px]">描述</TableHead>
                          <TableHead className="w-[120px]">类型</TableHead>
                          <TableHead className="w-[200px]">默认值</TableHead>
                          <TableHead className="w-[80px]">必填</TableHead>
                          <TableHead className="w-[80px]">操作</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {paramFields.map((field, index) => (
                          <TableRow key={field.id}>
                            <TableCell>
                              <FormField
                                control={form.control}
                                name={`params.${index}.name`}
                                render={({ field }) => (
                                  <FormItem>
                                    <FormControl>
                                      <Input placeholder="参数名" {...field} />
                                    </FormControl>
                                  </FormItem>
                                )}
                              />
                            </TableCell>
                            <TableCell>
                              <FormField
                                control={form.control}
                                name={`params.${index}.description`}
                                render={({ field }) => (
                                  <FormItem>
                                    <FormControl>
                                      <Input placeholder="描述" {...field} />
                                    </FormControl>
                                  </FormItem>
                                )}
                              />
                            </TableCell>
                            <TableCell>
                              <FormField
                                control={form.control}
                                name={`params.${index}.type`}
                                render={({ field }) => (
                                  <FormItem>
                                    <Select onValueChange={field.onChange} value={field.value}>
                                      <FormControl>
                                        <SelectTrigger>
                                          <SelectValue placeholder="类型" />
                                        </SelectTrigger>
                                      </FormControl>
                                      <SelectContent>
                                        {paramTypes.map((type) => (
                                          <SelectItem key={type.value} value={type.value}>
                                            {type.label}
                                          </SelectItem>
                                        ))}
                                      </SelectContent>
                                    </Select>
                                  </FormItem>
                                )}
                              />
                            </TableCell>
                            <TableCell>
                              <FormField
                                control={form.control}
                                name={`params.${index}.default`}
                                render={({ field }) => (
                                  <FormItem>
                                    <FormControl>
                                      <Input
                                        placeholder="默认值"
                                        disabled={form.watch(`params.${index}.type`) === 'object'}
                                        {...field}
                                      />
                                    </FormControl>
                                  </FormItem>
                                )}
                              />
                            </TableCell>
                            <TableCell>
                              <FormField
                                control={form.control}
                                name={`params.${index}.required`}
                                render={({ field }) => (
                                  <FormItem>
                                    <FormControl>
                                      <Checkbox
                                        checked={field.value}
                                        onCheckedChange={field.onChange}
                                      />
                                    </FormControl>
                                  </FormItem>
                                )}
                              />
                            </TableCell>
                            <TableCell>
                              <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                onClick={() => removeParam(index)}
                                className="text-red-500 hover:text-red-700"
                              >
                                <Trash2 className="h-4 w-4" />
                              </Button>
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                )}
              </div>

              {/* 返回参数 */}
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <h3 className="text-lg font-medium">返回参数</h3>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={addResponse}
                    className="flex items-center gap-2"
                  >
                    <Plus className="h-4 w-4" />
                    添加返回参数
                  </Button>
                </div>

                {responseFields.length > 0 && (
                  <div className="border rounded-lg">
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead className="min-w-[120px]">类型</TableHead>
                          <TableHead className="w-[80px]">操作</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {responseFields.map((field, index) => (
                          <TableRow key={field.id}>
                            <TableCell>
                              <FormField
                                control={form.control}
                                name={`response.${index}.type`}
                                render={({ field }) => (
                                  <FormItem>
                                    <Select onValueChange={field.onChange} value={field.value}>
                                      <FormControl>
                                        <SelectTrigger>
                                          <SelectValue placeholder="类型" />
                                        </SelectTrigger>
                                      </FormControl>
                                      <SelectContent>
                                        {responseTypes.map((type) => (
                                          <SelectItem key={type.value} value={type.value}>
                                            {type.label}
                                          </SelectItem>
                                        ))}
                                      </SelectContent>
                                    </Select>
                                  </FormItem>
                                )}
                              />
                            </TableCell>
                            <TableCell>
                              <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                onClick={() => removeResponse(index)}
                                className="text-red-500 hover:text-red-700"
                              >
                                <Trash2 className="h-4 w-4" />
                              </Button>
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                )}
              </div>

              {/* 提交按钮 */}
              <div className="flex justify-end">
                <Button type="submit" disabled={isSubmitting}>
                  {isSubmitting ? '生成中...' : '生成'}
                </Button>
              </div>
            </form>
          </Form>
        </CardContent>
      </Card>
    </div>
  )
}
