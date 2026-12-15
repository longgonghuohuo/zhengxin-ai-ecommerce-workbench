import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Clock, User, Globe, Smartphone, AlertCircle, CheckCircle } from 'lucide-react'
import { formatDate } from '@/utils/format'
import type { OperationRecord } from '../types'

interface OperationRecordDetailProps {
  recordId: number | null
  record?: OperationRecord | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function OperationRecordDetail({
  recordId,
  record: passedRecord,
  open,
  onOpenChange,
}: OperationRecordDetailProps) {
  // 使用传入的record数据
  const record = passedRecord

  // Debug logs
  console.log('OperationRecordDetail:', { recordId, passedRecord, record })

  // 格式化延迟时间
  const formatLatency = (latency: string) => {
    if (!latency) return '-'
    // 将纳秒转换为毫秒
    const ms = parseInt(latency) / 1000000
    if (ms < 1) {
      return `${(ms * 1000).toFixed(0)}μs`
    } else if (ms < 1000) {
      return `${ms.toFixed(2)}ms`
    } else {
      return `${(ms / 1000).toFixed(2)}s`
    }
  }

  // 获取状态标签类型
  const getStatusBadgeVariant = (status: number) => {
    if (status >= 200 && status < 300) return 'default'
    if (status >= 300 && status < 400) return 'secondary'
    if (status >= 400 && status < 500) return 'destructive'
    if (status >= 500) return 'destructive'
    return 'outline'
  }

  // 获取方法标签颜色
  const getMethodBadgeVariant = (method: string) => {
    switch (method) {
      case 'GET':
        return 'default'
      case 'POST':
        return 'default'
      case 'PUT':
        return 'secondary'
      case 'DELETE':
        return 'destructive'
      case 'PATCH':
        return 'outline'
      default:
        return 'outline'
    }
  }

  // 格式化JSON
  const formatJSON = (jsonString: string) => {
    if (!jsonString) return ''
    try {
      const parsed = JSON.parse(jsonString)
      return JSON.stringify(parsed, null, 2)
    } catch {
      return jsonString
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-4xl max-w-[calc(100vw-2rem)] max-h-[90vh] flex flex-col overflow-hidden p-0">
        <DialogHeader className="px-6 pt-6 pb-2 flex-shrink-0">
          <DialogTitle>操作记录详情</DialogTitle>
          <DialogDescription>查看详细的操作记录信息，包括请求和响应数据</DialogDescription>
        </DialogHeader>

        <div className="flex-1 overflow-y-auto px-6">
          {!recordId ? (
            <div className="flex items-center justify-center py-8">
              <div className="text-muted-foreground">请选择一条记录查看详情</div>
            </div>
          ) : !record ? (
            <div className="flex items-center justify-center py-8">
              <div className="text-muted-foreground">暂无数据</div>
            </div>
          ) : (
            <div className="space-y-6 pb-6">
              {/* 基本信息 */}
              <Card>
                <CardHeader>
                  <CardTitle className="flex items-center gap-2">
                    <Globe className="h-5 w-5" />
                    请求信息
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">请求方法</label>
                      <div className="mt-1">
                        <Badge variant={getMethodBadgeVariant(record.method)}>
                          {record.method}
                        </Badge>
                      </div>
                    </div>
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">状态码</label>
                      <div className="mt-1">
                        <Badge variant={getStatusBadgeVariant(record.status)}>
                          {record.status >= 200 && record.status < 300 ? (
                            <CheckCircle className="mr-1 h-3 w-3" />
                          ) : (
                            <AlertCircle className="mr-1 h-3 w-3" />
                          )}
                          {record.status}
                        </Badge>
                      </div>
                    </div>
                  </div>

                  <div>
                    <label className="text-sm font-medium text-muted-foreground">请求路径</label>
                    <div className="mt-1 p-2 bg-muted rounded-md font-mono text-sm">
                      {record.path}
                    </div>
                  </div>

                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">请求IP</label>
                      <div className="mt-1 text-sm">{record.ip}</div>
                    </div>
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">响应时间</label>
                      <div className="mt-1 text-sm flex items-center gap-1">
                        <Clock className="h-3 w-3" />
                        {formatLatency(record.latency)}
                      </div>
                    </div>
                  </div>
                </CardContent>
              </Card>

              {/* 用户信息 */}
              <Card>
                <CardHeader>
                  <CardTitle className="flex items-center gap-2">
                    <User className="h-5 w-5" />
                    操作用户
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">用户名</label>
                      <div className="mt-1 text-sm">{record.user?.userName || '-'}</div>
                    </div>
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">昵称</label>
                      <div className="mt-1 text-sm">{record.user?.nickName || '-'}</div>
                    </div>
                  </div>
                </CardContent>
              </Card>

              {/* 时间信息 */}
              <Card>
                <CardHeader>
                  <CardTitle className="flex items-center gap-2">
                    <Clock className="h-5 w-5" />
                    时间信息
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">创建时间</label>
                      <div className="mt-1 text-sm">{formatDate(record.CreatedAt)}</div>
                    </div>
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">更新时间</label>
                      <div className="mt-1 text-sm">{formatDate(record.UpdatedAt)}</div>
                    </div>
                  </div>
                </CardContent>
              </Card>

              {/* User Agent */}
              {record.agent && (
                <Card>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                      <Smartphone className="h-5 w-5" />
                      User Agent
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="p-2 bg-muted rounded-md text-sm font-mono break-all">
                      {record.agent}
                    </div>
                  </CardContent>
                </Card>
              )}

              {/* 错误信息 */}
              {record.error_message && (
                <Card>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2 text-destructive">
                      <AlertCircle className="h-5 w-5" />
                      错误信息
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="p-2 bg-destructive/10 border border-destructive/20 rounded-md text-sm">
                      {record.error_message}
                    </div>
                  </CardContent>
                </Card>
              )}

              {/* 请求体 */}
              {record.body && record.body !== '{}' && (
                <Card>
                  <CardHeader>
                    <CardTitle>请求体</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <pre className="p-4 bg-muted rounded-md text-sm overflow-x-auto whitespace-pre-wrap">
                      {formatJSON(record.body)}
                    </pre>
                  </CardContent>
                </Card>
              )}

              {/* 响应体 */}
              {record.resp && (
                <Card>
                  <CardHeader>
                    <CardTitle>响应体</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <pre className="p-4 bg-muted rounded-md text-sm overflow-x-auto whitespace-pre-wrap max-h-96 overflow-y-auto">
                      {formatJSON(record.resp)}
                    </pre>
                  </CardContent>
                </Card>
              )}
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}
