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
import {
  Brain,
  Settings,
  Server,
  Key,
  Calendar,
  Tag,
  Image,
  Video,
  File,
  Mic,
  CheckCircle,
  XCircle
} from 'lucide-react'
import { formatDate } from '@/utils/format'
import type { ModelManager } from '../types'
import { MODEL_TYPES, INPUT_TYPES } from '../types'

interface ModelDetailProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  model: ModelManager | null
}

export function ModelDetail({ open, onOpenChange, model }: ModelDetailProps) {
  if (!model) return null

  // 获取模型类型显示信息
  const getModelTypeInfo = (type: string) => {
    const typeInfo = MODEL_TYPES.find(t => t.value === type)
    return typeInfo ? typeInfo.label : type
  }

  // 获取状态显示信息
  const getStatusInfo = (status: boolean) => {
    return status
      ? { label: '启用', icon: CheckCircle, color: 'text-green-500', variant: 'default' as const }
      : { label: '禁用', icon: XCircle, color: 'text-red-500', variant: 'secondary' as const }
  }

  // 获取图标组件
  const getInputIcon = (iconName: string) => {
    switch (iconName) {
      case 'Image':
        return <Image className="h-4 w-4" />
      case 'Video':
        return <Video className="h-4 w-4" />
      case 'File':
        return <File className="h-4 w-4" />
      case 'Mic':
        return <Mic className="h-4 w-4" />
      default:
        return null
    }
  }

  const statusInfo = getStatusInfo(model.status)

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[700px] max-h-[80vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center">
            <Brain className="mr-2 h-5 w-5" />
            模型详情
          </DialogTitle>
          <DialogDescription>
            查看AI模型的详细配置信息
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-6">
          {/* 基本信息卡片 */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center text-lg">
                <Settings className="mr-2 h-5 w-5" />
                基本信息
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              {/* 模型名称和状态 */}
              <div className="flex items-center justify-between">
                <div>
                  <h3 className="text-xl font-semibold">{model.name}</h3>
                  <p className="text-muted-foreground mt-1">
                    {model.displayName}
                  </p>
                </div>
                <div className="flex items-center space-x-2">
                  <statusInfo.icon className={`h-5 w-5 ${statusInfo.color}`} />
                  <Badge variant={statusInfo.variant}>{statusInfo.label}</Badge>
                </div>
              </div>

              <Separator />

              {/* 详细信息 */}
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <div className="text-sm font-medium text-muted-foreground">模型类型</div>
                  <Badge variant="outline">{getModelTypeInfo(model.modelType)}</Badge>
                </div>

                <div className="space-y-2">
                  <div className="text-sm font-medium text-muted-foreground">模型提供商</div>
                  <div className="font-medium">{model.provider}</div>
                </div>

                <div className="space-y-2">
                  <div className="text-sm font-medium text-muted-foreground">倍率</div>
                  <div className="font-medium">{model.multiplier}</div>
                </div>

                <div className="space-y-2">
                  <div className="text-sm font-medium text-muted-foreground">ID</div>
                  <div className="font-mono text-sm">{model.ID}</div>
                </div>
              </div>
            </CardContent>
          </Card>

          {/* 连接信息卡片 */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center text-lg">
                <Server className="mr-2 h-5 w-5" />
                连接信息
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <div className="text-sm font-medium text-muted-foreground">基本地址</div>
                <div className="p-3 bg-muted rounded-md">
                  <code className="text-sm break-all">{model.baseUrl}</code>
                </div>
              </div>

              <div className="space-y-2">
                <div className="text-sm font-medium text-muted-foreground flex items-center">
                  <Key className="mr-1 h-4 w-4" />
                  API密钥
                </div>
                <div className="p-3 bg-muted rounded-md">
                  <code className="text-sm">
                    {model.apiKey ? '********' : '未设置'}
                  </code>
                </div>
              </div>
            </CardContent>
          </Card>

          {/* 支持的输入类型卡片 */}
          {(model.modelType === 'llm' || model.modelType === 'embedding') && (
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center text-lg">
                  <Tag className="mr-2 h-5 w-5" />
                  支持的输入类型
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="grid grid-cols-2 gap-4">
                  {INPUT_TYPES.map((inputType) => {
                    const isSupported = model.supportedInputs?.[inputType.key as keyof typeof model.supportedInputs]
                    return (
                      <div key={inputType.key} className="flex items-center space-x-3">
                        <div className="flex items-center space-x-2">
                          {getInputIcon(inputType.icon)}
                          <span className="text-sm font-medium">{inputType.label}</span>
                        </div>
                        <div className="flex items-center">
                          {isSupported ? (
                            <CheckCircle className="h-4 w-4 text-green-500" />
                          ) : (
                            <XCircle className="h-4 w-4 text-muted-foreground" />
                          )}
                        </div>
                      </div>
                    )
                  })}
                </div>

                {/* 如果没有任何输入类型支持，显示仅文本 */}
                {!model.supportedInputs?.image &&
                 !model.supportedInputs?.video &&
                 !model.supportedInputs?.file &&
                 !model.supportedInputs?.audio && (
                  <div className="mt-4 p-3 bg-muted rounded-md">
                    <div className="flex items-center space-x-2">
                      <Tag className="h-4 w-4 text-muted-foreground" />
                      <span className="text-sm text-muted-foreground">仅支持文本输入</span>
                    </div>
                  </div>
                )}
              </CardContent>
            </Card>
          )}

          {/* 时间信息卡片 */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center text-lg">
                <Calendar className="mr-2 h-5 w-5" />
                时间信息
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-1 gap-4">
                <div className="space-y-2">
                  <div className="text-sm font-medium text-muted-foreground">创建时间</div>
                  <div className="text-sm">{formatDate(model.CreatedAt)}</div>
                </div>

                <div className="space-y-2">
                  <div className="text-sm font-medium text-muted-foreground">更新时间</div>
                  <div className="text-sm">{formatDate(model.UpdatedAt)}</div>
                </div>

                {model.DeletedAt && (
                  <div className="space-y-2">
                    <div className="text-sm font-medium text-muted-foreground">删除时间</div>
                    <div className="text-sm">{formatDate(model.DeletedAt)}</div>
                  </div>
                )}
              </div>
            </CardContent>
          </Card>
        </div>
      </DialogContent>
    </Dialog>
  )
}