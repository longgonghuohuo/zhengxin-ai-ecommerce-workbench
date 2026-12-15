import { ApiDocumentationConfig, ApiSection, ApiEndpoint, HttpMethod } from './types'

/**
 * 创建API端点配置的辅助函数
 */
export function createApiEndpoint(config: {
  id: string
  title: string
  method: HttpMethod
  path: string
  description: string
  parameters?: Array<{
    name: string
    type: string
    required: boolean
    description: string
  }>
  curlExample: string
}): ApiEndpoint {
  return {
    id: config.id,
    title: config.title,
    method: config.method,
    path: config.path,
    description: config.description,
    parameters: config.parameters,
    curlExample: config.curlExample,
  }
}

/**
 * 创建cURL示例的辅助函数
 */
export function createCurlExample(config: {
  method: HttpMethod
  path: string
  headers?: Record<string, string>
  data?: string | object
  queryParams?: Record<string, string>
}): string {
  const { method, path, headers = {}, data, queryParams } = config

  let url = `\${baseUrl}${path}`

  // 添加查询参数
  if (queryParams && Object.keys(queryParams).length > 0) {
    const params = new URLSearchParams(queryParams).toString()
    url += `?${params}`
  }

  let curlCommand = `curl -X ${method} "${url}"`

  // 添加默认认证头
  const defaultHeaders: Record<string, string> = {
    Authorization: 'Bearer YOUR_API_KEY',
    ...headers,
  }

  // 如果有请求体，添加Content-Type
  if (data && method !== 'GET') {
    defaultHeaders['Content-Type'] = 'application/json'
  }

  // 添加请求头
  Object.entries(defaultHeaders).forEach(([key, value]) => {
    curlCommand += ` \\\\\n  -H "${key}: ${value}"`
  })

  // 添加请求体
  if (data && method !== 'GET') {
    const dataString = typeof data === 'string' ? data : JSON.stringify(data, null, 2)
    curlCommand += ` \\\\\n  -d '${dataString}'`
  }

  return curlCommand
}

/**
 * 创建标准的认证参数
 */
export function createAuthParameters() {
  return [
    {
      name: 'Authorization',
      type: 'string',
      required: true,
      description: 'Bearer token for API authentication',
    },
  ]
}
