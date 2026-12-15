import React, { useState, useEffect, useRef } from 'react'
import { useParams, useNavigate, useSearchParams } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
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
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import {
  MoreVertical,
  Edit,
  Trash2,
  Plus,
  Download,
  Upload,
  RefreshCw,
  FolderPlus,
  ChevronDown,
  Sparkles,
  Copy,
  Eye,
  HelpCircle,
} from 'lucide-react'
import {
  FieldDialog,
  ModernPreviewCodeDialog,
  type ModernPreviewCodeDialogRef,
} from '../components'
import type {
  AutoCodeForm,
  Field,
  DBForm,
  DBInfo,
  TableInfo,
  ColumnInfo,
  TypeOption,
} from '../types/autoCode'
import {
  createTemp,
  getDB,
  getTable,
  getColumn,
  preview,
  getMeta,
  llmAuto,
  eye,
} from '../api/autoCode'
import { getPackageList } from '../api'
import { toUpperCase, toLowerCase, toHump, toSQLLine } from '../utils/stringUtils'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'

// 表单验证模式
const formSchema = z.object({
  structName: z.string().min(1, '请输入结构体名称'),
  abbreviation: z.string().min(1, '请输入结构体简称'),
  description: z.string().min(1, '请输入结构体描述'),
  packageName: z.string().min(1, '文件名称：sysXxxxXxxx'),
  package: z.string().min(1, '请选择package'),
  tableName: z.string().optional(),
  businessDB: z.string().optional(),
  autoCreateApiToSql: z.boolean().optional(),
  autoCreateMenuToSql: z.boolean().optional(),
  autoCreateBtnAuth: z.boolean().optional(),
  autoMigrate: z.boolean().optional(),
  gvaModel: z.boolean().optional(),
  autoCreateResource: z.boolean().optional(),
  onlyTemplate: z.boolean().optional(),
  isTree: z.boolean().optional(),
  treeJson: z.string().optional(),
  generateWeb: z.boolean().optional(),
  generateServer: z.boolean().optional(),
})

// 生成唯一数字
const getOnlyNumber = () => {
  let randomNumber = ''
  while (randomNumber.length < 16) {
    randomNumber += Math.random().toString(16).substring(2)
  }
  return randomNumber.substring(0, 16)
}

// 常量定义
const gormModelList = ['id', 'created_at', 'updated_at', 'deleted_at']
const dataModelList = ['created_by', 'updated_by', 'deleted_by']

// 字段类型选项
const typeOptions: TypeOption[] = [
  { label: '字符串', value: 'string' },
  { label: '富文本', value: 'richtext' },
  { label: '整型', value: 'int' },
  { label: '布尔值', value: 'bool' },
  { label: '浮点型', value: 'float64' },
  { label: '时间', value: 'time.Time' },
  { label: '枚举', value: 'enum' },
  { label: '单图片（字符串）', value: 'picture' },
  { label: '多图片（json字符串）', value: 'pictures' },
  { label: '视频（字符串）', value: 'video' },
  { label: '文件（json字符串）', value: 'file' },
  { label: 'JSON', value: 'json' },
  { label: '数组', value: 'array' },
]

// 搜索类型选项
const typeSearchOptions: TypeOption[] = [
  { label: '=', value: '=' },
  { label: '<>', value: '<>' },
  { label: '>', value: '>' },
  { label: '<', value: '<' },
  { label: 'LIKE', value: 'LIKE' },
  { label: 'BETWEEN', value: 'BETWEEN' },
  { label: 'NOT BETWEEN', value: 'NOT BETWEEN' },
]

// 索引类型选项
const typeIndexOptions: TypeOption[] = [
  { label: 'index', value: 'index' },
  { label: 'uniqueIndex', value: 'uniqueIndex' },
]

