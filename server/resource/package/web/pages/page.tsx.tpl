{{- $global := . }}
{{- $templateID := printf "%s_%s" .Package .StructName }}
{{- if not .OnlyTemplate}}
import React, { useState, useEffect, useRef } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { Plus, Trash2, Edit, Search, RotateCcw, Info, HelpCircle, Calendar, Filter, ChevronDown, ChevronUp, RefreshCw } from 'lucide-react'
import { format } from 'date-fns'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { Calendar as CalendarComponent } from '@/components/ui/calendar'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { toast } from 'sonner'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { Checkbox } from '@/components/ui/checkbox'
import { Collapsible, CollapsibleContent } from '@/components/ui/collapsible'
import { CustomPagination } from '@/components/ui/custom-pagination'
{{- if .IsTree }}
import { TreeSelect } from '@/components/ui/tree-select'
{{- end }}
{{- if .HasExcel }}
import ExportExcel from '@/components/common/ExportExcel'
import ImportExcel from '@/components/common/ImportExcel'
import ExportTemplate from '@/components/common/ExportTemplate'
{{- end }}
{{- if or .HasPic .HasFile}}
import { getUrl } from '@/utils/image'
{{- end }}
{{- if .HasPic }}
import SelectImageComponent from '@/components/common/SelectImageComponent'
{{- end }}
{{- if .HasRichText }}
import RichEdit from '@/components/common/RichEdit'
import RichView from '@/components/common/RichView'
{{- end }}
{{- if .HasFile }}
import SelectFile from '@/components/common/SelectFile'
{{- end }}
{{- if .HasArray}}
import ArrayCtrl from '@/components/common/ArrayCtrl'
{{- end }}
{{- if .AutoCreateBtnAuth }}
import { useBtnAuth } from '@/utils/btnAuth'
{{- end }}
import { getDictFunc, formatDate, formatBoolean, filterDict, filterDataSource, returnArrImg, onDownloadFile } from '@/utils/format'
import {
  {{- if .HasDataSource }}
  get{{.StructName}}DataSource,
  {{- end }}
  create{{.StructName}},
  delete{{.StructName}},
  delete{{.StructName}}ByIds,
  update{{.StructName}},
  find{{.StructName}},
  get{{.StructName}}List
} from '@/features/{{.Package}}/api'
import type { {{.StructName}}Response, Update{{.StructName}}Request, {{.StructName}}ListRequest } from '@/features/{{.Package}}/types'

