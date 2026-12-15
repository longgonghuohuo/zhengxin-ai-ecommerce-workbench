{{- if not .OnlyTemplate }}
import React, { useState, useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { Calendar, RotateCcw } from 'lucide-react'
import { format } from 'date-fns'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Form,
  FormControl,
  FormDescription,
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
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { Calendar as CalendarComponent } from '@/components/ui/calendar'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
{{- if .IsTree }}
import { TreeSelect } from '@/components/ui/tree-select'
{{- end }}
import { getDictFunc } from '@/utils/format'
{{- if .HasPic }}
import SelectImageComponent from '@/components/common/SelectImageComponent'
{{- end }}
{{- if .HasFile }}
import SelectFile from '@/components/common/SelectFile'
{{- end }}
{{- if .HasRichText }}
import RichEdit from '@/components/common/RichEdit'
{{- end }}
{{- if .HasArray}}
import ArrayCtrl from '@/components/common/ArrayCtrl'
{{- end }}
import {
  {{- if .HasDataSource }}
  get{{.StructName}}DataSource,
  {{- end }}
  {{- if .IsTree }}
  get{{.StructName}}List,
  {{- end }}
  create{{.StructName}},
  update{{.StructName}},
  find{{.StructName}}
} from '@/features/{{.Package}}/api'
import type { {{.StructName}}Response, Create{{.StructName}}Request, Update{{.StructName}}Request } from '@/features/{{.Package}}/types'

const {{.StructName}}Form: React.FC = () => {
  const [searchParams] = useSearchParams()
  const [loading, setLoading] = useState(false)
  const [type, setType] = useState<'create' | 'update'>('create')
  const [editingRecord, setEditingRecord] = useState<{{.StructName}}Response | null>(null)
  
  {{- if .IsTree }}
  const [treeData, setTreeData] = useState<{{.StructName}}Response[]>([])
  
  const defaultProps = {
    children: 'children',
    label: '{{ .TreeJson }}',
    value: '{{ .PrimaryField.FieldJson }}'
  }
  
  const rootNode = {
    {{ .PrimaryField.FieldJson }}: 0,
    {{ .TreeJson }}: '根节点',
    children: []
  }
  {{- end }}
  
  {{- range $index, $element := .DictTypes}}
  const [{{ $element }}Options, set{{ $element | FirstUpper }}Options] = useState<Array<{label: string, value: any}>>([])
  {{- end }}
  
  {{- if .HasDataSource }}
  const [dataSource, setDataSource] = useState<Record<string, Array<{label: string, value: any}>>>({})
  {{- end }}

  // 表单schema
  const formSchema = z.object({
    {{- if .IsTree }}
    parentID: z.number().optional(),
    {{- end }}
    {{- range .Fields}}
    {{- if .Form}}
      {{- if eq .FieldType "bool" }}
    {{.FieldJson}}: z.boolean(){{- if not .Require }}.optional(){{- end }},
      {{- else if eq .FieldType "int" }}
    {{.FieldJson}}: z.number(){{- if not .Require }}.optional(){{- end }},
      {{- else if eq .FieldType "float64" }}
    {{.FieldJson}}: z.number(){{- if not .Require }}.optional(){{- end }},
      {{- else if eq .FieldType "string" }}
    {{.FieldJson}}: z.string(){{- if .Require }}.min(1, '{{ .ErrorText }}'){{- else }}.optional(){{- end }},
      {{- else if eq .FieldType "time.Time" }}
    {{.FieldJson}}: z.date(){{- if not .Require }}.optional(){{- end }},
      {{- else if eq .FieldType "array" }}
    {{.FieldJson}}: z.array(z.any()){{- if not .Require }}.optional(){{- end }},
      {{- else if eq .FieldType "json" }}
    {{.FieldJson}}: z.object({}){{- if not .Require }}.optional(){{- end }},
      {{- else }}
    {{.FieldJson}}: z.any(){{- if not .Require }}.optional(){{- end }},
      {{- end }}
    {{- end }}
    {{- end }}
  })

  type FormData = z.infer<typeof formSchema>

  const form = useForm<FormData>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      {{- if .IsTree }}
      parentID: undefined,
      {{- end }}
      {{- range .Fields}}
      {{- if .Form }}
        {{- if eq .FieldType "bool" }}
      {{.FieldJson}}: false,
        {{- else if eq .FieldType "string" }}
      {{.FieldJson}}: '',
        {{- else if eq .FieldType "richtext" }}
      {{.FieldJson}}: '',
        {{- else if eq .FieldType "int" }}
      {{.FieldJson}}: {{- if .DataSource }} undefined{{ else }} 0{{- end }},
        {{- else if eq .FieldType "time.Time" }}
      {{.FieldJson}}: undefined,
        {{- else if eq .FieldType "float64" }}
      {{.FieldJson}}: 0,
        {{- else if eq .FieldType "picture" }}
      {{.FieldJson}}: '',
        {{- else if eq .FieldType "video" }}
      {{.FieldJson}}: '',
        {{- else if eq .FieldType "pictures" }}
      {{.FieldJson}}: [],
        {{- else if eq .FieldType "file" }}
      {{.FieldJson}}: [],
        {{- else if eq .FieldType "json" }}
      {{.FieldJson}}: {},
        {{- else if eq .FieldType "array" }}
      {{.FieldJson}}: [],
        {{- end }}
      {{- end }}
      {{- end }}
    }
  })

  const normalizeFormValues = (data?: Partial<{{.StructName}}Response> | null): Partial<FormData> => {
    if (!data) {
      return {}
    }

    return {
      ...data,
      {{- range .Fields}}
      {{- if and .Form (eq .FieldType "time.Time") }}
      {{.FieldJson}}: data.{{.FieldJson}} ? new Date(data.{{.FieldJson}}) : undefined,
      {{- end }}
      {{- end }}
    }
  }
  
  {{- if .IsTree }}
  // 获取树形数据
  const getTreeData = async () => {
    const res = await get{{.StructName}}List()
    setTreeData(res || [])
  }
  {{- end }}
  
  {{- if .HasDataSource }}
  // 获取数据源
  const getDataSourceFunc = async () => {
    const res = await get{{.StructName}}DataSource()
    setDataSource(res || {})
  }
  {{- end }}
  
  // 初始化
  const init = async () => {
    const id = searchParams.get('id')
    if (id) {
      const res = await find{{.StructName}}(Number(id))
      setEditingRecord(res)
      form.reset(normalizeFormValues(res))
      setType('update')
    } else {
      setType('create')
      setEditingRecord(null)
    }
    
    {{- range $index, $element := .DictTypes }}
    const {{ $element }}Data = await getDictFunc('{{$element}}')
    set{{ $element | FirstUpper }}Options({{ $element }}Data)
    {{- end }}
  }
  
  useEffect(() => {
    init()
    {{- if .IsTree }}
    getTreeData()
    {{- end }}
    {{- if .HasDataSource }}
    getDataSourceFunc()
    {{- end }}
  }, [])
  
  // 保存
  const handleSubmit = async (values: FormData) => {
    setLoading(true)
    try {
      if (type === 'create') {
        await create{{.StructName}}(values as any)
      } else {
        // 确保更新时包含ID
        if (!editingRecord?.{{.PrimaryField.FieldJson}}) {
          toast.error('更新数据缺少ID')
          return
        }
        const updateData = {
          ...values,
          {{.PrimaryField.FieldJson}}: editingRecord.{{.PrimaryField.FieldJson}}
        }
        await update{{.StructName}}(updateData as any)
      }
      toast.success('操作成功')
    } finally {
      setLoading(false)
    }
  }
  
  // 重置
  const handleReset = () => {
    if (editingRecord) {
      form.reset(normalizeFormValues(editingRecord))
      return
    }
    form.reset()
  }
  
  return (
    <div className="p-6 max-w-4xl mx-auto">
      <div className="bg-white rounded-lg shadow p-6">
        <h2 className="text-2xl font-bold mb-6">{type === 'create' ? '新增' : '编辑'}{{.StructName}}</h2>
        <Form {...form}>
          <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-6">
            {{- if .IsTree }}
            <FormField
              control={form.control}
              name="parentID"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>父节点</FormLabel>
                  <FormControl>
                    <TreeSelect
                      data={[rootNode, ...treeData]}
                      placeholder="根节点"
                      {...field}
                      fieldNames={defaultProps}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            {{- end }}
            {{- range .Fields}}
            {{- if .Form }}
            <FormField
              control={form.control}
              name="{{.FieldJson}}"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{{.FieldDesc}}</FormLabel>
                  <FormControl>
                    {{- if .CheckDataSource}}
                    <Select {{if eq .DataSource.Association 2}}multiple{{end}} {...field} onValueChange={field.onChange}>
                      <SelectTrigger>
                        <SelectValue placeholder="请选择{{.FieldDesc}}" />
                      </SelectTrigger>
                      <SelectContent>
                        {dataSource['{{.FieldJson}}']?.map(item => (
                          <SelectItem key={item.value} value={item.value}>{item.label}</SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    {{- else if eq .FieldType "bool" }}
                    <div className="flex items-center space-x-2">
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                      <span className="text-sm text-muted-foreground">
                        {field.value ? '是' : '否'}
                      </span>
                    </div>
                    {{- else if eq .FieldType "string" }}
                      {{- if .DictType}}
                    <Select {{if eq .FieldType "array"}}multiple{{end}} {...field} onValueChange={field.onChange}>
                      <SelectTrigger>
                        <SelectValue placeholder="请选择{{.FieldDesc}}" />
                      </SelectTrigger>
                      <SelectContent>
                        {{ "{{" }}.DictType {{ "}}" }}Options.map(item => (
                          <SelectItem key={item.value} value={item.value}>{item.label}</SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                      {{- else }}
                    <Input placeholder="请输入{{.FieldDesc}}" {...field} />
                      {{- end }}
                    {{- else if eq .FieldType "richtext" }}
                    <RichEdit {...field} />
                    {{- else if eq .FieldType "json" }}
                    {/* 此字段为json结构，可以前端自行控制展示和数据绑定模式 */}
                    <Textarea rows={4} placeholder="请输入JSON格式数据" {...field} />
                    {{- else if eq .FieldType "array" }}
                    <ArrayCtrl editable {...field} />
                    {{- else if eq .FieldType "int" }}
                    <Input type="number" placeholder="请输入{{.FieldDesc}}" {...field} onChange={(e) => field.onChange(Number(e.target.value))} />
                    {{- else if eq .FieldType "time.Time" }}
                    <Popover>
                      <PopoverTrigger asChild>
                        <Button variant="outline" className="w-full justify-start text-left font-normal">
                          <Calendar className="mr-2 h-4 w-4" />
                          {field.value ? format(field.value, 'PPP') : '选择日期'}
                        </Button>
                      </PopoverTrigger>
                      <PopoverContent className="w-auto p-0">
                        <CalendarComponent
                          mode="single"
                          selected={field.value}
                          onSelect={field.onChange}
                        />
                      </PopoverContent>
                    </Popover>
                    {{- else if eq .FieldType "float64" }}
                    <Input type="number" step="0.01" placeholder="请输入{{.FieldDesc}}" {...field} onChange={(e) => field.onChange(Number(e.target.value))} />
                    {{- else if eq .FieldType "enum" }}
                    <Select {...field} onValueChange={field.onChange}>
                      <SelectTrigger>
                        <SelectValue placeholder="请选择{{.FieldDesc}}" />
                      </SelectTrigger>
                      <SelectContent>
                        {[{{ .DataTypeLong }}].map(item => (
                          <SelectItem key={item} value={item}>{item}</SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    {{- else if eq .FieldType "picture" }}
                    <SelectImageComponent fileType="image" {...field} />
                    {{- else if eq .FieldType "pictures" }}
                    <SelectImageComponent multiple fileType="image" {...field} />
                    {{- else if eq .FieldType "video" }}
                    <SelectImageComponent fileType="video" {...field} />
                    {{- else if eq .FieldType "file" }}
                    <SelectFile {...field} />
                    {{- end }}
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            {{- end }}
            {{- end }}
            
            <div className="flex gap-4 pt-4">
              <Button type="submit" disabled={loading}>
                {loading ? '保存中...' : '保存'}
              </Button>
              <Button type="button" variant="outline" onClick={handleReset}>
                <RotateCcw className="mr-2 h-4 w-4" />
                重置
              </Button>
            </div>
          </form>
        </Form>
      </div>
    </div>
  )
}

export default {{.StructName}}Form
{{- else }}
import React from 'react'

const {{.StructName}}Form: React.FC = () => {
  return <div>{{.StructName}} Form</div>
}

export default {{.StructName}}Form
{{- end }}
