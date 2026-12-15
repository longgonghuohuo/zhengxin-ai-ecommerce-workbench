import React, { useState, useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import { Loader2, Plus, Trash2, Sparkles } from 'lucide-react'

import { Button } from '@/components/ui/button'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'

import type {
  ExportTemplate,
  ExportTemplateFormData,
  DatabaseItem,
  TableItem,
  ColumnInfo,
  OperatorOption,
} from '../types'
import { useExportTemplate } from '../hooks/useExportTemplate'

// 表单验证schema
const formSchema = z.object({
  name: z.string().min(1, '请输入模板名称'),
  tableName: z.string().min(1, '请选择表名称'),
  dbName: z.string().optional(),
  templateID: z.string().min(1, '请输入模板标识'),
  templateInfo: z.string().min(1, '请输入模板信息'),
  limit: z.number().min(0).optional(),
  order: z.string().optional(),
})

interface ExportTemplateFormProps {
  initialData?: ExportTemplate
  onSubmit: (data: ExportTemplateFormData) => Promise<boolean>
  onCancel: () => void
}

export function ExportTemplateForm({ initialData, onSubmit, onCancel }: ExportTemplateFormProps) {
  const {
    aiLoading,
    dbList,
    tableOptions,
    typeSearchOptions,
    fetchDbList,
    fetchTableList,
    fetchColumnList,
    autoGenerate,
    autoComplete,
  } = useExportTemplate()

  const [prompt, setPrompt] = useState('')
  const [selectedTables, setSelectedTables] = useState<string[]>([])
  const [loading, setLoading] = useState(false)

  const form = useForm<ExportTemplateFormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: initialData?.name || '',
      tableName: initialData?.tableName || '',
      dbName: initialData?.dbName || '',
      templateID: initialData?.templateID || '',
      templateInfo: initialData?.templateInfo || '',
      limit: initialData?.limit || 0,
      order: initialData?.order || '',
      conditions: initialData?.conditions || [],
      joinTemplate: initialData?.joinTemplate || [],
    },
  })

  // 初始化数据
  useEffect(() => {
    fetchDbList()
    fetchTableList()
  }, [fetchDbList, fetchTableList])

  // 数据库变化时重新获取表列表
  const handleDbChange = (dbName: string) => {
    form.setValue('dbName', dbName)
    form.setValue('tableName', '')
    form.setValue('templateInfo', '')
    setSelectedTables([])
    fetchTableList(dbName)
  }

  // 添加导出条件
  const addCondition = () => {
    const conditions = form.getValues('conditions')
    form.setValue('conditions', [...conditions, { from: '', column: '', operator: '' }])
  }

  // 删除导出条件
  const removeCondition = (index: number) => {
    const conditions = form.getValues('conditions')
    form.setValue(
      'conditions',
      conditions.filter((_: any, i: number) => i !== index)
    )
  }

  // 添加关联条件
  const addJoin = () => {
    const joinTemplate = form.getValues('joinTemplate')
    form.setValue('joinTemplate', [...joinTemplate, { joins: 'LEFT JOIN', table: '', on: '' }])
  }

  // 删除关联条件
  const removeJoin = (index: number) => {
    const joinTemplate = form.getValues('joinTemplate')
    form.setValue(
      'joinTemplate',
      joinTemplate.filter((_: any, i: number) => i !== index)
    )
  }

  // AI 自动生成
  const handleAutoGenerate = async () => {
    if (selectedTables.length === 0) {
      toast.error('请先选择需要参与导出的表')
      return
    }

    const tableMap: Record<string, ColumnInfo[]> = {}
    for (const tableName of selectedTables) {
      const columns = await fetchColumnList(form.getValues('dbName'), tableName)
      tableMap[tableName] = columns
    }

    const result = await autoGenerate(prompt, form.getValues('dbName') || '', tableMap)

    if (result) {
      form.setValue('name', result.name)
      form.setValue('tableName', result.tableName)
      form.setValue('templateID', result.templateID)
      form.setValue('templateInfo', JSON.stringify(result.templateInfo, null, 2))
      form.setValue('joinTemplate', result.joinTemplate || [])
    }
  }

  // 自动补全
  const handleAutoComplete = async (useAI: boolean) => {
    const tableName = form.getValues('tableName')
    if (!tableName) {
      toast.error('请先选择业务库及选择表后再进行操作')
      return
    }

    const columns = await fetchColumnList(form.getValues('dbName'), tableName)

    if (useAI) {
      const result = await autoComplete(columns)
      if (result) {
        form.setValue('templateInfo', JSON.stringify(result.templateInfo, null, 2))
        form.setValue('name', result.name)
        form.setValue('templateID', result.templateID)
        return
      }
      toast.warning('AI自动补全失败，已调整为逻辑填写')
    }

    // 逻辑填写
    const templateInfo: Record<string, string> = {}
    columns.forEach((item) => {
      templateInfo[item.columnName] = item.columnComment || item.columnName
    })
    form.setValue('templateInfo', JSON.stringify(templateInfo, null, 2))
  }

  // 提交表单
  const handleSubmit = async (data: ExportTemplateFormData) => {
    // 验证模板信息是否为有效JSON
    try {
      JSON.parse(data.templateInfo)
    } catch {
      toast.error('模板信息格式不正确，请检查')
      return
    }

    // 验证导出条件
    for (const condition of data.conditions) {
      if (!condition.from || !condition.column || !condition.operator) {
        toast.error('请填写完整的导出条件')
        return
      }
    }

    // 验证关联条件
    for (const join of data.joinTemplate) {
      if (!join.joins || !join.on) {
        toast.error('请填写完整的关联')
        return
      }
    }

    setLoading(true)
    const success = await onSubmit(data)
    setLoading(false)

    if (success) {
      onCancel()
    }
  }

  const templatePlaceholder = `模板信息格式：key标识数据库column列名称（在join模式下需要写为 table.column），value标识导出excel列名称，如key为数据库关键字或函数，请按照关键字的处理模式处理，当前以mysql为例，如下：
{
  "table_column1":"第一列",
  "table_column3":"第三列",
  "table_column4":"第四列",
  "\`rows\`":"我属于数据库关键字或函数",
}
如果增加了JOINS导出key应该列为 {table_name1.table_column1:"第一列",table_name2.table_column2:"第二列"}
如果有重复的列名导出格式应为 {table_name1.table_column1 as key:"第一列",table_name2.table_column2 as key2:"第二列"}
JOINS模式下不支持导入`

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
        {/* 基础信息 */}
        <Card>
          <CardHeader>
            <CardTitle>基础信息</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <FormField
              control={form.control}
              name="dbName"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>
                    业务库
                    <span className="text-xs text-muted-foreground ml-2">
                      (需要提前到db-list自行配置多数据库)
                    </span>
                  </FormLabel>
                  <Select value={field.value} onValueChange={handleDbChange}>
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="选择业务库" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {dbList.map((item) => (
                        <SelectItem
                          key={item.aliasName}
                          value={item.aliasName}
                          disabled={item.disable}
                        >
                          <div className="flex justify-between w-full">
                            <span>{item.aliasName}</span>
                            <span className="text-muted-foreground text-xs">{item.dbName}</span>
                          </div>
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="tableName"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>表名称</FormLabel>
                  <div className="flex gap-2">
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="flex-1">
                          <SelectValue placeholder="请选择表" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {tableOptions.map((item) => (
                          <SelectItem key={item.tableName} value={item.tableName}>
                            {item.tableName}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <Button
                      type="button"
                      disabled={!field.value || aiLoading}
                      onClick={() => handleAutoComplete(true)}
                    >
                      {aiLoading ? (
                        <Loader2 className="h-4 w-4 animate-spin mr-2" />
                      ) : (
                        <Sparkles className="h-4 w-4 mr-2" />
                      )}
                      自动补全
                    </Button>
                    <Button
                      type="button"
                      variant="outline"
                      disabled={!field.value}
                      onClick={() => handleAutoComplete(false)}
                    >
                      自动生成模板
                    </Button>
                  </div>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>模板名称</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入模板名称" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="templateID"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>模板标识</FormLabel>
                  <FormControl>
                    <Input placeholder="模板标识为前端组件需要挂在的标识属性" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </CardContent>
        </Card>

        {/* AI 帮写 */}
        <Card>
          <CardHeader>
            <CardTitle>AI 帮写</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <FormLabel>需用到的表</FormLabel>
              <Select
                value=""
                onValueChange={(value) => {
                  if (!selectedTables.includes(value)) {
                    setSelectedTables([...selectedTables, value])
                  }
                }}
              >
                <SelectTrigger>
                  <SelectValue placeholder="使用AI的情况下请选择" />
                </SelectTrigger>
                <SelectContent>
                  {tableOptions.map((item) => (
                    <SelectItem key={item.tableName} value={item.tableName}>
                      {item.tableName}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <div className="flex flex-wrap gap-2 mt-2">
                {selectedTables.map((table) => (
                  <div
                    key={table}
                    className="bg-secondary text-secondary-foreground px-2 py-1 rounded text-sm flex items-center gap-1"
                  >
                    {table}
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      className="h-4 w-4 p-0"
                      onClick={() => setSelectedTables(selectedTables.filter((t) => t !== table))}
                    >
                      <Trash2 className="h-3 w-3" />
                    </Button>
                  </div>
                ))}
              </div>
            </div>

            <div>
              <FormLabel>AI 描述</FormLabel>
              <div className="relative">
                <Textarea
                  value={prompt}
                  onChange={(e) => setPrompt(e.target.value)}
                  placeholder="试试描述你要做的导出功能让AI帮你完成，在此之前请选择你需要导出的表所在的业务库，如不做选择，则默认使用gva库"
                  rows={5}
                />
                <Button
                  type="button"
                  className="absolute bottom-2 right-2"
                  disabled={aiLoading}
                  onClick={handleAutoGenerate}
                >
                  {aiLoading ? (
                    <Loader2 className="h-4 w-4 animate-spin mr-2" />
                  ) : (
                    <Sparkles className="h-4 w-4 mr-2" />
                  )}
                  帮写
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 模板信息 */}
        <Card>
          <CardHeader>
            <CardTitle>模板信息</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <FormField
              control={form.control}
              name="templateInfo"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>模板信息</FormLabel>
                  <FormControl>
                    <Textarea placeholder={templatePlaceholder} rows={12} {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="limit"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>默认导出条数</FormLabel>
                    <FormControl>
                      <Input
                        type="number"
                        {...field}
                        onChange={(e) => field.onChange(Number(e.target.value))}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="order"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>默认排序条件</FormLabel>
                    <FormControl>
                      <Input placeholder="例:id desc" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </CardContent>
        </Card>

        {/* 关联条件 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center justify-between">
              关联条件
              <Button type="button" variant="outline" size="sm" onClick={addJoin}>
                <Plus className="h-4 w-4 mr-2" />
                添加条件
              </Button>
            </CardTitle>
          </CardHeader>
          <CardContent>
            {form.watch('joinTemplate').map((_: any, index: number) => (
              <div key={index} className="flex gap-2 mb-2">
                <Select
                  value={form.watch(`joinTemplate.${index}.joins`)}
                  onValueChange={(value) => form.setValue(`joinTemplate.${index}.joins`, value)}
                >
                  <SelectTrigger className="w-32">
                    <SelectValue placeholder="关联方式" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="LEFT JOIN">LEFT JOIN</SelectItem>
                    <SelectItem value="INNER JOIN">INNER JOIN</SelectItem>
                    <SelectItem value="RIGHT JOIN">RIGHT JOIN</SelectItem>
                  </SelectContent>
                </Select>
                <Input
                  placeholder="请输入关联表"
                  value={form.watch(`joinTemplate.${index}.table`)}
                  onChange={(e) => form.setValue(`joinTemplate.${index}.table`, e.target.value)}
                />
                <Input
                  placeholder="关联条件 table1.a = table2.b"
                  value={form.watch(`joinTemplate.${index}.on`)}
                  onChange={(e) => form.setValue(`joinTemplate.${index}.on`, e.target.value)}
                />
                <Button
                  type="button"
                  variant="destructive"
                  size="sm"
                  onClick={() => removeJoin(index)}
                >
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            ))}
          </CardContent>
        </Card>

        {/* 导出条件 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center justify-between">
              导出条件
              <Button type="button" variant="outline" size="sm" onClick={addCondition}>
                <Plus className="h-4 w-4 mr-2" />
                添加条件
              </Button>
            </CardTitle>
          </CardHeader>
          <CardContent>
            {form.watch('conditions').map((_: any, index: number) => (
              <div key={index} className="flex gap-2 mb-2">
                <Input
                  placeholder="需要从查询条件取的json key"
                  value={form.watch(`conditions.${index}.from`)}
                  onChange={(e) => form.setValue(`conditions.${index}.from`, e.target.value)}
                />
                <Input
                  placeholder="表对应的column"
                  value={form.watch(`conditions.${index}.column`)}
                  onChange={(e) => form.setValue(`conditions.${index}.column`, e.target.value)}
                />
                <Select
                  value={form.watch(`conditions.${index}.operator`)}
                  onValueChange={(value) => form.setValue(`conditions.${index}.operator`, value)}
                >
                  <SelectTrigger className="w-32">
                    <SelectValue placeholder="查询条件" />
                  </SelectTrigger>
                  <SelectContent>
                    {typeSearchOptions.map((option) => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button
                  type="button"
                  variant="destructive"
                  size="sm"
                  onClick={() => removeCondition(index)}
                >
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            ))}
          </CardContent>
        </Card>

        <Separator />

        {/* 操作按钮 */}
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={onCancel}>
            取消
          </Button>
          <Button type="submit" disabled={loading}>
            {loading ? (
              <>
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                提交中...
              </>
            ) : (
              '确定'
            )}
          </Button>
        </div>
      </form>
    </Form>
  )
}
