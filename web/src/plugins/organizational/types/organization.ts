/**
 * 组织架构相关类型定义
 */

/**
 * 组织信息
 */
export interface Organization {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt?: string | null
  name: string
  type: number // 1: 公司, 2: 部门, 3: 其他
  parent_id: number
  sort: number
  status: number // 1: 正常, 2: 禁用
  logo?: string // 组织Logo
  brandEnabled?: boolean // 是否启用组织品牌,关闭时品牌展示回落顶级公司
  pointsBalance?: number // 账户余额字段(金额,单位:分)
  children?: Organization[]
}

/**
 * 组织有效品牌(名称+Logo)
 * 本组织未启用品牌时回落顶级公司节点;顶级也未启用时字段为空,前端使用系统默认 BRAND
 */
export interface OrgBranding {
  orgId: number
  sourceOrgId: number // 品牌实际来源组织ID,0=未启用
  name: string
  nameEn: string // 组织英文名(英文场景展示备选)
  logo: string
}

/**
 * 设置组织品牌请求(仅超级管理员)
 */
export interface SetOrgBrandingRequest {
  org_id: number
  name?: string // 空则不修改名称
  nameEn?: string // 组织英文名;空字符串=清除
  logo?: string // 空字符串=清除Logo
  enabled?: boolean // 是否启用组织品牌;不传则不修改
}

/**
 * 组织创建/更新请求基础类型
 */
export interface OrganizationRequest {
  ID?: number
  name: string
  type: number
  parent_id: number
  sort: number
  status: number
}

/**
 * 创建组织请求
 */
export type CreateOrganizationRequest = OrganizationRequest

/**
 * 更新组织请求
 */
export interface UpdateOrganizationRequest extends OrganizationRequest {
  ID: number // 与后端 GVA_MODEL/json:"ID" 对齐(禁止小写 id)
}

/**
 * 组织类型选项
 */
export interface OrganizationTypeOption {
  value: number
  label: string
  icon?: string
}

/**
 * 组织表单数据
 */
export interface OrganizationFormData {
  name: string
  type: number
  parent_id: number
  sort: number
  status: number
}
