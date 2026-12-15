import { useState, useCallback } from 'react'
import { toast } from 'sonner'
import type {
  ExportTemplate,
  ExportTemplateFormData,
  ExportTemplateSearchInfo,
  DatabaseItem,
  TableItem,
  ColumnInfo,
  OperatorOption,
} from '../types'
import {
  createSysExportTemplate,
  deleteSysExportTemplate,
  deleteSysExportTemplateByIds,
  updateSysExportTemplate,
  findSysExportTemplate,
  getSysExportTemplateList,
  getDB,
  getTable,
  getColumn,
  butler,
  exportExcel,
  exportTemplate,
} from '../api'

export const useExportTemplate = () => {
  const [loading, setLoading] = useState(false)
  const [aiLoading, setAiLoading] = useState(false)
  const [tableData, setTableData] = useState<ExportTemplate[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [dbList, setDbList] = useState<DatabaseItem[]>([])
  const [tableOptions, setTableOptions] = useState<TableItem[]>([])

  // 查询操作符选项
  const typeSearchOptions: OperatorOption[] = [
    { label: '=', value: '=' },
    { label: '<>', value: '<>' },
    { label: '>', value: '>' },
    { label: '<', value: '<' },
    { label: 'LIKE', value: 'LIKE' },
    { label: 'BETWEEN', value: 'BETWEEN' },
    { label: 'NOT BETWEEN', value: 'NOT BETWEEN' },
  ]

  // 获取数据库列表
  const fetchDbList = useCallback(async () => {
    try {
      const res = await getDB()
      setDbList(res.dbList)
    } catch (error) {
      toast.error('获取数据库列表失败')
    }
  }, [])

  // 获取表列表
  const fetchTableList = useCallback(async (businessDB?: string) => {
    try {
      const res = await getTable({ businessDB })
      setTableOptions(res.tables)
    } catch (error) {
      toast.error('获取表列表失败')
    }
  }, [])

  // 获取列信息
  const fetchColumnList = useCallback(async (businessDB: string | undefined, tableName: string) => {
    try {
      const res = await getColumn({ businessDB, tableName })
      return res.columns
    } catch (error) {
      toast.error('获取列信息失败')
      return []
    }
  }, [])

  // 获取模板列表
  const fetchTemplateList = useCallback(
    async (searchInfo: ExportTemplateSearchInfo = {}) => {
      setLoading(true)
      try {
        const params = {
          page,
          pageSize,
          ...searchInfo,
          startCreatedAt: searchInfo.startCreatedAt?.toISOString(),
          endCreatedAt: searchInfo.endCreatedAt?.toISOString(),
        }
        const res = await getSysExportTemplateList(params)
        setTableData(res.list)
        setTotal(res.total)
        setPage(res.page)
        setPageSize(res.pageSize)
      } catch (error) {
        toast.error('获取模板列表失败')
      } finally {
        setLoading(false)
      }
    },
    [page, pageSize]
  )

  // 创建模板
  const createTemplate = useCallback(async (data: ExportTemplateFormData) => {
    try {
      await createSysExportTemplate(data)
      toast.success('创建成功')
      return true
    } catch (error) {
      toast.error('创建失败')
      return false
    }
  }, [])

  // 更新模板
  const updateTemplate = useCallback(async (data: ExportTemplate) => {
    try {
      await updateSysExportTemplate(data)
      toast.success('更新成功')
      return true
    } catch (error) {
      toast.error('更新失败')
      return false
    }
  }, [])

  // 删除模板
  const deleteTemplate = useCallback(async (id: number) => {
    try {
      await deleteSysExportTemplate({ ID: id })
      toast.success('删除成功')
      return true
    } catch (error) {
      toast.error('删除失败')
      return false
    }
  }, [])

  // 批量删除模板
  const batchDeleteTemplates = useCallback(async (ids: number[]) => {
    try {
      await deleteSysExportTemplateByIds({ ids })
      toast.success('删除成功')
      return true
    } catch (error) {
      toast.error('删除失败')
      return false
    }
  }, [])

  // 查找模板
  const findTemplate = useCallback(async (id: number) => {
    try {
      const res = await findSysExportTemplate({ ID: id })
      return res
    } catch (error) {
      toast.error('查找模板失败')
      return null
    }
  }, [])

  // AI 自动生成
  const autoGenerate = useCallback(
    async (prompt: string, businessDB: string, tableMap: Record<string, ColumnInfo[]>) => {
      setAiLoading(true)
      try {
        const res = await butler({
          prompt,
          businessDB,
          tableMap,
          command: 'autoExportTemplate',
        })
        return JSON.parse(res.data)
      } catch (error) {
        toast.error('AI生成失败')
        return null
      } finally {
        setAiLoading(false)
      }
    },
    []
  )

  // AI 自动补全
  const autoComplete = useCallback(async (columns: ColumnInfo[]) => {
    setAiLoading(true)
    try {
      const res = await butler({
        data: columns,
        command: 'exportCompletion',
      })
      return JSON.parse(res.data)
    } catch (error) {
      toast.error('AI自动补全失败')
      return null
    } finally {
      setAiLoading(false)
    }
  }, [])

  // 导出Excel
  const handleExportExcel = useCallback(
    async (
      templateID: string,
      condition?: Record<string, any>,
      limit?: number,
      offset?: number,
      order?: string
    ) => {
      try {
        const res = await exportExcel({
          templateID,
          condition,
          limit,
          offset,
          order,
        })
        // 处理文件下载
        const blob = new Blob([res as any], {
          type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        })
        const url = window.URL.createObjectURL(blob)
        const link = document.createElement('a')
        link.href = url
        link.download = `${templateID}_export.xlsx`
        link.click()
        window.URL.revokeObjectURL(url)
        toast.success('导出成功')
      } catch (error) {
        toast.error('导出失败')
      }
    },
    []
  )

  // 导出模板
  const handleExportTemplate = useCallback(async (templateID: string) => {
    try {
      const res = await exportTemplate({ templateID })
      // 处理文件下载
      const blob = new Blob([res as any], {
        type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      })
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `${templateID}_template.xlsx`
      link.click()
      window.URL.revokeObjectURL(url)
      toast.success('导出模板成功')
    } catch (error) {
      toast.error('导出模板失败')
    }
  }, [])

  return {
    // 状态
    loading,
    aiLoading,
    tableData,
    total,
    page,
    pageSize,
    dbList,
    tableOptions,
    typeSearchOptions,

    // 方法
    setPage,
    setPageSize,
    fetchDbList,
    fetchTableList,
    fetchColumnList,
    fetchTemplateList,
    createTemplate,
    updateTemplate,
    deleteTemplate,
    batchDeleteTemplates,
    findTemplate,
    autoGenerate,
    autoComplete,
    handleExportExcel,
    handleExportTemplate,
  }
}
