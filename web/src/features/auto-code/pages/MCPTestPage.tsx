import React, { useState, useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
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
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Play, Copy, Settings } from 'lucide-react'
import { toast } from 'sonner'
import { mcpList, mcpTest } from '../api/autoCode'
import type { MCPTool, MCPToolInputProperty } from '../types/autoCode'

interface MCPTestResultItem {
  type?: 'text' | 'image'
  content?: string
  text?: string
  data?: string
  mimeType?: string
  [key: string]: unknown
}

type MCPTestResponse = string | MCPTestResultItem | MCPTestResultItem[]
type MCPFormValue = string | number | boolean

const getDefaultFormValue = (propDetails: MCPToolInputProperty): MCPFormValue => {
  const { default: defaultValue, type } = propDetails

  if (type === 'boolean') {
    if (typeof defaultValue === 'boolean') {
      return defaultValue
    }
    if (defaultValue === 'true') {
      return true
    }
    if (defaultValue === 'false') {
      return false
    }
    return false
  }

  if (type === 'number') {
    if (typeof defaultValue === 'number') {
      return defaultValue
    }
    if (typeof defaultValue === 'string' && defaultValue.trim() !== '') {
      const parsedValue = Number(defaultValue)
      if (!Number.isNaN(parsedValue)) {
        return parsedValue
      }
    }
    return ''
  }

  if (type === 'object' || type === 'array') {
    if (defaultValue === undefined) {
      return ''
    }
    return typeof defaultValue === 'string'
      ? defaultValue
      : JSON.stringify(defaultValue, null, 2)
  }

  if (typeof defaultValue === 'string') {
    return defaultValue
  }

  if (defaultValue === undefined) {
    return ''
  }

  return String(defaultValue)
}

