import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import {
  Key,
  Plus,
  Copy,
  Trash2,
  Loader2
} from 'lucide-react'
import { ApiDocumentationLayout } from '@/components/api-documentation'
import { copyText } from '@/lib/clipboard'
import {
  type AgentResponse as Agent,
  createApiKey,
  deleteApiKey,
  getApiKeyList,
  type CreateApiKeyRequest,
} from '../api'
import type { ApiKey } from '../types'
import { createAgentApiDocumentationConfig } from '../config/api-documentation-config'

interface AgentApiAccessProps {
  agent: Agent
}

export function AgentApiAccess({ agent }: AgentApiAccessProps) {
  const [isApiKeyDialogOpen, setIsApiKeyDialogOpen] = useState(false)
  const [isCreateKeyDialogOpen, setIsCreateKeyDialogOpen] = useState(false)
  const [newKeyName, setNewKeyName] = useState('')
  const [newKeyDescription, setNewKeyDescription] = useState('')
  const [createdKey, setCreatedKey] = useState<string | null>(null)
  const [showCreatedKey, setShowCreatedKey] = useState(false)

  const queryClient = useQueryClient()

  // 获取API密钥列表 - 只在Dialog打开时加载
  const {
    data: apiKeysData,
    isLoading: isLoadingKeys,
  } = useQuery({
    queryKey: ['apiKeys', agent.uuid],
    queryFn: () => getApiKeyList({ page: 1, pageSize: 100 }),
    enabled: !!agent.uuid && isApiKeyDialogOpen,
  })

  const apiKeys = (apiKeysData?.list || []).filter((key: ApiKey) =>
    key.allowedAgents?.includes(agent.uuid || '')
  )

  // 创建API密钥
  const createKeyMutation = useMutation({
    mutationFn: (data: CreateApiKeyRequest) => createApiKey(data),
    onSuccess: (response) => {
      toast.success('API密钥创建成功')
      setCreatedKey(response.key)
      setShowCreatedKey(true)
      setIsCreateKeyDialogOpen(false)
      setNewKeyName('')
      setNewKeyDescription('')
      queryClient.invalidateQueries({ queryKey: ['apiKeys', agent.uuid] })
    },
    onError: (error) => {
      toast.error(`创建API密钥失败: ${error.message}`)
    },
  })

  // 删除API密钥
  const deleteKeyMutation = useMutation({
    mutationFn: (id: number) => deleteApiKey(id),
    onSuccess: () => {
      toast.success('API密钥删除成功')
      queryClient.invalidateQueries({ queryKey: ['apiKeys', agent.uuid] })
    },
    onError: (error) => {
      toast.error(`删除API密钥失败: ${error.message}`)
    },
  })

  const handleCreateKey = () => {
    if (!newKeyName.trim()) {
      toast.error('请输入密钥名称')
      return
    }

    if (!agent.uuid) {
      toast.error('Agent UUID 缺失')
      return
    }

    createKeyMutation.mutate({
      name: newKeyName.trim(),
      description: newKeyDescription.trim() || undefined,
      allowedAgents: [agent.uuid],
    })
  }

  const handleCopyText = async (text: string, message: string) => {
    if (await copyText(text)) {
      toast.success(message)
    } else {
      toast.error('复制失败，请手动复制')
    }
  }

  const baseUrl = `${import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'}/agent/v1`

  // 创建API文档配置
  const apiDocConfig = createAgentApiDocumentationConfig(agent.uuid || '', baseUrl)

  // 头部操作按钮
  const headerActions = (
    <Dialog open={isApiKeyDialogOpen} onOpenChange={setIsApiKeyDialogOpen}>
      <DialogTrigger asChild>
        <Button variant="outline" size="lg">
          <Key className="h-4 w-4 mr-2" />
          API 密钥
        </Button>
      </DialogTrigger>
      <DialogContent className="max-w-6xl w-[90vw] sm:max-w-6xl h-[75vh] max-h-[75vh] overflow-y-auto flex flex-col">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Key className="h-5 w-5" />
            API密钥管理
          </DialogTitle>
          <DialogDescription>
            创建和管理用于访问 {agent.name} 的API密钥
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          {/* 创建密钥按钮 */}
          <div className="flex justify-end">
            <Dialog open={isCreateKeyDialogOpen} onOpenChange={setIsCreateKeyDialogOpen}>
              <DialogTrigger asChild>
                <Button>
                  <Plus className="h-4 w-4 mr-2" />
                  创建密钥
                </Button>
              </DialogTrigger>
              <DialogContent className="max-w-xl sm:max-w-xl">
                <DialogHeader>
                  <DialogTitle>创建API密钥</DialogTitle>
                  <DialogDescription>
                    为 {agent.name} 创建一个新的API密钥
                  </DialogDescription>
                </DialogHeader>
                <div className="space-y-4">
                  <div>
                    <Label htmlFor="keyName">密钥名称</Label>
                    <Input
                      id="keyName"
                      value={newKeyName}
                      onChange={(e) => setNewKeyName(e.target.value)}
                      placeholder="例如：生产环境密钥"
                      className="mt-1"
                    />
                  </div>
                  <div>
                    <Label htmlFor="keyDescription">描述（可选）</Label>
                    <Textarea
                      id="keyDescription"
                      value={newKeyDescription}
                      onChange={(e) => setNewKeyDescription(e.target.value)}
                      placeholder="描述这个密钥的用途"
                      className="mt-1"
                      rows={3}
                    />
                  </div>
                  <div className="flex justify-end gap-2">
                    <Button
                      variant="outline"
                      onClick={() => setIsCreateKeyDialogOpen(false)}
                    >
                      取消
                    </Button>
                    <Button
                      onClick={handleCreateKey}
                      disabled={createKeyMutation.isPending}
                    >
                      {createKeyMutation.isPending && (
                        <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                      )}
                      创建
                    </Button>
                  </div>
                </div>
              </DialogContent>
            </Dialog>
          </div>

          {/* 显示新创建的密钥 */}
          {createdKey && showCreatedKey && (
            <Card className="border-green-200 bg-green-50">
              <CardHeader className="pb-3">
                <CardTitle className="text-green-800 text-lg">
                  API密钥创建成功！
                </CardTitle>
                <CardDescription className="text-green-700">
                  请保存您的API密钥，它只会显示一次。
                </CardDescription>
              </CardHeader>
              <CardContent className="pt-0">
                <div className="flex items-center gap-2 p-3 bg-white rounded border">
                  <code className="flex-1 text-sm font-mono break-all">{createdKey}</code>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => handleCopyText(createdKey, 'API密钥已复制到剪贴板')}
                  >
                    <Copy className="h-4 w-4" />
                  </Button>
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  className="mt-3"
                  onClick={() => setShowCreatedKey(false)}
                >
                  我已保存
                </Button>
              </CardContent>
            </Card>
          )}

          {/* API密钥列表 */}
          {isLoadingKeys ? (
            <div className="flex justify-center py-8">
              <Loader2 className="h-6 w-6 animate-spin" />
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>名称</TableHead>
                  <TableHead>密钥</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead>使用次数</TableHead>
                  <TableHead>最后使用</TableHead>
                  <TableHead className="w-32">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {apiKeys.length ? (
                  apiKeys.map((key) => (
                    <TableRow key={key.id}>
                      <TableCell className="font-medium">{key.name}</TableCell>
                      <TableCell>
                        <code className="text-sm bg-muted px-2 py-1 rounded">
                          {key.keyPreview}
                        </code>
                      </TableCell>
                      <TableCell>
                        <Badge variant={key.isActive ? 'default' : 'secondary'}>
                          {key.isActive ? '启用' : '禁用'}
                        </Badge>
                      </TableCell>
                      <TableCell>{key.usageCount}</TableCell>
                      <TableCell>{key.lastUsedAt || '从未使用'}</TableCell>
                      <TableCell>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => deleteKeyMutation.mutate(key.id)}
                          disabled={deleteKeyMutation.isPending}
                          title="删除密钥"
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell colSpan={6} className="text-center py-8 text-muted-foreground">
                      暂无API密钥，点击"创建密钥"开始使用
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )

  return (
    <ApiDocumentationLayout
      config={{
        ...apiDocConfig,
        headerActions
      }}
    />
  )
}
