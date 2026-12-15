import { AlertTriangle, FlaskConical } from 'lucide-react'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import type { DataMode, SourceStatus } from '../types'
import { formatTimestamp } from './format'

interface DataBoundaryBannerProps {
  dataMode: DataMode
  sourceStatus?: SourceStatus
  dataAsOf?: string
}

export const DataBoundaryBanner = ({
  dataMode,
  sourceStatus,
  dataAsOf,
}: DataBoundaryBannerProps) => {
  if (dataMode === 'fixture') {
    return (
      <Alert>
        <FlaskConical className="h-4 w-4" />
        <AlertTitle>当前为合成数据</AlertTitle>
        <AlertDescription>
          仅用于第一阶段开发验证，不对应真实客户，也不会写入客户数据正本。
          {dataAsOf ? ` 示例截止时间：${formatTimestamp(dataAsOf)}。` : ''}
        </AlertDescription>
      </Alert>
    )
  }

  if (sourceStatus === 'stale' || sourceStatus === 'missing') {
    return (
      <Alert variant="destructive">
        <AlertTriangle className="h-4 w-4" />
        <AlertTitle>{sourceStatus === 'stale' ? '客户数据已过期' : '存在缺失来源'}</AlertTitle>
        <AlertDescription>
          页面不会把当前内容伪装成最新事实。
          {dataAsOf ? ` 数据截止到 ${formatTimestamp(dataAsOf)}。` : ''}
        </AlertDescription>
      </Alert>
    )
  }

  return null
}
