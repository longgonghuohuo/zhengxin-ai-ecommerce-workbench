import { AlertCircle, ShieldAlert } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { parseCustomerIntelligenceError } from '../api'

interface CustomerErrorStateProps {
  error: unknown
  onRetry?: () => void
}

const titles = {
  permission_denied: '没有查看权限',
  not_found: '没有找到对应数据',
  pending: '对象仍待人工确认',
  stale: '数据已过期',
  source_missing: '数据来源缺失',
  service_unavailable: '共享客户数据服务不可用',
  invalid_response: '共享服务响应不符合合同',
  invalid_request: '请求参数有误',
  session_scope_mismatch: '会话不属于当前用户',
  conflict: '审核版本已发生变化',
} as const

export const CustomerErrorState = ({ error, onRetry }: CustomerErrorStateProps) => {
  const detail = parseCustomerIntelligenceError(error)
  const Icon = detail.kind === 'permission_denied' ? ShieldAlert : AlertCircle

  return (
    <div className="py-16 text-center">
      <Icon className="mx-auto h-8 w-8 text-destructive/60" />
      <p className="mt-3 text-sm font-medium">{titles[detail.kind]}</p>
      <p className="mt-1 text-sm text-muted-foreground">{detail.message}</p>
      {detail.request_id ? (
        <p className="mt-2 font-mono text-xs text-muted-foreground">
          request_id: {detail.request_id}
        </p>
      ) : null}
      {onRetry && detail.retryable ? (
        <Button variant="outline" size="sm" className="mt-4" onClick={onRetry}>
          重试
        </Button>
      ) : null}
    </div>
  )
}
