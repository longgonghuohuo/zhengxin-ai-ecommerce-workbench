import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  {{.StructName}}Response,
  Create{{.StructName}}Request,
  Update{{.StructName}}Request,
  {{.StructName}}ListRequest
} from '../types'

// @Tags {{.StructName}}
// @Summary 创建{{.Description}}
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.{{.StructName}} true "创建{{.Description}}"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /{{.Abbreviation}}/create{{.StructName}} [post]
export const create{{.StructName}} = async (data: Create{{.StructName}}Request): Promise<{{.StructName}}Response> => {
  return service.post(`/{{.Abbreviation}}/create{{.StructName}}`, data)
}

// @Tags {{.StructName}}
// @Summary 删除{{.Description}}
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.{{.StructName}} true "删除{{.Description}}"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /{{.Abbreviation}}/delete{{.StructName}} [delete]
export const delete{{.StructName}} = async ({{.PrimaryField.FieldJson}}: {{if eq .PrimaryField.FieldType "string"}}string{{else}}number{{end}}): Promise<void> => {
  return service.delete(`/{{.Abbreviation}}/delete{{.StructName}}`, { params: { {{.PrimaryField.FieldJson}} } })
}

// @Tags {{.StructName}}
// @Summary 批量删除{{.Description}}
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除{{.Description}}"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /{{.Abbreviation}}/delete{{.StructName}}ByIds [delete]
export const delete{{.StructName}}ByIds = async ({{.PrimaryField.FieldJson}}s: {{if eq .PrimaryField.FieldType "string"}}string{{else}}number{{end}}[]): Promise<void> => {
  return service.delete(`/{{.Abbreviation}}/delete{{.StructName}}ByIds`, { params: { {{.PrimaryField.FieldJson}}s } })
}

// @Tags {{.StructName}}
// @Summary 更新{{.Description}}
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.{{.StructName}} true "更新{{.Description}}"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /{{.Abbreviation}}/update{{.StructName}} [put]
export const update{{.StructName}} = async (data: Update{{.StructName}}Request): Promise<{{.StructName}}Response> => {
  return service.put(`/{{.Abbreviation}}/update{{.StructName}}`, data)
}

// @Tags {{.StructName}}
// @Summary 用id查询{{.Description}}
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query model.{{.StructName}} true "用id查询{{.Description}}"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /{{.Abbreviation}}/find{{.StructName}} [get]
export const find{{.StructName}} = async ({{.PrimaryField.FieldJson}}: {{if eq .PrimaryField.FieldType "string"}}string{{else}}number{{end}}): Promise<{{.StructName}}Response> => {
  return service.get(`/{{.Abbreviation}}/find{{.StructName}}`, { params: { {{.PrimaryField.FieldJson}} } })
}

// @Tags {{.StructName}}
// @Summary 分页获取{{.Description}}列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "分页获取{{.Description}}列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /{{.Abbreviation}}/get{{.StructName}}List [get]
export const get{{.StructName}}List = async (params: {{.StructName}}ListRequest): Promise<PageResult<{{.StructName}}Response>> => {
  return service.get(`/{{.Abbreviation}}/get{{.StructName}}List`, { params })
}

{{if .HasDataSource}}
// @Tags {{.StructName}}
// @Summary 获取数据源
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /{{.Abbreviation}}/find{{.StructName}}DataSource [get]
export const get{{.StructName}}DataSource = async (): Promise<Record<string, { label: string; value: any }[]>> => {
  return service.get(`/{{.Abbreviation}}/get{{.StructName}}DataSource`)
}
{{end}}

// @Tags {{.StructName}}
// @Summary 不需要鉴权的{{.Description}}接口
// @Accept application/json
// @Produce application/json
// @Param data query request.{{.StructName}}Search true "分页获取{{.Description}}列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /{{.Abbreviation}}/get{{.StructName}}Public [get]
export const get{{.StructName}}Public = async (): Promise<any> => {
  return service.get(`/{{.Abbreviation}}/get{{.StructName}}Public`)
} 