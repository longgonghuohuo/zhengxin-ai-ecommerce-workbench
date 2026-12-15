import React from 'react'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Badge } from '@/components/ui/badge'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import {
  Server,
  Link,
  Zap,
  Calendar,
  Activity,
  User,
  Building
} from 'lucide-react'
import { formatDate } from '@/utils/format'
import type { McpServer } from '../types'

interface ServerDetailProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  server: McpServer | null
}

export function ServerDetail({ open, onOpenChange, server }: ServerDetailProps) {
  if (!server) return null

  // 获取状态显示信息
  const getStatusInfo = (status: number) => {
    return status === 1
      ? { label: '正常', color: 'bg-green-500', variant: 'default' as const }
      : { label: '异常', color: 'bg-muted', variant: 'secondary' as const }
  }


  // 获取连接类型显示信息
  const getConnectionTypeInfo = (type: string) => {
    switch (type) {
      case 'sse':
        return { label: 'SSE (Server-Sent Events)', color: 'text-primary' }
      case 'streamableHttp':
        return { label: '流式HTTP', color: 'text-primary' }
      default:
        return { label: type, color: 'text-muted-foreground' }
    }
  }

  const statusInfo = getStatusInfo(server.status)
  const connectionTypeInfo = getConnectionTypeInfo(server.connectionType)

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-[800px] sm:w-[900px] sm:max-w-[900px] max-w-none overflow-y-auto px-6">
        <SheetHeader className="space-y-3">
          <SheetTitle className="flex items-center text-xl">
            <Server className="mr-2 h-5 w-5" />
            MCP服务详情
          </SheetTitle>
          <SheetDescription>
            查看MCP服务器的详细配置信息和使用情况
          </SheetDescription>
        </SheetHeader>

        <div className="space-y-6 mt-6">
          {/* 基本信息和连接配置 - 两列布局 */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {/* 基本信息卡片 */}
            <Card>
              <CardHeader className="pb-3">
                <CardTitle className="flex items-center text-lg">
                  <User className="mr-2 h-4 w-4" />
                  基本信息
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                {/* 头像和名称 */}
                <div className="flex items-start space-x-4">
                  <Avatar className="w-14 h-14 flex-shrink-0">
                    <AvatarImage src={server.avatar} alt={server.name} />
                    <AvatarFallback className="bg-primary text-primary-foreground text-lg font-medium">
                      {server.name ? server.name.charAt(0).toUpperCase() : 'M'}
                    </AvatarFallback>
                  </Avatar>
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center space-x-3 mb-2">
                      <h3 className="text-lg font-semibold truncate">{server.name}</h3>
                      <div className="flex items-center space-x-2 flex-shrink-0">
                        <div
                          className={`w-2.5 h-2.5 rounded-full ${statusInfo.color}`}
                          title={statusInfo.label}
                        />
                        <Badge variant={statusInfo.variant} className="text-xs">{statusInfo.label}</Badge>
                      </div>
                    </div>
                    <p className="text-sm text-muted-foreground line-clamp-2">
                      {server.description || '暂无描述'}
                    </p>
                  </div>
                </div>

                <Separator />

                {/* 关键指标 */}
                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-1">
                    <div className="text-xs font-medium text-muted-foreground">使用次数</div>
                    <div className="flex items-center">
                      <Activity className="mr-1.5 h-4 w-4 text-primary" />
                      <span className="font-semibold text-lg">{server.usageCount || 0}</span>
                      <span className="text-xs text-muted-foreground ml-1">次</span>
                    </div>
                  </div>

                  <div className="space-y-1">
                    <div className="text-xs font-medium text-muted-foreground">组织ID</div>
                    <div className="flex items-center">
                      <Building className="mr-1.5 h-4 w-4 text-green-500" />
                      <span className="font-semibold">{server.orgID || 'N/A'}</span>
                    </div>
                  </div>

                  <div className="space-y-1">
                    <div className="text-xs font-medium text-muted-foreground">服务类型</div>
                    <Badge variant="outline" className="text-xs">{server.type}</Badge>
                  </div>

                </div>
              </CardContent>
            </Card>

            {/* 连接配置卡片 */}
            <Card>
              <CardHeader className="pb-3">
                <CardTitle className="flex items-center text-lg">
                  <Link className="mr-2 h-4 w-4" />
                  连接配置
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-2">
                  <div className="text-xs font-medium text-muted-foreground">连接类型</div>
                  <div className="flex items-center">
                    <Zap className={`mr-2 h-4 w-4 ${connectionTypeInfo.color}`} />
                    <span className="text-sm">{connectionTypeInfo.label}</span>
                  </div>
                </div>

                <div className="space-y-2">
                  <div className="text-xs font-medium text-muted-foreground">访问地址</div>
                  <div className="p-3 bg-muted rounded-md">
                    <code className="text-xs break-all">{server.endpointUrl}</code>
                  </div>
                </div>

                {/* 时间信息 */}
                <div className="space-y-3 pt-4 border-t">
                  <div className="text-sm font-medium text-muted-foreground">时间信息</div>
                  <div className="space-y-2">
                    <div className="flex justify-between text-xs">
                      <span className="text-muted-foreground">创建时间</span>
                      <span>{formatDate(server.CreatedAt)}</span>
                    </div>
                    <div className="flex justify-between text-xs">
                      <span className="text-muted-foreground">更新时间</span>
                      <span>{formatDate(server.UpdatedAt)}</span>
                    </div>
                    {server.lastCheckTime && (
                      <div className="flex justify-between text-xs">
                        <span className="text-muted-foreground">最后检查</span>
                        <span>{formatDate(server.lastCheckTime)}</span>
                      </div>
                    )}
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 工具信息卡片 - 全宽 */}
          {server.toolsList && server.toolsList !== '[]' && (
            <Card>
              <CardHeader className="pb-3">
                <CardTitle className="flex items-center text-lg">
                  <Activity className="mr-2 h-4 w-4" />
                  工具信息
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  <div className="space-y-2">
                    <div className="text-xs font-medium text-muted-foreground">工具列表</div>
                    <div className="space-y-2">
                      {(() => {
                        try {
                          let toolsArray = [];

                          if (!server.toolsList) return <div className="text-sm text-muted-foreground">暂无工具列表</div>;

                          if (Array.isArray(server.toolsList)) {
                            toolsArray = server.toolsList;
                          } else if (typeof server.toolsList === 'string') {
                            toolsArray = JSON.parse(server.toolsList);
                          } else {
                            toolsArray = [server.toolsList];
                          }

                          if (!Array.isArray(toolsArray) || toolsArray.length === 0) {
                            return <div className="text-sm text-muted-foreground">暂无工具列表</div>;
                          }

                          return toolsArray.map((tool, index) => (
                            <div key={index} className="p-3 bg-muted rounded-md border">
                              <div className="flex items-start justify-between mb-2">
                                <h4 className="font-medium text-sm text-foreground">{tool.name || `工具 ${index + 1}`}</h4>
                                <Badge variant="secondary" className="text-xs">#{index + 1}</Badge>
                              </div>
                              {tool.description && (
                                <p className="text-xs text-muted-foreground mb-2">{tool.description}</p>
                              )}
                              {tool.parameters && Object.keys(tool.parameters).length > 0 && (
                                <div className="mt-2">
                                  <div className="text-xs font-medium text-muted-foreground mb-1">参数:</div>
                                  <pre className="text-xs bg-background p-2 rounded border overflow-x-auto">
                                    {JSON.stringify(tool.parameters, null, 2)}
                                  </pre>
                                </div>
                              )}
                            </div>
                          ));
                        } catch (error) {
                          return (
                            <div className="p-3 bg-muted rounded-md">
                              <div className="text-sm text-destructive">工具列表格式错误</div>
                              <pre className="text-xs mt-2 overflow-x-auto">
                                {typeof server.toolsList === 'string' ? server.toolsList : JSON.stringify(server.toolsList, null, 2)}
                              </pre>
                            </div>
                          );
                        }
                      })()}
                    </div>
                  </div>

                  {server.toolsListUpdatedAt && (
                    <div className="space-y-1">
                      <div className="text-xs font-medium text-muted-foreground">工具列表更新时间</div>
                      <div className="flex items-center text-xs text-muted-foreground">
                        <Calendar className="mr-1.5 h-3 w-3" />
                        {formatDate(server.toolsListUpdatedAt)}
                      </div>
                    </div>
                  )}
                </div>
              </CardContent>
            </Card>
          )}
        </div>
      </SheetContent>
    </Sheet>
  )
}