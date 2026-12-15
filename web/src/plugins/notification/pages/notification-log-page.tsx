import { useState } from 'react'
import { Card, CardContent } from '@/components/ui/card'
import { PageHeader } from '@/components/ui/page-header'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { LogTable } from '../components'
import { useLogs } from '../hooks'

export const NotificationLogPage = () => {
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const { data: logResult, isLoading } = useLogs({ page, pageSize })

  return (
    <div className="space-y-4">
      <PageHeader title="通知记录" description="每次通知的发送结果（成功 / 部分 / 失败 / 去重跳过）" />

      <Card>
        <CardContent className="space-y-4 pt-6">
          <LogTable data={logResult?.list ?? []} loading={isLoading} />
          {(logResult?.total ?? 0) > 0 && (
            <CustomPagination
              current={page}
              pageSize={pageSize}
              total={logResult?.total ?? 0}
              disabled={isLoading}
              onChange={(nextPage, nextSize) => {
                setPage(nextPage)
                setPageSize(nextSize)
              }}
            />
          )}
        </CardContent>
      </Card>
    </div>
  )
}

export default NotificationLogPage
