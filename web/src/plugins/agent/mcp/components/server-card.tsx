import React from 'react'
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Edit,
  Trash2,
  RefreshCw,
  Eye,
  Activity,
  Building,
  Server,
  ArrowUpRight,
  MoreVertical,
} from 'lucide-react'
import type { McpServer } from '../types'

interface ServerCardProps {
  server: McpServer
  onEdit: (server: McpServer) => void
  onDelete: (server: McpServer) => void
  onRefresh: (server: McpServer) => void
  onView: (server: McpServer) => void
}

export function ServerCard({ server, onEdit, onDelete, onRefresh, onView }: ServerCardProps) {
  // 获取连接类型标签样式
  const getConnectionTypeVariant = (type: string) => {
    switch (type) {
      case 'sse':
        return 'default'
      case 'streamableHttp':
        return 'secondary'
      default:
        return 'outline'
    }
  }

  // 获取连接类型显示名称
  const getConnectionTypeName = (type: string) => {
    switch (type) {
      case 'sse':
        return 'SSE'
      case 'streamableHttp':
        return '流式HTTP'
      default:
        return type
    }
  }

  const getVisibilityLabel = (scope?: McpServer['visibilityScope']) => {
    return scope === 'private' ? '仅创建者可见' : '组织内可见'
  }

  const getRiskVariant = (
    riskLevel?: McpServer['riskLevel']
  ): 'default' | 'secondary' | 'destructive' => {
    switch (riskLevel) {
      case 'high':
        return 'destructive'
      case 'low':
        return 'secondary'
      default:
        return 'default'
    }
  }

  const getRiskLabel = (riskLevel?: McpServer['riskLevel']) => {
    switch (riskLevel) {
      case 'high':
        return '高风险'
      case 'low':
        return '低风险'
      default:
        return '中风险'
    }
  }

  return (
    <Card
      key={server.ID}
      className="overflow-hidden border border-border hover:shadow-md transition-all"
    >
      <CardHeader className="pb-2">
        <div className="flex items-start">
          <div className="flex-shrink-0 mr-3">
            <Avatar>
              <AvatarImage src={server.avatar || ''} alt={server.name || ''} />
              <AvatarFallback>{server.name?.charAt(0) || 'S'}</AvatarFallback>
            </Avatar>
          </div>
          <div className="flex-grow">
            <div className="flex items-center justify-between">
              <CardTitle className="flex items-center text-base">{server.name}</CardTitle>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="icon" className="h-6 w-6">
                    <MoreVertical className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onClick={() => onView(server)}>
                    <Eye className="mr-2 h-4 w-4" />
                    查看详情
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => onEdit(server)}>
                    <Edit className="mr-2 h-4 w-4" />
                    编辑
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => onRefresh(server)}>
                    <RefreshCw className="mr-2 h-4 w-4" />
                    刷新
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => onDelete(server)} className="text-destructive">
                    <Trash2 className="mr-2 h-4 w-4" />
                    删除
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
            <div className="text-sm text-muted-foreground mt-1">类型：{server.type || '未知'}</div>
          </div>
        </div>
      </CardHeader>
      <CardContent className="pb-2">
        <p className="text-sm text-muted-foreground mb-3 line-clamp-2">
          {server.description || '暂无描述'}
        </p>
        <div className="flex flex-wrap gap-1">
          {server.type && (
            <Badge variant="outline" className="text-xs">
              <Building className="mr-1 h-3 w-3" />
              {server.type}
            </Badge>
          )}
          {server.connectionType && (
            <Badge variant={getConnectionTypeVariant(server.connectionType)} className="text-xs">
              <Activity className="mr-1 h-3 w-3" />
              {getConnectionTypeName(server.connectionType)}
            </Badge>
          )}
          <Badge variant={server.status === 1 ? 'default' : 'destructive'} className="text-xs">
            <Server className="mr-1 h-3 w-3" />
            {server.status === 1 ? '正常' : '异常'}
          </Badge>
          <Badge variant="outline" className="text-xs">
            {getVisibilityLabel(server.visibilityScope)}
          </Badge>
          <Badge variant={getRiskVariant(server.riskLevel)} className="text-xs">
            {getRiskLabel(server.riskLevel)}
          </Badge>
        </div>
      </CardContent>
      <CardFooter className="pt-2">
        <Button onClick={() => onView(server)} className="w-full">
          <ArrowUpRight className="mr-2 h-4 w-4" />
          连接 MCP 服务器
        </Button>
      </CardFooter>
    </Card>
  )
}
