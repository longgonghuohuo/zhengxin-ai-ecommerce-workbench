import React from 'react'
import { Badge } from '@/components/ui/badge'
import { CodeExample } from './CodeExample'
import { ApiEndpoint as ApiEndpointType, CopyHandler } from './types'

interface ApiEndpointProps {
  endpoint: ApiEndpointType
  baseUrl: string
  onCopy: CopyHandler
}

const methodColorMap = {
  GET: 'default',
  POST: 'default',
  PUT: 'secondary',
  DELETE: 'destructive',
  PATCH: 'secondary',
} as const

export function ApiEndpoint({ endpoint, baseUrl, onCopy }: ApiEndpointProps) {
  const { title, method, path, description, parameters, curlExample } = endpoint

  return (
    <div id={endpoint.id} className="grid grid-cols-1 lg:grid-cols-2 gap-6">
      {/* 请求说明 */}
      <div className="space-y-4">
        <h3 className="text-lg font-semibold">{title}</h3>
        <div className="flex flex-col sm:flex-row sm:items-center gap-2">
          <Badge variant={methodColorMap[method]} className="font-mono w-fit">
            {method}
          </Badge>
          <code className="text-sm break-all">{path}</code>
        </div>
        <p className="text-muted-foreground text-sm">{description}</p>

        {parameters && parameters.length > 0 && (
          <div className="space-y-3">
            <h4 className="font-medium text-sm">{method === 'GET' ? '查询参数' : '请求参数'}</h4>
            <div className="space-y-2 text-sm">
              {parameters.map((param) => (
                <div key={param.name} className="border-l-2 border-muted pl-3">
                  <div className="flex flex-col sm:flex-row sm:justify-between gap-1">
                    <code className="font-mono text-xs sm:text-sm">{param.name}</code>
                    <span className="text-muted-foreground text-xs">{param.type}</span>
                  </div>
                  <p className="text-muted-foreground text-xs mt-1">
                    {param.description}
                    {param.required ? '（必需）' : '（可选）'}
                  </p>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>

      {/* 代码示例 */}
      <div className="space-y-4">
        <CodeExample
          title="cURL 示例"
          code={curlExample.replace(/\$\{baseUrl\}/g, baseUrl)}
          onCopy={onCopy}
          copyMessage={`${title}示例已复制`}
        />
      </div>
    </div>
  )
}
