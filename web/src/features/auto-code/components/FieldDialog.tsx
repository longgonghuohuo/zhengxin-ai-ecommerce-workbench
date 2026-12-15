import React, { useState, useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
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
} from '@/components/ui/form'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { Checkbox } from '@/components/ui/checkbox'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { ChevronDown } from 'lucide-react'
import { toast } from 'sonner'
import { WarningBar } from './WarningBar'
import type { Field, TypeOption, DBInfo, TableInfo, ColumnInfo } from '../types/autoCode'
import { toUpperCase, toLowerCase, toSQLLine } from '../utils/stringUtils'
import { getDB, getTable, getColumn } from '../api/autoCode'
import { getSysDictionaryList } from '@/features/dictionary/api'

interface FieldDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  field?: Field
  onConfirm: (field: Field) => void
  typeOptions: TypeOption[]
  typeSearchOptions: TypeOption[]
  typeIndexOptions: TypeOption[]
}

const fieldSchema = z.object({
  fieldName: z.string().min(1, '请输入字段英文名'),
  fieldDesc: z.string().min(1, '请输入字段中文名'),
  fieldJson: z.string().min(1, '请输入字段格式化json'),
  columnName: z.string().min(1, '请输入数据库字段'),
  fieldType: z.string().min(1, '请选择字段类型'),
  dataTypeLong: z.string().optional(),
  defaultValue: z.string().optional(),
  comment: z.string().optional(),
  errorText: z.string().optional(),
  dictType: z.string().optional(),
  fieldSearchType: z.string().optional(),
  fieldIndexType: z.string().optional(),
  primaryKey: z.boolean().optional(),
  require: z.boolean().optional(),
  sort: z.boolean().optional(),
  form: z.boolean().optional(),
  table: z.boolean().optional(),
  desc: z.boolean().optional(),
  excel: z.boolean().optional(),
  clearable: z.boolean().optional(),
  fieldSearchHide: z.boolean().optional(),
  dataSource: z
    .object({
      dbName: z.string().optional(),
      association: z.union([z.literal(1), z.literal(2)]).optional(),
      table: z.string().optional(),
      label: z.string().optional(),
      value: z.string().optional(),
      hasDeletedAt: z.boolean().optional(),
    })
    .optional(),
})

