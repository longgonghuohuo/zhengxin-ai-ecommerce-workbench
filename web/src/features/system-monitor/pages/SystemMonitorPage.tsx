import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Switch } from '@/components/ui/switch'
import { Progress } from '@/components/ui/progress'
import {
  RefreshCwIcon,
  ServerIcon,
  CpuIcon,
  HardDriveIcon,
  MemoryStickIcon,
  SettingsIcon,
  AlertTriangleIcon,
  CheckCircleIcon,
  XCircleIcon,
} from 'lucide-react'
import { CircularProgress } from '../components/CircularProgress'
import { useSystemMonitor, useSystemStats } from '../hooks/useSystemMonitor'
import { formatMbToGb, getProgressColors, formatCpuUsage } from '../api'

export default function SystemMonitorPage() {
  const {
    serverState,
    loading,
    autoRefresh,
    refreshInterval,
    refreshServerState,
    toggleAutoRefresh,
    handleReloadSystem,
    reloading,
  } = useSystemMonitor()

  const stats = useSystemStats(serverState)

  // 获取健康状态颜色和图标
  const getHealthBadge = () => {
    switch (stats.healthLevel) {
      case 'good':
        return (
          <Badge variant="default" className="bg-green-500 hover:bg-green-600">
            <CheckCircleIcon className="w-3 h-3 mr-1" />
            良好
          </Badge>
        )
      case 'warning':
        return (
          <Badge variant="secondary" className="bg-yellow-500 hover:bg-yellow-600 text-white">
            <AlertTriangleIcon className="w-3 h-3 mr-1" />
            警告
          </Badge>
        )
      case 'danger':
        return (
          <Badge variant="destructive">
            <XCircleIcon className="w-3 h-3 mr-1" />
            危险
          </Badge>
        )
    }
  }

  return (
    <div className="space-y-6">
      {/* 页面标题和操作 */}
      <PageHeader title="系统监控" description="实时监控服务器状态">
        {/* 系统健康状态 */}
        {serverState && getHealthBadge()}

        {/* 自动刷新开关 */}
        <div className="flex items-center gap-2">
          <span className="text-sm">自动刷新</span>
          <Switch checked={autoRefresh} onCheckedChange={toggleAutoRefresh} />
        </div>

        {/* 手动刷新按钮 */}
        <Button variant="outline" size="sm" onClick={refreshServerState} disabled={loading}>
          <RefreshCwIcon className={`w-4 h-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
          刷新
        </Button>

        {/* 重载系统按钮 */}
        <Button variant="outline" size="sm" onClick={handleReloadSystem} disabled={reloading}>
          <SettingsIcon className={`w-4 h-4 mr-2 ${reloading ? 'animate-spin' : ''}`} />
          重载系统
        </Button>
      </PageHeader>

      {/* 系统监控内容 */}
      {loading ? (
        <div className="grid gap-6 md:grid-cols-2">
          {[...Array(4)].map((_, i) => (
            <Card key={i}>
              <CardHeader>
                <div className="h-6 bg-muted rounded animate-pulse" />
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  <div className="h-4 bg-muted rounded animate-pulse" />
                  <div className="h-4 bg-muted rounded animate-pulse w-3/4" />
                  <div className="h-20 bg-muted rounded animate-pulse" />
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      ) : serverState ? (
        <>
          {/* 第一行：运行时信息和磁盘信息 */}
          <div className="grid gap-6 md:grid-cols-2">
            {/* 运行时信息 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <ServerIcon className="w-5 h-5" />
                  运行时信息
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="grid grid-cols-2 gap-4 text-sm">
                  <div>
                    <span className="text-muted-foreground">操作系统:</span>
                    <span className="ml-2 font-medium">{serverState.os.goos}</span>
                  </div>
                  <div>
                    <span className="text-muted-foreground">CPU核心:</span>
                    <span className="ml-2 font-medium">{serverState.os.numCpu}</span>
                  </div>
                  <div>
                    <span className="text-muted-foreground">编译器:</span>
                    <span className="ml-2 font-medium">{serverState.os.compiler}</span>
                  </div>
                  <div>
                    <span className="text-muted-foreground">Go版本:</span>
                    <span className="ml-2 font-medium">{serverState.os.goVersion}</span>
                  </div>
                  <div className="col-span-2">
                    <span className="text-muted-foreground">协程数量:</span>
                    <span className="ml-2 font-medium">{serverState.os.numGoroutine}</span>
                  </div>
                </div>
              </CardContent>
            </Card>

            {/* 磁盘信息 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <HardDriveIcon className="w-5 h-5" />
                  磁盘使用情况
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4 max-h-80 overflow-y-auto">
                {serverState.disk && serverState.disk.length > 0 ? (
                  serverState.disk.map((disk, index) => (
                    <div key={index} className="space-y-2">
                      <div className="flex items-center justify-between">
                        <div className="space-y-1">
                          <div className="text-sm font-medium">{disk.mountPoint}</div>
                          <div className="text-xs text-muted-foreground">
                            {formatMbToGb(disk.usedMb)}GB / {formatMbToGb(disk.totalMb)}GB
                          </div>
                        </div>
                        <CircularProgress
                          percentage={disk.usedPercent}
                          size="small"
                          colors={getProgressColors()}
                        />
                      </div>
                      {index < serverState.disk.length - 1 && (
                        <div className="border-b border-border" />
                      )}
                    </div>
                  ))
                ) : (
                  <div className="text-center py-4 text-muted-foreground text-sm">
                    暂无磁盘信息
                  </div>
                )}
              </CardContent>
            </Card>
          </div>

          {/* 第二行：CPU和内存 */}
          <div className="grid gap-6 md:grid-cols-2">
            {/* CPU信息 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <CpuIcon className="w-5 h-5" />
                  CPU使用情况
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="text-sm text-muted-foreground">
                  物理核心数: {serverState.cpu.cores}
                </div>
                <div className="space-y-3 max-h-60 overflow-y-auto">
                  {serverState.cpu.cpus.map((usage, index) => (
                    <div key={index} className="space-y-1">
                      <div className="flex justify-between text-sm">
                        <span>核心 {index}</span>
                        <span className="font-medium">{formatCpuUsage(usage)}</span>
                      </div>
                      <Progress value={usage} className="h-2" />
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>

            {/* 内存信息 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <MemoryStickIcon className="w-5 h-5" />
                  内存使用情况
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="flex items-center justify-between">
                  <div className="space-y-2">
                    <div className="grid grid-cols-2 gap-4 text-sm">
                      <div>
                        <span className="text-muted-foreground">总内存(MB):</span>
                        <span className="ml-2 font-medium">{serverState.ram.totalMb}</span>
                      </div>
                      <div>
                        <span className="text-muted-foreground">已用(MB):</span>
                        <span className="ml-2 font-medium">{serverState.ram.usedMb}</span>
                      </div>
                      <div>
                        <span className="text-muted-foreground">总内存(GB):</span>
                        <span className="ml-2 font-medium">
                          {formatMbToGb(serverState.ram.totalMb)}
                        </span>
                      </div>
                      <div>
                        <span className="text-muted-foreground">已用(GB):</span>
                        <span className="ml-2 font-medium">
                          {formatMbToGb(serverState.ram.usedMb)}
                        </span>
                      </div>
                    </div>
                  </div>
                  <CircularProgress
                    percentage={serverState.ram.usedPercent}
                    colors={getProgressColors()}
                  />
                </div>
              </CardContent>
            </Card>
          </div>
        </>
      ) : (
        <div className="text-center py-12">
          <p className="text-muted-foreground">无法获取服务器状态</p>
        </div>
      )}
    </div>
  )
}
