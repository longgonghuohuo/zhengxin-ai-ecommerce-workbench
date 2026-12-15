/* 基础项目结构 */

export interface NuwaModel {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt: string
}

// 字典详情项类型
export interface SysDictionaryDetail {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  label: string
  value: string
  extend: string
  status: boolean
  sort: number
  sysDictionaryID: number
}

// 字典类型
export interface SysDictionary {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  type: string
  status: boolean
  desc: string
  sysDictionaryDetails: SysDictionaryDetail[]
}

// API响应类型
export interface DictionaryApiResponse {
  code: number
  data: {
    resysDictionary: SysDictionary
  }
  msg: string
}

// 字典选项类型
export interface DictOption {
  label: string
  value: string
  extend?: string
}
