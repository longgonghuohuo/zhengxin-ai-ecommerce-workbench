import type { NuwaModel } from '@/types/types'

// 基于 server/model/system/sys_auto_code_package.go
export interface AutoCodePackage extends NuwaModel {
  desc?: string // 描述
  label: string // 展示名
  template: string // 模版
  packageName: string // 包名
  module: string // 模块
}
// 基于 server/model/system/request/sys_auto_code_package.go
export interface CreatePackageRequest {
  desc: string // 描述
  label: string // 展示名
  template: string // 模版
  packageName: string // 包名
  generateWeb: boolean // 是否生成前端代码
  generateServer: boolean // 是否生成后端代码
}

// 获取模板列表响应
export interface PackageListResponse {
  code: number
  data: {
    pkgs: AutoCodePackage[]
  }
  msg: string
}

// 获取模板文件响应
export interface TemplateListResponse {
  code: number
  data: string[]
  msg: string
}

// 删除包请求
export interface DeletePackageRequest {
  ID: number
}

// 通用响应
export interface CommonResponse {
  code: number
  data: unknown
  msg: string
}
