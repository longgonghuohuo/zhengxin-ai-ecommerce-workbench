import React from 'react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Badge } from '@/components/ui/badge'
import { Calendar, Type, FileText, Settings } from 'lucide-react'

interface KnowledgeBaseInfo {
  name?: string
  description?: string
  collectionName?: string
  status?: number
  documentCount?: number
  CreatedAt?: string
}

interface KnowledgeBaseOverviewProps {
  knowledgeBase?: KnowledgeBaseInfo
  isLoading: boolean
  error?: unknown
}

export const KnowledgeBaseOverview: React.FC<KnowledgeBaseOverviewProps> = ({
  knowledgeBase,
  isLoading,
  error,
}) => {
  // 格式化日期
  const formattedCreatedDate = knowledgeBase?.CreatedAt
    ? new Date(knowledgeBase.CreatedAt).toLocaleDateString()
    : '未知'

  // 渲染错误信息
  const renderError = (error: unknown) => (
    <div className="p-4 bg-red-50 text-red-800 rounded-md">
      {error instanceof Error ? error.message : '加载统计信息出错'}
    </div>
  )

  return (
    <Card>
      <CardHeader>
        <CardTitle>知识库概况</CardTitle>
        <CardDescription>此知识库的基本信息和统计数据</CardDescription>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="space-y-2">
            <Skeleton className="h-4 w-1/4" />
            <Skeleton className="h-4 w-1/3" />
          </div>
        ) : error ? (
          renderError(error)
        ) : knowledgeBase ? (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-x-4 gap-y-4">
            <div className="flex items-start">
              <Type className="h-4 w-4 mr-2 mt-0.5 text-muted-foreground flex-shrink-0" />
              <div>
                <dt className="font-medium text-muted-foreground">类型</dt>
                <dd>文档</dd>
              </div>
            </div>

            <div className="flex items-start">
              <FileText className="h-4 w-4 mr-2 mt-0.5 text-muted-foreground flex-shrink-0" />
              <div>
                <dt className="font-medium text-muted-foreground">文档数量</dt>
                <dd>{knowledgeBase.documentCount ?? '暂无'}</dd>
              </div>
            </div>

            <div className="flex items-start">
              <Settings className="h-4 w-4 mr-2 mt-0.5 text-muted-foreground flex-shrink-0" />
              <div>
                <dt className="font-medium text-muted-foreground">状态</dt>
                <dd>
                  {knowledgeBase.status === 1 ? (
                    <Badge
                      variant="outline"
                      className="bg-green-100 text-green-800 border-green-200"
                    >
                      启用
                    </Badge>
                  ) : knowledgeBase.status === 0 ? (
                    <Badge variant="outline" className="bg-red-100 text-red-800 border-red-200">
                      禁用
                    </Badge>
                  ) : (
                    <Badge
                      variant="outline"
                      className="bg-secondary text-muted-foreground border-border"
                    >
                      未设置
                    </Badge>
                  )}
                </dd>
              </div>
            </div>

            <div className="flex items-start">
              <Calendar className="h-4 w-4 mr-2 mt-0.5 text-muted-foreground flex-shrink-0" />
              <div>
                <dt className="font-medium text-muted-foreground">创建时间</dt>
                <dd>{formattedCreatedDate}</dd>
              </div>
            </div>
          </div>
        ) : (
          <p>没有可用的统计信息</p>
        )}
      </CardContent>
    </Card>
  )
}

export default KnowledgeBaseOverview
