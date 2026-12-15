import React from 'react'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { Badge } from '@/components/ui/badge'
import {
  CheckCircle,
  XCircle,
  Clock,
  Loader2,
  Download,
  FileText,
  Package,
  FolderOpen,
} from 'lucide-react'
import type { PluginPackageStep, PluginPackageResponse } from '../types'

interface PackageStepperDialogProps {
  open: boolean
  onClose: () => void
  packageResponse: PluginPackageResponse | null
  onDownload?: (downloadUrl: string) => void
  onOpenFolder?: (folderUrl: string) => void
}

const getStepIcon = (status: string) => {
  switch (status) {
    case 'completed':
      return <CheckCircle className="h-4 w-4 text-green-500" />
    case 'failed':
      return <XCircle className="h-4 w-4 text-red-500" />
    case 'running':
      return <Loader2 className="h-4 w-4 text-primary animate-spin" />
    default:
      return <Clock className="h-4 w-4 text-muted-foreground" />
  }
}

const getStepBadgeVariant = (status: string) => {
  switch (status) {
    case 'completed':
      return 'default' as const
    case 'failed':
      return 'destructive' as const
    case 'running':
      return 'secondary' as const
    default:
      return 'outline' as const
  }
}

const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

export const PackageStepperDialog: React.FC<PackageStepperDialogProps> = ({
  open,
  onClose,
  packageResponse,
  onDownload,
  onOpenFolder,
}) => {
  const isCompleted = packageResponse?.success
  const hasFailed = packageResponse?.steps?.some((step) => step.status === 'failed')
  const isRunning = packageResponse?.steps?.some((step) => step.status === 'running')

  const completedSteps =
    packageResponse?.steps?.filter((step) => step.status === 'completed').length || 0
  const totalSteps = packageResponse?.steps?.length || 0
  const overallProgress = totalSteps > 0 ? (completedSteps / totalSteps) * 100 : 0

  const handleDownload = () => {
    if (packageResponse?.downloadUrl && onDownload) {
      onDownload(packageResponse.downloadUrl)
    }
  }

  const handleOpenFolder = () => {
    if (packageResponse?.folderUrl && onOpenFolder) {
      onOpenFolder(packageResponse.folderUrl)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent className="max-w-lg max-h-[85vh] overflow-y-auto">
        <DialogHeader className="pb-4">
          <DialogTitle className="flex items-center gap-2">
            <Package className="h-5 w-5 text-primary" />
            插件打包进度
          </DialogTitle>
        </DialogHeader>

        <div className="space-y-5">
          {/* 总体进度 */}
          <div className="space-y-3">
            <div className="flex items-center justify-between text-sm">
              <span className="font-medium">总体进度</span>
              <span className="text-muted-foreground">
                {completedSteps} / {totalSteps}
              </span>
            </div>
            <Progress value={overallProgress} className="h-2" />
            <div className="text-center text-sm text-muted-foreground">
              {Math.round(overallProgress)}% 完成
            </div>
          </div>

          {/* 状态消息 */}
          {packageResponse?.message && (
            <div
              className={`p-3 rounded-lg text-sm ${
                isCompleted
                  ? 'bg-green-50 text-green-800 border border-green-200'
                  : hasFailed
                    ? 'bg-red-50 text-red-800 border border-red-200'
                    : 'bg-primary/10 text-primary border border-primary/30'
              }`}
            >
              {packageResponse.message}
            </div>
          )}

          {/* 步骤列表 */}
          {packageResponse?.steps && packageResponse.steps.length > 0 && (
            <div className="space-y-3">
              <h3 className="text-sm font-medium">详细步骤</h3>
              <div className="space-y-2 max-h-64 overflow-y-auto">
                {packageResponse.steps.map((step, index) => (
                  <div
                    key={step.step}
                    className={`p-3 rounded-lg border text-sm ${
                      step.status === 'completed'
                        ? 'bg-green-50 border-green-200'
                        : step.status === 'failed'
                          ? 'bg-red-50 border-red-200'
                          : step.status === 'running'
                            ? 'bg-primary/10 border-primary/30'
                            : 'bg-secondary border-border'
                    }`}
                  >
                    <div className="flex items-start gap-3">
                      <div className="flex-shrink-0 mt-0.5">{getStepIcon(step.status)}</div>
                      <div className="flex-1 min-w-0 space-y-2">
                        <div className="flex items-center gap-2">
                          <span className="font-medium text-sm truncate">{step.name}</span>
                          <Badge
                            variant={getStepBadgeVariant(step.status)}
                            className="text-xs flex-shrink-0"
                          >
                            {step.status === 'completed' && '完成'}
                            {step.status === 'failed' && '失败'}
                            {step.status === 'running' && '进行中'}
                            {step.status === 'pending' && '等待'}
                          </Badge>
                        </div>

                        <p className="text-xs text-muted-foreground">{step.description}</p>

                        {step.message && <p className="text-xs text-green-700">{step.message}</p>}

                        {step.error && <p className="text-xs text-red-700">错误: {step.error}</p>}

                        {step.status === 'running' && step.progress > 0 && (
                          <Progress value={step.progress} className="h-1" />
                        )}

                        {(step.startTime || step.endTime) && (
                          <div className="flex items-center gap-3 text-xs text-muted-foreground">
                            {step.startTime && <span>开始: {step.startTime}</span>}
                            {step.endTime && <span>结束: {step.endTime}</span>}
                          </div>
                        )}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* 包信息 */}
          {packageResponse?.packageInfo && (
            <div className="space-y-3">
              <h3 className="text-sm font-medium">包信息</h3>
              <div className="bg-secondary rounded-lg p-3 space-y-2 text-sm">
                <div className="grid grid-cols-1 gap-2">
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">插件名称:</span>
                    <span className="font-medium truncate ml-2">
                      {packageResponse.packageInfo.name}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">版本:</span>
                    <span className="font-medium">{packageResponse.packageInfo.version}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">作者:</span>
                    <span className="font-medium truncate ml-2">
                      {packageResponse.packageInfo.author}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">许可证:</span>
                    <span className="font-medium">{packageResponse.packageInfo.license}</span>
                  </div>
                  {packageResponse.packageInfo.webFramework && (
                    <div className="flex justify-between">
                      <span className="text-muted-foreground">Web框架:</span>
                      <span className="font-medium">
                        {packageResponse.packageInfo.webFramework}
                      </span>
                    </div>
                  )}
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">创建时间:</span>
                    <span className="font-medium text-xs">
                      {packageResponse.packageInfo.createdAt}
                    </span>
                  </div>
                  {packageResponse.fileSize && (
                    <div className="flex justify-between">
                      <span className="text-muted-foreground">文件大小:</span>
                      <span className="font-medium">
                        {formatFileSize(packageResponse.fileSize)}
                      </span>
                    </div>
                  )}
                </div>
              </div>
            </div>
          )}

          {/* 操作按钮 */}
          <div className="flex items-center justify-between pt-4 border-t">
            <div className="flex items-center gap-2">
              {isCompleted && packageResponse?.downloadUrl && (
                <Button onClick={handleDownload} className="flex items-center gap-2" size="sm">
                  <Download className="h-4 w-4" />
                  下载插件包
                </Button>
              )}
              {isCompleted && packageResponse?.folderUrl && (
                <Button
                  onClick={handleOpenFolder}
                  variant="outline"
                  className="flex items-center gap-2"
                  size="sm"
                >
                  <FolderOpen className="h-4 w-4" />
                  打开文件夹
                </Button>
              )}
            </div>
            <Button variant="outline" onClick={onClose} size="sm">
              {isCompleted || hasFailed ? '关闭' : '取消'}
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  )
}

export default PackageStepperDialog
