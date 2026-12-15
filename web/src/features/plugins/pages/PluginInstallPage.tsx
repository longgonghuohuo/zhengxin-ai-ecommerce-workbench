import React, { useState, useCallback, useEffect } from 'react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Package,
  Download,
  Trash2,
  Settings,
  Search,
  Filter,
  RefreshCw,
  Upload,
  ExternalLink,
  Play,
  Square,
  AlertTriangle,
  CheckCircle,
  Pause,
  XCircle,
  Clock,
  AlertCircle,
  FileText,
  Archive,
} from 'lucide-react'
import { toast } from 'sonner'
import { PageContainer } from '@/components/layout'
import { PluginInstallDialog } from '../components/PluginInstallDialog'
import { usePluginInstall } from '../hooks/usePluginInstall'
import { useInstalledPlugins } from '../hooks/useInstalledPlugins'
import { getStatusColor, getStatusText } from '../api'
import type { PluginInstallRequest, InstalledPlugin } from '../types'

export default function PluginInstallPage() {
  const [activeTab, setActiveTab] = useState('install')
  const [showInstallDialog, setShowInstallDialog] = useState(false)
  const [selectedPlugin, setSelectedPlugin] = useState<InstalledPlugin | null>(null)

  console.log('showInstallDialog', showInstallDialog)

  const { installing, installResult, installPlugin, clearResult } = usePluginInstall()

  const {
    plugins: installedPlugins,
    loading: loadingPlugins,
    stats,
    activatePlugin,
    deactivatePlugin,
    uninstallPlugin,
    refreshPlugins,
    activating,
    deactivating,
    uninstalling,
  } = useInstalledPlugins()

  // 确保 installedPlugins 是数组
  const safeInstalledPlugins = Array.isArray(installedPlugins) ? installedPlugins : []

  // 处理安装
  const handleInstall = async (request: PluginInstallRequest) => {
    try {
      await installPlugin(request)
      setShowInstallDialog(false)
      // 刷新已安装插件列表
      await refreshPlugins()
    } catch (error) {
      console.error('安装失败:', error)
    }
  }

  // 处理激活/停用
  const handleTogglePlugin = async (plugin: InstalledPlugin) => {
    if (plugin.status === 'active') {
      await deactivatePlugin(plugin.id)
    } else {
      await activatePlugin(plugin.id)
    }
  }

  // 处理卸载
  const handleUninstall = async (plugin: InstalledPlugin) => {
    if (confirm(`确定要卸载插件 "${plugin.name}" 吗？此操作不可撤销。`)) {
      await uninstallPlugin(plugin.id)
    }
  }

  // 获取状态图标
  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'active':
        return <CheckCircle className="h-4 w-4 text-green-500" />
      case 'inactive':
        return <Pause className="h-4 w-4 text-yellow-500" />
      case 'error':
        return <XCircle className="h-4 w-4 text-red-500" />
      case 'installing':
        return <Clock className="h-4 w-4 text-primary" />
      default:
        return <AlertCircle className="h-4 w-4 text-muted-foreground" />
    }
  }

  return (
    <PageContainer
      title="插件安装"
      description="安装和管理系统插件，扩展平台功能"
      actions={
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={refreshPlugins} disabled={loadingPlugins}>
            <RefreshCw className={`h-4 w-4 mr-2 ${loadingPlugins ? 'animate-spin' : ''}`} />
            刷新
          </Button>
          <Button
            variant={'outline'}
            onClick={() => {
              console.log('安装插件按钮被点击')
              console.log('当前 showInstallDialog 状态:', showInstallDialog)
              setShowInstallDialog(true)
              console.log('设置 showInstallDialog 为 true')
            }}
            size="sm"
          >
            <Upload className="h-4 w-4 mr-2" />
            安装插件
          </Button>
        </div>
      }
    >
      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">已安装</CardTitle>
            <Package className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats?.total || 0}</div>
            <p className="text-xs text-muted-foreground">总计插件数量</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">已激活</CardTitle>
            <CheckCircle className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-green-600">{stats?.active || 0}</div>
            <p className="text-xs text-muted-foreground">正在运行的插件</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">未激活</CardTitle>
            <Pause className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-yellow-600">{stats?.inactive || 0}</div>
            <p className="text-xs text-muted-foreground">已安装但未激活</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">错误</CardTitle>
            <XCircle className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-red-600">{stats?.error || 0}</div>
            <p className="text-xs text-muted-foreground">运行异常的插件</p>
          </CardContent>
        </Card>
      </div>

      {/* 主要内容 */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-4">
        <TabsList>
          <TabsTrigger value="install">安装插件</TabsTrigger>
          <TabsTrigger value="installed">已安装插件</TabsTrigger>
        </TabsList>

        <TabsContent value="install" className="space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            {/* 文件上传安装 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Upload className="h-5 w-5" />
                  文件上传安装
                </CardTitle>
                <CardDescription>上传 ZIP 格式的插件包进行安装</CardDescription>
              </CardHeader>
              <CardContent>
                <Button
                  onClick={() => setShowInstallDialog(true)}
                  className="w-full"
                  disabled={installing}
                >
                  <Upload className="h-4 w-4 mr-2" />
                  选择插件文件
                </Button>
                <div className="mt-4 text-sm text-muted-foreground">
                  <p>支持的格式：</p>
                  <ul className="list-disc list-inside mt-1 space-y-1">
                    <li>ZIP 压缩包（最大 100MB）</li>
                    <li>包含标准插件目录结构</li>
                    <li>包含 manifest.json 配置文件</li>
                  </ul>
                </div>
              </CardContent>
            </Card>

            {/* URL 安装 */}
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Download className="h-5 w-5" />
                  URL 安装
                </CardTitle>
                <CardDescription>从网络地址下载并安装插件</CardDescription>
              </CardHeader>
              <CardContent>
                <Button
                  onClick={() => setShowInstallDialog(true)}
                  className="w-full"
                  variant="outline"
                  disabled={installing}
                >
                  <ExternalLink className="h-4 w-4 mr-2" />从 URL 安装
                </Button>
                <div className="mt-4 text-sm text-muted-foreground">
                  <p>支持的来源：</p>
                  <ul className="list-disc list-inside mt-1 space-y-1">
                    <li>GitHub 仓库链接</li>
                    <li>直接下载链接</li>
                    <li>插件市场链接</li>
                  </ul>
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 安装说明 */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <FileText className="h-5 w-5" />
                安装说明
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div>
                <h4 className="font-medium mb-2">插件包结构要求：</h4>
                <div className="bg-muted p-4 rounded-lg font-mono text-sm">
                  <div>plugin-name.zip</div>
                  <div>├── server/plugin/plugin-name/</div>
                  <div>│ ├── api/</div>
                  <div>│ ├── config/</div>
                  <div>│ ├── model/</div>
                  <div>│ ├── router/</div>
                  <div>│ └── service/</div>
                  <div>└── web/src/plugins/plugin-name/</div>
                  <div>│ ├── api/</div>
                  <div>│ ├── components/</div>
                  <div>│ ├── pages/</div>
                  <div>│ └── types/</div>
                </div>
              </div>

              <div>
                <h4 className="font-medium mb-2">安装流程：</h4>
                <ol className="list-decimal list-inside space-y-1 text-sm text-muted-foreground">
                  <li>上传或指定插件包</li>
                  <li>系统验证插件包格式</li>
                  <li>解压并安装到指定目录</li>
                  <li>注册插件到系统</li>
                  <li>可选择立即激活插件</li>
                </ol>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="installed" className="space-y-4">
          <Card>
            <CardHeader>
              <CardTitle>已安装插件</CardTitle>
              <CardDescription>管理系统中已安装的插件，可以激活、停用或卸载</CardDescription>
            </CardHeader>
            <CardContent>
              {loadingPlugins ? (
                <div className="text-center py-8">
                  <RefreshCw className="h-8 w-8 animate-spin mx-auto mb-2" />
                  <p>加载插件列表...</p>
                </div>
              ) : safeInstalledPlugins.length === 0 ? (
                <div className="text-center py-8">
                  <Package className="h-8 w-8 mx-auto mb-2 text-muted-foreground" />
                  <p className="text-muted-foreground">暂无已安装的插件</p>
                  <Button
                    className="mt-4"
                    onClick={() => {
                      setActiveTab('install')
                      setShowInstallDialog(true)
                    }}
                  >
                    <Upload className="h-4 w-4 mr-2" />
                    安装第一个插件
                  </Button>
                </div>
              ) : (
                <div className="space-y-4">
                  {safeInstalledPlugins.map((plugin: InstalledPlugin) => (
                    <div
                      key={plugin.id}
                      className="flex items-center justify-between p-4 border rounded-lg"
                    >
                      <div className="flex items-center space-x-4">
                        {getStatusIcon(plugin.status)}
                        <div className="flex-1">
                          <div className="flex items-center gap-2">
                            <h4 className="font-medium">{plugin.name}</h4>
                            <Badge variant="outline">{plugin.installedVersion}</Badge>
                            <Badge
                              variant={
                                getStatusColor(plugin.status) as
                                  | 'default'
                                  | 'destructive'
                                  | 'outline'
                                  | 'secondary'
                              }
                            >
                              {getStatusText(plugin.status)}
                            </Badge>
                          </div>
                          <p className="text-sm text-muted-foreground mt-1">{plugin.description}</p>
                          <div className="flex items-center gap-4 mt-2 text-xs text-muted-foreground">
                            <span>
                              安装时间: {new Date(plugin.installDate).toLocaleDateString()}
                            </span>
                            {plugin.lastActiveDate && (
                              <span>
                                最后活跃: {new Date(plugin.lastActiveDate).toLocaleDateString()}
                              </span>
                            )}
                          </div>
                          {plugin.errorMessage && (
                            <div className="mt-2">
                              <Alert variant="destructive">
                                <AlertCircle className="h-4 w-4" />
                                <AlertDescription className="text-xs">
                                  {plugin.errorMessage}
                                </AlertDescription>
                              </Alert>
                            </div>
                          )}
                        </div>
                      </div>

                      <div className="flex items-center space-x-2">
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => setSelectedPlugin(plugin)}
                        >
                          <Settings className="h-4 w-4 mr-2" />
                          配置
                        </Button>

                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => handleTogglePlugin(plugin)}
                          disabled={activating || deactivating}
                        >
                          {plugin.status === 'active' ? (
                            <>
                              <Pause className="h-4 w-4 mr-2" />
                              停用
                            </>
                          ) : (
                            <>
                              <Play className="h-4 w-4 mr-2" />
                              激活
                            </>
                          )}
                        </Button>

                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => handleUninstall(plugin)}
                          disabled={uninstalling}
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
      </Tabs>

      {/* 安装对话框 */}
      <PluginInstallDialog
        open={showInstallDialog}
        onClose={() => setShowInstallDialog(false)}
        onInstall={handleInstall}
        loading={installing}
      />

      {/* 安装结果日志 - 底部显示 */}
      {installResult && (
        <div className="fixed bottom-4 right-4 left-4 md:left-auto md:w-96 z-50">
          <Card
            className={`shadow-lg border-2 ${
              installResult.success
                ? 'border-green-500 bg-green-50/95 dark:bg-green-950/95'
                : 'border-red-500 bg-red-50/95 dark:bg-red-950/95'
            } backdrop-blur-sm`}
          >
            <CardHeader className="pb-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  {installResult.success ? (
                    <CheckCircle className="h-5 w-5 text-green-600" />
                  ) : (
                    <XCircle className="h-5 w-5 text-red-600" />
                  )}
                  <CardTitle
                    className={`text-sm ${
                      installResult.success
                        ? 'text-green-800 dark:text-green-200'
                        : 'text-red-800 dark:text-red-200'
                    }`}
                  >
                    {installResult.success ? '安装成功' : '安装失败'}
                  </CardTitle>
                </div>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => clearResult()}
                  className="h-6 w-6 p-0"
                >
                  <XCircle className="h-4 w-4" />
                </Button>
              </div>
            </CardHeader>
            <CardContent className="pt-0 space-y-3">
              <p
                className={`text-sm font-medium ${
                  installResult.success
                    ? 'text-green-700 dark:text-green-300'
                    : 'text-red-700 dark:text-red-300'
                }`}
              >
                {installResult.message}
              </p>

              {/* 显示插件信息 */}
              {installResult.plugin && (
                <div className="p-3 bg-white/80 dark:bg-foreground/80 border border-green-200 dark:border-green-700 rounded-lg">
                  <div className="flex items-center gap-2 mb-1">
                    <Package className="h-4 w-4 text-green-600" />
                    <span className="text-sm font-medium text-green-800 dark:text-green-200">
                      {installResult.plugin.name}
                    </span>
                    <Badge variant="outline" className="text-xs">
                      {installResult.plugin.version}
                    </Badge>
                  </div>
                  <p className="text-xs text-green-600 dark:text-green-400">
                    状态：{installResult.plugin.status}
                  </p>
                </div>
              )}

              {/* 显示备份信息 */}
              {installResult.backupPath && (
                <div className="p-2 bg-primary/10 dark:bg-primary/50 border border-primary/30 dark:border-primary rounded text-xs">
                  <div className="flex items-center gap-1 text-primary dark:text-primary/80">
                    <Archive className="h-3 w-3" />
                    <span className="font-medium">备份已创建</span>
                  </div>
                  <p className="text-primary dark:text-primary/80 mt-1 font-mono text-xs break-all">
                    {installResult.backupPath}
                  </p>
                </div>
              )}

              {/* 显示安装日志 */}
              {installResult.logs && installResult.logs.length > 0 && (
                <div className="space-y-2">
                  <div className="flex items-center gap-1">
                    <FileText className="h-4 w-4 text-muted-foreground" />
                    <span className="text-sm font-medium text-muted-foreground dark:text-muted-foreground">
                      安装日志
                    </span>
                  </div>
                  <div className="max-h-32 overflow-y-auto space-y-1">
                    {installResult.logs.map((log: string, index: number) => (
                      <div
                        key={index}
                        className="text-xs font-mono bg-secondary dark:bg-foreground p-2 rounded border-l-2 border-border dark:border-border"
                      >
                        <div className="flex items-start gap-2">
                          <span className="text-muted-foreground dark:text-muted-foreground font-bold min-w-[1.5rem]">
                            {index + 1}.
                          </span>
                          <span className="text-muted-foreground dark:text-muted-foreground">{log}</span>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* 显示冲突信息 */}
              {installResult.conflictInfo && installResult.conflictInfo.length > 0 && (
                <div className="space-y-2">
                  <div className="flex items-center gap-1">
                    <AlertTriangle className="h-4 w-4 text-yellow-600" />
                    <span className="text-sm font-medium text-yellow-700 dark:text-yellow-300">
                      文件冲突处理
                    </span>
                  </div>
                  <div className="space-y-1 max-h-24 overflow-y-auto">
                    {installResult.conflictInfo.map((conflict: any, index: number) => (
                      <div
                        key={index}
                        className="text-xs bg-yellow-50 dark:bg-yellow-950/50 border border-yellow-200 dark:border-yellow-700 p-2 rounded"
                      >
                        <div className="space-y-1">
                          <p>
                            <span className="font-medium text-yellow-800 dark:text-yellow-200">
                              文件：
                            </span>
                            <span className="font-mono text-yellow-700 dark:text-yellow-300">
                              {conflict.filePath}
                            </span>
                          </p>
                          <p>
                            <span className="font-medium text-yellow-800 dark:text-yellow-200">
                              处理：
                            </span>
                            <span className="text-yellow-700 dark:text-yellow-300">
                              {conflict.action}
                            </span>
                          </p>
                          {conflict.backupPath && (
                            <p>
                              <span className="font-medium text-yellow-800 dark:text-yellow-200">
                                备份：
                              </span>
                              <span className="font-mono text-yellow-700 dark:text-yellow-300">
                                {conflict.backupPath}
                              </span>
                            </p>
                          )}
                          {conflict.errorMessage && (
                            <p>
                              <span className="font-medium text-red-800 dark:text-red-200">
                                错误：
                              </span>
                              <span className="text-red-700 dark:text-red-300">
                                {conflict.errorMessage}
                              </span>
                            </p>
                          )}
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* 操作按钮 */}
              <div className="flex justify-end gap-2 pt-2 border-t border-border dark:border-border">
                {installResult.success && (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => {
                      setActiveTab('installed')
                      refreshPlugins()
                      clearResult()
                    }}
                    className="text-xs"
                  >
                    <RefreshCw className="h-3 w-3 mr-1" />
                    查看已安装
                  </Button>
                )}
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => clearResult()}
                  className="text-xs"
                >
                  关闭
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </PageContainer>
  )
}
