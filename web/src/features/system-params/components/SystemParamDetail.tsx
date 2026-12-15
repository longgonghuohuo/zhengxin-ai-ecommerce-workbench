import React from 'react'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Clock, Key, FileText, Info, Code } from 'lucide-react'
import { useSystemParam } from '../hooks/useSystemParamQuery'
import type { SystemParam } from '../types'

interface SystemParamDetailProps {
  paramId: number | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function SystemParamDetail({ paramId, open, onOpenChange }: SystemParamDetailProps) {
  const { data: param, isLoading } = useSystemParam(paramId || 0)

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl max-h-[90vh]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Info className="h-5 w-5" />
            参数详情
          </DialogTitle>
          <DialogDescription>查看系统参数的详细信息和使用说明</DialogDescription>
        </DialogHeader>

        <ScrollArea className="max-h-[70vh]">
          {isLoading ? (
            <div className="flex items-center justify-center py-8">
              <div className="text-muted-foreground">加载中...</div>
            </div>
          ) : param ? (
            <div className="space-y-6">
              {/* 基本信息 */}
              <Card>
                <CardHeader>
                  <CardTitle className="text-lg flex items-center gap-2">
                    <FileText className="h-5 w-5" />
                    基本信息
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">参数名称</label>
                      <div className="mt-1 text-sm">{param.name}</div>
                    </div>
                    <div>
                      <label className="text-sm font-medium text-muted-foreground">参数键</label>
                      <div className="mt-1">
                        <Badge variant="outline" className="font-mono">
                          {param.key}
                        </Badge>
                      </div>
                    </div>
                  </div>

                  <div>
                    <label className="text-sm font-medium text-muted-foreground">参数说明</label>
                    <div className="mt-1 text-sm">{param.desc || '暂无说明'}</div>
                  </div>
                </CardContent>
              </Card>

              {/* 参数值 */}
              <Card>
                <CardHeader>
                  <CardTitle className="text-lg flex items-center gap-2">
                    <Key className="h-5 w-5" />
                    参数值
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="bg-secondary p-4 rounded-lg">
                    <pre className="text-sm whitespace-pre-wrap break-words">{param.value}</pre>
                  </div>
                </CardContent>
              </Card>

              {/* 使用说明 */}
              <Card className="bg-primary/10 border-primary/30">
                <CardHeader>
                  <CardTitle className="text-lg flex items-center gap-2">
                    <Code className="h-5 w-5" />
                    使用说明
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div>
                    <h4 className="font-medium mb-2">前端使用方式：</h4>
                    <div className="bg-primary/10 p-3 rounded font-mono text-sm">
                      <div>import &#123; getParams &#125; from '@/utils/params'</div>
                      <div className="mt-1">const value = await getParams("{param.key}")</div>
                    </div>
                  </div>

                  <div>
                    <h4 className="font-medium mb-2">后端使用方式：</h4>
                    <div className="bg-primary/10 p-3 rounded font-mono text-sm">
                      <div>
                        import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/service/system"
                      </div>
                      <div className="mt-1">
                        value := new(system.SysParamsService).GetSysParam("{param.key}")
                      </div>
                    </div>
                  </div>
                </CardContent>
              </Card>

              {/* 时间信息 */}
              <Card>
                <CardHeader>
                  <CardTitle className="text-lg flex items-center gap-2">
                    <Clock className="h-5 w-5" />
                    时间信息
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="grid grid-cols-2 gap-4 text-sm">
                    <div>
                      <label className="font-medium text-muted-foreground">创建时间</label>
                      <div className="mt-1">{formatDate(param.CreatedAt)}</div>
                    </div>
                    <div>
                      <label className="font-medium text-muted-foreground">更新时间</label>
                      <div className="mt-1">{formatDate(param.UpdatedAt)}</div>
                    </div>
                  </div>
                </CardContent>
              </Card>
            </div>
          ) : (
            <div className="flex items-center justify-center py-8">
              <div className="text-muted-foreground">参数不存在</div>
            </div>
          )}
        </ScrollArea>
      </DialogContent>
    </Dialog>
  )
}
