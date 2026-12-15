/**
 * 插件核心管理页面
 */

import { useState } from 'react'
import { PageContainer } from '@/components/layout'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Badge } from '@/components/ui/badge'
import { Progress } from '@/components/ui/progress'
import {
  Plus,
  Settings,
  Activity,
  Package,
  Play,
  Pause,
  Trash2,
  Upload,
  Download,
  RefreshCw,
  AlertTriangle,
  CheckCircle,
  XCircle,
  Clock,
} from 'lucide-react'
import {
  usePluginCore,
  usePluginList,
  usePluginStats,
  usePluginActions,
  usePluginEvents,
} from '../hooks/usePluginCore'
import { PluginStatus } from '../types'

export function PluginCorePage() {
  const [activeTab, setActiveTab] = useState('installed')
  const [showInstallDialog, setShowInstallDialog] = useState(false)

  const { state, plugins, activePlugins, status: managerStatus } = usePluginCore()

  const { plugins: installedPlugins, isLoading, refetch } = usePluginList()
  const { stats } = usePluginStats()
  const { events } = usePluginEvents()
  const actions = usePluginActions()

  const handleInstallSuccess = () => {
    setShowInstallDialog(false)
    refetch()
  }

  const getStatusIcon = (status: PluginStatus) => {
    switch (status) {
      case PluginStatus.Activated:
        return <CheckCircle className="h-4 w-4 text-green-500" />
      case PluginStatus.Deactivated:
      case PluginStatus.Installed:
        return <Pause className="h-4 w-4 text-yellow-500" />
      case PluginStatus.Error:
        return <XCircle className="h-4 w-4 text-red-500" />
      case PluginStatus.Loading:
        return <Clock className="h-4 w-4 text-primary" />
      default:
        return <AlertTriangle className="h-4 w-4 text-muted-foreground" />
    }
  }

  const getStatusColor = (status: PluginStatus) => {
    switch (status) {
      case PluginStatus.Activated:
        return 'bg-green-500'
      case PluginStatus.Deactivated:
      case PluginStatus.Installed:
        return 'bg-yellow-500'
      case PluginStatus.Error:
        return 'bg-red-500'
      case PluginStatus.Loading:
        return 'bg-primary'
      default:
        return 'bg-muted-foreground'
    }
  }

  return (
    <PageContainer
      title="插件核心管理"
      description="管理系统插件的安装、配置和运行状态"
      actions={
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={() => refetch()} disabled={isLoading}>
            <RefreshCw className={`h-4 w-4 mr-2 ${isLoading ? 'animate-spin' : ''}`} />
            刷新
          </Button>
          <Button onClick={() => setShowInstallDialog(true)} size="sm">
            <Plus className="h-4 w-4 mr-2" />
            安装插件
          </Button>
        </div>
      }
    >
      {/* 系统状态卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">管理器状态</CardTitle>
            <Activity className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="flex items-center space-x-2">
              <div
                className={`w-2 h-2 rounded-full ${
                  managerStatus === 'ready'
                    ? 'bg-green-500'
                    : managerStatus === 'error'
                      ? 'bg-red-500'
                      : 'bg-yellow-500'
                }`}
              />
              <span className="text-sm font-medium capitalize">
                {managerStatus === 'ready'
                  ? '运行中'
                  : managerStatus === 'error'
                    ? '错误'
                    : '初始化中'}
              </span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">已安装插件</CardTitle>
            <Package className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats?.total || plugins.size}</div>
            <p className="text-xs text-muted-foreground">
              激活 {stats?.active || activePlugins.size} 个
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">内存使用</CardTitle>
            <Activity className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">
              {stats?.memoryUsage ? `${stats.memoryUsage.toFixed(1)}MB` : '--'}
            </div>
            <Progress value={stats?.memoryUsage || 0} className="mt-2" />
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">CPU 使用率</CardTitle>
            <Activity className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">
              {stats?.cpuUsage ? `${stats.cpuUsage.toFixed(1)}%` : '--'}
            </div>
            <Progress value={stats?.cpuUsage || 0} className="mt-2" />
          </CardContent>
        </Card>
      </div>

      {/* 主要内容区域 */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-4">
        <TabsList>
          <TabsTrigger value="installed">已安装插件</TabsTrigger>
          <TabsTrigger value="stats">统计信息</TabsTrigger>
          <TabsTrigger value="events">事件日志</TabsTrigger>
          <TabsTrigger value="settings">系统设置</TabsTrigger>
        </TabsList>

        <TabsContent value="installed" className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle>已安装插件</CardTitle>
              <CardDescription>管理系统中已安装的插件</CardDescription>
            </CardHeader>
            <CardContent>
              {isLoading ? (
                <div className="text-center py-8">
                  <RefreshCw className="h-8 w-8 animate-spin mx-auto mb-2" />
                  <p>加载插件列表...</p>
                </div>
              ) : installedPlugins.length === 0 ? (
                <div className="text-center py-8">
                  <Package className="h-8 w-8 mx-auto mb-2 text-muted-foreground" />
                  <p className="text-muted-foreground">暂无已安装的插件</p>
                </div>
              ) : (
                <div className="space-y-4">
                  {installedPlugins.map((plugin) => (
                    <div
                      key={plugin.manifest.id}
                      className="flex items-center justify-between p-4 border rounded-lg"
                    >
                      <div className="flex items-center space-x-4">
                        {getStatusIcon(plugin.status)}
                        <div>
                          <h4 className="font-medium">{plugin.manifest.name}</h4>
                          <p className="text-sm text-muted-foreground">
                            {plugin.manifest.description}
                          </p>
                          <div className="flex items-center space-x-2 mt-1">
                            <Badge variant="outline">{plugin.manifest.version}</Badge>
                            <Badge
                              variant={
                                plugin.status === PluginStatus.Activated ? 'default' : 'secondary'
                              }
                            >
                              {plugin.status === PluginStatus.Activated ? '已激活' : '未激活'}
                            </Badge>
                          </div>
                        </div>
                      </div>
                      <div className="flex items-center space-x-2">
                        {plugin.status === PluginStatus.Activated ? (
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => actions.deactivate(plugin.manifest.id)}
                            disabled={actions.isDeactivating}
                          >
                            <Pause className="h-4 w-4 mr-2" />
                            停用
                          </Button>
                        ) : (
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => actions.activate(plugin.manifest.id)}
                            disabled={actions.isActivating}
                          >
                            <Play className="h-4 w-4 mr-2" />
                            激活
                          </Button>
                        )}
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => actions.uninstall(plugin.manifest.id)}
                          disabled={actions.isUninstalling}
                        >
                          <Trash2 className="h-4 w-4 mr-2" />
                          卸载
                        </Button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="stats" className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle>插件统计信息</CardTitle>
              <CardDescription>系统插件的详细统计数据</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div className="text-center p-4 border rounded-lg">
                  <div className="text-2xl font-bold text-green-600">{stats?.active || 0}</div>
                  <div className="text-sm text-muted-foreground">激活插件</div>
                </div>
                <div className="text-center p-4 border rounded-lg">
                  <div className="text-2xl font-bold text-yellow-600">{stats?.inactive || 0}</div>
                  <div className="text-sm text-muted-foreground">未激活插件</div>
                </div>
                <div className="text-center p-4 border rounded-lg">
                  <div className="text-2xl font-bold text-red-600">{stats?.error || 0}</div>
                  <div className="text-sm text-muted-foreground">错误插件</div>
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="events" className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle>事件日志</CardTitle>
              <CardDescription>插件系统的实时事件记录</CardDescription>
            </CardHeader>
            <CardContent>
              {events.length === 0 ? (
                <div className="text-center py-8">
                  <Activity className="h-8 w-8 mx-auto mb-2 text-muted-foreground" />
                  <p className="text-muted-foreground">暂无事件记录</p>
                </div>
              ) : (
                <div className="space-y-2 max-h-96 overflow-y-auto">
                  {events
                    .slice(-20)
                    .reverse()
                    .map((event, index) => (
                      <div
                        key={index}
                        className="flex items-center justify-between p-2 border rounded text-sm"
                      >
                        <div className="flex items-center space-x-2">
                          <div className={`w-2 h-2 rounded-full ${getStatusColor(event.type)}`} />
                          <span>{event.name}</span>
                        </div>
                        <span className="text-muted-foreground">
                          {new Date(event.timestamp).toLocaleTimeString()}
                        </span>
                      </div>
                    ))}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="settings" className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle>插件系统设置</CardTitle>
              <CardDescription>配置插件系统的全局设置和行为</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="space-y-2">
                  <label className="text-sm font-medium">最大插件数量</label>
                  <div className="text-sm text-muted-foreground">当前限制: 100 个插件</div>
                </div>

                <div className="space-y-2">
                  <label className="text-sm font-medium">自动加载</label>
                  <div className="text-sm text-muted-foreground">启动时自动加载已安装的插件</div>
                </div>

                <div className="space-y-2">
                  <label className="text-sm font-medium">沙箱模式</label>
                  <div className="text-sm text-muted-foreground">在隔离环境中运行插件</div>
                </div>

                <div className="space-y-2">
                  <label className="text-sm font-medium">热重载</label>
                  <div className="text-sm text-muted-foreground">开发模式下支持插件热重载</div>
                </div>
              </div>

              <div className="flex justify-end space-x-2 pt-4">
                <Button variant="outline">重置</Button>
                <Button>保存设置</Button>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </PageContainer>
  )
}
