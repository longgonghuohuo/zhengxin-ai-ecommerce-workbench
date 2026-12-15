{{if .Fields -}}
// Based on Go model.{{.StructName}}
export interface {{.StructName}}Response {
{{- if .GvaModel}}
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt?: string
{{- end}}
{{- range .Fields}}
{{- if eq .FieldType "bool"}}
  {{.FieldJson}}: boolean{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "int"}}
  {{.FieldJson}}: number{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "float64"}}
  {{.FieldJson}}: number{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "string"}}
  {{.FieldJson}}: string{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "*string"}}
  {{.FieldJson}}?: string | null{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "*int"}}
  {{.FieldJson}}?: number | null{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "time.Time"}}
  {{.FieldJson}}: string{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else}}
  {{.FieldJson}}: any{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- end}}
{{- end}}
}

// Based on Go request.Create{{.StructName}}
export interface Create{{.StructName}}Request {
{{- range .Fields}}
{{- $isSystemField := or (eq .FieldJson "ID") (eq .FieldJson "CreatedAt") (eq .FieldJson "UpdatedAt") (eq .FieldJson "DeletedAt")}}
{{- if not $isSystemField}}
{{- if eq .FieldType "bool"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: boolean{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "int"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: number{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "float64"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: number{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "string"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: string{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "*string"}}
  {{.FieldJson}}?: string | null{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "*int"}}
  {{.FieldJson}}?: number | null{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "time.Time"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: string{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: any{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- end}}
{{- end}}
{{- end}}
}

// Based on Go request.Update{{.StructName}}
export interface Update{{.StructName}}Request {
{{- if .PrimaryField}}
  {{.PrimaryField.FieldJson}}: {{if eq .PrimaryField.FieldType "string"}}string{{else}}number{{end}}{{if .PrimaryField.FieldDesc}} // {{.PrimaryField.FieldDesc}}{{end}}
{{- else}}
  ID: number
{{- end}}
{{- range .Fields}}
{{- $isSystemField := or (eq .FieldJson "ID") (eq .FieldJson "CreatedAt") (eq .FieldJson "UpdatedAt") (eq .FieldJson "DeletedAt")}}
{{- $isPrimaryField := and $.PrimaryField (eq .FieldJson $.PrimaryField.FieldJson)}}
{{- if and (not $isSystemField) (not $isPrimaryField)}}
{{- if eq .FieldType "bool"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: boolean{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "int"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: number{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "float64"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: number{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "string"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: string{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "*string"}}
  {{.FieldJson}}?: string | null{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "*int"}}
  {{.FieldJson}}?: number | null{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else if eq .FieldType "time.Time"}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: string{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- else}}
  {{.FieldJson}}{{if not .Require}}?{{end}}: any{{if .FieldDesc}} // {{.FieldDesc}}{{end}}
{{- end}}
{{- end}}
{{- end}}
}

// Based on Go request.{{.StructName}}Search
export interface {{.StructName}}ListRequest {
  page: number
  pageSize: number
{{- if .GvaModel}}
  StartCreatedAt?: string
  EndCreatedAt?: string
{{- end}}
{{- range .Fields}}
{{- if .FieldSearchType}}
{{- if eq .FieldType "time.Time"}}
  Start{{.FieldName}}?: string
  End{{.FieldName}}?: string
{{- else}}
  {{.FieldJson}}?: {{if eq .FieldType "bool"}}boolean{{else if eq .FieldType "int"}}number{{else if eq .FieldType "float64"}}number{{else if eq .FieldType "*string"}}string | null{{else if eq .FieldType "*int"}}number | null{{else}}string{{end}}
{{- end}}
{{- end}}
{{- end}}
}

{{- else -}}
// Based on Go model.{{.PackageName | title}}
export interface {{.PackageName | title}}Response {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name?: string | null
  description?: string | null
}

// Based on Go request.Create{{.PackageName | title}}
export interface Create{{.PackageName | title}}Request {
  name: string
  description?: string | null
}

// Based on Go request.Update{{.PackageName | title}}
export interface Update{{.PackageName | title}}Request {
  ID: number
  name: string
  description?: string | null
}

// Based on Go request.{{.PackageName | title}}Search
export interface {{.PackageName | title}}ListRequest {
  page: number
  pageSize: number
  name?: string | null
}
{{- end}}

// {{.PackageName | title}} types
{{- if .Fields}}
export type {{.StructName}}Type = string
{{- else}}
export type {{.PackageName | title}}Type = string
{{- end}} 