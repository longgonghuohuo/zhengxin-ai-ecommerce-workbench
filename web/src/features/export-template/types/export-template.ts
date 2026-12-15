import type { PageResult } from '@/types/api'

// 导出模板基础类型
export interface ExportTemplate {
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  name: string // 模板名称
  tableName: string // 表名称
  dbName?: string // 数据库名称
  templateID: string // 模板标识
  templateInfo: string // 模板信息 (JSON格式)
  limit?: number // 默认导出条数
  order?: string // 默认排序条件
  conditions?: ExportCondition[] // 导出条件
  joinTemplate?: JoinTemplate[] // 关联条件
}

// 导出条件
export interface ExportCondition {
  ID?: number
  templateID?: string
  from: string // 查询条件的JSON key
  column: string // 表对应的column
  operator: string // 查询操作符
}

// 关联模板
export interface JoinTemplate {
  ID?: number
  templateID?: string
  joins: string // 关联方式 (LEFT JOIN, INNER JOIN, RIGHT JOIN)
  table: string // 关联表
  on: string // 关联条件
}

// 搜索条件
export interface ExportTemplateSearchInfo {
  name?: string
  tableName?: string
  templateID?: string
  startCreatedAt?: Date
  endCreatedAt?: Date
}

// 获取模板列表请求
export interface GetExportTemplateListRequest {
  page: number
  pageSize: number
  name?: string
  tableName?: string
  templateID?: string
  startCreatedAt?: string
  endCreatedAt?: string
}

// 删除请求
export interface DeleteExportTemplateRequest {
  ID: number
}

// 批量删除请求
export interface DeleteExportTemplateByIdsRequest {
  ids: number[]
}

// 导出Excel请求参数
export interface ExportExcelRequest {
  templateID: string
  condition?: Record<string, any>
  limit?: number
  offset?: number
  order?: string
}

// 导出模板请求参数
export interface ExportTemplateRequest {
  templateID: string
}

// 表单数据类型
export interface ExportTemplateFormData
  extends Omit<ExportTemplate, 'ID' | 'CreatedAt' | 'UpdatedAt' | 'DeletedAt'> {
  conditions: ExportCondition[]
  joinTemplate: JoinTemplate[]
}

// 查询操作符选项
export interface OperatorOption {
  label: string
  value: string
}