export const CodeGeneratePage: React.FC = () => {
  const { id } = useParams()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  // 状态管理
  const [isAdd, setIsAdd] = useState(false)
  const [prompt, setPrompt] = useState('')
  const [dbList, setDbList] = useState<DBInfo[]>([])
  const [tableOptions, setTableOptions] = useState<TableInfo[]>([])
  const [dbOptions, setDbOptions] = useState<{ database: string }[]>([])
  const [pkgs, setPkgs] = useState<any[]>([])
  const [fields, setFields] = useState<Field[]>([])
  const [dialogOpen, setDialogOpen] = useState(false)
  const [previewOpen, setPreviewOpen] = useState(false)
  const [currentField, setCurrentField] = useState<Field | undefined>()
  const [previewCode, setPreviewCode] = useState<Record<string, string>>({})
  const [expertMode, setExpertMode] = useState(false)
  const previewRef = useRef<ModernPreviewCodeDialogRef>(null)

  // 数据库表单
  const dbForm = useForm<DBForm>({
    defaultValues: {
      businessDB: 'gva',
      dbName: '',
      tableName: '',
    },
  })

  // 主表单
  const form = useForm<AutoCodeForm>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      structName: '',
      tableName: '',
      packageName: '',
      package: '',
      abbreviation: '',
      description: '',
      businessDB: 'gva',
      autoCreateApiToSql: true,
      autoCreateMenuToSql: true,
      autoCreateBtnAuth: false,
      autoMigrate: true,
      gvaModel: true,
      autoCreateResource: false,
      onlyTemplate: false,
      isTree: false,
      treeJson: '',
      generateWeb: true,
      generateServer: true,
      fields: [],
    },
  })

  // 监听字段变化
  useEffect(() => {
    form.setValue('fields', fields)
  }, [fields])

  // 监听生成选项变化
  useEffect(() => {
    const subscription = form.watch((value, { name }) => {
      if (name === 'generateServer' && !value.generateServer) {
        form.setValue('autoCreateApiToSql', false)
        form.setValue('autoMigrate', false)
      }
      if (name === 'generateWeb' && !value.generateWeb) {
        form.setValue('autoCreateMenuToSql', false)
        form.setValue('autoCreateBtnAuth', false)
      }
    })
    return () => subscription.unsubscribe()
  }, [form])

  // 初始化
  useEffect(() => {
    const initializeData = async () => {
      // 获取isAdd参数
      const isAddParam = searchParams.get('isAdd')
      if (isAddParam === '1') {
        setIsAdd(true)
      }

      await loadDBList()
      await handleDBChange() // 获取默认的数据库选项
      await loadPackages()
      loadCatchData()

      // 如果有ID参数，加载对应的数据
      if (id) {
        loadAutoCodeData(Number(id))
      } else {
        // 新建模式，不需要加载数据
      }
    }

    initializeData()
  }, [id, navigate, searchParams])

  // 加载缓存数据
  const loadCatchData = () => {
    const data = window.sessionStorage.getItem('autoCode')
    if (data && !id) {
      const formData = JSON.parse(data)

      // 转换空字符串为占位符值
      const processedData = {
        ...formData,
        businessDB: formData.businessDB || 'gva',
      }

      const processedFields = (formData.fields || []).map((field: Field) => ({
        ...field,
        fieldType: field.fieldType || 'string',
        fieldIndexType: field.fieldIndexType || 'none',
        fieldSearchType: field.fieldSearchType || 'none',
        dictType: field.dictType || 'none',
        dataSource: {
          ...field.dataSource,
          dbName: field.dataSource?.dbName || 'gva',
        },
      }))

      form.reset(processedData)
      setFields(processedFields)
    }
  }

  // 保存缓存数据
  const catchData = () => {
    const formData = form.getValues()

    // 转换占位符值为空字符串
    const cacheData = {
      ...formData,
      businessDB: formData.businessDB === 'gva' ? '' : formData.businessDB,
      fields: fields.map((field) => ({
        ...field,
        fieldIndexType: field.fieldIndexType === 'none' ? '' : field.fieldIndexType,
        fieldSearchType: field.fieldSearchType === 'none' ? '' : field.fieldSearchType,
        dictType: field.dictType === 'none' ? '' : field.dictType,
        dataSource: {
          ...field.dataSource,
          dbName: field.dataSource.dbName === 'gva' ? '' : field.dataSource.dbName,
        },
      })),
    }

    window.sessionStorage.setItem('autoCode', JSON.stringify(cacheData))
    toast.success('暂存成功')
  }

  // 清除缓存
  const clearCatch = () => {
    window.sessionStorage.removeItem('autoCode')
    form.reset()
    setFields([])
    toast.success('清除成功')
  }

  // 加载数据库列表
  const loadDBList = async () => {
    try {
      // 初始化时不传businessDB参数，获取默认的数据库列表
      const res = await getDB()
      if (res) {
        setDbList(res.dbList || [])
        setDbOptions(res.dbs || [])
      }
    } catch (error) {
      console.error('加载数据库列表失败:', error)
    }
  }

  // 加载包列表
  const loadPackages = async () => {
    try {
      const packages = await getPackageList()
      setPkgs(packages)
    } catch (error) {
      console.error('加载包列表失败:', error)
    }
  }

  // 加载自动代码数据
  const loadAutoCodeData = async (autoId: number) => {
    try {
      const res = await getMeta({ id: autoId })
      if (res) {
        const add = window.location.search.includes('isAdd')
        setIsAdd(add)
        const data = JSON.parse(res.meta)

        // 转换空字符串为占位符值
        const processedData = {
          ...data,
          businessDB: data.businessDB || 'gva',
        }

        const processedFields = (data.fields || []).map((field: Field) => ({
          ...field,
          fieldType: field.fieldType || 'string',
          fieldIndexType: field.fieldIndexType || 'none',
          fieldSearchType: field.fieldSearchType || 'none',
          dictType: field.dictType || 'none',
          dataSource: {
            ...field.dataSource,
            dbName: field.dataSource?.dbName || 'gva',
          },
        }))

        form.reset(processedData)
        setFields(processedFields)

        if (add) {
          processedFields.forEach((field: Field) => {
            field.disabled = true
          })
        }
      }
    } catch (error) {
      console.error('加载自动代码数据失败:', error)
    }
  }

  // 处理数据库变化
  const handleDBChange = async () => {
    try {
      const values = dbForm.getValues()
      // 重置数据库名和表名
      dbForm.setValue('dbName', '')
      dbForm.setValue('tableName', '')

      // 将"gva"转换为空字符串以保持与后端API的兼容性
      const businessDB = values.businessDB === 'gva' ? '' : values.businessDB
      const res = await getDB({ businessDB })
      if (res) {
        setDbOptions(res.dbs || [])
        setDbList(res.dbList || [])
      }
    } catch (error) {
      console.error('获取数据库失败:', error)
    }
  }

  // 处理数据库名称变化
  const handleDbNameChange = async () => {
    try {
      const values = dbForm.getValues()
      // 将"gva"转换为空字符串以保持与后端API的兼容性
      const businessDB = values.businessDB === 'gva' ? '' : values.businessDB
      const res = await getTable({
        businessDB,
        dbName: values.dbName,
      })
      if (res) {
        setTableOptions(res.tables || [])
      }
      dbForm.setValue('tableName', '')
    } catch (error) {
      console.error('获取表列表失败:', error)
    }
  }

  // 获取列信息
  const handleGetColumns = async () => {
    try {
      const values = dbForm.getValues()
      // 将"gva"转换为空字符串以保持与后端API的兼容性
      const businessDB = values.businessDB === 'gva' ? '' : values.businessDB
      const res = await getColumn({
        ...values,
        businessDB,
      })
      if (res) {
        let dbtype = ''
        if (values.businessDB && values.businessDB !== 'gva') {
          const db = dbList.find((item) => item.aliasName === values.businessDB)
          dbtype = db?.dbtype || ''
        }

        form.setValue('gvaModel', false)
        const tbHump = toHump(values.tableName)
        form.setValue('structName', toUpperCase(tbHump))
        form.setValue('tableName', values.tableName)
        form.setValue('packageName', toLowerCase(tbHump))
        form.setValue('abbreviation', toLowerCase(tbHump))
        form.setValue('description', tbHump + '表')
        form.setValue('autoCreateApiToSql', true)
        form.setValue('generateServer', true)
        form.setValue('generateWeb', true)

        const newFields: Field[] = []
        res.columns?.forEach((col: ColumnInfo) => {
          if (needAppend(col)) {
            const fbHump = toHump(col.columnName)
            newFields.push({
              onlyNumber: getOnlyNumber(),
              fieldName: toUpperCase(fbHump),
              fieldDesc: col.columnComment || fbHump + '字段',
              fieldType: getFieldType(col.dataType),
              dataType: col.dataType,
              fieldJson: fbHump,
              primaryKey: col.primaryKey,
              dataTypeLong: col.dataTypeLong?.split(',')[0] || '',
              columnName: dbtype === 'oracle' ? col.columnName.toUpperCase() : col.columnName,
              comment: col.columnComment || '',
              require: false,
              errorText: '',
              clearable: true,
              fieldSearchType: 'none',
              fieldIndexType: 'none',
              dictType: 'none',
              form: true,
              table: true,
              excel: false,
              desc: true,
              sort: false,
              defaultValue: '',
              fieldSearchHide: false,
              dataSource: {
                dbName: 'gva',
                association: 1,
                table: '',
                label: '',
                value: '',
                hasDeletedAt: false,
              },
            })
          }
        })
        setFields(newFields)
      }
    } catch (error) {
      console.error('获取列信息失败:', error)
    }
  }

  // 判断是否需要添加字段
  const needAppend = (col: ColumnInfo): boolean => {
    let isAppend = true
    if (form.getValues('gvaModel') && gormModelList.some((gormfd) => gormfd === col.columnName)) {
      isAppend = false
    }
    if (
      form.getValues('autoCreateResource') &&
      dataModelList.some((datafd) => datafd === col.columnName)
    ) {
      isAppend = false
    }
    return isAppend
  }

  // 获取字段类型映射
  const getFieldType = (dataType: string): string => {
    const typeMap: Record<string, string> = {
      varchar: 'string',
      text: 'string',
      int: 'int',
      bigint: 'int',
      tinyint: 'bool',
      decimal: 'float64',
      float: 'float64',
      double: 'float64',
      datetime: 'time.Time',
      timestamp: 'time.Time',
      date: 'time.Time',
      json: 'json',
    }
    return typeMap[dataType.toLowerCase()] || 'string'
  }

  // 处理AI生成
  const handleAIGenerate = async (useStructName = false) => {
    if (useStructName && !form.getValues('structName')) {
      toast.error('请输入结构体名称')
      return
    }
    if (!useStructName && !prompt) {
      toast.error('请输入描述')
      return
    }

    if (fields.length > 0) {
      const confirmed = await confirm({
        title: '确认清空数据',
        description: 'AI生成会清空当前数据，是否继续？',
        variant: 'destructive',
        confirmText: '确认清空',
        cancelText: '取消',
      })

      if (!confirmed) {
        return
      }
    }

    try {
      const res = await llmAuto({
        prompt: useStructName ? '结构体名称为' + form.getValues('structName') : prompt,
      })
      if (res) {
        const json = JSON.parse(res)

        // 转换空字符串为占位符值
        const processedData = {
          ...form.getValues(),
          ...json,
          businessDB: json.businessDB || 'gva',
          generateServer: true,
          generateWeb: true,
        }

        const processedFields = (json.fields || []).map((item: Field) => ({
          ...item,
          fieldName: toUpperCase(item.fieldName),
          fieldType: item.fieldType || 'string',
          fieldIndexType: item.fieldIndexType || 'none',
          fieldSearchType: item.fieldSearchType || 'none',
          dictType: item.dictType || 'none',
          dataSource: {
            ...item.dataSource,
            dbName: item.dataSource?.dbName || 'gva',
          },
        }))

        form.reset(processedData)
        setFields(processedFields)
      }
    } catch (error) {
      console.error('AI生成失败:', error)
      toast.error('AI生成失败')
    }
  }

  // 添加/编辑字段
  const handleFieldEdit = (field?: Field) => {
    setCurrentField(field)
    setDialogOpen(true)
  }

  // 确认字段编辑
  const handleFieldConfirm = (field: Field) => {
    if (currentField) {
      // 编辑
      setFields(fields.map((f) => (f.onlyNumber === currentField.onlyNumber ? field : f)))
    } else {
      // 新增
      setFields([...fields, field])
    }
    setDialogOpen(false)
  }

  // 删除字段
  const handleFieldDelete = async (index: number) => {
    const confirmed = await confirm({
      title: '确认删除字段',
      description: '确定要删除这个字段吗？',
      variant: 'destructive',
      confirmText: '确认删除',
      cancelText: '取消',
    })

    if (confirmed) {
      setFields(fields.filter((_, i) => i !== index))
    }
  }

  // 导出JSON
  const exportJson = () => {
    const formData = form.getValues()

    // 转换占位符值为空字符串
    const exportData = {
      ...formData,
      businessDB: formData.businessDB === 'gva' ? '' : formData.businessDB,
      fields: fields.map((field) => ({
        ...field,
        fieldIndexType: field.fieldIndexType === 'none' ? '' : field.fieldIndexType,
        fieldSearchType: field.fieldSearchType === 'none' ? '' : field.fieldSearchType,
        dictType: field.dictType === 'none' ? '' : field.dictType,
        dataSource: {
          ...field.dataSource,
          dbName: field.dataSource.dbName === 'gva' ? '' : field.dataSource.dbName,
        },
      })),
    }

    const dataStr = JSON.stringify(exportData, null, 2)
    const blob = new Blob([dataStr], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'form_data.json'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  // 导入JSON
  const importJson = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    if (!file) return

    const reader = new FileReader()
    reader.onload = (e) => {
      try {
        const data = JSON.parse(e.target?.result as string)

        // 转换空字符串为占位符值
        const processedData = {
          ...data,
          businessDB: data.businessDB || 'gva',
          generateServer: true,
          generateWeb: true,
        }

        const processedFields = (data.fields || []).map((field: Field) => ({
          ...field,
          fieldType: field.fieldType || 'string',
          fieldIndexType: field.fieldIndexType || 'none',
          fieldSearchType: field.fieldSearchType || 'none',
          dictType: field.dictType || 'none',
          dataSource: {
            ...field.dataSource,
            dbName: field.dataSource?.dbName || 'gva',
          },
        }))

        form.reset(processedData)
        setFields(processedFields)
        toast.success('JSON 文件导入成功')
      } catch (_) {
        toast.error('无效的 JSON 文件')
      }
    }
    reader.readAsText(file)
  }

  // 生成代码
  const handleGenerate = async (isPreview: boolean) => {
    const valid = await form.trigger()
    if (!valid) return

    const values = form.getValues()

    if (values.isTree && !values.treeJson) {
      toast.error('请填写树型结构的前端展示json属性')
      return
    }

    if (!values.generateWeb && !values.generateServer) {
      toast.error('请至少选择一个生成项')
      return
    }

    if (!values.onlyTemplate) {
      if (fields.length <= 0) {
        toast.error('请填写至少一个field')
        return
      }

      if (!values.gvaModel && fields.every((item) => !item.primaryKey)) {
        toast.error('您至少需要创建一个主键才能保证自动化代码的可行性')
        return
      }

      if (fields.some((item) => item.fieldName === values.structName)) {
        toast.error('存在与结构体同名的字段')
        return
      }

      if (fields.some((item) => item.fieldJson === values.package)) {
        toast.error('存在与模板同名的的字段JSON')
        return
      }

      if (fields.some((item) => !item.fieldType)) {
        toast.error('请填写所有字段类型后进行提交')
        return
      }

      if (values.package === values.abbreviation) {
        toast.error('package和结构体简称不可同名')
        return
      }
    }

    // 处理数据
    const submitData = {
      ...values,
      structName: toUpperCase(values.structName),
      tableName: values.tableName || toSQLLine(toLowerCase(values.structName)),
      humpPackageName: toSQLLine(values.packageName),
      businessDB: values.businessDB === 'gva' ? '' : values.businessDB,
      fields: fields.map((field) => ({
        ...field,
        fieldName: toUpperCase(field.fieldName),
        fieldIndexType: field.fieldIndexType === 'none' ? '' : field.fieldIndexType,
        fieldSearchType: field.fieldSearchType === 'none' ? '' : field.fieldSearchType,
        dictType: field.dictType === 'none' ? '' : field.dictType,
        dataTypeLong:
          field.fieldType === 'enum' ? formatEnumValue(field.dataTypeLong) : field.dataTypeLong,
        dataSource: {
          ...field.dataSource,
          dbName: field.dataSource.dbName === 'gva' ? '' : field.dataSource.dbName,
        },
      })),
    }

    try {
      if (isPreview) {
        const res = await preview({
          ...submitData,
          isAdd: !!isAdd,
          fields: submitData.fields.filter((item) => !item.disabled),
        })
        if (res) {
          setPreviewCode(res.autoCode)
          setPreviewOpen(true)
        }
      } else {
        await createTemp(submitData)
        toast.success('自动化代码创建成功，自动移动成功')
        clearCatch()
      }
    } catch (error) {
      console.error('生成失败:', error)
      toast.error('生成失败')
    }
  }

  // 格式化枚举值
  const formatEnumValue = (value: string): string => {
    if (!value) return value
    value = value.replace(/[\[\]{}()]/g, '')
    const arr = value.split(',')
    return arr
      .map((ele) => {
        if (ele.indexOf("'") === -1) {
          return `'${ele}'`
        }
        return ele
      })
      .join(',')
  }

  return (
    <div className="space-y-4">
      {/* 从数据库创建 */}
      {!isAdd && (
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">从数据库创建</CardTitle>
          </CardHeader>
          <CardContent>
            <Form {...dbForm}>
              <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                <FormField
                  control={dbForm.control}
                  name="businessDB"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        业务库
                        <TooltipProvider>
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <HelpCircle className="inline-block h-3 w-3 ml-1" />
                            </TooltipTrigger>
                            <TooltipContent>
                              注：需要提前到db-list自行配置多数据库，如未配置需配置后重启服务方可使用。
                            </TooltipContent>
                          </Tooltip>
                        </TooltipProvider>
                      </FormLabel>
                      <Select
                        value={field.value || 'gva'}
                        onValueChange={(value) => {
                          // 将"gva"转换为空字符串以保持与后端API的兼容性
                          const businessDB = value === 'gva' ? '' : value
                          field.onChange(businessDB)
                          handleDBChange()
                        }}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="选择业务库" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="gva">GVA库</SelectItem>
                          {dbList
                            .filter((item) => item.aliasName && item.aliasName.trim() !== '')
                            .map((item) => (
                              <SelectItem
                                key={item.aliasName}
                                value={item.aliasName}
                                disabled={item.disable}
                              >
                                {item.aliasName} ({item.dbName})
                              </SelectItem>
                            ))}
                        </SelectContent>
                      </Select>
                    </FormItem>
                  )}
                />

                <FormField
                  control={dbForm.control}
                  name="dbName"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>数据库名</FormLabel>
                      <Select
                        value={field.value}
                        onValueChange={(value) => {
                          field.onChange(value)
                          handleDbNameChange()
                        }}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="请选择数据库" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          {dbOptions
                            .filter((item) => item.database && item.database.trim() !== '')
                            .map((item) => (
                              <SelectItem key={item.database} value={item.database}>
                                {item.database}
                              </SelectItem>
                            ))}
                        </SelectContent>
                      </Select>
                    </FormItem>
                  )}
                />

                <FormField
                  control={dbForm.control}
                  name="tableName"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>表名</FormLabel>
                      <Select
                        value={field.value}
                        onValueChange={field.onChange}
                        disabled={!dbForm.watch('dbName')}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="请选择表" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          {tableOptions
                            .filter((item) => item.tableName && item.tableName.trim() !== '')
                            .map((item) => (
                              <SelectItem key={item.tableName} value={item.tableName}>
                                {item.tableName}
                              </SelectItem>
                            ))}
                        </SelectContent>
                      </Select>
                    </FormItem>
                  )}
                />

                <FormItem className="flex items-end">
                  <Button onClick={handleGetColumns}>使用此表</Button>
                </FormItem>
              </div>
            </Form>
          </CardContent>
        </Card>
      )}

      {/* 自动化结构 */}
      <Card>
        <CardHeader>
          <CardTitle className="text-lg">自动化结构</CardTitle>
        </CardHeader>
        <CardContent>
          <Form {...form}>
            <form className="space-y-4">
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <FormField
                  control={form.control}
                  name="structName"
                  disabled={isAdd}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>结构名称</FormLabel>
                      <div className="flex gap-2">
                        <FormControl>
                          <Input {...field} placeholder="首字母自动转换大写" />
                        </FormControl>
                        <Button
                          disabled={form.watch('onlyTemplate')}
                          onClick={() => handleAIGenerate(true)}
                        >
                          <Sparkles className="h-4 w-4 mr-2" />
                          生成
                        </Button>
                      </div>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="abbreviation"
                  disabled={isAdd}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        结构简称
                        <TooltipProvider>
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <HelpCircle className="inline-block h-3 w-3 ml-1" />
                            </TooltipTrigger>
                            <TooltipContent>简称会作为入参对象名和路由group</TooltipContent>
                          </Tooltip>
                        </TooltipProvider>
                      </FormLabel>
                      <FormControl>
                        <Input {...field} placeholder="请输入Struct简称" />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="description"
                  disabled={isAdd}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>中文名称</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder="中文描述作为自动api描述" />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="tableName"
                  disabled={isAdd}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>表名</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder="指定表名（非必填）" />
                      </FormControl>
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="packageName"
                  disabled={isAdd}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        文件名称
                        <TooltipProvider>
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <HelpCircle className="inline-block h-3 w-3 ml-1" />
                            </TooltipTrigger>
                            <TooltipContent>
                              生成文件的默认名称(建议为驼峰格式,首字母小写,如sysXxxXxxx)
                            </TooltipContent>
                          </Tooltip>
                        </TooltipProvider>
                      </FormLabel>
                      <FormControl>
                        <Input
                          {...field}
                          placeholder="请输入文件名称"
                          onBlur={(e) => {
                            field.onChange(toLowerCase(e.target.value))
                          }}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="package"
                  disabled={isAdd}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>选择模板</FormLabel>
                      <div className="flex gap-2">
                        <Select value={field.value} onValueChange={field.onChange}>
                          <FormControl>
                            <SelectTrigger>
                              <SelectValue placeholder="请选择模板" />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            {pkgs
                              .filter((item) => item.packageName && item.packageName.trim() !== '')
                              .reduce((unique: any[], item: any) => {
                                // 去重，保留ID最大的（最新的）记录
                                const existingIndex = unique.findIndex(
                                  (pkg: any) => pkg.packageName === item.packageName
                                )
                                if (existingIndex === -1) {
                                  unique.push(item)
                                } else if (item.ID > unique[existingIndex].ID) {
                                  unique[existingIndex] = item
                                }
                                return unique
                              }, [])
                              .sort((a: any, b: any) => a.packageName.localeCompare(b.packageName))
                              .map((item: any) => (
                                <SelectItem
                                  key={`${item.packageName}-${item.ID}`}
                                  value={item.packageName}
                                >
                                  {item.packageName} ({item.label})
                                </SelectItem>
                              ))}
                          </SelectContent>
                        </Select>
                        <Button variant="ghost" size="icon" onClick={loadPackages}>
                          <RefreshCw className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => navigate('/systemTools/autoPkg')}
                        >
                          <FolderPlus className="h-4 w-4" />
                        </Button>
                      </div>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="businessDB"
                  disabled={isAdd}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        业务库
                        <TooltipProvider>
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <HelpCircle className="inline-block h-3 w-3 ml-1" />
                            </TooltipTrigger>
                            <TooltipContent>
                              注：需要提前到db-list自行配置多数据库，此项为空则会使用gva本库创建自动化代码
                            </TooltipContent>
                          </Tooltip>
                        </TooltipProvider>
                      </FormLabel>
                      <Select
                        value={field.value || 'gva'}
                        onValueChange={(value) => {
                          // 将"gva"转换为空字符串以保持与后端API的兼容性
                          const businessDB = value === 'gva' ? '' : value
                          field.onChange(businessDB)
                        }}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="选择业务库" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="gva">GVA库</SelectItem>
                          {dbList
                            .filter((item) => item.aliasName && item.aliasName.trim() !== '')
                            .map((item) => (
                              <SelectItem
                                key={item.aliasName}
                                value={item.aliasName}
                                disabled={item.disable}
                              >
                                {item.aliasName} ({item.dbName})
                              </SelectItem>
                            ))}
                        </SelectContent>
                      </Select>
                    </FormItem>
                  )}
                />
              </div>
            </form>
          </Form>
        </CardContent>
      </Card>

      {/* 专家模式 */}
      <Card>
        <CardContent className="pt-6">
          <Collapsible open={expertMode} onOpenChange={setExpertMode}>
            <CollapsibleTrigger className="flex items-center justify-between w-full">
              <h3 className="text-lg font-medium text-muted-foreground">专家模式</h3>
              <div className="flex items-center gap-2">
                <span className="text-sm">{expertMode ? '收起' : '展开'}</span>
                <ChevronDown
                  className={`h-4 w-4 transition-transform ${expertMode ? 'rotate-180' : ''}`}
                />
              </div>
            </CollapsibleTrigger>
            <CollapsibleContent>
              <Form {...form}>
                <div className="pt-4 space-y-6">
                  {/* 基础设置 */}
                  <div>
                    <h4 className="text-base font-medium mb-4">基础设置</h4>
                    <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                      <FormField
                        control={form.control}
                        name="gvaModel"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox
                                checked={field.value}
                                onCheckedChange={(checked) => {
                                  if (checked && fields.length > 0) {
                                    if (
                                      window.confirm(
                                        '如果您开启GVA默认结构，会自动添加ID,CreatedAt,UpdatedAt,DeletedAt字段，此行为将自动清除您目前在下方创建的重名字段，是否继续？'
                                      )
                                    ) {
                                      setFields(
                                        fields.filter(
                                          (item) =>
                                            !gormModelList.some(
                                              (gormfd) => gormfd === item.columnName
                                            )
                                        )
                                      )
                                      field.onChange(checked)
                                    }
                                  } else {
                                    field.onChange(checked)
                                  }
                                }}
                              />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">
                              使用GVA结构
                              <TooltipProvider>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <HelpCircle className="inline-block h-3 w-3 ml-1" />
                                  </TooltipTrigger>
                                  <TooltipContent>
                                    注：会自动在结构体global.Model其中包含主键和软删除相关操作配置
                                  </TooltipContent>
                                </Tooltip>
                              </TooltipProvider>
                            </FormLabel>
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name="autoCreateBtnAuth"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox
                                checked={field.value}
                                onCheckedChange={field.onChange}
                                disabled={!form.watch('generateWeb')}
                              />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">
                              创建按钮权限
                              <TooltipProvider>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <HelpCircle className="inline-block h-3 w-3 ml-1" />
                                  </TooltipTrigger>
                                  <TooltipContent>
                                    注：会自动产生页面内的按钮权限配置，若不在角色管理中进行按钮分配则按钮不可见
                                  </TooltipContent>
                                </Tooltip>
                              </TooltipProvider>
                            </FormLabel>
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name="generateWeb"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox checked={field.value} onCheckedChange={field.onChange} />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">生成前端</FormLabel>
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name="generateServer"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox checked={true} disabled />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">生成后端</FormLabel>
                          </FormItem>
                        )}
                      />
                    </div>
                  </div>

                  <Separator />

                  {/* 自动化设置 */}
                  <div>
                    <h4 className="text-base font-medium mb-4">自动化设置</h4>
                    <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                      <FormField
                        control={form.control}
                        name="autoCreateApiToSql"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox
                                checked={field.value}
                                onCheckedChange={field.onChange}
                                disabled={!form.watch('generateServer')}
                              />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">
                              自动创建API
                              <TooltipProvider>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <HelpCircle className="inline-block h-3 w-3 ml-1" />
                                  </TooltipTrigger>
                                  <TooltipContent>注：把自动生成的API注册进数据库</TooltipContent>
                                </Tooltip>
                              </TooltipProvider>
                            </FormLabel>
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name="autoCreateMenuToSql"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox
                                checked={field.value}
                                onCheckedChange={field.onChange}
                                disabled={!form.watch('generateWeb')}
                              />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">
                              自动创建菜单
                              <TooltipProvider>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <HelpCircle className="inline-block h-3 w-3 ml-1" />
                                  </TooltipTrigger>
                                  <TooltipContent>注：把自动生成的菜单注册进数据库</TooltipContent>
                                </Tooltip>
                              </TooltipProvider>
                            </FormLabel>
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name="autoMigrate"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox
                                checked={field.value}
                                onCheckedChange={field.onChange}
                                disabled={!form.watch('generateServer')}
                              />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">
                              同步表结构
                              <TooltipProvider>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <HelpCircle className="inline-block h-3 w-3 ml-1" />
                                  </TooltipTrigger>
                                  <TooltipContent>
                                    注：自动同步数据库表结构，如果不需要可以选择关闭
                                  </TooltipContent>
                                </Tooltip>
                              </TooltipProvider>
                            </FormLabel>
                          </FormItem>
                        )}
                      />
                    </div>
                  </div>

                  <Separator />

                  {/* 高级设置 */}
                  <div>
                    <h4 className="text-base font-medium mb-4">高级设置</h4>
                    <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                      <FormField
                        control={form.control}
                        name="autoCreateResource"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox checked={field.value} onCheckedChange={field.onChange} />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">
                              创建资源标识
                              <TooltipProvider>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <HelpCircle className="inline-block h-3 w-3 ml-1" />
                                  </TooltipTrigger>
                                  <TooltipContent>
                                    注：会自动在结构体添加 created_by updated_by
                                    deleted_by，方便用户进行资源权限控制
                                  </TooltipContent>
                                </Tooltip>
                              </TooltipProvider>
                            </FormLabel>
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name="onlyTemplate"
                        render={({ field }) => (
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox
                                checked={field.value}
                                onCheckedChange={(checked) => {
                                  if (checked) {
                                    if (
                                      window.confirm(
                                        '使用基础模板将不会生成任何结构体和CURD,仅仅配置enter等属性方便自行开发非CURD逻辑'
                                      )
                                    ) {
                                      setFields([])
                                      field.onChange(checked)
                                    }
                                  } else {
                                    field.onChange(checked)
                                  }
                                }}
                              />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">
                              基础模板
                              <TooltipProvider>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <HelpCircle className="inline-block h-3 w-3 ml-1" />
                                  </TooltipTrigger>
                                  <TooltipContent>
                                    注：使用基础模板将不会生成任何结构体和CURD,仅仅配置enter等属性方便自行开发非CURD逻辑
                                  </TooltipContent>
                                </Tooltip>
                              </TooltipProvider>
                            </FormLabel>
                          </FormItem>
                        )}
                      />
                    </div>
                  </div>

                  <Separator />

                  {/* 树形结构设置 */}
                  <div>
                    <h4 className="text-base font-medium mb-4">树形结构设置</h4>
                    <FormField
                      control={form.control}
                      name="isTree"
                      render={({ field }) => (
                        <div className="flex items-center gap-4">
                          <FormItem className="flex items-center space-x-2">
                            <FormControl>
                              <Checkbox checked={field.value} onCheckedChange={field.onChange} />
                            </FormControl>
                            <FormLabel className="font-normal cursor-pointer">
                              树型结构
                              <TooltipProvider>
                                <Tooltip>
                                  <TooltipTrigger asChild>
                                    <HelpCircle className="inline-block h-3 w-3 ml-1" />
                                  </TooltipTrigger>
                                  <TooltipContent>
                                    注：会自动创建parentID来进行父子关系关联,仅支持主键为int类型
                                  </TooltipContent>
                                </Tooltip>
                              </TooltipProvider>
                            </FormLabel>
                          </FormItem>
                          <FormField
                            control={form.control}
                            name="treeJson"
                            render={({ field }) => (
                              <FormItem className="flex-1">
                                <FormControl>
                                  <Input
                                    {...field}
                                    disabled={!form.watch('isTree')}
                                    placeholder="前端展示json属性"
                                  />
                                </FormControl>
                              </FormItem>
                            )}
                          />
                        </div>
                      )}
                    />
                  </div>
                </div>
              </Form>
            </CollapsibleContent>
          </Collapsible>
        </CardContent>
      </Card>

      {/* 字段列表 */}
      <Card>
        <CardHeader>
          <div className="flex justify-between items-center">
            <CardTitle className="text-lg">字段列表</CardTitle>
            <Button onClick={() => handleFieldEdit()} disabled={form.watch('onlyTemplate')}>
              <Plus className="h-4 w-4 mr-2" />
              新增字段
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <div className="border rounded-lg overflow-x-auto">
            <Table className="min-w-[2000px]">
              <TableHeader>
                <TableRow>
                  {!isAdd && <TableHead className="w-[50px]"></TableHead>}
                  <TableHead className="w-[60px]">序列</TableHead>
                  <TableHead className="w-[60px]">主键</TableHead>
                  <TableHead className="w-[160px]">字段名称</TableHead>
                  <TableHead className="w-[160px]">中文名</TableHead>
                  <TableHead className="w-[160px]">默认值</TableHead>
                  <TableHead className="w-[80px]">必填</TableHead>
                  <TableHead className="w-[80px]">排序</TableHead>
                  <TableHead className="w-[100px]">新建/编辑</TableHead>
                  <TableHead className="w-[80px]">表格</TableHead>
                  <TableHead className="w-[80px]">详情</TableHead>
                  {!isAdd && <TableHead className="w-[100px]">导入/导出</TableHead>}
                  <TableHead className="w-[160px]">字段Json</TableHead>
                  <TableHead className="w-[160px]">字段类型</TableHead>
                  <TableHead className="w-[160px]">索引类型</TableHead>
                  <TableHead className="w-[160px]">字段长度/枚举值</TableHead>
                  <TableHead className="w-[160px]">数据库字段</TableHead>
                  <TableHead className="w-[160px]">数据库字段描述</TableHead>
                  <TableHead className="w-[130px]">搜索条件</TableHead>
                  <TableHead className="w-[200px] text-right sticky right-0 bg-background shadow-sm">
                    操作
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {fields.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={20} className="text-center py-8 text-muted-foreground">
                      暂无数据
                    </TableCell>
                  </TableRow>
                ) : (
                  fields.map((field, index) => (
                    <TableRow key={field.onlyNumber || index}>
                      {!isAdd && (
                        <TableCell>
                          <MoreVertical className="h-4 w-4 cursor-grab" />
                        </TableCell>
                      )}
                      <TableCell>{index + 1}</TableCell>
                      <TableCell>
                        <Checkbox
                          checked={field.primaryKey}
                          disabled={field.disabled}
                          onCheckedChange={(checked) => {
                            const newFields = [...fields]
                            newFields[index].primaryKey = !!checked
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Input value={field.fieldName} disabled />
                      </TableCell>
                      <TableCell>
                        <Input
                          value={field.fieldDesc}
                          disabled={field.disabled}
                          onChange={(e) => {
                            const newFields = [...fields]
                            newFields[index].fieldDesc = e.target.value
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Input
                          value={field.defaultValue}
                          disabled={field.disabled}
                          onChange={(e) => {
                            const newFields = [...fields]
                            newFields[index].defaultValue = e.target.value
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Checkbox
                          checked={field.require}
                          disabled={field.disabled}
                          onCheckedChange={(checked) => {
                            const newFields = [...fields]
                            newFields[index].require = !!checked
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Checkbox
                          checked={field.sort}
                          disabled={field.disabled}
                          onCheckedChange={(checked) => {
                            const newFields = [...fields]
                            newFields[index].sort = !!checked
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Checkbox
                          checked={field.form}
                          disabled={field.disabled}
                          onCheckedChange={(checked) => {
                            const newFields = [...fields]
                            newFields[index].form = !!checked
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Checkbox
                          checked={field.table}
                          disabled={field.disabled}
                          onCheckedChange={(checked) => {
                            const newFields = [...fields]
                            newFields[index].table = !!checked
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Checkbox
                          checked={field.desc}
                          disabled={field.disabled}
                          onCheckedChange={(checked) => {
                            const newFields = [...fields]
                            newFields[index].desc = !!checked
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      {!isAdd && (
                        <TableCell>
                          <Checkbox
                            checked={field.excel}
                            onCheckedChange={(checked) => {
                              const newFields = [...fields]
                              newFields[index].excel = !!checked
                              setFields(newFields)
                            }}
                          />
                        </TableCell>
                      )}
                      <TableCell>
                        <Input
                          value={field.fieldJson}
                          disabled={field.disabled}
                          onChange={(e) => {
                            const newFields = [...fields]
                            newFields[index].fieldJson = e.target.value
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Select
                          value={field.fieldType || 'string'}
                          disabled={field.disabled}
                          onValueChange={(value) => {
                            const newFields = [...fields]
                            newFields[index].fieldType = value
                            setFields(newFields)
                          }}
                        >
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            {typeOptions
                              .filter((option) => option.value && option.value.trim() !== '')
                              .map((option) => (
                                <SelectItem key={option.value} value={option.value}>
                                  {option.label}
                                </SelectItem>
                              ))}
                          </SelectContent>
                        </Select>
                      </TableCell>
                      <TableCell>
                        <Select
                          value={field.fieldIndexType || 'none'}
                          disabled={field.disabled}
                          onValueChange={(value) => {
                            const newFields = [...fields]
                            newFields[index].fieldIndexType = value
                            setFields(newFields)
                          }}
                        >
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            <SelectItem value="none">无</SelectItem>
                            {typeIndexOptions
                              .filter((option) => option.value && option.value.trim() !== '')
                              .map((option) => (
                                <SelectItem key={option.value} value={option.value}>
                                  {option.label}
                                </SelectItem>
                              ))}
                          </SelectContent>
                        </Select>
                      </TableCell>
                      <TableCell>
                        <Input
                          value={field.dataTypeLong}
                          disabled={field.disabled}
                          onChange={(e) => {
                            const newFields = [...fields]
                            newFields[index].dataTypeLong = e.target.value
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Input
                          value={field.columnName}
                          disabled={field.disabled}
                          onChange={(e) => {
                            const newFields = [...fields]
                            newFields[index].columnName = e.target.value
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Input
                          value={field.comment}
                          disabled={field.disabled}
                          onChange={(e) => {
                            const newFields = [...fields]
                            newFields[index].comment = e.target.value
                            setFields(newFields)
                          }}
                        />
                      </TableCell>
                      <TableCell>
                        <Select
                          value={field.fieldSearchType || 'none'}
                          disabled={field.fieldType === 'json' || field.disabled}
                          onValueChange={(value) => {
                            const newFields = [...fields]
                            newFields[index].fieldSearchType = value
                            setFields(newFields)
                          }}
                        >
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            <SelectItem value="none">无</SelectItem>
                            {typeSearchOptions
                              .filter((option) => option.value && option.value.trim() !== '')
                              .map((option) => (
                                <SelectItem
                                  key={option.value}
                                  value={option.value}
                                  disabled={
                                    (field.fieldType !== 'string' && option.value === 'LIKE') ||
                                    (!['int', 'time.Time', 'float64'].includes(field.fieldType) &&
                                      ['BETWEEN', 'NOT BETWEEN'].includes(option.value))
                                  }
                                >
                                  {option.label}
                                </SelectItem>
                              ))}
                          </SelectContent>
                        </Select>
                      </TableCell>
                      <TableCell className="text-right sticky right-0 bg-background shadow-sm">
                        {!field.disabled && (
                          <div className="flex flex-col sm:flex-row gap-1 justify-end">
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => handleFieldEdit(field)}
                              className="text-xs sm:text-sm"
                            >
                              <Edit className="h-3 w-3 sm:h-4 sm:w-4 sm:mr-2" />
                              <span className="hidden sm:inline">高级编辑</span>
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => handleFieldDelete(index)}
                              className="text-xs sm:text-sm text-destructive hover:text-destructive"
                            >
                              <Trash2 className="h-3 w-3 sm:h-4 sm:w-4 sm:mr-2" />
                              <span className="hidden sm:inline">删除</span>
                            </Button>
                          </div>
                        )}
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          {/* 操作按钮 */}
          <div className="flex justify-end gap-2 mt-4">
            <Button variant="outline" disabled={isAdd} onClick={exportJson}>
              <Download className="h-4 w-4 mr-2" />
              导出json
            </Button>
            <label>
              <input
                type="file"
                accept=".json"
                onChange={importJson}
                disabled={isAdd}
                className="hidden"
              />
              <Button variant="outline" disabled={isAdd} asChild>
                <span>
                  <Upload className="h-4 w-4 mr-2" />
                  导入json
                </span>
              </Button>
            </label>
            <Button variant="outline" disabled={isAdd} onClick={clearCatch}>
              清除暂存
            </Button>
            <Button variant="outline" disabled={isAdd} onClick={catchData}>
              暂存
            </Button>
            <Button disabled={isAdd} onClick={() => handleGenerate(false)}>
              生成代码
            </Button>
            <Button variant="outline" onClick={() => handleGenerate(true)}>
              <Eye className="h-4 w-4 mr-2" />
              {isAdd ? '查看代码' : '预览代码'}
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 字段编辑对话框 */}
      <FieldDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        field={currentField}
        onConfirm={handleFieldConfirm}
        typeOptions={typeOptions}
        typeSearchOptions={typeSearchOptions}
        typeIndexOptions={typeIndexOptions}
      />

      {/* 代码预览对话框 */}
      <Sheet open={previewOpen} onOpenChange={setPreviewOpen}>
        <SheetContent className="w-full sm:max-w-4xl">
          <SheetHeader>
            <SheetTitle className="flex justify-between items-center">
              <span>操作栏</span>
              <div className="flex gap-2">
                <Button onClick={() => previewRef.current?.selectText()}>全选</Button>
                <Button onClick={() => previewRef.current?.copy()}>
                  <Copy className="h-4 w-4 mr-2" />
                  复制
                </Button>
              </div>
            </SheetTitle>
          </SheetHeader>
          {previewOpen && (
            <ModernPreviewCodeDialog ref={previewRef} previewCode={previewCode} isAdd={isAdd} />
          )}
        </SheetContent>
      </Sheet>

      {/* 确认对话框 */}
      <ConfirmDialog />
    </div>
  )
}
