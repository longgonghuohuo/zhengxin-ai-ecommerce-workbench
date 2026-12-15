import React, { useEffect, useState, useCallback } from 'react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Settings, Eye, EyeOff } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import type { SplitterConfig as ISplitterConfig, SplitterPreset } from '../types'
import { getSplitterPresets } from '../api'

// 共享的文本分割逻辑
const sharedSplitTextByType = (
  text: string,
  type: string,
  customSeparators: string[],
  chunkSize: number,
  overlapSize: number
): string[] => {
  if (!text) return []

  switch (type) {
    case 'markdown':
      return splitMarkdownText(text)
    case 'recursive':
      return splitRecursiveText(text, customSeparators, chunkSize, overlapSize)
    case 'semantic':
      return [
        `语义智能切割需要服务器端的 AI 模型支持，无法在前端进行预览。\n\n该切割方式会根据文本的语义相似度进行智能分割，保持相关内容的连贯性。\n\n请直接上传文件查看实际的切割效果。`,
      ]
    default:
      return splitRecursiveText(text, customSeparators, chunkSize, overlapSize)
  }
}

const splitMarkdownText = (text: string): string[] => {
  if (!text) return []

  // 基于标题层级分割 Markdown 文本
  const chunks: string[] = []
  const lines = text.split('\n')
  let currentChunk = ''
  let currentHeader = ''

  for (const line of lines) {
    // 检查是否为标题行
    if (line.match(/^#{1,3}\s+/)) {
      // 如果有当前块，先保存
      if (currentChunk.trim()) {
        chunks.push((currentHeader + '\n\n' + currentChunk).trim())
      }
      // 开始新的块
      currentHeader = line
      currentChunk = ''
    } else {
      // 添加到当前块
      if (currentChunk) {
        currentChunk += '\n' + line
      } else {
        currentChunk = line
      }
    }
  }

  // 添加最后一个块
  if (currentChunk.trim()) {
    chunks.push((currentHeader + '\n\n' + currentChunk).trim())
  }

  // 如果没有标题，直接返回整个文本
  if (chunks.length === 0) {
    return [text]
  }

  return chunks.slice(0, 8) // 限制预览块数量
}

const splitRecursiveText = (
  text: string,
  customSeparators: string[],
  chunkSize: number,
  overlapSize: number
): string[] => {
  if (!text) return []

  const separators = customSeparators.length > 0 ? customSeparators : ['\n\n', '\n']

  // 简化的文本分割预览逻辑
  let chunks: string[] = []
  const currentText = text

  // 按分隔符分割
  for (const separator of separators) {
    const parts = currentText.split(separator)
    if (parts.length > 1) {
      chunks = parts.filter((part) => part.trim().length > 0)
      break
    }
  }

  if (chunks.length === 0) {
    chunks = [currentText]
  }

  // 按块大小进一步分割
  const finalChunks: string[] = []
  for (const chunk of chunks) {
    if (chunk.length <= chunkSize) {
      finalChunks.push(chunk.trim())
    } else {
      // 将大块分割成小块
      for (let i = 0; i < chunk.length; i += chunkSize - overlapSize) {
        const subChunk = chunk.slice(i, i + chunkSize)
        if (subChunk.trim().length > 0) {
          finalChunks.push(subChunk.trim())
        }
      }
    }
  }

  return finalChunks.slice(0, 8) // 限制预览块数量
}

interface SplitterConfigProps {
  value: ISplitterConfig
  onChange: (config: ISplitterConfig) => void
  className?: string
  onPreviewToggle?: (isPreview: boolean) => void
  renderPreviewExternal?: boolean
  previewFiles?: File[]
}

export const SplitterConfig: React.FC<SplitterConfigProps> = ({
  value,
  onChange,
  className = '',
  onPreviewToggle,
  renderPreviewExternal = false,
  previewFiles = [],
}) => {
  const [separatorsInput, setSeparatorsInput] = useState('')
  const [presets, setPresets] = useState<SplitterPreset[]>([])
  const [loadingPresets, setLoadingPresets] = useState(false)
  const [isPreviewMode, setIsPreviewMode] = useState(false)
  const [previewChunks, setPreviewChunks] = useState<string[]>([])
  const [isPreviewLoading, setIsPreviewLoading] = useState(false)

  // 初始化分隔符输入
  useEffect(() => {
    if (value.customSeparators && value.customSeparators.length > 0) {
      // 将特殊字符转换为转义字符显示在输入框中
      const displaySeparators = value.customSeparators.map((sep) => {
        return sep
          .replace(/\\/g, '\\\\') // 先处理反斜杠
          .replace(/\n/g, '\\n')
          .replace(/\t/g, '\\t')
          .replace(/\r/g, '\\r')
      })
      setSeparatorsInput(displaySeparators.join(', '))
    }
  }, [value.customSeparators])

  // 加载预设配置
  useEffect(() => {
    const loadPresets = async () => {
      setLoadingPresets(true)
      try {
        const presetsData = await getSplitterPresets()
        setPresets(presetsData)
      } catch (error) {
        console.error('Failed to load splitter presets:', error)
      } finally {
        setLoadingPresets(false)
      }
    }

    loadPresets()
  }, [])

  const generatePreview = useCallback(async () => {
    if (!isPreviewMode) return

    setIsPreviewLoading(true)

    // 检查是否支持预览
    if (value.type === 'semantic') {
      setPreviewChunks([
        `语义智能切割需要服务器端的 AI 模型支持，无法在前端进行预览。\n\n该切割方式会根据文本的语义相似度进行智能分割，保持相关内容的连贯性。\n\n请直接上传文件查看实际的切割效果。`,
      ])
      setIsPreviewLoading(false)
      return
    }

    if (!previewFiles || previewFiles.length === 0) {
      // 如果没有文件，显示示例文本
      let sampleText = ''
      if (value.type === 'markdown') {
        sampleText = `# 第一级标题\n\n这是第一级标题下的内容。Markdown 切割会根据标题层级进行分割。\n\n## 第二级标题\n\n这是第二级标题下的内容。每个标题层级会成为一个独立的文档块。\n\n### 第三级标题\n\n这是第三级标题下的内容。切割不受字符长度限制，完全基于标题结构。\n\n## 另一个第二级标题\n\n这是另一个第二级标题的内容。\n\n普通段落内容不会单独分割，会归属到最近的上级标题下。`
      } else {
        sampleText = `这是一个示例文档内容。\n\n文档分割预览功能可以帮助你理解当前配置下的分割效果。\n\n第一段内容包含了基本信息和介绍。这段文字会根据你设置的分段标识符进行分割。\n\n第二段内容包含了更多详细信息。当段落超过最大块长度时，会按照设置的分隔符进行分割。\n\n第三段展示了分段重叠的效果。重叠部分有助于保持上下文的连续性，提高检索效果。\n\n你可以调整分段标识符、最大长度和重叠长度来优化分割效果。`
      }
      // 添加延迟模拟真实的处理时间
      await new Promise((resolve) => setTimeout(resolve, 300))

      const chunks = sharedSplitTextByType(
        sampleText,
        value.type || 'paragraph',
        value.customSeparators || [],
        value.chunkSize || 1000,
        value.overlapSize || 200
      )
      setPreviewChunks(chunks)
      setIsPreviewLoading(false)
      return
    }

    try {
      // 读取第一个文件的内容
      const file = previewFiles[0]
      let fileContent = ''

      if (file.type === 'text/plain' || file.name.endsWith('.txt') || file.name.endsWith('.md')) {
        // 对于文本文件，直接读取内容
        fileContent = await readFileAsText(file)
      } else {
        // 对于其他类型文件，显示提示信息
        fileContent = `文件类型: ${file.type || '未知'}\n文件名: ${file.name}\n文件大小: ${formatFileSize(file.size)}\n\n注意：当前预览功能仅支持纯文本文件(.txt, .md)。其他格式的文件将在上传时由服务器进行解析和处理。\n\n这是一个示例文本，展示了分割效果。实际的文档内容将根据文件类型进行相应的解析处理。`
      }

      // 添加延迟模拟真实的处理时间
      await new Promise((resolve) => setTimeout(resolve, 300))

      const chunks = sharedSplitTextByType(
        fileContent,
        value.type || 'paragraph',
        value.customSeparators || [],
        value.chunkSize || 1000,
        value.overlapSize || 200
      )
      setPreviewChunks(chunks)
      setIsPreviewLoading(false)
    } catch (error) {
      console.error('读取文件失败:', error)
      // 如果读取失败，显示错误信息
      const errorText = `文件读取失败: ${error instanceof Error ? error.message : '未知错误'}\n\n请确保文件没有损坏且格式正确。`
      const chunks = sharedSplitTextByType(errorText, 'recursive', ['\n\n', '\n'], 1000, 200)
      setPreviewChunks(chunks)
      setIsPreviewLoading(false)
    }
  }, [
    isPreviewMode,
    previewFiles,
    value.chunkSize,
    value.customSeparators,
    value.overlapSize,
    value.type,
  ])

  // 监听配置变化，自动更新预览
  useEffect(() => {
    if (isPreviewMode) {
      void generatePreview()
    }
  }, [generatePreview, isPreviewMode])

  const handleConfigChange = (
    field: keyof ISplitterConfig,
    newValue: string | number | string[] | undefined
  ) => {
    const newConfig = { ...value, [field]: newValue }
    onChange(newConfig)
  }

  const handleSeparatorsChange = (input: string) => {
    setSeparatorsInput(input)
    const rawSeparators = input
      .split(',')
      .map((s) => s.trim())
      .filter((s) => s.length > 0)
    // 处理转义字符：将 \n, \t, \r 等转换为实际的特殊字符
    const processedSeparators = rawSeparators.map((sep) => {
      return sep
        .replace(/\\n/g, '\n')
        .replace(/\\t/g, '\t')
        .replace(/\\r/g, '\r')
        .replace(/\\\\/g, '\\') // 处理双反斜杠
    })
    handleConfigChange('customSeparators', processedSeparators)
  }

  const applyPreset = (presetId: string) => {
    const preset = presets.find((p) => p.name === presetId)
    if (preset) {
      const newConfig: ISplitterConfig = {
        type: preset.type,
        chunkSize: preset.chunkSize,
        overlapSize: preset.overlapSize,
        customSeparators: preset.separators,
      }

      // 将特殊字符转换为转义字符显示在输入框中
      const displaySeparators = (preset.separators || []).map((sep) => {
        return sep
          .replace(/\\/g, '\\\\') // 先处理反斜杠
          .replace(/\n/g, '\\n')
          .replace(/\t/g, '\\t')
          .replace(/\r/g, '\\r')
      })
      setSeparatorsInput(displaySeparators.join(', '))
      onChange(newConfig)
    }
  }

  const resetToDefault = () => {
    const defaultConfig: ISplitterConfig = {
      type: 'recursive',
      chunkSize: 1000,
      overlapSize: 200,
      customSeparators: [],
    }

    setSeparatorsInput('')
    onChange(defaultConfig)
  }

  const togglePreview = () => {
    const newPreviewMode = !isPreviewMode
    setIsPreviewMode(newPreviewMode)
    onPreviewToggle?.(newPreviewMode)

    if (newPreviewMode) {
      generatePreview()
    }
  }

  const readFileAsText = (file: File): Promise<string> => {
    return new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = (e) => {
        const result = e.target?.result
        if (typeof result === 'string') {
          resolve(result)
        } else {
          reject(new Error('无法读取文件内容'))
        }
      }
      reader.onerror = () => reject(new Error('文件读取错误'))
      reader.readAsText(file, 'UTF-8')
    })
  }

  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 Bytes'
    const k = 1024
    const sizes = ['Bytes', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  }

  // 渲染预览内容的组件
  const renderPreviewContent = () => (
    <Card className={renderPreviewExternal ? 'h-full' : 'mt-4'}>
      <CardHeader>
        <CardTitle className="text-sm">分割预览</CardTitle>
        <CardDescription className="text-xs">
          基于当前配置的文本分割效果预览 (共 {previewChunks.length} 块)
        </CardDescription>
      </CardHeader>
      <CardContent>
        <div className="space-y-3 max-h-80 overflow-y-auto">
          {isPreviewLoading
            ? // 骨架屏
              Array.from({ length: 4 }).map((_, index) => (
                <div key={index} className="p-3 border rounded-lg bg-muted/30">
                  <div className="flex items-center justify-between mb-2">
                    <Skeleton className="h-4 w-16" />
                    <Skeleton className="h-4 w-12" />
                  </div>
                  <div className="space-y-2">
                    <Skeleton className="h-4 w-full" />
                    <Skeleton className="h-4 w-full" />
                    <Skeleton className="h-4 w-3/4" />
                  </div>
                </div>
              ))
            : previewChunks.map((chunk, index) => (
                <div key={index} className="p-3 border rounded-lg bg-muted/30">
                  <div className="flex items-center justify-between mb-2">
                    <span className="text-xs font-medium text-muted-foreground">
                      块 {index + 1}
                    </span>
                    <span className="text-xs text-muted-foreground">{chunk.length} 字符</span>
                  </div>
                  <p className="text-sm text-foreground leading-relaxed">{chunk}</p>
                </div>
              ))}
        </div>
      </CardContent>
    </Card>
  )

  return (
    <div className={className}>
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div className="flex items-center space-x-2">
              <Settings className="w-5 h-5" />
              <CardTitle>分段设置</CardTitle>
            </div>
            <Button
              variant={isPreviewMode ? 'default' : 'outline'}
              size="sm"
              onClick={togglePreview}
              className="flex items-center gap-2"
            >
              {isPreviewMode ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
              {isPreviewMode ? '关闭预览' : '预览块'}
            </Button>
          </div>
          <CardDescription>通用文本分块模式，稳定和灵活的选择间的平衡</CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          {/* 预设配置快速选择 - 优化样式 */}
          {presets.length > 0 && (
            <div className="space-y-2">
              <Label className="text-sm font-medium">快速应用预设</Label>
              <div className="grid grid-cols-2 gap-2">
                {presets.slice(0, 4).map((preset) => (
                  <Button
                    key={preset.name}
                    variant="outline"
                    size="sm"
                    className="h-auto p-3 text-left"
                    onClick={() => applyPreset(preset.name)}
                    disabled={loadingPresets}
                  >
                    <div className="flex flex-col w-full">
                      <span className="font-medium text-sm">{preset.name}</span>
                      <span className="text-xs text-muted-foreground truncate">
                        {preset.description}
                      </span>
                    </div>
                  </Button>
                ))}
              </div>
              {presets.length > 4 && (
                <Select onValueChange={applyPreset} disabled={loadingPresets}>
                  <SelectTrigger className="w-full">
                    <SelectValue placeholder="更多预设..." />
                  </SelectTrigger>
                  <SelectContent>
                    {presets.slice(4).map((preset) => (
                      <SelectItem key={preset.name} value={preset.name}>
                        <div className="flex flex-col">
                          <span>{preset.name}</span>
                          <span className="text-xs text-muted-foreground">
                            {preset.description}
                          </span>
                        </div>
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            </div>
          )}

          {/* 切割模式选择 */}
          <div className="space-y-2">
            <Label className="text-sm font-medium">切割模式</Label>
            <Select value={value.type} onValueChange={(val) => handleConfigChange('type', val)}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="recursive">通用</SelectItem>
                <SelectItem value="markdown">Markdown</SelectItem>
                <SelectItem value="semantic">语义</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {/* 分段标识符、最大长度、重叠长度 - 放到一行 */}
          <div className="space-y-4">
            <div>
              <Label className="text-sm font-medium">分段标识符</Label>
              <p className="text-xs text-muted-foreground mt-1">
                分隔符是用于分隔文本的字符。\n\n 和 \n
                是常用于分隔段落和行的分隔符。用逗号分隔多个分隔符，例如：\n\n,\n,。当段落超过最大块长度时，会按行进行分割。你也可以使用自定义的特殊分隔符(例如
                ***)。
              </p>
              <Textarea
                value={separatorsInput}
                onChange={(e) => handleSeparatorsChange(e.target.value)}
                placeholder="输入分隔符，用逗号分隔，例如：\n\n,\n,。,！,？"
                className="mt-2 font-mono text-sm min-h-[60px]"
              />
            </div>

            {value.type !== 'markdown' && (
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <Label className="text-sm font-medium">分段最大长度</Label>
                  <Input
                    type="number"
                    value={value.chunkSize}
                    onChange={(e) =>
                      handleConfigChange('chunkSize', parseInt(e.target.value) || 1000)
                    }
                    min={200}
                    max={4000}
                    step={100}
                    className="mt-1"
                  />
                  <p className="text-xs text-muted-foreground mt-1">{value.chunkSize} 字符</p>
                </div>
                <div>
                  <Label className="text-sm font-medium">重叠长度</Label>
                  <Input
                    type="number"
                    value={value.overlapSize}
                    onChange={(e) =>
                      handleConfigChange('overlapSize', parseInt(e.target.value) || 200)
                    }
                    min={0}
                    max={Math.min((value.chunkSize || 1000) - 100, 1000)}
                    step={50}
                    className="mt-1"
                  />
                  <p className="text-xs text-muted-foreground mt-1">{value.overlapSize} 字符</p>
                </div>
              </div>
            )}
          </div>

          {/* 重置按钮 */}
          <div className="flex justify-end">
            <Button variant="outline" size="sm" onClick={resetToDefault}>
              重置配置
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 预览区域 - 仅在非外部渲染模式下显示 */}
      {isPreviewMode && !renderPreviewExternal && renderPreviewContent()}
    </div>
  )
}

// 导出预览内容组件，供外部使用
export const SplitterPreviewContent: React.FC<{
  config: ISplitterConfig
  previewFiles?: File[]
  className?: string
}> = ({ config, previewFiles = [], className = '' }) => {
  const [previewChunks, setPreviewChunks] = useState<string[]>([])
  const [isPreviewLoading, setIsPreviewLoading] = useState(false)

  const generatePreview = useCallback(async () => {
    setIsPreviewLoading(true)

    // 检查是否支持预览
    if (config.type === 'semantic') {
      setPreviewChunks([
        `语义智能切割需要服务器端的 AI 模型支持，无法在前端进行预览。\n\n该切割方式会根据文本的语义相似度进行智能分割，保持相关内容的连贯性。\n\n请直接上传文件查看实际的切割效果。`,
      ])
      setIsPreviewLoading(false)
      return
    }

    if (!previewFiles || previewFiles.length === 0) {
      // 如果没有文件，显示示例文本
      let sampleText = ''
      if (config.type === 'markdown') {
        sampleText = `# 第一级标题\n\n这是第一级标题下的内容。Markdown 切割会根据标题层级进行分割。\n\n## 第二级标题\n\n这是第二级标题下的内容。每个标题层级会成为一个独立的文档块。\n\n### 第三级标题\n\n这是第三级标题下的内容。切割不受字符长度限制，完全基于标题结构。\n\n## 另一个第二级标题\n\n这是另一个第二级标题的内容。\n\n普通段落内容不会单独分割，会归属到最近的上级标题下。`
      } else {
        sampleText = `这是一个示例文档内容。\n\n文档分割预览功能可以帮助你理解当前配置下的分割效果。\n\n第一段内容包含了基本信息和介绍。这段文字会根据你设置的分段标识符进行分割。\n\n第二段内容包含了更多详细信息。当段落超过最大块长度时，会按照设置的分隔符进行分割。\n\n第三段展示了分段重叠的效果。重叠部分有助于保持上下文的连续性，提高检索效果。\n\n你可以调整分段标识符、最大长度和重叠长度来优化分割效果。`
      }
      // 添加延迟模拟真实的处理时间
      await new Promise((resolve) => setTimeout(resolve, 300))

      const chunks = sharedSplitTextByType(
        sampleText,
        config.type || 'paragraph',
        config.customSeparators || [],
        config.chunkSize || 1000,
        config.overlapSize || 200
      )
      setPreviewChunks(chunks)
      setIsPreviewLoading(false)
      return
    }

    try {
      // 读取第一个文件的内容
      const file = previewFiles[0]
      let fileContent = ''

      if (file.type === 'text/plain' || file.name.endsWith('.txt') || file.name.endsWith('.md')) {
        // 对于文本文件，直接读取内容
        fileContent = await readFileAsText(file)
      } else {
        // 对于其他类型文件，显示提示信息
        fileContent = `文件类型: ${file.type || '未知'}\n文件名: ${file.name}\n文件大小: ${formatFileSize(file.size)}\n\n注意：当前预览功能仅支持纯文本文件(.txt, .md)。其他格式的文件将在上传时由服务器进行解析和处理。\n\n这是一个示例文本，展示了分割效果。实际的文档内容将根据文件类型进行相应的解析处理。`
      }

      // 添加延迟模拟真实的处理时间
      await new Promise((resolve) => setTimeout(resolve, 300))

      const chunks = sharedSplitTextByType(
        fileContent,
        config.type || 'paragraph',
        config.customSeparators || [],
        config.chunkSize || 1000,
        config.overlapSize || 200
      )
      setPreviewChunks(chunks)
      setIsPreviewLoading(false)
    } catch (error) {
      console.error('读取文件失败:', error)
      // 如果读取失败，显示错误信息
      const errorText = `文件读取失败: ${error instanceof Error ? error.message : '未知错误'}\n\n请确保文件没有损坏且格式正确。`
      const chunks = sharedSplitTextByType(errorText, 'recursive', ['\n\n', '\n'], 1000, 200)
      setPreviewChunks(chunks)
      setIsPreviewLoading(false)
    }
  }, [config.chunkSize, config.customSeparators, config.overlapSize, config.type, previewFiles])

  const readFileAsText = (file: File): Promise<string> => {
    return new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = (e) => {
        const result = e.target?.result
        if (typeof result === 'string') {
          resolve(result)
        } else {
          reject(new Error('无法读取文件内容'))
        }
      }
      reader.onerror = () => reject(new Error('文件读取错误'))
      reader.readAsText(file, 'UTF-8')
    })
  }

  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 Bytes'
    const k = 1024
    const sizes = ['Bytes', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  }

  useEffect(() => {
    void generatePreview()
  }, [generatePreview])

  return (
    <Card className={`h-full flex flex-col ${className}`}>
      <CardHeader className="flex-shrink-0">
        <CardTitle className="text-sm">分割预览</CardTitle>
        <CardDescription className="text-xs">
          基于当前配置的文本分割效果预览 (共 {previewChunks.length} 块)
        </CardDescription>
      </CardHeader>
      <CardContent className="flex-1 overflow-hidden">
        <div className="space-y-3 h-full overflow-y-auto">
          {isPreviewLoading
            ? // 骨架屏
              Array.from({ length: 6 }).map((_, index) => (
                <div key={index} className="p-3 border rounded-lg bg-muted/30">
                  <div className="flex items-center justify-between mb-2">
                    <Skeleton className="h-4 w-16" />
                    <Skeleton className="h-4 w-12" />
                  </div>
                  <div className="space-y-2">
                    <Skeleton className="h-4 w-full" />
                    <Skeleton className="h-4 w-full" />
                    <Skeleton className="h-4 w-3/4" />
                  </div>
                </div>
              ))
            : previewChunks.map((chunk, index) => (
                <div key={index} className="p-3 border rounded-lg bg-muted/30">
                  <div className="flex items-center justify-between mb-2">
                    <span className="text-xs font-medium text-muted-foreground">
                      块 {index + 1}
                    </span>
                    <span className="text-xs text-muted-foreground">{chunk.length} 字符</span>
                  </div>
                  <p className="text-sm text-foreground leading-relaxed">{chunk}</p>
                </div>
              ))}
        </div>
      </CardContent>
    </Card>
  )
}

export default SplitterConfig