export const FieldDialog: React.FC<FieldDialogProps> = ({
  open,
  onOpenChange,
  field,
  onConfirm,
  typeOptions,
  typeSearchOptions,
  typeIndexOptions,
}) => {
  const [isOpen, setIsOpen] = useState(false)
  const [dbList, setDbList] = useState<DBInfo[]>([])
  const [tableList, setTableList] = useState<TableInfo[]>([])
  const [columnList, setColumnList] = useState<ColumnInfo[]>([])
  const [dictOptions, setDictOptions] = useState<any[]>([])

  const form = useForm<Field>({
    resolver: zodResolver(fieldSchema),
    defaultValues: field || {
      fieldName: '',
      fieldDesc: '',
      fieldJson: '',
      columnName: '',
      fieldType: '',
      dataTypeLong: '',
      comment: '',
      defaultValue: '',
      require: false,
      sort: false,
      form: true,
      desc: true,
      table: true,
      excel: false,
      errorText: '',
      primaryKey: false,
      clearable: true,
      fieldSearchType: 'none',
      fieldSearchHide: false,
      fieldIndexType: 'none',
      dictType: 'none',
      dataSource: {
        dbName: 'gva',
        association: 1,
        table: '',
        label: '',
        value: '',
        hasDeletedAt: false,
      },
    },
  })

  useEffect(() => {
    if (field) {
      // 转换空字符串为占位符值
      const processedField = {
        ...field,
        fieldIndexType: field.fieldIndexType || 'none',
        fieldSearchType: field.fieldSearchType || 'none',
        dictType: field.dictType || 'none',
        dataSource: {
          ...field.dataSource,
          dbName: field.dataSource.dbName || 'gva',
        },
      }
      form.reset(processedField)
    }
    loadDictionaries()
    loadDBList()
  }, [field])

  const loadDictionaries = async () => {
    try {
      const res = await getSysDictionaryList({
        page: 1,
        pageSize: 999999,
      })
      if (res) {
        // 将DictionaryResponse[]转换为{ value, label }格式
        const options = res.map((item) => ({
          value: item.type,
          label: item.name,
        }))
        setDictOptions(options)
      }
    } catch (error) {
      console.error('加载字典失败:', error)
    }
  }

  const loadDBList = async () => {
    try {
      const res = await getDB()
      if (res) {
        setDbList(res.dbList || [])
      }
    } catch (error) {
      console.error('加载数据库列表失败:', error)
    }
  }

  const loadTableList = async (dbName: string) => {
    try {
      const businessDB = dbName === 'gva' ? '' : dbName
      const res = await getTable({ businessDB })
      if (res) {
        setTableList(res.tables || [])
      }
    } catch (error) {
      console.error('加载表列表失败:', error)
    }
  }

  const loadColumnList = async (dbName: string, tableName: string) => {
    try {
      const businessDB = dbName === 'gva' ? '' : dbName
      const res = await getColumn({
        businessDB,
        dbName: '',
        tableName,
      })
      if (res) {
        const columns = res.columns || []
        setColumnList(columns)

        // 检查是否有 deleted_at 字段
        const hasDeletedAt = columns.some((col: ColumnInfo) => col.columnName === 'deleted_at')
        form.setValue('dataSource.hasDeletedAt', hasDeletedAt)

        // 默认设置第一个字段
        if (columns.length > 0) {
          form.setValue('dataSource.label', columns[0].columnName)
          form.setValue('dataSource.value', columns[0].columnName)
        }
      }
    } catch (error) {
      console.error('加载列信息失败:', error)
    }
  }

  const handleAutoFill = () => {
    const fieldName = form.getValues('fieldName')
    if (fieldName) {
      form.setValue('fieldJson', toLowerCase(fieldName))
      form.setValue('columnName', toSQLLine(toLowerCase(fieldName)))
    }
  }

  const canSelectSearchType = (fieldType: string, searchType: string): boolean => {
    if (fieldType === 'richtext') {
      return searchType !== 'LIKE'
    }
    if (fieldType !== 'string' && searchType === 'LIKE') {
      return true
    }
    const nonNumericTypes = ['int', 'time.Time', 'float64']
    if (!nonNumericTypes.includes(fieldType) && ['BETWEEN', 'NOT BETWEEN'].includes(searchType)) {
      return true
    }
    return false
  }

  const handleFieldTypeChange = (value: string) => {
    form.setValue('fieldType', value)
    form.setValue('fieldSearchType', 'none')
    form.setValue('dictType', 'none')
  }

  const handleAssociationChange = (value: 1 | 2) => {
    form.setValue('dataSource.association', value)
    if (value === 2) {
      if (
        confirm(
          '一对多关联模式下，数据类型会改变为数组，后端表现为json，具体表现为数组模式，是否继续？'
        )
      ) {
        form.setValue('fieldType', 'array')
      } else {
        form.setValue('dataSource.association', 1)
      }
    }
  }

  const onSubmit = (data: Field) => {
    // 处理枚举值格式
    if (data.fieldType === 'enum' && data.dataTypeLong) {
      const regex = /^('([^']*)'(?:,'([^']+)'*)*)$/
      if (!regex.test(data.dataTypeLong)) {
        toast.error('枚举值格式错误，请使用英文逗号分隔，每个值用单引号包裹')
        return
      }
    }

    // 转换占位符值为空字符串
    const processedData = {
      ...data,
      fieldName: toUpperCase(data.fieldName),
      fieldIndexType: data.fieldIndexType === 'none' ? '' : data.fieldIndexType,
      fieldSearchType: data.fieldSearchType === 'none' ? '' : data.fieldSearchType,
      dictType: data.dictType === 'none' ? '' : data.dictType,
      dataSource: {
        ...data.dataSource,
        dbName: data.dataSource.dbName === 'gva' ? '' : data.dataSource.dbName,
      },
    }

    onConfirm(processedData)
    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{field ? '编辑字段' : '新增字段'}</DialogTitle>
        </DialogHeader>

        <WarningBar title="id , created_at , updated_at , deleted_at 会自动生成请勿重复创建。搜索时如果条件为LIKE只支持字符串" />

        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="fieldName"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>字段名称</FormLabel>
                    <div className="flex gap-2">
                      <FormControl>
                        <Input {...field} placeholder="字段英文名" />
                      </FormControl>
                      <Button type="button" onClick={handleAutoFill}>
                        自动填充
                      </Button>
                    </div>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="fieldDesc"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>字段中文名</FormLabel>
                    <FormControl>
                      <Input {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="fieldJson"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>字段JSON</FormLabel>
                    <FormControl>
                      <Input {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="columnName"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>数据库字段名</FormLabel>
                    <FormControl>
                      <Input {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="comment"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>数据库字段描述</FormLabel>
                    <FormControl>
                      <Input {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="fieldType"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>字段类型</FormLabel>
                    <Select value={field.value} onValueChange={handleFieldTypeChange}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="请选择字段类型" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {typeOptions.map((option) => (
                          <SelectItem
                            key={option.value}
                            value={option.value}
                            disabled={option.disabled}
                          >
                            {option.label}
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
                name="dataTypeLong"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>
                      {form.watch('fieldType') === 'enum' ? '枚举值' : '类型长度'}
                    </FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        placeholder={
                          form.watch('fieldType') === 'enum' ? "例:'北京','天津'" : '数据库类型长度'
                        }
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="fieldSearchType"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>字段查询条件</FormLabel>
                    <Select
                      value={field.value}
                      onValueChange={field.onChange}
                      disabled={form.watch('fieldType') === 'json'}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="请选择字段查询条件" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {typeSearchOptions.map((option) => (
                          <SelectItem
                            key={option.value}
                            value={option.value}
                            disabled={canSelectSearchType(form.watch('fieldType'), option.value)}
                          >
                            {option.label}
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
                name="dictType"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>关联字典</FormLabel>
                    <Select
                      value={field.value}
                      onValueChange={field.onChange}
                      disabled={
                        form.watch('fieldType') !== 'string' && form.watch('fieldType') !== 'array'
                      }
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="请选择字典" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="none">无</SelectItem>
                        {dictOptions.map((dict: any) => (
                          <SelectItem key={dict.type} value={dict.type}>
                            {dict.type}({dict.name})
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
                name="defaultValue"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>默认值</FormLabel>
                    <FormControl>
                      <Input {...field} placeholder="请输入默认值" />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="primaryKey"
                render={({ field }) => (
                  <FormItem className="flex items-center space-x-2">
                    <FormLabel>主键</FormLabel>
                    <FormControl>
                      <Checkbox checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="fieldIndexType"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>索引类型</FormLabel>
                    <Select
                      value={field.value}
                      onValueChange={field.onChange}
                      disabled={form.watch('fieldType') === 'json'}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="请选择字段索引类型" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="none">无</SelectItem>
                        {typeIndexOptions.map((option) => (
                          <SelectItem key={option.value} value={option.value}>
                            {option.label}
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
                name="form"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between">
                    <FormLabel>前端新建/编辑</FormLabel>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="table"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between">
                    <FormLabel>前端表格列</FormLabel>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="desc"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between">
                    <FormLabel>前端详情</FormLabel>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="excel"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between">
                    <FormLabel>导入/导出</FormLabel>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="sort"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between">
                    <FormLabel>是否排序</FormLabel>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="require"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between">
                    <FormLabel>是否必填</FormLabel>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="clearable"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between">
                    <FormLabel>是否可清空</FormLabel>
                    <FormControl>
                      <Switch checked={field.value} onCheckedChange={field.onChange} />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="fieldSearchHide"
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between">
                    <FormLabel>隐藏查询条件</FormLabel>
                    <FormControl>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                        disabled={
                          form.watch('fieldSearchType') === 'none' || !form.watch('fieldSearchType')
                        }
                      />
                    </FormControl>
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="errorText"
                render={({ field }) => (
                  <FormItem className="col-span-2">
                    <FormLabel>校验失败文案</FormLabel>
                    <FormControl>
                      <Input {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <Collapsible open={isOpen} onOpenChange={setIsOpen}>
              <CollapsibleTrigger className="flex items-center gap-2 text-sm font-medium">
                数据源配置（高级配置）
                <ChevronDown
                  className={`h-4 w-4 transition-transform ${isOpen ? 'rotate-180' : ''}`}
                />
              </CollapsibleTrigger>
              <CollapsibleContent className="mt-4">
                <div className="grid grid-cols-1 gap-4">
                  <div className="grid grid-cols-5 gap-2">
                    <FormField
                      control={form.control}
                      name="dataSource.dbName"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>数据库</FormLabel>
                          <Select
                            value={field.value}
                            onValueChange={(value) => {
                              field.onChange(value)
                              loadTableList(value)
                            }}
                          >
                            <FormControl>
                              <SelectTrigger>
                                <SelectValue placeholder="选择数据库" />
                              </SelectTrigger>
                            </FormControl>
                            <SelectContent>
                              <SelectItem value="gva">GVA库</SelectItem>
                              {dbList.map((db) => (
                                <SelectItem
                                  key={db.aliasName}
                                  value={db.aliasName}
                                  disabled={db.disable}
                                >
                                  {db.aliasName} ({db.dbName})
                                </SelectItem>
                              ))}
                            </SelectContent>
                          </Select>
                        </FormItem>
                      )}
                    />

                    <FormField
                      control={form.control}
                      name="dataSource.association"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>关联模式</FormLabel>
                          <Select
                            value={field.value?.toString()}
                            onValueChange={(value) =>
                              handleAssociationChange(Number(value) as 1 | 2)
                            }
                          >
                            <FormControl>
                              <SelectTrigger>
                                <SelectValue />
                              </SelectTrigger>
                            </FormControl>
                            <SelectContent>
                              <SelectItem value="1">一对一</SelectItem>
                              <SelectItem value="2">一对多</SelectItem>
                            </SelectContent>
                          </Select>
                        </FormItem>
                      )}
                    />

                    <FormField
                      control={form.control}
                      name="dataSource.table"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>数据源表</FormLabel>
                          <Select
                            value={field.value}
                            onValueChange={(value) => {
                              field.onChange(value)
                              if (value && form.watch('dataSource.dbName')) {
                                loadColumnList(form.watch('dataSource.dbName')!, value)
                              }
                            }}
                          >
                            <FormControl>
                              <SelectTrigger>
                                <SelectValue placeholder="选择数据表" />
                              </SelectTrigger>
                            </FormControl>
                            <SelectContent>
                              {tableList.map((table) => (
                                <SelectItem key={table.tableName} value={table.tableName}>
                                  {table.tableName}
                                </SelectItem>
                              ))}
                            </SelectContent>
                          </Select>
                        </FormItem>
                      )}
                    />

                    <FormField
                      control={form.control}
                      name="dataSource.value"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>存储字段</FormLabel>
                          <Select value={field.value} onValueChange={field.onChange}>
                            <FormControl>
                              <SelectTrigger>
                                <SelectValue placeholder="选择存储字段" />
                              </SelectTrigger>
                            </FormControl>
                            <SelectContent>
                              {columnList.map((col) => (
                                <SelectItem key={col.columnName} value={col.columnName}>
                                  {col.columnName} ({col.dataType})
                                </SelectItem>
                              ))}
                            </SelectContent>
                          </Select>
                        </FormItem>
                      )}
                    />

                    <FormField
                      control={form.control}
                      name="dataSource.label"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>展示字段</FormLabel>
                          <Select value={field.value} onValueChange={field.onChange}>
                            <FormControl>
                              <SelectTrigger>
                                <SelectValue placeholder="选择展示字段" />
                              </SelectTrigger>
                            </FormControl>
                            <SelectContent>
                              {columnList.map((col) => (
                                <SelectItem key={col.columnName} value={col.columnName}>
                                  {col.columnName} ({col.dataType})
                                </SelectItem>
                              ))}
                            </SelectContent>
                          </Select>
                        </FormItem>
                      )}
                    />
                  </div>
                </div>
              </CollapsibleContent>
            </Collapsible>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                取消
              </Button>
              <Button type="submit">确定</Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