const {{.StructName}}Page: React.FC = () => {
  {{- if .AutoCreateBtnAuth }}
  const btnAuth = useBtnAuth()
  {{- end }}
  
  const [loading, setLoading] = useState(false)
  const [btnLoading, setBtnLoading] = useState(false)
  const [showAllQuery, setShowAllQuery] = useState(false)
  const [tableData, setTableData] = useState<{{.StructName}}Response[]>([])
  const [selectedRows, setSelectedRows] = useState<{{.StructName}}Response[]>([])
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [total, setTotal] = useState(0)
  const [dialogVisible, setDialogVisible] = useState(false)
  const [detailVisible, setDetailVisible] = useState(false)
  const [detailData, setDetailData] = useState<{{.StructName}}Response | null>(null)
  const [type, setType] = useState<'create' | 'update'>('create')
  const [editingRecord, setEditingRecord] = useState<{{.StructName}}Response | null>(null)
  const [searchForm, setSearchForm] = useState<Partial<{{.StructName}}ListRequest>>({})
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<{{.StructName}}Response | null>(null)
  {{- if .NeedSort}}
  const [sortInfo, setSortInfo] = useState<{sort?: string, order?: 'asc' | 'desc'}>({})
  {{- end}}

  {{- range $index, $element := .DictTypes}}
  const [{{ $element }}Options, set{{ $element | FirstUpper }}Options] = useState<Array<{label: string, value: any}>>([])
  {{- end }}

  {{- if .HasDataSource }}
  const [dataSource, setDataSource] = useState<Record<string, Array<{label: string, value: any}>>>({})
  {{- end }}

  {{- if .IsTree }}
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

  // 获取字典数据
  const setOptions = async () => {
    {{- range $index, $element := .DictTypes }}
    const {{ $element }}Data = await getDictFunc('{{$element}}')
    set{{ $element | FirstUpper }}Options({{ $element }}Data)
    {{- end }}
  }

  {{- if .HasDataSource }}
  // 获取数据源
  const getDataSourceFunc = async () => {
    const res = await get{{.StructName}}DataSource()
    setDataSource(res || {})
  }
  {{- end }}

  // 获取表格数据
  const getTableData = async () => {
    setLoading(true)
    try {
      {{- if not .IsTree }}
      const params: {{.StructName}}ListRequest = {
        page,
        pageSize,
        ...searchForm,
        {{- if .NeedSort}}
        ...sortInfo
        {{- end}}
      }
      const res = await get{{.StructName}}List(params)
      {{- else }}
      const res = await get{{.StructName}}List()
      {{- end }}
      {{- if not .IsTree }}
      setTableData(res.list || [])
      setTotal(res.total || 0)
      {{- else }}
      setTableData(res || [])
      {{- end }}
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    getTableData()
    setOptions()
    {{- if .HasDataSource }}
    getDataSourceFunc()
    {{- end }}
  }, [page, pageSize{{- if .NeedSort}}, sortInfo{{- end}}])

  {{- if not .IsTree }}
  // 搜索
  const onSearch = () => {
    setPage(1)
    getTableData()
  }

  // 重置
  const onReset = () => {
    setSearchForm({})
    setPage(1)
    {{- if .NeedSort}}
    setSortInfo({})
    {{- end}}
    getTableData()
  }
  {{- end }}

  // 删除
  const handleDelete = (record: {{.StructName}}Response) => {
    setDeleteTarget(record)
    setDeleteDialogOpen(true)
  }

  const confirmDelete = async () => {
    if (!deleteTarget) return
    await delete{{.StructName}}(deleteTarget.{{.PrimaryField.FieldJson}})
    toast.success('删除成功')
    {{- if not .IsTree }}
    if (tableData.length === 1 && page > 1) {
      setPage(page - 1)
    } else {
      getTableData()
    }
    {{- else }}
    getTableData()
    {{- end }}
    setDeleteDialogOpen(false)
    setDeleteTarget(null)
  }

  // 批量删除
  const handleBatchDelete = () => {
    if (selectedRows.length === 0) {
      toast.error('请选择要删除的数据')
      return
    }
    setDeleteDialogOpen(true)
  }

  const confirmBatchDelete = async () => {
    await delete{{.StructName}}ByIds(selectedRows.map(row => row.{{.PrimaryField.FieldJson}}))
    toast.success('删除成功')
    setSelectedRows([])
    {{- if not .IsTree }}
    if (tableData.length === selectedRows.length && page > 1) {
      setPage(page - 1)
    } else {
      getTableData()
    }
    {{- else }}
    getTableData()
    {{- end }}
    setDeleteDialogOpen(false)
  }

  // 打开弹窗
  const openDialog = async (record?: {{.StructName}}Response) => {
    if (record) {
      setType('update')
      setEditingRecord(record)
      const res = await find{{.StructName}}(record.{{.PrimaryField.FieldJson}})
      form.reset(normalizeFormValues(res))
    } else {
      setType('create')
      setEditingRecord(null)
      form.reset({
        {{- if .IsTree }}
        parentID: record?.{{.PrimaryField.FieldJson}},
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
      })
    }
    setDialogVisible(true)
  }

  // 提交表单
  const handleSubmit = async (values: FormData) => {
    setBtnLoading(true)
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
      setDialogVisible(false)
      getTableData()
    } finally {
      setBtnLoading(false)
    }
  }

  // 查看详情
  const handleView = async (record: {{.StructName}}Response) => {
    const res = await find{{.StructName}}(record.{{.PrimaryField.FieldJson}})
    setDetailData(res)
    setDetailVisible(true)
  }

  {{- if .NeedSort}}
  // 排序
  const handleSort = (field: string) => {
    const sortMap: Record<string, string> = {
      CreatedAt: 'CreatedAt',
      ID: 'ID',
      {{- range .Fields}}
      {{- if and .Table .Sort}}
      {{- if not (eq .ColumnName "")}}
      {{.FieldJson}}: '{{.ColumnName}}',
      {{- end}}
      {{- end}}
      {{- end}}
    }
    let sort = sortMap[field]
    if (!sort) {
      sort = field.replace(/[A-Z]/g, match => `_${match.toLowerCase()}`)
    }
    
    if (sortInfo.sort === sort) {
      setSortInfo({
        sort,
        order: sortInfo.order === 'asc' ? 'desc' : 'asc'
      })
    } else {
      setSortInfo({ sort, order: 'asc' })
    }
  }
  {{- end}}

  // 全选/取消全选
  const handleSelectAll = (checked: boolean) => {
    if (checked) {
      setSelectedRows([...tableData])
    } else {
      setSelectedRows([])
    }
  }

  // 选择单行
  const handleSelectRow = (row: {{.StructName}}Response, checked: boolean) => {
    if (checked) {
      setSelectedRows([...selectedRows, row])
    } else {
      setSelectedRows(selectedRows.filter(r => r.{{.PrimaryField.FieldJson}} !== row.{{.PrimaryField.FieldJson}}))
    }
  }

  const isSelected = (row: {{.StructName}}Response) => {
    return selectedRows.some(r => r.{{.PrimaryField.FieldJson}} === row.{{.PrimaryField.FieldJson}})
  }

  return (
    <div className="space-y-6 px-1 pb-2 sm:px-0">
      <PageHeader
        title="{{.Description}}"
        description="管理{{.Description}}数据，支持搜索筛选、表格浏览和快捷维护"
      >
        <Button variant="outline" onClick={getTableData} disabled={loading}>
          <RefreshCw className="mr-2 h-4 w-4" />
          刷新
        </Button>
        <Button {{ if $global.AutoCreateBtnAuth }}disabled={!btnAuth.add}{{ end }} onClick={() => openDialog()}>
          <Plus className="mr-2 h-4 w-4" />
          新增
        </Button>
        <Button
          {{ if $global.AutoCreateBtnAuth }}disabled={!btnAuth.batchDelete || selectedRows.length === 0}{{ else }}disabled={selectedRows.length === 0}{{ end }}
          variant="destructive"
          onClick={handleBatchDelete}
        >
          <Trash2 className="mr-2 h-4 w-4" />
          删除
        </Button>
        {{- if .HasExcel }}
        <ExportTemplate {{ if $global.AutoCreateBtnAuth }}disabled={!btnAuth.exportTemplate}{{ end }} templateId="{{$templateID}}" />
        <ExportExcel {{ if $global.AutoCreateBtnAuth }}disabled={!btnAuth.exportExcel}{{ end }} templateId="{{$templateID}}" />
        <ImportExcel {{ if $global.AutoCreateBtnAuth }}disabled={!btnAuth.importExcel}{{ end }} templateId="{{$templateID}}" onSuccess={getTableData} />
        {{- end }}
      </PageHeader>
      <Card>
        <CardContent className="space-y-6 p-6">
          <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
            <div className="space-y-1">
              <div className="flex items-center gap-3">
                <h3 className="text-lg font-semibold tracking-tight">{{.Description}}数据列表</h3>
                <Badge variant="secondary">共 {total} 条</Badge>
                {selectedRows.length > 0 ? <Badge variant="outline">已选 {selectedRows.length} 项</Badge> : null}
              </div>
              <p className="text-sm text-muted-foreground">
                支持搜索筛选、批量操作与右侧侧栏新增编辑。
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              {{- if not .IsTree }}
              <Button
                variant="outline"
                onClick={() => setShowAllQuery((prev) => !prev)}
                className="bg-background"
              >
                <Filter className="mr-2 h-4 w-4" />
                搜索筛选
                {showAllQuery ? <ChevronUp className="ml-2 h-4 w-4" /> : <ChevronDown className="ml-2 h-4 w-4" />}
              </Button>
              {{- end }}
            </div>
          </div>

          {{- if not .IsTree }}
          <Collapsible open={showAllQuery} onOpenChange={setShowAllQuery}>
            <CollapsibleContent className="mb-2 space-y-4">
              <div className="rounded-2xl border border-border/70 bg-muted/30 p-4 shadow-sm">
                <div className="flex flex-wrap items-end gap-4">
                  {{- if .GvaModel }}
                  <div className="min-w-[240px] flex-1 space-y-2">
                    <Label className="flex items-center gap-1">
                      创建日期
                      <TooltipProvider>
                        <Tooltip>
                          <TooltipTrigger>
                            <HelpCircle className="h-4 w-4" />
                          </TooltipTrigger>
                          <TooltipContent>
                            <p>搜索范围是开始日期（包含）至结束日期（不包含）</p>
                          </TooltipContent>
                        </Tooltip>
                      </TooltipProvider>
                    </Label>
                    <div className="flex gap-2">
                      <Popover>
                        <PopoverTrigger asChild>
                          <Button variant="outline" className="justify-start text-left font-normal">
                            <Calendar className="mr-2 h-4 w-4" />
                            {searchForm.StartCreatedAt ? format(new Date(searchForm.StartCreatedAt), 'PPP') : '开始日期'}
                          </Button>
                        </PopoverTrigger>
                        <PopoverContent className="w-auto p-0">
                          <CalendarComponent
                            mode="single"
                            selected={searchForm.StartCreatedAt ? new Date(searchForm.StartCreatedAt) : undefined}
                            onSelect={(date) => setSearchForm({...searchForm, StartCreatedAt: date ? date.toISOString() : undefined})}
                          />
                        </PopoverContent>
                      </Popover>
                      <Popover>
                        <PopoverTrigger asChild>
                          <Button variant="outline" className="justify-start text-left font-normal">
                            <Calendar className="mr-2 h-4 w-4" />
                            {searchForm.EndCreatedAt ? format(new Date(searchForm.EndCreatedAt), 'PPP') : '结束日期'}
                          </Button>
                        </PopoverTrigger>
                        <PopoverContent className="w-auto p-0">
                          <CalendarComponent
                            mode="single"
                            selected={searchForm.EndCreatedAt ? new Date(searchForm.EndCreatedAt) : undefined}
                            onSelect={(date) => setSearchForm({...searchForm, EndCreatedAt: date ? date.toISOString() : undefined})}
                          />
                        </PopoverContent>
                      </Popover>
                    </div>
                  </div>
                  {{- end }}
                  {{- range .Fields}}
                  {{- if .FieldSearchType }}
                  <div className="min-w-[220px] flex-1 space-y-2">
                    <Label>{{.FieldDesc}}</Label>
                    {{- if .DictType}}
                    <Select value={searchForm.{{.FieldJson}} || 'all'} onValueChange={(value) => setSearchForm({...searchForm, {{.FieldJson}}: value === 'all' ? undefined : value})}>
                      <SelectTrigger>
                        <SelectValue placeholder="请选择" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="all">全部</SelectItem>
                        {{"{{" }}{{ .DictType }}Options.map(item => (
                          <SelectItem key={item.value} value={item.value}>{item.label}</SelectItem>
                        )){{ "}}" }}
                      </SelectContent>
                    </Select>
                    {{- else if eq .FieldType "bool"}}
                    <Select
                      value={searchForm.{{.FieldJson}} === undefined ? 'all' : searchForm.{{.FieldJson}} ? 'true' : 'false'}
                      onValueChange={(value) =>
                        setSearchForm({
                          ...searchForm,
                          {{.FieldJson}}: value === 'all' ? undefined : value === 'true',
                        })
                      }
                    >
                      <SelectTrigger>
                        <SelectValue placeholder="请选择" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="all">全部</SelectItem>
                        <SelectItem value="true">是</SelectItem>
                        <SelectItem value="false">否</SelectItem>
                      </SelectContent>
                    </Select>
                    {{- else if eq .FieldType "time.Time"}}
                    <div className="flex gap-2">
                      <Popover>
                        <PopoverTrigger asChild>
                          <Button variant="outline" className="justify-start text-left font-normal">
                            <Calendar className="mr-2 h-4 w-4" />
                            {searchForm.Start{{.FieldName}} ? format(new Date(searchForm.Start{{.FieldName}}), 'PPP') : '开始日期'}
                          </Button>
                        </PopoverTrigger>
                        <PopoverContent className="w-auto p-0">
                          <CalendarComponent
                            mode="single"
                            selected={searchForm.Start{{.FieldName}} ? new Date(searchForm.Start{{.FieldName}}) : undefined}
                            onSelect={(date) => setSearchForm({...searchForm, Start{{.FieldName}}: date ? date.toISOString() : undefined})}
                          />
                        </PopoverContent>
                      </Popover>
                      <Popover>
                        <PopoverTrigger asChild>
                          <Button variant="outline" className="justify-start text-left font-normal">
                            <Calendar className="mr-2 h-4 w-4" />
                            {searchForm.End{{.FieldName}} ? format(new Date(searchForm.End{{.FieldName}}), 'PPP') : '结束日期'}
                          </Button>
                        </PopoverTrigger>
                        <PopoverContent className="w-auto p-0">
                          <CalendarComponent
                            mode="single"
                            selected={searchForm.End{{.FieldName}} ? new Date(searchForm.End{{.FieldName}}) : undefined}
                            onSelect={(date) => setSearchForm({...searchForm, End{{.FieldName}}: date ? date.toISOString() : undefined})}
                          />
                        </PopoverContent>
                      </Popover>
                    </div>
                    {{- else if eq .FieldType "int"}}
                    <Input
                      type="number"
                      placeholder="请输入{{.FieldDesc}}"
                      value={searchForm.{{.FieldJson}} || ''}
                      onChange={(e) => setSearchForm({...searchForm, {{.FieldJson}}: e.target.value ? Number(e.target.value) : undefined})}
                    />
                    {{- else if eq .FieldType "float64"}}
                    <Input
                      type="number"
                      step="0.01"
                      placeholder="请输入{{.FieldDesc}}"
                      value={searchForm.{{.FieldJson}} || ''}
                      onChange={(e) => setSearchForm({...searchForm, {{.FieldJson}}: e.target.value ? Number(e.target.value) : undefined})}
                    />
                    {{- else}}
                    <Input
                      placeholder="请输入{{.FieldDesc}}"
                      value={searchForm.{{.FieldJson}} || ''}
                      onChange={(e) => setSearchForm({...searchForm, {{.FieldJson}}: e.target.value || undefined})}
                    />
                    {{- end}}
                  </div>
                  {{- end}}
                  {{- end }}
                  <div className="flex shrink-0 gap-2">
                    <Button onClick={onSearch} className="min-w-[96px]">
                      <Search className="mr-2 h-4 w-4" />
                      查询
                    </Button>
                    <Button variant="outline" onClick={onReset} className="min-w-[96px] bg-background">
                      <RotateCcw className="mr-2 h-4 w-4" />
                      重置
                    </Button>
                  </div>
                </div>
              </div>
            </CollapsibleContent>
          </Collapsible>
          {{- end }}

          <div className="overflow-hidden rounded-2xl border border-border/70 bg-background shadow-sm">
            <div className="overflow-x-auto">
              <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-[50px]">
                  <Checkbox 
                    checked={selectedRows.length === tableData.length && tableData.length > 0}
                    onCheckedChange={handleSelectAll}
                  />
                </TableHead>
                {{- if .GvaModel }}
                <TableHead {{- if .NeedSort}} className="cursor-pointer" onClick={() => handleSort('CreatedAt')}{{- end }}>
                  日期
                  {{- if .NeedSort}}
                  {sortInfo.sort === 'CreatedAt' && (sortInfo.order === 'asc' ? ' ↑' : ' ↓')}
                  {{- end}}
                </TableHead>
                {{- end }}
                {{- range .Fields}}
                {{- if .Table}}
                <TableHead {{- if and .Sort (not (eq .ColumnName ""))}} className="cursor-pointer" onClick={() => handleSort('{{.FieldJson}}')}{{- end }}>
                  {{.FieldDesc}}
                  {{- if and .Sort (not (eq .ColumnName ""))}}
                  {sortInfo.sort === '{{.ColumnName}}' && (sortInfo.order === 'asc' ? ' ↑' : ' ↓')}
                  {{- end}}
                </TableHead>
                {{- end }}
                {{- end }}
                <TableHead>操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={100} className="text-center py-10">
                    加载中...
                  </TableCell>
                </TableRow>
              ) : tableData.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={100} className="text-center py-10">
                    暂无数据
                  </TableCell>
                </TableRow>
              ) : (
                tableData.map((row) => (
                  <TableRow key={row.{{.PrimaryField.FieldJson}}}>
                    <TableCell>
                      <Checkbox 
                        checked={isSelected(row)}
                        onCheckedChange={(checked) => handleSelectRow(row, !!checked)}
                      />
                    </TableCell>
                    {{- if .GvaModel }}
                    <TableCell>{formatDate(row.CreatedAt)}</TableCell>
                    {{- end }}
                    {{- range .Fields}}
                    {{- if .Table}}
                    <TableCell>
                      {{- if .DictType}}
                      {filterDict(row.{{.FieldJson}}, {{.DictType}}Options)}
                      {{- else if .CheckDataSource}}
                      {filterDataSource(row.{{.FieldJson}}, dataSource['{{.FieldJson}}'])}
                      {{- else if eq .FieldType "bool"}}
                      {formatBoolean(row.{{.FieldJson}})}
                      {{- else if eq .FieldType "time.Time"}}
                      {formatDate(row.{{.FieldJson}})}
                      {{- else if eq .FieldType "picture"}}
                      <img src={getUrl(row.{{.FieldJson}})} className="w-20 h-20 object-cover" />
                      {{- else if eq .FieldType "pictures"}}
                      {returnArrImg(row.{{.FieldJson}})}
                      {{- else if eq .FieldType "file"}}
                      <Button variant="link" onClick={() => onDownloadFile(row.{{.FieldJson}})}>下载文件</Button>
                      {{- else if eq .FieldType "richtext"}}
                      <RichView content={row.{{.FieldJson}}} />
                      {{- else if eq .FieldType "json"}}
                      <pre className="text-xs">{JSON.stringify(row.{{.FieldJson}}, null, 2)}</pre>
                      {{- else}}
                      {row.{{.FieldJson}}}
                      {{- end}}
                    </TableCell>
                    {{- end }}
                    {{- end }}
                    <TableCell>
                      <div className="flex gap-2">
                        {{- if .IsTree }}
                        <Button {{ if $global.AutoCreateBtnAuth }}disabled={!btnAuth.add}{{ end }} variant="ghost" size="sm" onClick={() => openDialog(row)}>
                          <Plus className="h-4 w-4" />
                          新增子节点
                        </Button>
                        {{- end }}
                        <Button {{ if $global.AutoCreateBtnAuth }}disabled={!btnAuth.info}{{ end }} variant="ghost" size="sm" onClick={() => handleView(row)}>
                          <Info className="h-4 w-4" />
                          查看
                        </Button>
                        <Button {{ if $global.AutoCreateBtnAuth }}disabled={!btnAuth.edit}{{ end }} variant="ghost" size="sm" onClick={() => openDialog(row)}>
                          <Edit className="h-4 w-4" />
                          编辑
                        </Button>
                        <Button 
                          {{ if .IsTree }}disabled={row.children?.length > 0 {{ if $global.AutoCreateBtnAuth }}|| !btnAuth.delete{{ end }}}{{ else if $global.AutoCreateBtnAuth }}disabled={!btnAuth.delete}{{ end }} 
                          variant="ghost" 
                          size="sm"
                          onClick={() => handleDelete(row)}
                        >
                          <Trash2 className="h-4 w-4" />
                          删除
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
              </Table>
            </div>
          </div>

        {{- if not .IsTree }}
          <div className="rounded-2xl border border-border/70 bg-muted/20 px-4 py-3">
            <CustomPagination
              current={page}
              pageSize={pageSize}
              total={total}
              onChange={(nextPage, nextPageSize) => {
                setPage(nextPage)
                setPageSize(nextPageSize)
              }}
            />
          </div>
        {{- end }}
        </CardContent>
      </Card>

      <Sheet open={dialogVisible} onOpenChange={setDialogVisible}>
        <SheetContent className="w-full overflow-y-auto sm:max-w-2xl">
          <SheetHeader>
            <SheetTitle>{type === 'create' ? '新增' : '编辑'}{{.Description}}</SheetTitle>
            <SheetDescription>在右侧完成{{.Description}}的新增与编辑。</SheetDescription>
          </SheetHeader>
          <div className="mt-6 px-1 sm:px-2">
          <Form {...form}>
            <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-5 pb-6">
              {{- if .IsTree }}
              <FormField
                control={form.control}
                name="parentID"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>父节点</FormLabel>
                    <FormControl>
                      <TreeSelect
                        data={[rootNode, ...tableData]}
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
              {{- if .Form}}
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
                          {{"{{" }}{{ .DictType }}Options.map(item => (
                            <SelectItem key={item.value} value={item.value}>{item.label}</SelectItem>
                          )){{ "}}" }}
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
                          {[{{.DataTypeLong}}].map(item => (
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
              <div className="flex justify-end gap-2 border-t pt-4">
                <Button type="button" variant="outline" onClick={() => setDialogVisible(false)}>
                  取消
                </Button>
                <Button type="submit" disabled={btnLoading}>
                  {btnLoading ? '提交中...' : '确定'}
                </Button>
              </div>
            </form>
          </Form>
          </div>
        </SheetContent>
      </Sheet>

      <Sheet open={detailVisible} onOpenChange={setDetailVisible}>
        <SheetContent className="w-[600px] sm:w-[800px] overflow-y-auto">
          <SheetHeader>
            <SheetTitle>查看详情</SheetTitle>
          </SheetHeader>
          <div className="mt-6 space-y-4">
            {{- if .IsTree }}
            <div className="grid grid-cols-4 gap-4">
              <div className="font-medium">父节点</div>
              <div className="col-span-3">
                <TreeSelect
                  value={detailData?.parentID}
                  data={[rootNode, ...tableData]}
                  disabled
                  fieldNames={defaultProps}
                  placeholder="根节点"
                />
              </div>
            </div>
            {{- end }}
            {{- range .Fields}}
            {{- if .Desc }}
            <div className="grid grid-cols-4 gap-4">
              <div className="font-medium">{{.FieldDesc}}</div>
              <div className="col-span-3">
                {{- if .DictType}}
                {filterDict(detailData?.{{.FieldJson}}, {{.DictType}}Options)}
                {{- else if .CheckDataSource}}
                {filterDataSource(detailData?.{{.FieldJson}}, dataSource['{{.FieldJson}}'])}
                {{- else if eq .FieldType "bool"}}
                {formatBoolean(detailData?.{{.FieldJson}})}
                {{- else if eq .FieldType "time.Time"}}
                {formatDate(detailData?.{{.FieldJson}})}
                {{- else if eq .FieldType "picture"}}
                <img src={getUrl(detailData?.{{.FieldJson}})} className="w-20 h-20 object-cover" />
                {{- else if eq .FieldType "pictures"}}
                {returnArrImg(detailData?.{{.FieldJson}})}
                {{- else if eq .FieldType "file"}}
                <Button variant="link" onClick={() => onDownloadFile(detailData?.{{.FieldJson}})}>下载文件</Button>
                {{- else if eq .FieldType "richtext"}}
                <RichView content={detailData?.{{.FieldJson}}} />
                {{- else if eq .FieldType "json"}}
                <pre className="text-sm bg-gray-100 p-2 rounded">{JSON.stringify(detailData?.{{.FieldJson}}, null, 2)}</pre>
                {{- else if eq .FieldType "array"}}
                {detailData?.{{.FieldJson}}?.join(', ')}
                {{- else}}
                {detailData?.{{.FieldJson}}}
                {{- end}}
              </div>
            </div>
            {{- end }}
            {{- end }}
          </div>
        </SheetContent>
      </Sheet>

      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认删除</DialogTitle>
            <DialogDescription>
              {deleteTarget ? '确定要删除这条数据吗？' : '确定要删除选中的数据吗？'}此操作不可逆。
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteDialogOpen(false)}>
              取消
            </Button>
            <Button variant="destructive" onClick={deleteTarget ? confirmDelete : confirmBatchDelete}>
              确定删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

export default {{.StructName}}Page
{{- else}}
import React from 'react'

const {{.StructName}}Page: React.FC = () => {
  return <div>{{.StructName}} Page</div>
}

export default {{.StructName}}Page
{{- end }}