export const MCPTestPage: React.FC = () => {
  const [mcpTools, setMcpTools] = useState<MCPTool[]>([])
  const [mcpServerConfig, setMcpServerConfig] = useState<string>('')
  const [testDialogVisible, setTestDialogVisible] = useState(false)
  const [currentTestingTool, setCurrentTestingTool] = useState<MCPTool | null>(null)
  const [apiResponse, setApiResponse] = useState<MCPTestResponse | null>(null)
  const [isLoading, setIsLoading] = useState(false)
  const [isTesting, setIsTesting] = useState(false)

  const form = useForm<Record<string, MCPFormValue>>({
    defaultValues: {},
  })

  // 获取 MCP 工具列表
  const fetchMcpTools = async () => {
    try {
      setIsLoading(true)
      const response = await mcpList()

      if (response.list?.tools) {
        setMcpTools(response.list.tools)
        setMcpServerConfig(JSON.stringify(response.mcpServerConfig, null, 2))
      } else {
        toast.error('获取工具列表失败或数据格式不正确')
      }
    } catch (error) {
      console.error('获取 MCP 工具列表失败:', error)
      toast.error('获取工具列表失败')
    } finally {
      setIsLoading(false)
    }
  }

  useEffect(() => {
    fetchMcpTools()
  }, [])

  // 复制配置到剪贴板
  const copyMcpConfig = async () => {
    try {
      await navigator.clipboard.writeText(mcpServerConfig)
      toast.success('配置已复制到剪贴板')
    } catch (err) {
      toast.error('复制失败: ' + err)
    }
  }

  // 打开测试对话框
  const openTestDialog = (tool: MCPTool) => {
    setCurrentTestingTool(tool)
    setApiResponse(null)

    // 重置表单并初始化默认值
    const defaultValues: Record<string, MCPFormValue> = {}
    if (tool.inputSchema?.properties) {
      Object.keys(tool.inputSchema.properties).forEach((propName) => {
        const propDetails = tool.inputSchema!.properties![propName]
        defaultValues[propName] = getDefaultFormValue(propDetails)
      })
    }

    form.reset(defaultValues)
    setTestDialogVisible(true)
  }

  // 处理测试工具
  const handleTestTool = async (data: Record<string, MCPFormValue>) => {
    if (!currentTestingTool) {
      toast.warning('没有选中的测试工具')
      return
    }

    try {
      setIsTesting(true)
      const toolName = currentTestingTool.name
      const payload: Record<string, unknown> = { ...data }

      // 处理对象和数组类型的参数
      if (currentTestingTool.inputSchema?.properties) {
        Object.keys(currentTestingTool.inputSchema.properties).forEach((propName) => {
          const propDetails = currentTestingTool.inputSchema!.properties![propName]
          const propValue = payload[propName]

          if (propValue === '') {
            delete payload[propName]
            return
          }

          if (
            (propDetails.type === 'object' || propDetails.type === 'array') &&
            typeof propValue === 'string'
          ) {
            try {
              payload[propName] = JSON.parse(propValue)
            } catch (e) {
              toast.error(`参数 ${propName} 的JSON格式无效: ${e}`)
              throw new Error(`参数 ${propName} JSON无效`)
            }
          }
        })
      }

      const response = await mcpTest({
        name: toolName,
        arguments: payload,
      })

      setApiResponse(response)
      toast.success('API调用成功')
    } catch (error) {
      console.error('测试工具失败:', error)
      toast.error('测试失败，请重试')
    } finally {
      setIsTesting(false)
    }
  }

  // 渲染参数输入组件
  const renderParameterInput = (propName: string, propDetails: MCPToolInputProperty) => {
    const isRequired = currentTestingTool?.inputSchema?.required?.includes(propName)
    const enumOptions = Array.isArray(propDetails.enum) ? propDetails.enum : []

    if (propDetails.type === 'string' && enumOptions.length === 0) {
      return (
        <FormField
          control={form.control}
          name={propName}
          rules={isRequired ? { required: `请输入 ${propDetails.description || propName}` } : {}}
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                {propDetails.description || propName}
                {isRequired && <span className="text-red-500 ml-1">*</span>}
              </FormLabel>
              <FormControl>
                <Input
                  name={field.name}
                  ref={field.ref}
                  onBlur={field.onBlur}
                  disabled={field.disabled}
                  placeholder={propDetails.description || `请输入${propName}`}
                  value={typeof field.value === 'string' ? field.value : ''}
                  onChange={(event) => field.onChange(event.target.value)}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      )
    }

    if (propDetails.type === 'number') {
      return (
        <FormField
          control={form.control}
          name={propName}
          rules={isRequired ? { required: `请输入 ${propDetails.description || propName}` } : {}}
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                {propDetails.description || propName}
                {isRequired && <span className="text-red-500 ml-1">*</span>}
              </FormLabel>
              <FormControl>
                <Input
                  type="number"
                  name={field.name}
                  ref={field.ref}
                  onBlur={field.onBlur}
                  disabled={field.disabled}
                  placeholder={propDetails.description || `请输入数字${propName}`}
                  value={typeof field.value === 'number' ? field.value : ''}
                  onChange={(event) =>
                    field.onChange(
                      event.target.value === '' ? '' : Number(event.target.value)
                    )
                  }
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      )
    }

    if (propDetails.type === 'boolean') {
      return (
        <FormField
          control={form.control}
          name={propName}
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                {propDetails.description || propName}
                {isRequired && <span className="text-red-500 ml-1">*</span>}
              </FormLabel>
              <Select
                onValueChange={(value) => field.onChange(value === 'true')}
                value={typeof field.value === 'boolean' ? String(field.value) : undefined}
              >
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder={propDetails.description || '请选择'} />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem value="true">True</SelectItem>
                  <SelectItem value="false">False</SelectItem>
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />
      )
    }

    if (propDetails.type === 'string' && enumOptions.length > 0) {
      return (
        <FormField
          control={form.control}
          name={propName}
          rules={isRequired ? { required: `请选择 ${propDetails.description || propName}` } : {}}
          render={({ field }) => (
            <FormItem>
              <FormLabel>
                {propDetails.description || propName}
                {isRequired && <span className="text-red-500 ml-1">*</span>}
              </FormLabel>
              <Select
                onValueChange={field.onChange}
                value={typeof field.value === 'string' ? field.value : undefined}
              >
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder={propDetails.description || `请选择${propName}`} />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  {enumOptions.map((enumValue: string) => (
                    <SelectItem key={enumValue} value={enumValue}>
                      {enumValue}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />
      )
    }

    // 默认为 textarea（对象、数组等复杂类型）
    return (
      <FormField
        control={form.control}
        name={propName}
        rules={isRequired ? { required: `请输入 ${propDetails.description || propName}` } : {}}
        render={({ field }) => (
          <FormItem>
            <FormLabel>
              {propDetails.description || propName}
              {isRequired && <span className="text-red-500 ml-1">*</span>}
            </FormLabel>
            <FormControl>
              <Textarea
                name={field.name}
                ref={field.ref}
                onBlur={field.onBlur}
                disabled={field.disabled}
                placeholder={`${propDetails.description || propName} (请输入JSON格式)`}
                className="min-h-[80px]"
                value={typeof field.value === 'string' ? field.value : ''}
                onChange={(event) => field.onChange(event.target.value)}
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        )}
      />
    )
  }

  // 渲染 API 响应
  const renderApiResponse = () => {
    if (!apiResponse) return null

    const normalizedResponse =
      Array.isArray(apiResponse) && apiResponse.length === 1 ? apiResponse[0] : apiResponse

    if (typeof normalizedResponse === 'string') {
      return (
        <pre className="bg-secondary p-3 rounded whitespace-pre-wrap break-words overflow-y-auto">
          {normalizedResponse}
        </pre>
      )
    }

    if (Array.isArray(normalizedResponse)) {
      return (
        <pre className="bg-secondary p-3 rounded whitespace-pre-wrap break-words overflow-y-auto">
          {JSON.stringify(normalizedResponse, null, 2)}
        </pre>
      )
    }

    if (
      normalizedResponse.type === 'image' &&
      (typeof normalizedResponse.content === 'string' || typeof normalizedResponse.data === 'string')
    ) {
      const imageSrc =
        normalizedResponse.content ||
        `data:${normalizedResponse.mimeType || 'image/png'};base64,${normalizedResponse.data}`

      return (
        <img
          className="max-w-full max-h-[300px] object-contain"
          src={imageSrc}
          alt="API Response"
        />
      )
    }

    if (
      normalizedResponse.type === 'text' &&
      (typeof normalizedResponse.content === 'string' || typeof normalizedResponse.text === 'string')
    ) {
      return (
        <pre className="bg-secondary p-3 rounded whitespace-pre-wrap break-words overflow-y-auto">
          {normalizedResponse.content || normalizedResponse.text}
        </pre>
      )
    }

    return (
      <pre className="bg-secondary p-3 rounded whitespace-pre-wrap break-words overflow-y-auto">
        {JSON.stringify(normalizedResponse, null, 2)}
      </pre>
    )
  }

  return (
    <div className="space-y-6">
      <PageHeader title="MCP 工具测试" description="测试 MCP (Model Context Protocol) 工具" />

      {/* MCP 服务器配置 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center justify-between">
            <span>MCP 服务器配置示例</span>
            <Button
              variant="outline"
              size="sm"
              onClick={copyMcpConfig}
              className="flex items-center gap-2"
            >
              <Copy className="h-4 w-4" />
              复制配置
            </Button>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <pre className="font-mono whitespace-pre-wrap break-words bg-secondary p-3 rounded text-muted-foreground">
            {mcpServerConfig}
          </pre>
        </CardContent>
      </Card>

      {/* MCP 工具列表 */}
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {isLoading ? (
          <div className="col-span-full text-center py-8">
            <p className="text-muted-foreground">加载中...</p>
          </div>
        ) : mcpTools.length === 0 ? (
          <div className="col-span-full text-center py-8">
            <p className="text-muted-foreground">暂无 MCP 工具</p>
          </div>
        ) : (
          mcpTools.map((tool) => (
            <Card key={tool.name} className="flex flex-col">
              <CardHeader>
                <CardTitle className="flex items-center justify-between">
                  <span className="truncate">{tool.name}</span>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => openTestDialog(tool)}
                    className="flex items-center gap-2 flex-shrink-0"
                  >
                    <Play className="h-4 w-4" />
                    测试
                  </Button>
                </CardTitle>
              </CardHeader>
              <CardContent className="flex-1">
                <p className="text-sm text-muted-foreground mb-3">{tool.description}</p>

                {tool.inputSchema?.properties &&
                Object.keys(tool.inputSchema.properties).length > 0 ? (
                  <div className="space-y-2">
                    <div className="flex items-center gap-2">
                      <Settings className="h-4 w-4" />
                      <span className="text-sm font-medium">
                        参数列表 ({Object.keys(tool.inputSchema.properties).length})
                      </span>
                    </div>
                    <div className="space-y-2 max-h-32 overflow-y-auto">
                      {Object.entries(tool.inputSchema.properties).map(
                        ([propName, propDetails]: [string, MCPToolInputProperty]) => (
                          <div
                            key={propName}
                            className="flex flex-col p-2 bg-secondary rounded border"
                          >
                            <div className="flex items-center justify-between">
                              <div className="flex items-center gap-2">
                                <span className="font-medium text-sm">{propName}</span>
                                {tool.inputSchema?.required?.includes(propName) && (
                                  <span className="text-red-500 text-xs">*</span>
                                )}
                              </div>
                              <Badge variant="secondary" className="text-xs">
                                {propDetails.type}
                              </Badge>
                            </div>
                            <p className="text-xs text-muted-foreground mt-1 line-clamp-2">
                              {propDetails.description || '无描述'}
                            </p>
                          </div>
                        )
                      )}
                    </div>
                  </div>
                ) : (
                  <div className="text-center py-4 text-muted-foreground">
                    <span className="text-sm italic">无输入参数</span>
                  </div>
                )}
              </CardContent>
            </Card>
          ))
        )}
      </div>

      {/* 测试对话框 */}
      <Dialog open={testDialogVisible} onOpenChange={setTestDialogVisible}>
        <DialogContent className="max-w-2xl max-h-[80vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>
              {currentTestingTool ? `${currentTestingTool.name} - 参数测试` : '参数测试'}
            </DialogTitle>
          </DialogHeader>

          {currentTestingTool && (
            <Form {...form}>
              <form onSubmit={form.handleSubmit(handleTestTool)} className="space-y-4">
                {currentTestingTool.inputSchema?.properties &&
                  Object.entries(currentTestingTool.inputSchema.properties).map(
                    ([propName, propDetails]: [string, MCPToolInputProperty]) =>
                      renderParameterInput(propName, propDetails)
                  )}

                {apiResponse && (
                  <div className="mt-6 p-4 border border-border rounded bg-secondary">
                    <h4 className="text-base font-medium mb-3">API 返回结果:</h4>
                    {renderApiResponse()}
                  </div>
                )}

                <DialogFooter>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => setTestDialogVisible(false)}
                  >
                    取消
                  </Button>
                  <Button type="submit" disabled={isTesting}>
                    {isTesting ? '测试中...' : '测试'}
                  </Button>
                </DialogFooter>
              </form>
            </Form>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}
