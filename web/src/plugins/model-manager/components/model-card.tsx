/**
 * Model 卡片组件
 * 用卡片形式展示单个模型的信息
 */
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Switch } from '@/components/ui/switch'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import {
  MoreHorizontal,
  Edit,
  Trash2,
  Bot,
  Database,
  ArrowUpDown,
  Image,
  Video,
  Type,
  Mic,
  File,
  Eye,
} from 'lucide-react'
import type { ModelManager } from '../types'

interface ModelCardProps {
  model: ModelManager
  onEdit: () => void
  onDelete: () => void
  onToggleStatus: () => void
  onView?: () => void
  className?: string
}

// 模型类型图标映射
const typeIcons: Record<string, React.ReactNode> = {
  llm: <Bot className="h-4 w-4" />,
  embedding: <Database className="h-4 w-4" />,
  rerank: <ArrowUpDown className="h-4 w-4" />,
  image: <Image className="h-4 w-4" />,
  video: <Video className="h-4 w-4" />,
}

// 模型类型颜色映射
const typeColors: Record<string, string> = {
  llm: 'bg-primary/10 text-primary border-primary/30',
  embedding: 'bg-primary/10 text-primary border-primary/30',
  rerank: 'bg-orange-500/10 text-orange-600 border-orange-200',
  image: 'bg-pink-500/10 text-pink-600 border-pink-200',
  video: 'bg-primary/10 text-primary border-primary/30',
}

// 能力图标映射
const capabilityIcons: Record<string, React.ReactNode> = {
  text: <Type className="h-3 w-3" />,
  image: <Image className="h-3 w-3" />,
  video: <Video className="h-3 w-3" />,
  audio: <Mic className="h-3 w-3" />,
  file: <File className="h-3 w-3" />,
}

export function ModelCard({
  model,
  onEdit,
  onDelete,
  onToggleStatus,
  onView,
  className,
}: ModelCardProps) {
  // 获取支持的输入类型
  const supportedInputs = Object.entries(model.supportedInputs || {})
    .filter(([_, supported]) => supported)
    .map(([key]) => key)

  // 获取支持的输出类型
  const supportedOutputs = Object.entries(model.supportedOutputs || {})
    .filter(([_, supported]) => supported)
    .map(([key]) => key)

  return (
    <Card
      className={cn(
        'group relative overflow-hidden transition-all hover:shadow-md',
        !model.status && 'opacity-60',
        className
      )}
    >
      <CardContent className="p-4">
        {/* 头部: 状态开关和操作菜单 */}
        <div className="flex items-start justify-between mb-3">
          <div className="flex items-center gap-2">
            {/* 模型类型标识 */}
            <div
              className={cn(
                'flex items-center justify-center w-8 h-8 rounded-lg border',
                typeColors[model.modelType] || 'bg-muted'
              )}
            >
              {typeIcons[model.modelType]}
            </div>
          </div>

          <div className="flex items-center gap-2">
            {/* 状态开关 */}
            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger asChild>
                  <div>
                    <Switch
                      checked={model.status}
                      onCheckedChange={onToggleStatus}
                      className="scale-75"
                    />
                  </div>
                </TooltipTrigger>
                <TooltipContent>
                  <p>{model.status ? '点击禁用' : '点击启用'}</p>
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>

            {/* 操作菜单 */}
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-7 w-7 opacity-0 group-hover:opacity-100 transition-opacity"
                >
                  <MoreHorizontal className="h-4 w-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-32">
                {onView && (
                  <DropdownMenuItem onClick={onView}>
                    <Eye className="h-4 w-4 mr-2" />
                    查看
                  </DropdownMenuItem>
                )}
                <DropdownMenuItem onClick={onEdit}>
                  <Edit className="h-4 w-4 mr-2" />
                  编辑
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={onDelete} className="text-destructive">
                  <Trash2 className="h-4 w-4 mr-2" />
                  删除
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>

        {/* 模型名称 */}
        <div className="mb-2">
          <h4 className="font-medium text-sm truncate" title={model.name}>
            {model.name}
          </h4>
          {model.displayName && model.displayName !== model.name && (
            <p className="text-xs text-muted-foreground truncate" title={model.displayName}>
              {model.displayName}
            </p>
          )}
        </div>

        {/* 模型能力标签 */}
        {(supportedInputs.length > 0 || supportedOutputs.length > 0) && (
          <div className="flex flex-wrap gap-1 mt-3">
            {/* 输入能力 */}
            {supportedInputs.map((input) => (
              <TooltipProvider key={`input-${input}`}>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <div
                      className={cn(
                        'flex items-center justify-center w-6 h-6 rounded',
                        'bg-green-500/10 text-green-600'
                      )}
                    >
                      {capabilityIcons[input]}
                    </div>
                  </TooltipTrigger>
                  <TooltipContent>
                    <p>支持{input === 'text' ? '文本' : input === 'image' ? '图像' : input === 'video' ? '视频' : input === 'audio' ? '语音' : '文件'}输入</p>
                  </TooltipContent>
                </Tooltip>
              </TooltipProvider>
            ))}

            {/* 分隔符 */}
            {supportedInputs.length > 0 && supportedOutputs.length > 0 && (
              <div className="w-px h-6 bg-border mx-1" />
            )}

            {/* 输出能力 */}
            {supportedOutputs.map((output) => (
              <TooltipProvider key={`output-${output}`}>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <div
                      className={cn(
                        'flex items-center justify-center w-6 h-6 rounded',
                        'bg-primary/10 text-primary'
                      )}
                    >
                      {capabilityIcons[output]}
                    </div>
                  </TooltipTrigger>
                  <TooltipContent>
                    <p>支持{output === 'text' ? '文本' : output === 'image' ? '图像' : output === 'video' ? '视频' : '语音'}输出</p>
                  </TooltipContent>
                </Tooltip>
              </TooltipProvider>
            ))}
          </div>
        )}

        {/* 倍率 */}
        {model.multiplier !== 1 && (
          <div className="mt-2">
            <Badge variant="outline" className="text-xs">
              倍率 ×{model.multiplier}
            </Badge>
          </div>
        )}
      </CardContent>
    </Card>
  )
}

/**
 * Model 添加卡片（虚线边框样式）
 */
interface ModelAddCardProps {
  onClick: () => void
  className?: string
}

export function ModelAddCard({ onClick, className }: ModelAddCardProps) {
  return (
    <Card
      className={cn(
        'border-dashed cursor-pointer transition-colors hover:border-primary hover:bg-accent/50',
        className
      )}
      onClick={onClick}
    >
      <CardContent className="flex flex-col items-center justify-center h-full min-h-[120px] p-4">
        <div className="w-10 h-10 rounded-full bg-muted flex items-center justify-center mb-2">
          <Bot className="h-5 w-5 text-muted-foreground" />
        </div>
        <span className="text-sm text-muted-foreground">添加模型</span>
      </CardContent>
    </Card>
  )
}
