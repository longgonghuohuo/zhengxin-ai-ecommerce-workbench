import { LucideIcon } from 'lucide-react'

export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH'

export interface ApiParameter {
  name: string
  type: string
  required: boolean
  description: string
}

export interface ApiEndpoint {
  id: string
  title: string
  method: HttpMethod
  path: string
  description: string
  parameters?: ApiParameter[]
  requestBody?: string
  responseExample?: string
  curlExample: string
}

export interface ApiSection {
  id: string
  title: string
  icon: LucideIcon
  description: string
  endpoints: ApiEndpoint[]
}

export interface ApiDocumentationConfig {
  title: string
  description: string
  baseUrl: string
  sections: ApiSection[]
  headerActions?: React.ReactNode
}

export interface CopyHandler {
  (text: string, message: string): void
}
